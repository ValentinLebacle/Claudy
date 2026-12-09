// Firmware Claude Companion — protocole 1 (docs/PROTOCOL.md) + animation de démarrage.
// L'écran n'est pas encore branché : la pose est affichée sur le port série en build de prévisualisation.

#include <Arduino.h>

#include "boot_anim.h"

static const char FW_VERSION[] = "0.0.2";
static const int PROTO = 1;
static const size_t MAX_LINE = 128;

static char rx[MAX_LINE];
static size_t rx_len = 0;

static BootAnim boot;

// CRC-8, polynôme 0x07, init 0x00 (voir PROTOCOL.md §2)
static uint8_t crc8(const char *data, size_t len) {
  uint8_t crc = 0x00;
  for (size_t i = 0; i < len; i++) {
    crc ^= (uint8_t)data[i];
    for (int b = 0; b < 8; b++) {
      crc = (crc & 0x80) ? (uint8_t)((crc << 1) ^ 0x07) : (uint8_t)(crc << 1);
    }
  }
  return crc;
}

static const char *stageName() {
  switch (boot.stage()) {
    case BootStage::SLEEP: return "SLEEP";
    case BootStage::WAKE: return "WAKE";
    default: return "IDLE";
  }
}

// Envoie "<payload>*<CRC8 hex>\n"
static void send_line(const String &payload) {
  char suffix[4];
  snprintf(suffix, sizeof(suffix), "*%02X", crc8(payload.c_str(), payload.length()));
  Serial.print(payload);
  Serial.print(suffix);
  Serial.print('\n');
}

static void reply_err(const char *code) { send_line(String("ERR ") + code); }

// Traite une ligne reçue, sans le '\n'
static void handle_line(const char *line) {
  const char *star = strrchr(line, '*');
  if (!star || star - line < 1 || strlen(star) != 3) {
    reply_err("BAD_FORMAT");
    return;
  }
  size_t payload_len = star - line;
  uint8_t expected = (uint8_t)strtol(star + 1, nullptr, 16);
  if (crc8(line, payload_len) != expected) {
    reply_err("BAD_CRC");
    return;
  }

  String cmd(line);
  cmd = cmd.substring(0, payload_len);
  String state = stageName();

  if (cmd.startsWith("HELLO")) {
    if (cmd.indexOf("proto=1") < 0) {
      send_line(String("ERR PROTO ") + PROTO);
      return;
    }
    send_line(String("HELLO fw=") + FW_VERSION + " proto=1 pack=none state=" + state);
  } else if (cmd == "PING") {
    send_line(String("STATUS pong state=") + state);
  } else if (cmd == "STATUS") {
    send_line(String("STATUS fw=") + FW_VERSION + " proto=1 pack=none state=" + state +
              " uptime=" + String(millis() / 1000) + " cpu=" + String(getCpuFrequencyMhz()) +
              " heap_free=" + String(ESP.getFreeHeap()) + " heap_total=" + String(ESP.getHeapSize()) +
              " sketch=" + String(ESP.getSketchSize()) + " sketch_free=" + String(ESP.getFreeSketchSpace()));
  } else {
    send_line("ERR UNKNOWN_CMD");
  }
}

void setup() {
  Serial.begin(115200);
  delay(1500);  // laisse le temps à l'hôte d'ouvrir le port

  // Claudy dort pendant l'initialisation, puis se réveille.
  boot.start(millis());
  // Initialisation (écran, protocole...) : ici, prête immédiatement.
  boot.markReady();

  send_line(String("HELLO fw=") + FW_VERSION + " proto=1 pack=none state=" + stageName());
}

void loop() {
  unsigned long now = millis();

  // Animation de démarrage (le rendu écran viendra ici quand l'écran sera branché).
  Pose pose = boot.update(now);

#ifdef BOOT_PREVIEW
  static unsigned long last_print = 0;
  if (now - last_print >= 100) {
    last_print = now;
    Serial.printf("PREVIEW t=%lu stage=%s eye=%.2f mouth_open=%.2f curve=%.2f brow=%.2f pupil=%.2f,%.2f\n",
                  now, stageName(), pose.eyeOpen, pose.mouthOpen, pose.mouthCurve, pose.browTilt,
                  pose.pupilX, pose.pupilY);
  }
#else
  (void)pose;
#endif

  while (Serial.available()) {
    char c = (char)Serial.read();
    if (c == '\r') continue;
    if (c == '\n') {
      rx[rx_len] = '\0';
      if (rx_len > 0) handle_line(rx);
      rx_len = 0;
    } else if (rx_len < MAX_LINE - 1) {
      rx[rx_len++] = c;
    } else {
      rx_len = 0;
      reply_err("BAD_FORMAT");
    }
  }
}

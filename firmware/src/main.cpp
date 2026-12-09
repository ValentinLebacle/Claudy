// Test de liaison (protocole 1, voir docs/PROTOCOL.md).
// Ne pilote pas d'écran : valide seulement USB série + commandes + CRC-8.

#include <Arduino.h>

static const char FW_VERSION[] = "0.0.1";
static const int PROTO = 1;
static const size_t MAX_LINE = 128;

static char rx[MAX_LINE];
static size_t rx_len = 0;
static unsigned long last_ping_ms = 0;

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

// Envoie "<payload>*<CRC8 hex>\n"
static void send_line(const String &payload) {
  char suffix[4];
  snprintf(suffix, sizeof(suffix), "*%02X", crc8(payload.c_str(), payload.length()));
  Serial.print(payload);
  Serial.print(suffix);
  Serial.print('\n');
}

static void reply_err(const char *code) {
  send_line(String("ERR ") + code);
}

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

  if (cmd.startsWith("HELLO")) {
    if (cmd.indexOf("proto=1") < 0) {
      send_line(String("ERR PROTO ") + PROTO);
      return;
    }
    send_line(String("HELLO fw=") + FW_VERSION + " proto=1 pack=none state=BOOT");
  } else if (cmd == "PING") {
    last_ping_ms = millis();
    send_line(String("STATUS pong state=BOOT"));
  } else if (cmd == "STATUS") {
    send_line(String("STATUS fw=") + FW_VERSION + " proto=1 pack=none state=BOOT uptime=" +
              String(millis() / 1000));
  } else {
    send_line("ERR UNKNOWN_CMD");
  }
}

void setup() {
  Serial.begin(115200);
  delay(1500);  // laisse le temps à l'hôte d'ouvrir le port
  send_line(String("HELLO fw=") + FW_VERSION + " proto=1 pack=none state=BOOT");
}

void loop() {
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

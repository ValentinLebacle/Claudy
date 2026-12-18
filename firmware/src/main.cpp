// Firmware Claudy — protocole 1 (docs/PROTOCOL.md).
// Démarrage (sommeil puis réveil), notifications NOTE/CLEAR, bouton et INPUT (ADR-026).
// L'écran n'est pas encore branché : en build de prévisualisation, la pose et les notes sont affichées sur le port série.

#include <Arduino.h>
#include <Preferences.h>

#include "anims.h"
#include "boot_anim.h"
#include "button.h"
#include "display.h"
#include "idle.h"
#include "notes.h"
#include "props.h"
#include "reaction.h"
#include "watch.h"

static const char FW_VERSION[] = "0.0.12";
static const int PROTO = 1;
static const size_t MAX_LINE = 128;
static const size_t MAX_TEXT = 40;

static char rx[MAX_LINE];
static size_t rx_len = 0;

static BootAnim boot;
static Button button;
static Display lcd;
static NoteQueue notes;
static Reaction reaction;
static IdleLife idle;
static WatchLook watch;
static PropLayer props;
static Pose last_pose{1.0f, 0.0f, 0.0f, 0.0f, 0.2f, 0.0f};

// Sortie d'usine (ADR-035) : état gardé en flash (NVS), il survit à la coupure de courant.
// Présent : Claudy dort « dans sa boîte » jusqu'au premier appui, puis joue le premier
// réveil ; l'état n'est effacé qu'à la fin de cette animation.
static Preferences prefs;
static bool factory = false;
static bool unboxing = false;  // animation de premier réveil en cours
// Sauts de l'animation de premier réveil (décalage vertical du visage).
static bool hop_on = false;
static unsigned long hop_t0 = 0;
static uint16_t hop_start = 0, hop_ms = 1;
static uint8_t hop_n = 0;
static float hop_px = 0.0f;

static void setFactory(bool on) {
  factory = on;
  prefs.putBool("factory", on);
}

// Prénom du propriétaire (ADR-042) : 1 à 12 caractères A-Z a-z 0-9 '-', gardé en NVS (clé `owner`).
static const size_t MAX_NAME = 12;
static const uint16_t NAME_REF = 65535;  // référence réservée à la note locale (PROTOCOL.md §4.2)
static bool validName(const String &n) {
  if (n.length() < 1 || n.length() > MAX_NAME) return false;
  for (size_t i = 0; i < n.length(); i++) {
    char c = n[i];
    if (!isalnum((unsigned char)c) && c != '-') return false;
  }
  return true;
}

// Humeur de base (MOOD, PROTOCOL.md §4.3) : normal, surveillance (PC verrouillé), sommeil (PC en veille).
enum class Mood : uint8_t { NORMAL, WATCH, SLEEP };
static Mood mood = Mood::NORMAL;
static Pose mood_from{1.0f, 0.0f, 0.0f, 0.0f, 0.2f, 0.0f};
static unsigned long mood_t0 = 0;

// Mode chill (ADR-032) : après un long moment sans rien (aucune note, aucun appui,
// aucun changement d'humeur), Claudy se détend : paupières lourdes, regard qui
// dérive lentement, clignements alanguis. Tout événement le fait revenir.
#ifndef CHILL_AFTER_MS
#define CHILL_AFTER_MS 600000UL  // 10 min
#endif
static unsigned long last_activity = 0;
static float chill = 0.0f;  // 0 = normal, 1 = chill complet
static bool chill_forced = false;  // MOOD chill : sans attendre le délai

// Pose détendue, à partir de la pose courante.
static Pose chillPose(const Pose &p, unsigned long now) {
  Pose c = p;
  c.eyeOpen = 0.5f;
  // Le regard dérive lentement, un peu vers le bas (deux sinus lents, pas de boucle visible).
  float t = (float)now;
  c.pupilX = 0.45f * sinf(t * 2.0f * (float)M_PI / 23000.0f) + 0.15f * sinf(t * 2.0f * (float)M_PI / 9100.0f);
  c.pupilY = 0.25f + 0.1f * sinf(t * 2.0f * (float)M_PI / 17000.0f);
  c.browTilt = 0.0f;
  return c;
}

// Humeur « seul » (ADR-039) : décidée par la carte quand le PC se tait (le cœur envoie
// PING toutes les 5 s). Pas en sommeil, ni dans sa boîte.
#ifndef ALONE_AFTER_MS
#define ALONE_AFTER_MS 15000UL
#endif
// Après un appui quand il est seul : il vit normalement ce temps-là, puis, toujours
// sans PC, il recommence à chercher.
#ifndef ALONE_PRESS_MS
#define ALONE_PRESS_MS 60000UL
#endif
enum class Alone : uint8_t { NO, NOTICE, RESIGNED };
static Alone alone = Alone::NO;
static unsigned long last_rx = 0;       // dernière ligne valide du PC
static unsigned long alone_t0 = 0;      // début de la pose résignée
static unsigned long alone_hold = 0;    // pas seul avant cet instant (après un appui)
static bool pcSilent(unsigned long now) { return now - last_rx >= ALONE_AFTER_MS; }

// Éléments autorisés par l'animation en cours (AnimDef::features).
static uint8_t reaction_features = FT_EYES;

static const char *moodName() {
  switch (mood) {
    case Mood::WATCH: return "watch";
    case Mood::SLEEP: return "sleep";
    default: return "normal";
  }
}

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

static void reply_err(const String &code) { send_line(String("ERR ") + code); }

static void playAnim(uint8_t id, unsigned long now) {
  const AnimDef *def = findAnim(id);
  if (!def) return;
  reaction.play(def->keys, def->count, last_pose, now);
  props.play(def->tracks, def->track_count, now);
  reaction_features = def->features;
  hop_on = true;
  hop_t0 = now;
  if (id == ANIM_FIRST_WAKE) {
    hop_start = FIRST_WAKE_HOP_T0, hop_ms = FIRST_WAKE_HOP_MS, hop_n = FIRST_WAKE_HOPS, hop_px = FIRST_WAKE_HOP_PX;
  } else if (id == ANIM_ALONE_BACK) {
    hop_start = ALONE_BACK_HOP_T0, hop_ms = ALONE_BACK_HOP_MS, hop_n = ALONE_BACK_HOPS, hop_px = ALONE_HOP_PX;
  } else if (id == ANIM_ALONE_HELLO) {
    hop_start = ALONE_HELLO_HOP_T0, hop_ms = ALONE_HELLO_HOP_MS, hop_n = ALONE_HELLO_HOPS, hop_px = ALONE_HOP_PX;
  } else {
    hop_on = false;
  }
}

// Sauts (premier réveil, joie de l'humeur « seul ») : rebonds paraboliques, en pixels
// de grille vers le haut.
static float hopOffset(unsigned long now) {
  if (!hop_on) return 0.0f;
  unsigned long t = now - hop_t0;
  if (t < hop_start || t >= (unsigned long)hop_start + hop_n * hop_ms) return 0.0f;
  float u = (float)((t - hop_start) % hop_ms) / hop_ms;
  return hop_px * 4.0f * u * (1.0f - u);
}

// Notes compatibles avec l'humeur (ADR-031) : un Claudy menaçant ne porte pas de
// casquette d'aviateur. En surveillance, seules les alertes (priorité 60 et plus)
// s'affichent ; endormi, seuls les messages système (90 et plus). Les autres restent
// dans la file, invisibles, et réapparaissent au retour à la normale si elles n'ont
// pas expiré.
static uint8_t moodMinPrio() {
  if (factory) return 100;  // dans sa boîte : aucune note (ADR-035)
  // PC muet depuis 15 s (ADR-039) : ses notes sont masquées, pas supprimées ; elles
  // reviennent avec lui si elles n'ont pas expiré.
  if (pcSilent(millis())) return 100;
  switch (mood) {
    case Mood::WATCH: return 60;
    case Mood::SLEEP: return 90;
    default: return 0;
  }
}

static uint16_t shown_ref = 0;          // note visible à l'écran (0 = aucune)
static unsigned long shown_at = 0;      // instant de son apparition

static bool noteVisible(const Note &n) { return n.valid && n.prio >= moodMinPrio(); }

#ifdef SCREEN_MIRROR
// Note affichée, pour le simulateur d'écran (ligne SCR, docs/PROTOCOL.md §4.9).
static void sendNoteMirror() {
  const Note &n = notes.current();
  if (shown_ref != 0 && n.valid && n.ref == shown_ref) {
    send_line(String("SCR note ref=") + n.ref + " prio=" + n.prio + " act=" + (n.act ? 1 : 0) +
              " anim=" + n.anim + " text=" + n.text);
  } else {
    send_line("SCR note ref=0");
  }
}
#endif

// Recalcule ce qui est affiché : après un changement de note, d'humeur ou un réveil.
static void onNoteChanged(unsigned long now) {
  const Note &n = notes.current();
  bool awake = boot.stage() == BootStage::DONE;
  uint16_t ref = noteVisible(n) ? n.ref : 0;
  if (ref != shown_ref) {
    shown_ref = ref;
    shown_at = now;
    last_activity = now;
    // Endormi, une note n'ouvre pas les yeux : seul le texte apparaît.
    if (ref != 0 && awake) playAnim(n.anim, now);
#ifdef SCREEN_MIRROR
    sendNoteMirror();
#endif
  }
  // Costume (casquette d'aviateur…) : seulement éveillé et d'humeur normale (ADR-030, ADR-031).
  const AnimDef *def = (ref != 0 && awake && mood == Mood::NORMAL) ? findAnim(n.anim) : nullptr;
  if (def && def->costume != PROP_NONE) props.setCostume(def->costume, shown_at + def->costume_from);
  else props.setCostume(PROP_NONE, now);
#ifdef BOOT_PREVIEW
  if (n.valid) {
    Serial.printf("PREVIEW note ref=%u prio=%u act=%d anim=%u text=%s\n", n.ref, n.prio, n.act ? 1 : 0, n.anim, n.text);
  } else {
    Serial.println("PREVIEW note none");
  }
#endif
}

// Entier décimal dans [minv, maxv]
static bool parseRange(const String &s, long minv, long maxv, long &out) {
  if (s.length() == 0 || s.length() > 6) return false;
  for (size_t i = 0; i < s.length(); i++) {
    if (!isDigit(s[i])) return false;
  }
  out = s.toInt();
  return out >= minv && out <= maxv;
}

// NOTE ref=<n> prio=<p> ttl=<s> anim=<id> act=<0|1> text=<texte>   (PROTOCOL.md §4.2)
static void handleNote(const String &args, unsigned long now) {
  int tpos = args.indexOf("text=");
  if (tpos < 0) {
    reply_err("BAD_FORMAT");
    return;
  }
  String head = args.substring(0, tpos);
  String text = args.substring(tpos + 5);

  long ref = -1, prio = -1, ttl = -1, anim = -1, act = -1;
  int start = 0;
  while (start < (int)head.length()) {
    int sp = head.indexOf(' ', start);
    if (sp < 0) sp = head.length();
    String tok = head.substring(start, sp);
    start = sp + 1;
    if (tok.length() == 0) continue;
    int eq = tok.indexOf('=');
    if (eq < 0) {
      reply_err("BAD_FORMAT");
      return;
    }
    String k = tok.substring(0, eq);
    String v = tok.substring(eq + 1);
    bool ok = true;
    if (k == "ref") ok = parseRange(v, 1, 65535, ref);
    else if (k == "prio") ok = parseRange(v, 0, 99, prio);
    else if (k == "ttl") ok = parseRange(v, 1, 600, ttl);
    else if (k == "anim") ok = parseRange(v, 0, 255, anim);
    else if (k == "act") ok = parseRange(v, 0, 1, act);
    // Clé inconnue : ignorée (ajout compatible, PROTOCOL.md §8)
    if (!ok) {
      reply_err("BAD_FORMAT");
      return;
    }
  }
  if (ref < 0 || prio < 0 || ttl < 0 || anim < 0 || act < 0) {
    reply_err("BAD_FORMAT");
    return;
  }

  // Texte : ASCII imprimable, 40 caractères au plus, une seule coupure de ligne '|'
  if (text.length() > MAX_TEXT) {
    reply_err("TEXT_TOO_LONG");
    return;
  }
  int bars = 0;
  for (size_t i = 0; i < text.length(); i++) {
    char c = text[i];
    if (c < 32 || c > 126) {
      reply_err("BAD_FORMAT");
      return;
    }
    if (c == '|') bars++;
  }
  if (bars > 1) {
    reply_err("TEXT_TOO_LONG");
    return;
  }

  Note n;
  n.valid = true;
  n.ref = (uint16_t)ref;
  n.prio = (uint8_t)prio;
  n.expires_at = now + (unsigned long)ttl * 1000UL;
  n.act = (act == 1);
  strncpy(n.text, text.c_str(), MAX_TEXT);
  n.text[MAX_TEXT] = '\0';

  // Animation inconnue : on répond l'erreur, mais le texte est affiché quand même.
  // Le bandeau plein écran (ADR-043) n'est pas dans la table : c'est l'écran qui le dessine.
  bool known = (anim == 0) || anim == ANIM_MARQUEE || findAnim((uint8_t)anim) != nullptr;
  n.anim = known ? (uint8_t)anim : 0;

  if (notes.push(n)) onNoteChanged(now);

  if (known) send_line("OK NOTE");
  else reply_err(String("UNKNOWN_ANIM ") + anim);
}

// CLEAR ref=<n>   (PROTOCOL.md §4.2) : toujours OK, même si la référence est inconnue.
static void handleClear(const String &args, unsigned long now) {
  long ref = -1;
  String a = args;
  a.trim();
  if (!a.startsWith("ref=") || !parseRange(a.substring(4), 1, 65535, ref)) {
    reply_err("BAD_FORMAT");
    return;
  }
  bool changed = notes.clear((uint16_t)ref);
  if (notes.update(now)) changed = true;
  if (changed) onNoteChanged(now);
  send_line("OK CLEAR");
}

// MOOD <normal|watch|sleep|chill>   (PROTOCOL.md §4.3, ADR-029, ADR-032)
// `chill` = humeur normale, mode chill tout de suite et sans délai (tests, simulateur).
static void handleMood(String name, unsigned long now) {
  name.trim();
  Mood m;
  chill_forced = (name == "chill");
  if (name == "normal" || name == "chill") m = Mood::NORMAL;
  else if (name == "watch") m = Mood::WATCH;
  else if (name == "sleep") m = Mood::SLEEP;
  else {
    reply_err(String("UNKNOWN_MOOD ") + name);
    return;
  }
  if (m != mood) {
    if (factory && !unboxing) {
      // Dans sa boîte (ADR-035) : l'humeur est mémorisée, elle ne le réveille pas.
    } else if (m == Mood::SLEEP) {
      boot.sleep(now);  // s'endort ; ne se réveillera qu'au prochain MOOD normal ou watch
    } else {
      if (mood == Mood::SLEEP) boot.markReady();  // réveil : même séquence qu'au démarrage
      if (m == Mood::WATCH) watch.start(now);
      mood_from = last_pose;
      mood_t0 = now;
      last_activity = now;
    }
    mood = m;
    onNoteChanged(now);  // masque ou réaffiche la note selon la nouvelle humeur
  }
  send_line("OK MOOD");
}

// Premier appui en sortie d'usine (ADR-035) : réveil immédiat, puis l'animation spéciale.
// L'état reste en flash jusqu'à la fin de l'animation (voir loop).
static void unbox(unsigned long now) {
  unboxing = true;
  // Une veille demandée par le PC pendant l'attente ne le rendort pas : sans PC
  // (batterie d'un nouveau propriétaire), personne ne le réveillerait.
  if (mood == Mood::SLEEP) mood = Mood::NORMAL;
  if (mood == Mood::WATCH) watch.start(now);
  boot.wakeNow();
  // Il salue son propriétaire (ADR-042) : note locale, au-dessus de toute note du PC (prio 0-99)
  // et visible malgré l'état « dans sa boîte » (moodMinPrio = 100).
  String name = prefs.getString("owner", "");
  if (name.length() > 0) {
    Note n;
    n.valid = true;
    n.ref = NAME_REF;
    n.prio = 100;
    n.expires_at = now + 12000UL;
    snprintf(n.text, sizeof(n.text), "Bonjour %s !|Je suis Claudy !", name.c_str());
    notes.push(n);
    onNoteChanged(now);
  }
  // Après la note : son anim 0 aurait arrêté le premier réveil.
  playAnim(ANIM_FIRST_WAKE, now);
}

// FACTORY [owner=<prénom>] | FACTORY off   (PROTOCOL.md §4.10, ADR-035, ADR-042)
static void handleFactory(String arg, unsigned long now) {
  arg.trim();
  bool named = arg.startsWith("owner=");
  if (named && !validName(arg.substring(6))) {
    reply_err("BAD_FORMAT");
  } else if (arg.length() == 0 || named) {
    prefs.putString("owner", named ? arg.substring(6) : String());  // sans prénom : on efface l'ancien
    setFactory(true);
    unboxing = false;
    send_line("OK FACTORY");
    // S'endort tout de suite, pour qu'on voie que c'est pris en compte.
    boot.sleep(now);
    reaction.play(nullptr, 0, last_pose, now);
    props.play(nullptr, 0, now);
    chill_forced = false;
    onNoteChanged(now);
  } else if (arg == "off") {
    bool boxed = factory && !unboxing;
    setFactory(false);
    unboxing = false;
    send_line("OK FACTORY");
    // Il dormait dans sa boîte : réveil habituel, sauf si le PC est en veille.
    if (boxed && mood != Mood::SLEEP) {
      if (mood == Mood::WATCH) watch.start(now);
      boot.markReady();
    }
    onNoteChanged(now);
  } else {
    reply_err("BAD_FORMAT");
  }
}

// Traite une ligne reçue, sans le '\n'
static void handle_line(const char *line, unsigned long now) {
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

  // Le PC parle : il n'est plus seul (ADR-039). Joie seulement s'il s'était résigné
  // ou cherchait encore ; une note qui arrive juste après prend le relais.
  bool was_silent = pcSilent(now);
  last_rx = now;
  if (was_silent) onNoteChanged(now);  // les notes masquées reviennent
  if (alone != Alone::NO) {
    alone = Alone::NO;
    if (boot.stage() == BootStage::DONE) playAnim(ANIM_ALONE_BACK, now);  // après : la joie d'abord
  }

  String cmd(line);
  cmd = cmd.substring(0, payload_len);
  String state = stageName();

  if (cmd.startsWith("HELLO")) {
    if (cmd.indexOf("proto=1") < 0) {
      send_line(String("ERR PROTO ") + PROTO);
      return;
    }
    send_line(String("HELLO fw=") + FW_VERSION + " proto=1 pack=builtin state=" + state + " factory=" + (factory ? 1 : 0));
  } else if (cmd == "PING") {
    send_line(String("STATUS pong state=") + state);
  } else if (cmd == "STATUS") {
    send_line(String("STATUS fw=") + FW_VERSION + " proto=1 pack=builtin state=" + state +
              " uptime=" + String(millis() / 1000) + " cpu=" + String(getCpuFrequencyMhz()) +
              " heap_free=" + String(ESP.getFreeHeap()) + " heap_total=" + String(ESP.getHeapSize()) +
              " sketch=" + String(ESP.getSketchSize()) + " sketch_free=" + String(ESP.getFreeSketchSpace()) + " factory=" + (factory ? 1 : 0));
  } else if (cmd.startsWith("NOTE ")) {
    handleNote(cmd.substring(5), now);
  } else if (cmd.startsWith("CLEAR ")) {
    handleClear(cmd.substring(6), now);
  } else if (cmd.startsWith("MOOD ")) {
    handleMood(cmd.substring(5), now);
  } else if (cmd == "FACTORY" || cmd.startsWith("FACTORY ")) {
    handleFactory(cmd.substring(7), now);
  } else {
    reply_err("UNKNOWN_CMD");
  }
}

void setup() {
  Serial.begin(115200);
  delay(1500);  // laisse le temps à l'hôte d'ouvrir le port

  button.begin();
#ifdef LCD_SELFTEST
  // Diagnostic de l'écran : chaque réglage SPI (reset matériel par RES entre deux)
  // affiche un nombre de bandes différent, 3 s chacun, en boucle.
  static const uint8_t modes[] = {SPI_MODE0, SPI_MODE3};
  static const uint32_t speeds[] = {40000000, 10000000, 1000000};
  for (;;) {
    uint8_t n = 0;
    for (uint8_t m : modes)
      for (uint32_t hz : speeds) {
        n++;
        lcd.mode = m;
        lcd.hz = hz;
        lcd.begin();
        lcd.bars(n);
        Serial.printf("LCDTEST %u bandes : mode=%u hz=%lu\n", n, m == SPI_MODE3 ? 3 : 0, (unsigned long)hz);
        delay(3000);
      }
  }
#endif
  lcd.begin();
  idle.begin(millis());

  prefs.begin("claudy", false);
  factory = prefs.getBool("factory", false);

  // Claudy dort pendant l'initialisation, puis se réveille.
  boot.start(millis());
  // Initialisation (écran, protocole...) : ici, prête immédiatement.
  // Sortie d'usine : pas de réveil, il attend le premier appui (ADR-035).
  if (!factory) boot.markReady();

  send_line(String("HELLO fw=") + FW_VERSION + " proto=1 pack=builtin state=" + stageName() + " factory=" + (factory ? 1 : 0));
}

void loop() {
  unsigned long now = millis();

  // Pose : démarrage ou sommeil d'abord, puis humeur, puis réaction par-dessus.
  Pose pose = boot.update(now);
  bool awake = (boot.stage() == BootStage::DONE);
  bool asleep = (boot.stage() == BootStage::SLEEP);
  // Fin du réveil : fondu de la pose neutre vers l'humeur (utile après un réveil en surveillance).
  static bool was_awake = false;
  if (awake && !was_awake) {
    mood_from = last_pose;
    mood_t0 = now;
    last_activity = now;
  }
  // Réveil ou endormissement : la note visible et le costume suivent (ADR-031).
  if (awake != was_awake) onNoteChanged(now);
  was_awake = awake;
  if (awake && mood == Mood::WATCH) pose = watch.update(now);
  // Changement d'humeur : fondu de 600 ms depuis la pose précédente.
  if (awake && now - mood_t0 < 600) pose = lerpPose(mood_from, pose, easeInOut((now - mood_t0) / 600.0f));
  // Mode chill (ADR-032) : entrée lente (5 s), sortie rapide (0,6 s).
  static unsigned long prev_now = now;
  float dt = (float)(now - prev_now);
  prev_now = now;
  // Humeur « seul » (ADR-039) : la carte n'entend plus le PC depuis 15 s.
  bool can_alone = awake && mood != Mood::SLEEP && !factory && !unboxing;
  if (!can_alone) {
    alone = Alone::NO;
  } else if (alone == Alone::NO && !reaction.active() && pcSilent(now) &&
             (long)(now - alone_hold) >= 0) {
    // Une note du PC affichée ne l'en empêche pas : PC muet, elle est masquée (moodMinPrio).
    alone = Alone::NOTICE;
    onNoteChanged(now);
    playAnim(ANIM_ALONE_NOTICE, now);
  } else if (alone == Alone::NOTICE && !reaction.active()) {
    alone = Alone::RESIGNED;
    alone_t0 = now;
  }
  if (alone == Alone::RESIGNED) pose = alonePose(now, alone_t0);

  bool chilling = awake && mood == Mood::NORMAL && alone == Alone::NO && shown_ref == 0 && !reaction.active() &&
                  (chill_forced || now - last_activity >= CHILL_AFTER_MS);
  if (chilling) chill = fminf(1.0f, chill + dt / 5000.0f);
  else chill = fmaxf(0.0f, chill - dt / 600.0f);
  if (chill > 0.0f) pose = lerpPose(pose, chillPose(pose, now), easeInOut(chill));

  // Réaction : par-dessus l'humeur ; endormi, seul le coup d'œil (K_PEEK) est joué.
  bool reacting = (awake || asleep) && reaction.active();
  if (reacting) pose = reaction.update(now);
  // Fin du premier réveil : l'état « sortie d'usine » est effacé seulement maintenant,
  // pour que le premier réveil se rejoue si le courant est coupé au milieu (ADR-035).
  if (unboxing && !reaction.active()) {
    unboxing = false;
    setFactory(false);
    onNoteChanged(now);  // les notes en file peuvent apparaître
  }
  // Vie au repos : clignements, et coups d'œil hors surveillance (ADR-028).
  // En chill, le regard dérive déjà : pas de coups d'œil vifs.
  // Seul et résigné : clignements, mais pas de coups d'œil vifs (il a les siens).
  if (awake) idle.apply(pose, now, !reacting, mood != Mood::WATCH && chill < 0.3f && alone == Alone::NO, chill);
  float bob = idle.bobY(now, asleep, chill);
  if (awake) bob -= hopOffset(now);
  last_pose = pose;

  // Éléments visibles (ADR-019) : yeux toujours ; sourcils froncés en surveillance ;
  // bouche et sourcils pendant le réveil ou une réaction éveillée.
  uint8_t features = FT_EYES;
  // Réveil vers la surveillance (veille → verrouillé) : pas de bâillement ni de sourire,
  // seulement les yeux qui s'ouvrent et les sourcils qui se froncent ensuite.
  if (boot.stage() == BootStage::WAKE && mood == Mood::WATCH) features = FT_EYES | FT_BROWS;
  else if (boot.stage() == BootStage::WAKE) features = FT_EYES | FT_BROWS | FT_MOUTH;
  // Réaction : seulement les éléments que l'animation autorise ET que la pose utilise
  // vraiment à cet instant, pour qu'ils n'apparaissent pas d'un coup en transition.
  else if (awake && reacting) features = reaction_features & expressiveFeatures(pose);
  else if (awake && alone == Alone::RESIGNED) features = FT_EYES | FT_BROWS;  // sourcils tristes
  else if (awake && mood == Mood::WATCH) features = FT_EYES | FT_BROWS;

  // Endormi : rarement, il ouvre un œil, regarde, puis le referme (ADR-029).
  // Pas pendant le court sommeil du démarrage, et pas plus d'une fois toutes les 45 s.
  static unsigned long next_one_eye = 0;
  if (!asleep || mood != Mood::SLEEP || factory) {  // dans sa boîte : il n'ouvre pas un œil
    next_one_eye = 0;
  } else if (next_one_eye == 0) {
    next_one_eye = now + random(45000, 150000);
  } else if (now >= next_one_eye && !reaction.active()) {
    if (random(2)) reaction.play(K_ONE_EYE_R, sizeof(K_ONE_EYE_R) / sizeof(K_ONE_EYE_R[0]), pose, now);
    else reaction.play(K_ONE_EYE_L, sizeof(K_ONE_EYE_L) / sizeof(K_ONE_EYE_L[0]), pose, now);
    next_one_eye = now + random(45000, 150000);
  }

  // Expiration des notes et promotion de la note en attente.
  if (notes.update(now)) onNoteChanged(now);

  // Bouton : désigne la note actionnable affichée (ADR-026).
  if (button.pressed(now)) {
    last_activity = now;
    chill_forced = false;  // un appui le sort aussi du chill imposé
    // Endormi, l'appui sert seulement à le réveiller un instant : aucune note n'est consommée.
    // Une note masquée par l'humeur n'est pas consommée non plus (ADR-031).
    uint16_t ref = (asleep || shown_ref == 0) ? 0 : notes.press();
    send_line(String("INPUT btn=1 ref=") + ref);
    // Premier appui en sortie d'usine : il « naît » (ADR-035).
    if (factory && asleep && !unboxing) unbox(now);
    // Seul (ADR-039) : quelqu'un est là ! Il vit ensuite normalement une minute.
    else if (awake && alone != Alone::NO) {
      alone = Alone::NO;
      alone_hold = now + ALONE_PRESS_MS;
      playAnim(ANIM_ALONE_HELLO, now);
    }
    // Pendant le premier réveil, un appui ne l'interrompt pas. Une animation en cours
    // n'est coupée que si l'appui sert à quelque chose (note actionnable) ; sinon elle
    // finit, et l'accusé de réception n'est joué qu'au repos.
    else if (awake && !unboxing && (ref != 0 || !reaction.active())) playAnim(ANIM_ACK, now);
    // Endormi : il se réveille à moitié, jette un œil et se rendort (ADR-029).
    // (remplace l'œil ouvert en cours, en partant de la pose actuelle : pas de saut)
    else if (asleep) reaction.play(K_PEEK, sizeof(K_PEEK) / sizeof(K_PEEK[0]), pose, now);
    if (ref != 0) {
      notes.update(now);
      onNoteChanged(now);
    }
  }

  // Écran réel : 30 images/s. Endormi : pas d'accessoire (ADR-030).
  static unsigned long last_lcd = 0;
  if (now - last_lcd >= 33) {
    last_lcd = now;
    ActiveProp shown[4];
    uint8_t n = awake ? props.collect(now, shown, 4) : 0;
    const Note &cur = notes.current();
    bool show = shown_ref != 0 && cur.valid && cur.ref == shown_ref;
    long marquee = (show && cur.anim == ANIM_MARQUEE) ? (long)(now - shown_at) : -1;
    // Bandeau passé une fois : le visage revient, sans texte, jusqu'à la fin de la note.
    if (marquee >= Display::marqueeMs(cur.text)) {
      marquee = -1;
      show = false;
    }
    lcd.draw(pose, features, bob, shown, n, show ? cur.text : "", show && cur.act, marquee);
  }

#ifdef SCREEN_MIRROR
  // Miroir de l'écran (simulateur PC) : pose à 30 images/s, note affichée chaque seconde.
  static unsigned long last_pose_tx = 0, last_note_tx = 0;
  if (now - last_pose_tx >= 33) {  // 30 images/s : assez pour voir un clignement de 200 ms
    last_pose_tx = now;
    char buf[192];
    snprintf(buf, sizeof(buf), "SCR pose st=%s md=%s rx=%d ft=%u eo=%.2f px=%.2f py=%.2f bt=%.2f mc=%.2f mo=%.2f oy=%.2f es=%.2f eb=%.2f cl=%.2f al=%u",
             stageName(), moodName(), reacting ? 1 : 0, features, pose.eyeOpen, pose.pupilX, pose.pupilY,
             pose.browTilt, pose.mouthCurve, pose.mouthOpen, bob, pose.eyeSide, pose.eyeBig, chill, (unsigned)alone);
    send_line(buf);
  }
  if (now - last_note_tx >= 1000) {
    last_note_tx = now;
    sendNoteMirror();
  }
  // Accessoires visibles (ADR-030), au rythme des poses. Endormi : aucun.
  // Chaque forme est décrite une fois (puis toutes les 5 s, pour une page ouverte en retard).
  static uint32_t described = 0;
  static unsigned long last_describe_reset = 0;
  static bool had_props = false;
  if (now - last_describe_reset >= 5000) {
    last_describe_reset = now;
    described = 0;
  }
  if (now - last_pose_tx == 0) {  // même tour que la ligne de pose
    ActiveProp active[4];
    uint8_t n = awake ? props.collect(now, active, 4) : 0;
    if (n > 0 || had_props) {
      String line = "SCR props";
      for (uint8_t i = 0; i < n; i++) {
        const PropDef *def = findProp(active[i].id);
        if (!def) continue;
        if (!(described & (1UL << active[i].id))) {
          described |= 1UL << active[i].id;
          String sh = String("SCR shape ") + active[i].id + " face=" + (def->face ? 1 : 0);
          for (uint8_t k = 0; k < def->count; k++) {
            const Shape &s = def->shapes[k];
            sh += String(" ") + s.kind + "," + s.x + "," + s.y + "," + s.w + "," + s.h;
          }
          send_line(sh);
        }
        line += String(" ") + active[i].id + "@" + active[i].x + "," + active[i].y;
      }
      send_line(line);
    }
    had_props = n > 0;
  }
#endif

#ifdef BOOT_PREVIEW
  static unsigned long last_print = 0;
  if (now - last_print >= 100) {
    last_print = now;
    Serial.printf("PREVIEW t=%lu stage=%s eye=%.2f mouth_open=%.2f curve=%.2f brow=%.2f pupil=%.2f,%.2f\n",
                  now, stageName(), pose.eyeOpen, pose.mouthOpen, pose.mouthCurve, pose.browTilt,
                  pose.pupilX, pose.pupilY);
  }
#endif

  while (Serial.available()) {
    char c = (char)Serial.read();
    if (c == '\r') continue;
    if (c == '\n') {
      rx[rx_len] = '\0';
      if (rx_len > 0) handle_line(rx, now);
      rx_len = 0;
    } else if (rx_len < MAX_LINE - 1) {
      rx[rx_len++] = c;
    } else {
      rx_len = 0;
      reply_err("BAD_FORMAT");
    }
  }
}

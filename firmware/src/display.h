// Écran réel : LCD IPS 1,54" 240×240, ST7789V en SPI (docs/hardware/DISPLAY.md).
// Le visage est dessiné sur la grille 80×80 (ADR-003) puis agrandi ×3 à l'envoi,
// avec les mêmes règles que le simulateur (host/internal/sim/screen.html).
#pragma once

#include <Arduino.h>
#include <SPI.h>

#include "anims.h"  // PROP_FLAMES (overdrive.h)
#include "font.h"
#include "pose.h"
#include "props.h"

// Câblage (DISPLAY.md §5). -1 = broche non pilotée (CS relié à la masse, RES à 3V3, BLK en l'air).
// CS et RES ne doivent jamais flotter : l'écran se désynchronise ou se réinitialise au hasard.
#ifndef LCD_SCK
#define LCD_SCK 4
#endif
#ifndef LCD_MOSI
#define LCD_MOSI 6
#endif
#ifndef LCD_DC
#define LCD_DC 5
#endif
#ifndef LCD_CS
#define LCD_CS 7
#endif
#ifndef LCD_RST
#define LCD_RST 10
#endif
#ifndef LCD_BLK
#define LCD_BLK -1
#endif
// Mode 0 avec CS piloté ; mode 3 si CS est relié à la masse.
#ifndef LCD_SPI_MODE
#define LCD_SPI_MODE SPI_MODE0
#endif
// Orientation (MADCTL) : 0x00 = d'origine ; 0x60 (MV|MX) = tournée de 90° dans le sens
// horaire, pour le montage dans le boîtier. Les dalles 240×240 ont une mémoire de 240×320 :
// les valeurs qui utilisent MY (0xA0, 0xC0) demanderaient un décalage de 80 lignes.
#ifndef LCD_MADCTL
#define LCD_MADCTL 0x60
#endif
#ifndef LCD_SPI_HZ
#define LCD_SPI_HZ 40000000
#endif

class Display {
 public:
  static constexpr int G = 80;            // grille logique
  static constexpr uint16_t FG = 0xFD80;  // ambre #FFB000 en RGB565 (ADR-018)
  static constexpr uint16_t BG = 0x1081;  // #11100D

  // Durée d'un passage du bandeau plein écran (drawMarquee), en millisecondes.
  static long marqueeMs(const char *text) {
    return (long)((G + (int)strlen(text) * 4 * 13) / 0.12f);
  }

  void begin() {
    pinMode(LCD_DC, OUTPUT);
    if (LCD_CS >= 0) { pinMode(LCD_CS, OUTPUT); digitalWrite(LCD_CS, HIGH); }
    if (LCD_BLK >= 0) { pinMode(LCD_BLK, OUTPUT); digitalWrite(LCD_BLK, HIGH); }
    SPI.begin(LCD_SCK, -1, LCD_MOSI, -1);  // pas de MISO : GPIO5 reste libre pour DC
    // Une seule transaction, jamais refermée : l'écran est seul sur le bus, et chaque
    // beginTransaction reconfigure le périphérique. Avec CS à la masse, un front parasite
    // décale l'écran d'un bit pour toujours (image figée).
    SPI.endTransaction();  // ré-initialisation (diagnostic) : sinon le verrou du bus bloque
    SPI.beginTransaction(SPISettings(hz, MSBFIRST, mode));
    if (LCD_RST >= 0) {
      pinMode(LCD_RST, OUTPUT);
      digitalWrite(LCD_RST, LOW); delay(20);
      digitalWrite(LCD_RST, HIGH); delay(150);
    }
    cmd(0x01); delay(150);                // SWRESET (seul reset possible si RES est à 3V3)
    cmd(0x11); delay(120);                // SLPOUT
    cmd(0x3A, 0x55);                      // COLMOD : RGB565
    cmd(0x36, LCD_MADCTL);                // MADCTL : orientation (voir LCD_MADCTL)
    cmd(0x21);                            // INVON : obligatoire sur les dalles IPS
    cmd(0x13);                            // NORON
    cmd(0x29); delay(20);                 // DISPON
  }

  uint32_t hz = LCD_SPI_HZ;      // réglables pour le diagnostic (LCD_SELFTEST)
  uint8_t mode = LCD_SPI_MODE;

  // Diagnostic : n bandes horizontales rouge / vert / bleu sur fond noir.
  void bars(uint8_t n) {
    static const uint16_t cols[3] = {0xF800, 0x07E0, 0x001F};
    memset(grid_, 0, sizeof(grid_));
    flushWith([&](int gy, int) -> uint16_t {
      int band = gy * (2 * n + 1) / G;  // bandes séparées par du noir
      return (band & 1) ? cols[(band / 2) % 3] : 0x0000;
    });
  }

  // Une image complète : fond, visage, accessoires, note, puis envoi agrandi ×3.
  // text : texte de la note affichée ("" = aucune), act : note actionnable.
  // marqueeMs >= 0 : bandeau plein écran à la place de tout le reste, depuis marqueeMs ms.
  void draw(const Pose &p, uint8_t features, float offsetY, const ActiveProp *props, uint8_t nProps,
            const char *text, bool act, long marqueeMs = -1) {
    memset(grid_, 0, sizeof(grid_));
    if (marqueeMs >= 0) {
      drawMarquee(text, marqueeMs);
      flush();
      return;
    }
    // Musique (ADR-044) : le visage est imprimé sur un CD qui tourne.
    bool disc = false;
    for (uint8_t i = 0; i < nProps; i++) disc |= props[i].id == PROP_DISC;
    // Sur le CD : deux yeux en rectangles pleins, sans bouche ni sourcils, regard au centre.
    if (disc) drawFace(Pose{1.0f, 0.0f, 0.0f, 0.0f, 0.0f, 0.0f, 0.0f}, FT_EYES, 0);
    else drawFace(p, features, offsetY);
    if (disc) drawCd(text[0] || act, offsetY);
    for (uint8_t i = 0; i < nProps; i++) drawProp(props[i], offsetY);
    drawNote(text, act);
    flush();
  }

 private:
  uint8_t grid_[G][G];
  uint16_t line_[240 * 3];

  void cmd(uint8_t c) {
    if (LCD_CS >= 0) digitalWrite(LCD_CS, LOW);
    digitalWrite(LCD_DC, LOW);
    SPI.transfer(c);
    if (LCD_CS >= 0) digitalWrite(LCD_CS, HIGH);
  }
  void cmd(uint8_t c, uint8_t arg) {
    cmd(c);
    data(&arg, 1);
  }
  void data(const uint8_t *d, size_t n) {
    if (LCD_CS >= 0) digitalWrite(LCD_CS, LOW);
    digitalWrite(LCD_DC, HIGH);
    SPI.writeBytes(d, n);
    if (LCD_CS >= 0) digitalWrite(LCD_CS, HIGH);
  }

  // ponytail: image entière à chaque fois (~23 ms à 40 MHz) ; zones modifiées seulement si la cadence manque.
  void flush() {
    flushWith([&](int gy, int gx) -> uint16_t { return grid_[gy][gx] ? FG : BG; });
  }
  template <typename F> void flushWith(F color) {
    const uint8_t win[4] = {0, 0, 0, 239};
    cmd(0x2A); data(win, 4);              // CASET 0..239
    cmd(0x2B); data(win, 4);              // RASET 0..239
    cmd(0x2C);                            // RAMWR
    for (int gy = 0; gy < G; gy++) {
      for (int gx = 0; gx < G; gx++) {
        uint16_t c = color(gy, gx);
        c = (uint16_t)((c >> 8) | (c << 8));  // octet de poids fort en premier
        line_[gx * 3] = line_[gx * 3 + 1] = line_[gx * 3 + 2] = c;
      }
      memcpy(line_ + 240, line_, 480);
      memcpy(line_ + 480, line_, 480);
      data((const uint8_t *)line_, sizeof(line_));
    }
  }

  void set(int x, int y, uint8_t v = 1) {
    if (x >= 0 && x < G && y >= 0 && y < G) grid_[y][x] = v;
  }
  void rect(float x, float y, float w, float h, uint8_t v = 1) {
    for (int yy = lroundf(y); yy < lroundf(y + h); yy++)
      for (int xx = lroundf(x); xx < lroundf(x + w); xx++) set(xx, yy, v);
  }
  // Trait de 2 pixels de grille (lineWidth = 2 du simulateur).
  void dot(float x, float y) { rect(x - 1, y - 1, 2, 2); }
  void line(float x0, float y0, float x1, float y1) {
    int n = (int)(fmaxf(fabsf(x1 - x0), fabsf(y1 - y0)) * 2) + 1;
    for (int i = 0; i <= n; i++) dot(lerpf(x0, x1, (float)i / n), lerpf(y0, y1, (float)i / n));
  }

  void drawFace(const Pose &p, uint8_t features, float oy) {
    const float xs[2] = {27, 53};
    const float opens[2] = {eyeOpenLeft(p), eyeOpenRight(p)};
    const float cy = 38 + oy;
    for (int i = 0; i < 2; i++) {
      float x = xs[i];
      if (opens[i] < 0.08f) { line(x - 6, cy, x + 6, cy); continue; }
      float s = eyeScale(p), ry = fmaxf(1.0f, 9.0f * opens[i]) * s;
      rect(x - 6 * s + p.pupilX * 3, cy - ry + p.pupilY, 12 * s, ry * 2);
    }
    if (features & FT_BROWS) {
      line(27 - 7, 24 + oy + p.browTilt * 2, 27 + 7, 24 + oy - p.browTilt * 2);
      line(53 + 7, 24 + oy + p.browTilt * 2, 53 - 7, 24 + oy - p.browTilt * 2);
    }
    if (features & FT_MOUTH) {
      const float mx = 40, my = 56 + oy;
      if (p.mouthOpen > 0.05f) {
        float ry = fmaxf(1.0f, 6.0f * p.mouthOpen), ecy = my + 2;
        for (int y = (int)floorf(ecy - ry); y <= (int)ceilf(ecy + ry); y++)
          for (int x = (int)mx - 5; x <= (int)mx + 5; x++) {
            float dx = (x + 0.5f - mx) / 5.0f, dy = (y + 0.5f - ecy) / ry;
            if (dx * dx + dy * dy <= 1.0f) set(x, y);
          }
      } else {  // courbe quadratique (mx-8,my) → (mx+8,my), contrôle (mx, my + courbe*8)
        float px = mx - 8, py = my;
        for (int i = 1; i <= 16; i++) {
          float t = i / 16.0f, u = 1 - t;
          float x = u * u * (mx - 8) + 2 * u * t * mx + t * t * (mx + 8);
          float y = u * u * my + 2 * u * t * (my + p.mouthCurve * 8) + t * t * my;
          line(px, py, x, y);
          px = x; py = y;
        }
      }
    }
  }

  // Casque de la musique (ADR-044), forme B : tout est dessiné à gauche puis recopié en
  // miroir (colonne c ↔ 79 - c), pour que les deux écouteurs soient identiques.
  void mrect(int x, int y, int w, int h, uint8_t v = 1) {
    for (int yy = y; yy < y + h; yy++)
      for (int xx = x; xx < x + w; xx++) { set(xx, yy, v); set(79 - xx, yy, v); }
  }
  void drawHeadphones(int ox, int oy) {
    // Arceau : quart d'ellipse épais de 3 (centre 39,5 ; 30), de l'écouteur au sommet.
    for (int k = 0; k <= 80; k++) {
      float a = 3.1416f + 1.5708f * k / 80;
      int x = (int)floorf(39.5f + 33.0f * cosf(a) - 1.0f), y = (int)floorf(30.0f + 26.0f * sinf(a) - 1.0f);
      mrect(x + ox, y + oy, 3, 3);
    }
    mrect(5 + ox, 24 + oy, 8, 26);      // coque, coins arrondis…
    mrect(4 + ox, 26 + oy, 10, 22);
    mrect(7 + ox, 29 + oy, 4, 16, 0);   // …anneau
    mrect(8 + ox, 30 + oy, 2, 14);
    mrect(14 + ox, 28 + oy, 2, 18);     // coussinet contre la tête
  }

  // CD de la musique (ADR-044) : un disque ambre, le visage imprimé en sombre dessus,
  // qui tourne à 25 tours/min. Trou central, anneau transparent autour, reflet fixe.
  // Avec une note, le CD est plus petit et remonte pour laisser le texte en bas (y 63).
  void drawCd(bool roomForText, float bob) {
    static uint8_t face[G][G];
    memcpy(face, grid_, sizeof(face));
    memset(grid_, 0, sizeof(grid_));
    const float R = roomForText ? 30.0f : 37.0f;
    const float cx = 40.0f, cy = (roomForText ? 31.5f : 40.0f) + bob;
    const float k = roomForText ? 1.0f : 0.95f;  // échelle du visage sur le CD
    float a = millis() * (6.2832f * 25.0f / 60000.0f);
    float ca = cosf(a), sa = sinf(a);
    for (int y = 0; y < G; y++) {
      for (int x = 0; x < G; x++) {
        float dx = x + 0.5f - cx, dy = y + 0.5f - cy, d = sqrtf(dx * dx + dy * dy);
        if (d > R) continue;
        if (d < 2.6f) continue;                 // trou central
        if (d >= 4.6f && d < 5.6f) continue;    // anneau transparent du moyeu
        // Reflet fixe (la lumière ne tourne pas) : un arc sombre en haut à droite.
        float ang = atan2f(dy, dx);
        if (d > R - 4.0f && d < R - 2.6f && ang > -1.2f && ang < -0.55f) continue;
        // Point du visage d'origine (centre 40, 40), en tournant dans l'autre sens.
        float sx = 40.0f + (dx * ca + dy * sa) / k, sy = 40.0f + (-dx * sa + dy * ca) / k;
        int ix = (int)floorf(sx), iy = (int)floorf(sy);
        bool ink = ix >= 0 && ix < G && iy >= 0 && iy < G && face[iy][ix];
        grid_[y][x] = ink ? 0 : 1;
      }
    }
  }

  // Bulle de pensée de Claude Code (ADR-045) : ovale en haut à droite, une petite bulle
  // vers la tête, et trois points qui s'allument l'un après l'autre (un tour en 1,2 s).
  void drawThought(int ox, int oy) {
    const float cx = 62.5f + ox, cy = 9.0f + oy, rx = 13.0f, ry = 7.0f;
    for (int y = (int)(cy - ry) - 1; y <= (int)(cy + ry) + 1; y++)
      for (int x = (int)(cx - rx) - 1; x <= (int)(cx + rx) + 1; x++) {
        float dx = (x + 0.5f - cx) / rx, dy = (y + 0.5f - cy) / ry, d = dx * dx + dy * dy;
        if (d <= 1.0f) set(x, y, d > 0.72f ? 1 : 0);  // contour, intérieur vidé
      }
    int lit = (millis() / 300) % 4;  // 0 à 3 points allumés
    for (int i = 0; i < lit; i++) rect(56 + ox + i * 6, 8 + oy, 2, 2);
    rect(48 + ox, 17 + oy, 2, 2);  // petite bulle vers la tête
  }

  // Flammes du PC à fond (ADR-041), recalculées à chaque image : elles ondulent, leur hauteur
  // vacille et des braises s'en échappent. (Le simulateur garde la forme fixe S_FLAMES.)
  void drawFlames(float ox, float oy) {
    float t = (float)millis();
    flame(40 + ox, 21 + oy, 17, 5.0f, 0.0f, t, 0.0f);   // grande, au centre
    flame(19 + ox, 22 + oy, 12, 3.5f, -1.0f, t, 1.7f);  // petites, penchées vers l'extérieur
    flame(61 + ox, 22 + oy, 12, 3.5f, 1.0f, t, 3.1f);
  }
  // Bruit lisse dans [-1, 1] : trois sinus de fréquences non multiples.
  static float wob(float t, float ph) {
    return 0.5f * sinf(t * 0.017f + ph) + 0.3f * sinf(t * 0.031f + ph * 2.3f) + 0.2f * sinf(t * 0.057f + ph * 3.7f);
  }
  void flame(float cx, float base, float H, float W, float lean, float t, float ph) {
    float h = H * (0.82f + 0.18f * wob(t, ph));
    tongue(cx, base, h, W, lean, t, ph, 1);
    tongue(cx, base, h * (0.5f + 0.1f * wob(t, ph + 5)), W * 0.45f, lean, t, ph + 0.8f, 0);  // cœur creux
    for (int i = 0; i < 2; i++) {  // braises : partent de la pointe et montent en zigzag
      float k = fmodf(t + i * 450.0f + ph * 1000.0f, 900.0f) / 900.0f;
      float y = base - h - k * 8.0f;
      float x = cx + lean * 4.0f + sinf(k * 7.0f + ph + i) * 2.0f;
      if (y > 0) set(lroundf(x), lroundf(y));
    }
  }
  // Langue de flamme : large en bas, pointue en haut, qui ondule de plus en plus vers la pointe.
  void tongue(float cx, float base, float h, float W, float lean, float t, float ph, uint8_t v) {
    for (int i = 0; i <= (int)h; i++) {
      float u = i / h;
      float hw = W * (u < 0.25f ? 0.75f + u : 1.0f) * powf(1.0f - u, 0.7f);
      float x = cx + sinf(t * 0.011f + u * 3.5f + ph) * 2.0f * u + lean * u * u * 4.0f;
      if (hw > 0.25f) rect(x - hw, base - i, 2 * hw, 1, v);
    }
  }

  // Bandeau plein écran (ADR-043) : tout l'écran en ambre, le texte en creux, police ×13
  // (une lettre = 39 × 65 pixels de grille, presque toute la hauteur), de droite à gauche
  // à 120 pixels de grille par seconde, une seule fois. « BOOOORING » traverse l'écran en
  // 4,6 s, « FEUR » en 2,4 s ; ensuite le visage revient jusqu'à la fin de la note.
  void drawMarquee(const char *text, long ms) {
    const int S = 13, Y = (G - 5 * S) / 2;
    rect(0, 0, G, G);
    int len = strlen(text);
    int w = len * 4 * S;
    int x = G - min((int)(ms * 0.12f), G + w);
    for (int k = 0; k < len; k++, x += 4 * S) {
      if (x > G || x + 3 * S < 0) continue;
      uint16_t g = FONT3X5[(text[k] >= 32 && text[k] <= 126 && text[k] != '|' ? text[k] : ' ') - 32];
      for (int r = 0; r < 5; r++)
        for (int c = 0; c < 3; c++)
          if (g & (1 << (14 - r * 3 - c))) rect(x + c * S, Y + r * S, S, S, 0);
    }
  }

  // Note (ADR-022, ADR-026) : bandeau sous le visage, 2 lignes de 20 caractères centrées.
  // `|` force un retour à la ligne ; sinon une ligne trop longue est coupée à 20.
  void drawNote(const char *text, bool act) {
    if (!text[0] && !act) return;  // clin d'œil sans texte (ADR-033)
    if (act) for (int r = 0; r < 5; r++) rect(74, 3 + r, r < 3 ? r + 1 : 5 - r, 1);  // « appuyez »
    if (!text[0]) return;
    rect(0, 63, G, 1);
    // Nouveau texte : le défilement repart du début.
    if (strncmp(text, note_seen_, sizeof(note_seen_) - 1) != 0) {
      strncpy(note_seen_, text, sizeof(note_seen_) - 1);
      note_t0_ = millis();
    }
    char lines[2][41] = {};
    const char *bar = strchr(text, '|');
    if (bar) {
      strncpy(lines[0], text, min((int)(bar - text), 40));
      strncpy(lines[1], bar + 1, 40);
    } else {
      strncpy(lines[0], text, 20);
      if (strlen(text) > 20) strncpy(lines[1], text + 20, 20);
    }
    for (int i = 0; i < 2; i++) {
      int len = strlen(lines[i]);
      int w = len * 4 - 1;
      int x = (G - w) / 2;
      if (w > G) x = -scrollOffset(w - G + 2) + 1;  // ligne trop longue : elle glisse
      for (int k = 0; k < len; k++, x += 4) glyph(lines[i][k], x, 67 + i * 7);
    }
  }
  // Défilement lent d'une ligne trop longue : 1,5 s immobile au début, glisse à
  // 8 pixels de grille par seconde jusqu'à la fin, 1,5 s immobile, puis recommence.
  int scrollOffset(int over) {
    const long hold = 1500, move = over * 125L;
    long t = (long)(millis() - note_t0_) % (2 * hold + move);
    if (t < hold) return 0;
    if (t < hold + move) return (int)((t - hold) / 125);
    return over;
  }
  char note_seen_[41] = {};
  unsigned long note_t0_ = 0;
  void glyph(char c, int x, int y) {
    uint16_t g = FONT3X5[(c >= 32 && c <= 126 ? c : '?') - 32];
    for (int r = 0; r < 5; r++)
      for (int col = 0; col < 3; col++)
        if (g & (1 << (14 - r * 3 - col))) set(x + col, y + r);
  }

  void drawProp(const ActiveProp &a, float offsetY) {
    if (a.id == PROP_FLAMES) return drawFlames(a.x, a.y + offsetY);
    if (a.id == PROP_DISC) return;  // dessiné par drawCd
    if (a.id == PROP_THOUGHT) return drawThought(lroundf(a.x), lroundf(a.y + offsetY));
    if (a.id == PROP_HEADPHONES) return drawHeadphones(lroundf(a.x), lroundf(a.y + offsetY));
    const PropDef *def = findProp(a.id);
    if (!def) return;
    float ox = a.x, oy = a.y + (def->face ? offsetY : 0);
    for (uint8_t k = 0; k < def->count; k++) {
      const Shape &s = def->shapes[k];
      if (s.kind == SH_RECT) rect(ox + s.x, oy + s.y, s.w, s.h, 1);
      else if (s.kind == SH_HOLE) rect(ox + s.x, oy + s.y, s.w, s.h, 0);
      else if (s.kind == SH_LINE) {
        int n = max(abs(s.w), abs(s.h));
        for (int i = 0; i <= n; i++)
          set(lroundf(ox + s.x + (n ? (float)s.w * i / n : 0)), lroundf(oy + s.y + (n ? (float)s.h * i / n : 0)));
      }
    }
  }
};

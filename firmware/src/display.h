// Écran réel : LCD IPS 1,54" 240×240, ST7789V en SPI (docs/hardware/DISPLAY.md).
// Le visage est dessiné sur la grille 80×80 (ADR-003) puis agrandi ×3 à l'envoi,
// avec les mêmes règles que le simulateur (host/internal/sim/screen.html).
#pragma once

#include <Arduino.h>
#include <SPI.h>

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
#ifndef LCD_SPI_HZ
#define LCD_SPI_HZ 40000000
#endif

class Display {
 public:
  static constexpr int G = 80;            // grille logique
  static constexpr uint16_t FG = 0xFD80;  // ambre #FFB000 en RGB565 (ADR-018)
  static constexpr uint16_t BG = 0x1081;  // #11100D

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
    cmd(0x36, 0x00);                      // MADCTL : orientation par défaut, pas de décalage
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
  void draw(const Pose &p, uint8_t features, float offsetY, const ActiveProp *props, uint8_t nProps,
            const char *text, bool act) {
    memset(grid_, 0, sizeof(grid_));
    drawFace(p, features, offsetY);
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
      float ry = fmaxf(1.0f, 9.0f * opens[i]);
      rect(x - 6 + p.pupilX * 3, cy - ry + p.pupilY, 12, ry * 2);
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

  // Note (ADR-022, ADR-026) : bandeau sous le visage, 2 lignes de 20 caractères centrées.
  // `|` force un retour à la ligne ; sinon une ligne trop longue est coupée à 20.
  void drawNote(const char *text, bool act) {
    if (!text[0] && !act) return;  // clin d'œil sans texte (ADR-033)
    if (act) for (int r = 0; r < 5; r++) rect(74, 3 + r, r < 3 ? r + 1 : 5 - r, 1);  // « appuyez »
    if (!text[0]) return;
    rect(0, 63, G, 1);
    char lines[2][21] = {};
    const char *bar = strchr(text, '|');
    if (bar) {
      strncpy(lines[0], text, min((int)(bar - text), 20));
      strncpy(lines[1], bar + 1, 20);
    } else {
      strncpy(lines[0], text, 20);
      if (strlen(text) > 20) strncpy(lines[1], text + 20, 20);
    }
    for (int i = 0; i < 2; i++) {
      int len = strlen(lines[i]);
      int x = (G - (len * 4 - 1)) / 2;
      for (int k = 0; k < len; k++, x += 4) glyph(lines[i][k], x, 67 + i * 7);
    }
  }
  void glyph(char c, int x, int y) {
    uint16_t g = FONT3X5[(c >= 32 && c <= 126 ? c : '?') - 32];
    for (int r = 0; r < 5; r++)
      for (int col = 0; col < 3; col++)
        if (g & (1 << (14 - r * 3 - col))) set(x + col, y + r);
  }

  void drawProp(const ActiveProp &a, float offsetY) {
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

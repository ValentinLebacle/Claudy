// Accessoires et objets (ADR-030) : composition légère par-dessus le visage.
//
// - Un accessoire (« prop ») est une petite liste de formes sur la grille 80×80 :
//   rectangle plein, rectangle « trou » (couleur du fond) ou trait.
// - Une animation peut faire apparaître des accessoires sur une période, en les
//   déplaçant d'un point à un autre (un avion qui traverse l'écran).
// - Une animation peut aussi laisser un « costume » tant que sa notification est
//   affichée (la casquette de pilote pendant que l'avion est dans la zone).
// Tout est en données constantes (flash) : quelques octets par forme.
#pragma once

#include <stddef.h>
#include <stdint.h>

#include "pose.h"

enum ShapeKind : uint8_t {
  SH_RECT = 1,  // rectangle plein : x, y, largeur, hauteur
  SH_HOLE = 2,  // rectangle de la couleur du fond (découpe dans un rectangle plein)
  SH_LINE = 3,  // trait d'épaisseur 1 de (x, y) à (x + w, y + h)
};

struct Shape {
  uint8_t kind;
  int8_t x, y, w, h;
};

struct PropDef {
  const Shape *shapes;
  uint8_t count;
  bool face;  // true : suit le visage (flottement) ; false : fixe dans l'écran
};

enum PropId : uint8_t {
  PROP_NONE = 0,
  PROP_PILOT_CAP = 1,  // casquette d'aviateur, lunettes relevées sur le bandeau
  PROP_PLANE = 2,      // petit avion vu de profil, nez vers la droite
  PROP_DISGUISE = 3,   // déguisement : chapeau, lunettes et moustache (navigation privée)
  PROP_SPARKLES = 4,   // étincelles autour de la tête (premier réveil, ADR-035)
  PROP_HAND = 5,       // petite main ouverte, paume face à nous (geste « 67 », ADR-036)
  PROP_COUNT
};

// Casquette de commandant de bord, vue de face : dessus large, bandeau galonné,
// visière, et l'insigne à ailes au centre (découpé dans la casquette).
// Les yeux occupent y 29 à 47 et les sourcils y 22 à 26 : la casquette reste au-dessus.
static const Shape S_PILOT_CAP[] = {
    {SH_RECT, 15, 2, 50, 6},   // dessus, plus large que la tête
    {SH_RECT, 19, 8, 42, 2},   // raccord vers le bandeau
    {SH_RECT, 21, 10, 38, 4},  // bandeau
    {SH_HOLE, 21, 12, 38, 1},  // galon du bandeau
    {SH_RECT, 18, 14, 44, 3},  // visière
    {SH_HOLE, 37, 3, 6, 5},    // insigne : écusson…
    {SH_RECT, 39, 4, 2, 3},    // …et son centre
    {SH_HOLE, 26, 4, 10, 1},   // aile gauche
    {SH_HOLE, 29, 5, 7, 1},
    {SH_HOLE, 31, 6, 5, 1},
    {SH_HOLE, 44, 4, 10, 1},   // aile droite
    {SH_HOLE, 44, 5, 7, 1},
    {SH_HOLE, 44, 6, 5, 1},
};

// Avion de 14 × 9 : fuselage, ailes, dérive, hublots.
static const Shape S_PLANE[] = {
    {SH_RECT, 0, 4, 13, 3},   // fuselage
    {SH_RECT, 13, 5, 1, 1},   // nez
    {SH_LINE, 7, 4, -3, -4},  // aile vers le haut
    {SH_LINE, 7, 6, -3, 3},   // aile vers le bas
    {SH_RECT, 0, 1, 2, 3},    // dérive
    {SH_HOLE, 8, 5, 1, 1},    // hublots
    {SH_HOLE, 10, 5, 1, 1},
};

// Déguisement d'espion (navigation privée, ADR-033) : chapeau mou, lunettes rondes
// autour des yeux, grosse moustache. Les yeux (x 18 à 36 et 44 à 62 regard compris,
// y 28 à 48) restent visibles dans les verres ; la bouche est cachée par la moustache.
static const Shape S_DISGUISE[] = {
    // Chapeau mou : calotte pincée, ruban, large bord relevé aux extrémités.
    {SH_RECT, 26, 3, 28, 9},
    {SH_HOLE, 37, 3, 6, 2},     // pincement du dessus
    {SH_HOLE, 26, 9, 28, 1},    // ruban
    {SH_RECT, 14, 12, 52, 3},   // bord
    {SH_RECT, 11, 10, 3, 3},    // bord relevé à gauche
    {SH_RECT, 66, 10, 3, 3},    // et à droite
    // Lunettes : deux verres aux coins arrondis, pont et branches.
    {SH_LINE, 18, 27, 18, 0}, {SH_LINE, 18, 49, 18, 0}, {SH_LINE, 16, 29, 0, 18}, {SH_LINE, 38, 29, 0, 18},
    {SH_LINE, 16, 29, 2, -2}, {SH_LINE, 36, 27, 2, 2}, {SH_LINE, 16, 47, 2, 2}, {SH_LINE, 36, 49, 2, -2},
    {SH_LINE, 44, 27, 18, 0}, {SH_LINE, 44, 49, 18, 0}, {SH_LINE, 42, 29, 0, 18}, {SH_LINE, 64, 29, 0, 18},
    {SH_LINE, 42, 29, 2, -2}, {SH_LINE, 62, 27, 2, 2}, {SH_LINE, 42, 47, 2, 2}, {SH_LINE, 62, 49, 2, -2},
    {SH_LINE, 38, 32, 4, 0},    // pont
    {SH_LINE, 16, 31, -4, -1},  // branches
    {SH_LINE, 64, 31, 4, -1},
    // Moustache en guidon : épaisse au centre, effilée, pointes relevées.
    {SH_RECT, 31, 53, 18, 3},
    {SH_HOLE, 39, 53, 2, 1},    // creux sous le nez
    {SH_RECT, 27, 54, 4, 3},
    {SH_RECT, 49, 54, 4, 3},
    {SH_RECT, 24, 55, 3, 2},
    {SH_RECT, 53, 55, 3, 2},
    {SH_LINE, 23, 56, -2, -3},
    {SH_LINE, 56, 56, 2, -3},
};

// Étincelles (premier réveil, ADR-035) : cinq petites croix autour de la tête,
// hors des yeux (y 28 à 48) et de la bouche (y 50 à 60).
#define SPARK(x, y) {SH_LINE, (x) - 2, y, 4, 0}, {SH_LINE, x, (y) - 2, 0, 4}
static const Shape S_SPARKLES[] = {
    SPARK(10, 12), SPARK(70, 9), SPARK(40, 5), SPARK(6, 42), SPARK(74, 38),
};
#undef SPARK
// Main ouverte de 13 × 15 (geste « 67 », ADR-036), paume face à nous : quatre doigts
// de 2 pixels séparés d'un vide, paume, pouce sur le côté, poignet.
static const Shape S_HAND[] = {
    {SH_RECT, 0, 2, 2, 5},   // auriculaire
    {SH_RECT, 3, 0, 2, 7},   // annulaire
    {SH_RECT, 6, 0, 2, 7},   // majeur
    {SH_RECT, 9, 1, 2, 6},   // index
    {SH_RECT, 0, 7, 11, 5},  // paume
    {SH_RECT, 11, 6, 2, 4},  // pouce
    {SH_RECT, 3, 12, 5, 3},  // poignet
};

#define PROP_DEF(s, face) {s, (uint8_t)(sizeof(s) / sizeof(s[0])), face}

inline const PropDef *findPropOverdrive(uint8_t id);  // overdrive.h (ADR-041)
inline const PropDef *findPropClaude(uint8_t id);     // claude.h (ADR-045)
inline const PropDef *findPropMusic(uint8_t id);      // music.h (ADR-044)
inline const PropDef *findPropAlone(uint8_t id);      // alone.h (ADR-039)

inline const PropDef *findProp(uint8_t id) {
  if (const PropDef *p = findPropOverdrive(id)) return p;
  if (const PropDef *p = findPropClaude(id)) return p;
  if (const PropDef *p = findPropMusic(id)) return p;
  if (const PropDef *p = findPropAlone(id)) return p;
  static const PropDef table[PROP_COUNT] = {
      {nullptr, 0, false},
      PROP_DEF(S_PILOT_CAP, true),
      PROP_DEF(S_PLANE, false),
      PROP_DEF(S_DISGUISE, true),
      PROP_DEF(S_SPARKLES, true),
      PROP_DEF(S_HAND, false),
  };
  if (id == PROP_NONE || id >= PROP_COUNT) return nullptr;
  return &table[id];
}

// Apparition d'un accessoire pendant une animation : visible de t0 à t1 (ms),
// position interpolée de (x0, y0) à (x1, y1).
struct PropTrack {
  uint8_t prop;
  uint16_t t0, t1;
  int8_t x0, y0, x1, y1;
};

struct ActiveProp {
  uint8_t id;
  int8_t x, y;
};

// Couche des accessoires : pistes de l'animation en cours + costume de la note affichée.
class PropLayer {
 public:
  void play(const PropTrack *tracks, uint8_t count, unsigned long now) {
    tracks_ = tracks;
    count_ = count;
    t0_ = now;
  }

  // Costume affiché à partir de `from` (millis) ; PROP_NONE pour le retirer.
  void setCostume(uint8_t prop, unsigned long from) {
    costume_ = prop;
    costume_from_ = from;
  }

  // Accessoires visibles à l'instant `now`. Retourne leur nombre.
  uint8_t collect(unsigned long now, ActiveProp *out, uint8_t max) const {
    uint8_t n = 0;
    if (costume_ != PROP_NONE && (long)(now - costume_from_) >= 0 && n < max) {
      out[n++] = ActiveProp{costume_, 0, 0};
    }
    unsigned long t = now - t0_;
    for (uint8_t i = 0; i < count_ && n < max; i++) {
      const PropTrack &k = tracks_[i];
      if (t < k.t0 || t >= k.t1) continue;
      float u = (float)(t - k.t0) / (float)(k.t1 - k.t0);
      out[n++] = ActiveProp{k.prop, (int8_t)lerpf(k.x0, k.x1, u), (int8_t)lerpf(k.y0, k.y1, u)};
    }
    return n;
  }

 private:
  const PropTrack *tracks_ = nullptr;
  uint8_t count_ = 0;
  unsigned long t0_ = 0;
  uint8_t costume_ = PROP_NONE;
  unsigned long costume_from_ = 0;
};

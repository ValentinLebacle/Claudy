// Musique en cours (connecteur musique, ADR-044) : Claudy devient un CD qui tourne.
// Son visage est imprimé sur un disque ambre qui tourne à 25 tours/min tant que la note
// est affichée (l'écran le dessine, display.h drawCd). Sur le CD, son visage se réduit à
// deux yeux en rectangles pleins, sans bouche.
//
// Même principe que overdrive.h : fichier à part, findAnim et findProp cherchent ici.
#pragma once

#include "anims.h"

static const uint8_t ANIM_MUSIC = 14;  // 7 à 13 sont pris ou réservés
static const uint8_t PROP_DISC = 9;    // 6 et 7 réservés, 8 = flammes
// Après le CD, tant que la musique joue : Claudy garde un casque audio.
static const uint8_t ANIM_HEADPHONES = 15;
static const uint8_t PROP_HEADPHONES = 10;

// Forme fixe pour le simulateur (le vrai écran dessine le CD qui tourne) :
// un octogone autour du visage, centre (40, 33).
static const Shape S_DISC[] = {
    {SH_LINE, 31, 4, 18, 0},  {SH_LINE, 49, 4, 12, 8},  {SH_LINE, 61, 12, 8, 12}, {SH_LINE, 69, 24, 0, 18},
    {SH_LINE, 69, 42, -8, 12}, {SH_LINE, 61, 54, -12, 8}, {SH_LINE, 49, 62, -18, 0}, {SH_LINE, 31, 62, -12, -8},
    {SH_LINE, 19, 54, -8, -12}, {SH_LINE, 11, 42, 0, -18}, {SH_LINE, 11, 24, 8, -12}, {SH_LINE, 19, 12, 12, -8},
};

// Il ferme à demi les yeux, sourit et se balance de gauche à droite (le regard suit).
#define MU_POSE(px) Pose{0.55f, (px), 0.0f, 0.0f, 0.8f, 0.0f}
static const ReactionKey K_MUSIC[] = {
    {300, MU_POSE(0.0f)},
    {800, MU_POSE(-0.6f)}, {1300, MU_POSE(0.6f)}, {1800, MU_POSE(-0.6f)}, {2300, MU_POSE(0.6f)},
    {2800, MU_POSE(-0.6f)}, {3300, MU_POSE(0.6f)},
    {3800, Pose{0.8f, 0.0f, 0.0f, 0.0f, 0.5f, 0.0f}},
};
#undef MU_POSE

// Le disque apparaît tout de suite et reste (costume) tant que la note est affichée.
static const PropTrack T_MUSIC[] = {
    {PROP_DISC, 0, 300, 0, 0, 0, 0},
};

// Casque : arceau de 2 pixels au-dessus de la tête, deux écouteurs à hauteur des yeux
// (y 27 à 47), coussinets tournés vers le visage.
static const Shape S_HEADPHONES[] = {
    // Arceau (deux traits décalés d'un pixel pour l'épaisseur)
    {SH_LINE, 8, 27, 2, -11}, {SH_LINE, 10, 16, 7, -8}, {SH_LINE, 17, 8, 11, -5}, {SH_LINE, 28, 3, 24, 0},
    {SH_LINE, 52, 3, 11, 5}, {SH_LINE, 63, 8, 7, 8}, {SH_LINE, 70, 16, 2, 11},
    {SH_LINE, 9, 27, 2, -11}, {SH_LINE, 11, 16, 7, -7}, {SH_LINE, 18, 9, 10, -5}, {SH_LINE, 28, 4, 24, 0},
    {SH_LINE, 52, 4, 10, 5}, {SH_LINE, 62, 9, 7, 7}, {SH_LINE, 69, 16, 2, 11},
    // Écouteur gauche : coque, rainure, coussinet
    {SH_RECT, 4, 27, 9, 20}, {SH_HOLE, 6, 31, 2, 12}, {SH_RECT, 13, 30, 3, 14},
    // Écouteur droit
    {SH_RECT, 67, 27, 9, 20}, {SH_HOLE, 72, 31, 2, 12}, {SH_RECT, 64, 30, 3, 14},
};

// Il met son casque (qui descend sur sa tête), ferme les yeux de plaisir, puis écoute.
#define HP_POSE(px) Pose{0.6f, (px), 0.0f, 0.0f, 0.6f, 0.0f}
static const ReactionKey K_HEADPHONES[] = {
    {300, Pose{1.0f, 0.0f, -0.4f, 0.0f, 0.3f, 0.0f}},  // regarde le casque arriver
    {700, Pose{0.05f, 0.0f, 0.0f, 0.0f, 0.8f, 0.0f}},   // yeux fermés, sourire
    {1500, Pose{0.05f, 0.0f, 0.0f, 0.0f, 0.8f, 0.0f}},
    {1900, HP_POSE(-0.4f)}, {2400, HP_POSE(0.4f)}, {2900, HP_POSE(0.0f)},
};
#undef HP_POSE

static const PropTrack T_HEADPHONES[] = {
    {PROP_HEADPHONES, 0, 500, 0, -30, 0, 0},  // descend sur la tête
};

inline const AnimDef *findAnimMusic(uint8_t id) {
  static const AnimDef def = ANIM_DEF_PROPS(K_MUSIC, T_MUSIC, PROP_DISC, 300, FT_EYES);
  static const AnimDef hp = ANIM_DEF_PROPS(K_HEADPHONES, T_HEADPHONES, PROP_HEADPHONES, 500, FT_EYES | FT_MOUTH);
  if (id == ANIM_HEADPHONES) return &hp;
  return id == ANIM_MUSIC ? &def : nullptr;
}

inline const PropDef *findPropMusic(uint8_t id) {
  static const PropDef def = PROP_DEF(S_DISC, true);
  static const PropDef hp = PROP_DEF(S_HEADPHONES, true);
  if (id == PROP_HEADPHONES) return &hp;
  return id == PROP_DISC ? &def : nullptr;
}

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

// Casque (forme B, choisie par l'utilisateur) : arceau rond et épais, coques arrondies
// de 8 pixels avec un anneau, à hauteur des yeux. Le vrai écran le dessine (display.h,
// drawHeadphones, symétrique au pixel près) ; cette forme simplifiée sert au simulateur.
static const Shape S_HEADPHONES[] = {
    {SH_LINE, 8, 30, 2, -12}, {SH_LINE, 10, 18, 8, -9}, {SH_LINE, 18, 9, 12, -4}, {SH_LINE, 30, 5, 19, 0},
    {SH_LINE, 49, 5, 12, 4}, {SH_LINE, 61, 9, 8, 9}, {SH_LINE, 69, 18, 2, 12},
    {SH_RECT, 5, 24, 8, 26}, {SH_RECT, 4, 26, 10, 22}, {SH_HOLE, 7, 29, 4, 16}, {SH_RECT, 8, 30, 2, 14}, {SH_RECT, 14, 28, 2, 18},
    {SH_RECT, 67, 24, 8, 26}, {SH_RECT, 66, 26, 10, 22}, {SH_HOLE, 69, 29, 4, 16}, {SH_RECT, 70, 30, 2, 14}, {SH_RECT, 64, 28, 2, 18},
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

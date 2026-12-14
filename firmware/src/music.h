// Musique en cours (connecteur musique, ADR-044) : Claudy devient un disque qui tourne.
// Des sillons apparaissent autour de son visage, qui devient l'étiquette du disque ;
// ils tournent (l'écran fait tourner les reflets, display.h drawDisc) tant que la note
// est affichée. Claudy, l'air content, se balance en rythme pendant l'entrée.
//
// Même principe que overdrive.h : fichier à part, findAnim et findProp cherchent ici.
#pragma once

#include "anims.h"

static const uint8_t ANIM_MUSIC = 14;  // 7 à 13 sont pris ou réservés
static const uint8_t PROP_DISC = 9;    // 6 et 7 réservés, 8 = flammes

// Forme fixe pour le simulateur (le vrai écran dessine des cercles qui tournent) :
// deux octogones de sillons autour du visage, centre (40, 33).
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

inline const AnimDef *findAnimMusic(uint8_t id) {
  static const AnimDef def = ANIM_DEF_PROPS(K_MUSIC, T_MUSIC, PROP_DISC, 300, FT_EYES | FT_MOUTH);
  return id == ANIM_MUSIC ? &def : nullptr;
}

inline const PropDef *findPropMusic(uint8_t id) {
  static const PropDef def = PROP_DEF(S_DISC, true);
  return id == PROP_DISC ? &def : nullptr;
}

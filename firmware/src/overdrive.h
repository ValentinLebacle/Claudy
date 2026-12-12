// PC à fond (connecteur stats PC, ADR-041) : Claudy s'excite. Yeux écarquillés,
// grand sourire, il tremble, et des flammes jaillissent de sa tête ; il les garde
// tant que la note est affichée (le PC la retire quand la charge redescend).
//
// Fichier à part pour ne pas toucher aux tables d'anims.h et props.h pendant que
// d'autres branches y ajoutent les numéros 7 à 11 et 4 à 7 : findAnim et findProp
// cherchent ici d'abord. À la fusion, on pourra replier ces entrées dans les tables.
#pragma once

#include "anims.h"

static const uint8_t ANIM_OVERDRIVE = 12;  // numéros réservés pour cette branche
static const uint8_t PROP_FLAMES = 8;

// Trois flammes au-dessus des sourcils (y 22 à 26) : la grande au centre, deux plus
// petites penchées vers l'extérieur, chacune avec un cœur creux (y 1 à 18).
static const Shape S_FLAMES[] = {
    // Centre : langue en goutte, pointe penchée, cœur creux
    {SH_RECT, 40, 1, 1, 1}, {SH_RECT, 40, 2, 2, 2}, {SH_RECT, 39, 4, 3, 2}, {SH_RECT, 38, 6, 5, 3}, {SH_RECT, 37, 9, 7, 3},
    {SH_RECT, 36, 12, 9, 4}, {SH_RECT, 37, 16, 7, 2}, {SH_RECT, 38, 18, 5, 1}, {SH_HOLE, 39, 12, 3, 5}, {SH_HOLE, 40, 10, 1, 2},
    // Gauche, penchée vers l'extérieur
    {SH_RECT, 16, 5, 1, 1}, {SH_RECT, 16, 6, 2, 2}, {SH_RECT, 17, 8, 3, 2}, {SH_RECT, 18, 10, 5, 3}, {SH_RECT, 18, 13, 7, 3},
    {SH_RECT, 19, 16, 5, 2}, {SH_RECT, 20, 18, 3, 1}, {SH_HOLE, 20, 13, 3, 4},
    // Droite (symétrique)
    {SH_RECT, 63, 5, 1, 1}, {SH_RECT, 62, 6, 2, 2}, {SH_RECT, 60, 8, 3, 2}, {SH_RECT, 57, 10, 5, 3}, {SH_RECT, 55, 13, 7, 3},
    {SH_RECT, 56, 16, 5, 2}, {SH_RECT, 57, 18, 3, 1}, {SH_HOLE, 57, 13, 3, 4},
};

// Pose excitée ; le regard vibre de ±0,5 toutes les 60 ms : tout le bloc des yeux tremble.
#define OD_POSE(px) Pose{1.0f, (px), 0.0f, 0.4f, 0.9f, 0.5f}
#define OD_SHAKE(t) {(t), OD_POSE(-0.5f)}, {(t) + 60, OD_POSE(0.5f)}
static const ReactionKey K_OVERDRIVE[] = {
    {200, OD_POSE(0.0f)},  // les yeux s'écarquillent, grand sourire
    OD_SHAKE(300), OD_SHAKE(420), OD_SHAKE(540), OD_SHAKE(660), OD_SHAKE(780),
    OD_SHAKE(900), OD_SHAKE(1020), OD_SHAKE(1140), OD_SHAKE(1260), OD_SHAKE(1380),
    OD_SHAKE(1500), OD_SHAKE(1620), OD_SHAKE(1740), OD_SHAKE(1860), OD_SHAKE(1980),
    OD_SHAKE(2100), OD_SHAKE(2220),
    {2400, OD_POSE(0.0f)},
    {2900, Pose{1.0f, 0.0f, 0.0f, 0.2f, 0.7f, 0.2f}},  // se calme un peu, sourire
};
#undef OD_SHAKE
#undef OD_POSE

// Les flammes jaillissent (montent de 4 px), puis vacillent d'un pixel toutes les 120 ms ;
// le costume prend le relais à 2900 ms.
#define OD_FLICK(t) {PROP_FLAMES, (t), (t) + 120, 0, -1, 0, -1}, {PROP_FLAMES, (t) + 120, (t) + 240, 0, 0, 0, 0}
static const PropTrack T_OVERDRIVE[] = {
    {PROP_FLAMES, 200, 500, 0, 4, 0, 0},
    OD_FLICK(500), OD_FLICK(740), OD_FLICK(980), OD_FLICK(1220), OD_FLICK(1460),
    OD_FLICK(1700), OD_FLICK(1940), OD_FLICK(2180), OD_FLICK(2420), OD_FLICK(2660),
};
#undef OD_FLICK

inline const AnimDef *findAnimOverdrive(uint8_t id) {
  static const AnimDef def = ANIM_DEF_PROPS(K_OVERDRIVE, T_OVERDRIVE, PROP_FLAMES, 2900,
                                            FT_EYES | FT_BROWS | FT_MOUTH);
  return id == ANIM_OVERDRIVE ? &def : nullptr;
}

inline const PropDef *findPropOverdrive(uint8_t id) {
  static const PropDef def = PROP_DEF(S_FLAMES, true);
  return id == PROP_FLAMES ? &def : nullptr;
}

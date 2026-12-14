// Claude Code (connecteur claudecode, ADR-045) :
//   - « think » (16) : une session travaille. Claudy lève les yeux vers une bulle de
//     pensée où trois points s'allument tour à tour (display.h, drawThought), tant que
//     la note est affichée ;
//   - « waiting » (17) : une session attend une réponse (permission, question). Un « ! »
//     surgit d'un coup au-dessus de sa tête, il sursaute, et le « ! » reste tant que la
//     note est affichée (demande de l'utilisateur : un point d'exclamation spontané).
//
// Même principe que overdrive.h : fichier à part, findAnim et findProp cherchent ici.
#pragma once

#include "anims.h"

static const uint8_t ANIM_THINK = 16;    // 14 et 15 : musique (ADR-044)
static const uint8_t ANIM_WAITING = 17;
static const uint8_t PROP_THOUGHT = 11;  // 9 et 10 : musique (ADR-044)
static const uint8_t PROP_EXCLAIM = 12;

// Bulle fixe pour le simulateur (le vrai écran anime les points) : en haut à droite.
static const Shape S_THOUGHT[] = {
    {SH_LINE, 52, 2, 20, 0}, {SH_LINE, 52, 16, 20, 0}, {SH_LINE, 49, 5, 0, 8}, {SH_LINE, 75, 5, 0, 8},
    {SH_LINE, 50, 3, 1, 1}, {SH_LINE, 73, 3, 1, 1}, {SH_LINE, 50, 14, 1, 1}, {SH_LINE, 73, 14, 1, 1},
    {SH_RECT, 55, 8, 2, 2}, {SH_RECT, 61, 8, 2, 2}, {SH_RECT, 67, 8, 2, 2},
    {SH_RECT, 48, 17, 2, 2},
};

// Point d'exclamation au-dessus de la tête, à droite (x 63 à 68, y 2 à 22) : barre
// qui s'affine vers le bas, puis le point.
static const Shape S_EXCLAIM[] = {
    {SH_RECT, 63, 2, 6, 5},
    {SH_RECT, 64, 7, 4, 5},
    {SH_RECT, 65, 12, 2, 4},
    {SH_RECT, 64, 18, 4, 4},
};

// Réfléchit : regard en haut à droite vers la bulle, sourcils un peu froncés, puis il
// garde ce regard (le costume reprend à 900 ms).
#define TH_POSE(px, py) Pose{0.85f, (px), (py), -0.35f, 0.0f, 0.0f}
static const ReactionKey K_THINK[] = {
    {300, TH_POSE(0.6f, -0.7f)},
    {1200, TH_POSE(0.6f, -0.7f)},
    {1500, TH_POSE(0.3f, -0.5f)},
};
#undef TH_POSE

static const PropTrack T_THINK[] = {
    {PROP_THOUGHT, 0, 900, 0, 6, 0, 0},  // la bulle monte un peu en apparaissant
};

// Attend : « ! » qui surgit d'un coup (rebond de 4 px), Claudy sursaute, yeux grands
// ouverts et sourcils levés ; le « ! » reste tant que la note est affichée.
static const ReactionKey K_WAITING[] = {
    {120, Pose{1.0f, 0.2f, -0.4f, 0.7f, 0.0f, 0.5f}},  // sursaut
    {700, Pose{1.0f, 0.0f, 0.0f, 0.5f, 0.0f, 0.2f}},
    {1400, Pose{1.0f, 0.0f, 0.0f, 0.4f, 0.0f, 0.0f}},
};

static const PropTrack T_WAITING[] = {
    {PROP_EXCLAIM, 0, 90, 0, -4, 0, -4},   // apparaît d'un coup, un peu trop haut…
    {PROP_EXCLAIM, 90, 220, 0, -4, 0, 2},  // …retombe, dépasse…
    {PROP_EXCLAIM, 220, 320, 0, 2, 0, 0},  // …et se pose
};

inline const AnimDef *findAnimClaude(uint8_t id) {
  static const AnimDef think = ANIM_DEF_PROPS(K_THINK, T_THINK, PROP_THOUGHT, 900, FT_EYES | FT_BROWS);
  static const AnimDef waiting = ANIM_DEF_PROPS(K_WAITING, T_WAITING, PROP_EXCLAIM, 320,
                                                FT_EYES | FT_BROWS | FT_MOUTH);
  if (id == ANIM_THINK) return &think;
  if (id == ANIM_WAITING) return &waiting;
  return nullptr;
}

inline const PropDef *findPropClaude(uint8_t id) {
  static const PropDef thought = PROP_DEF(S_THOUGHT, true);
  static const PropDef exclaim = PROP_DEF(S_EXCLAIM, true);
  if (id == PROP_THOUGHT) return &thought;
  if (id == PROP_EXCLAIM) return &exclaim;
  return nullptr;
}

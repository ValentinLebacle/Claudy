// Humeur « seul » (ADR-039) : la carte n'entend plus le PC depuis 15 s (PC éteint,
// planté, appli fermée, ou Claudy sur batterie). Elle le décide seule, sans PC :
//   - « remarque » (18) : il regarde à gauche, à droite, puis un « ? » surgit au-dessus
//     de sa tête ; il ne comprend pas, et finit par se résigner ;
//   - résigné (pose de base, alonePose) : regard bas, paupières lourdes, sourcils
//     tristes ; de temps en temps, un coup d'œil plein d'espoir vers le haut ;
//   - « retour » (19) : le PC parle de nouveau, sursaut de joie et petit saut ;
//   - « coucou » (20) : un appui quand il est seul, quelqu'un est là ! Trois petits sauts.
// Joie sans bouche (choix de l'utilisateur, variante B) : grands yeux, sans sourcils.
//
// Même principe que overdrive.h : fichier à part, findAnim et findProp cherchent ici.
#pragma once

#include <math.h>
#include "anims.h"

static const uint8_t ANIM_ALONE_NOTICE = 18;  // 16 et 17 : Claude Code (ADR-045)
static const uint8_t ANIM_ALONE_BACK = 19;
static const uint8_t ANIM_ALONE_HELLO = 20;
static const uint8_t PROP_QUESTION = 13;      // 11 et 12 : Claude Code (ADR-045)

// Sauts de joie (calculés dans main.cpp, comme ceux du premier réveil).
static const uint16_t ALONE_BACK_HOP_T0 = 450, ALONE_BACK_HOP_MS = 500;
static const uint8_t ALONE_BACK_HOPS = 1;
static const uint16_t ALONE_HELLO_HOP_T0 = 450, ALONE_HELLO_HOP_MS = 320;
static const uint8_t ALONE_HELLO_HOPS = 3;
static const float ALONE_HOP_PX = 3.0f;

// Point d'interrogation au-dessus de la tête, à droite (x 62 à 70, y 2 à 19), à la
// place du « ! » de Claude Code : crochet, barre, puis le point.
static const Shape S_QUESTION[] = {
    {SH_RECT, 62, 4, 3, 2}, {SH_RECT, 63, 2, 7, 3}, {SH_RECT, 68, 4, 3, 5},
    {SH_RECT, 65, 8, 4, 3}, {SH_RECT, 65, 11, 3, 3}, {SH_RECT, 65, 17, 3, 3},
};

// Ordre des valeurs : eyeOpen, pupilX, pupilY, browTilt, mouthCurve, mouthOpen, eyeSide, eyeBig.
// Pose résignée : celle où « remarque » finit et d'où « retour » et « coucou » partent.
#define RESIGNED Pose{0.45f, 0.0f, 1.0f, 0.6f, 0.0f, 0.0f}

// Remarque, 7 s : il cherche à gauche, à droite, sourcils inquiets ; le « ? » surgit
// (2,9 s), il lève les yeux vers lui, cligne, puis baisse le regard.
static const ReactionKey K_ALONE_NOTICE[] = {
    {500, Pose{1.0f, -1.0f, 0.0f, 0.5f, 0.0f, 0.0f}},
    {1300, Pose{1.0f, -1.0f, 0.0f, 0.5f, 0.0f, 0.0f}},
    {1700, Pose{1.0f, 1.0f, 0.0f, 0.5f, 0.0f, 0.0f}},
    {2500, Pose{1.0f, 1.0f, 0.0f, 0.5f, 0.0f, 0.0f}},
    {2900, Pose{1.0f, 0.0f, 0.0f, 0.6f, 0.0f, 0.0f}},
    {3400, Pose{1.0f, 0.4f, -1.0f, 0.7f, 0.0f, 0.0f}},
    {4500, Pose{1.0f, 0.6f, -1.0f, 0.7f, 0.0f, 0.0f}},
    {4600, Pose{0.0f, 0.6f, -1.0f, 0.7f, 0.0f, 0.0f}},  // clignement
    {4750, Pose{1.0f, 0.6f, -1.0f, 0.7f, 0.0f, 0.0f}},
    {5800, Pose{1.0f, 0.4f, -1.0f, 0.7f, 0.0f, 0.0f}},
    {7000, RESIGNED},
};

// Le « ? » surgit avec le même rebond que le « ! » (ADR-045), puis s'efface à 6,5 s.
static const PropTrack T_ALONE_NOTICE[] = {
    {PROP_QUESTION, 2900, 2990, 0, -4, 0, -4},
    {PROP_QUESTION, 2990, 3120, 0, -4, 0, 2},
    {PROP_QUESTION, 3120, 3220, 0, 2, 0, 0},
    {PROP_QUESTION, 3220, 6500, 0, 0, 0, 0},
};

// Retour du PC, 2,8 s : sursaut (yeux vers le haut, sourcils levés), puis grands yeux
// sans sourcils (browTilt 0 : les sourcils s'effacent d'eux-mêmes) et un saut.
static const ReactionKey K_ALONE_BACK[] = {
    {250, Pose{1.0f, 0.0f, -1.0f, 0.8f, 0.0f, 0.0f, 0.0f, 0.3f}},
    {450, Pose{1.0f, 0.0f, 0.0f, 0.0f, 0.0f, 0.0f, 0.0f, 1.0f}},
    {2300, Pose{1.0f, 0.0f, 0.0f, 0.0f, 0.0f, 0.0f, 0.0f, 1.0f}},
    {2800, Pose{1.0f, 0.0f, 0.0f, 0.0f, 0.2f, 0.0f}},
};

// Coucou (appui quand il est seul), 2,8 s : même joie, avec trois petits sauts.
static const ReactionKey K_ALONE_HELLO[] = {
    {200, Pose{1.0f, 0.0f, -1.0f, 0.9f, 0.0f, 0.0f, 0.0f, 0.3f}},
    {450, Pose{1.0f, 0.0f, 0.0f, 0.0f, 0.0f, 0.0f, 0.0f, 1.0f}},
    {2300, Pose{1.0f, 0.0f, 0.0f, 0.0f, 0.0f, 0.0f, 0.0f, 1.0f}},
    {2800, Pose{1.0f, 0.0f, 0.0f, 0.0f, 0.2f, 0.0f}},
};

// Pose résignée, en boucle de 14 s depuis t0 : le regard traîne doucement en bas, puis
// un coup d'œil plein d'espoir vers le haut (10,3 à 11,6 s), et il rebaisse les yeux.
inline Pose alonePose(unsigned long now, unsigned long t0) {
  Pose p = RESIGNED;
  float t = (float)((now - t0) % 14000UL);
  p.pupilX = 0.3f * sinf(t * 2.0f * (float)M_PI / 14000.0f);
  float k = 0.0f;
  if (t >= 10000.0f && t < 10300.0f) k = (t - 10000.0f) / 300.0f;
  else if (t >= 10300.0f && t < 11300.0f) k = 1.0f;
  else if (t >= 11300.0f && t < 11900.0f) k = 1.0f - (t - 11300.0f) / 600.0f;
  if (k > 0.0f) p = lerpPose(p, Pose{1.0f, 0.2f, -1.0f, 0.4f, 0.0f, 0.0f}, easeInOut(k));
  return p;
}
#undef RESIGNED

inline const AnimDef *findAnimAlone(uint8_t id) {
  static const AnimDef notice = ANIM_DEF_PROPS(K_ALONE_NOTICE, T_ALONE_NOTICE, PROP_NONE, 0, FT_EYES | FT_BROWS);
  static const AnimDef back = ANIM_DEF(K_ALONE_BACK, FT_EYES | FT_BROWS);
  static const AnimDef hello = ANIM_DEF(K_ALONE_HELLO, FT_EYES | FT_BROWS);
  if (id == ANIM_ALONE_NOTICE) return &notice;
  if (id == ANIM_ALONE_BACK) return &back;
  if (id == ANIM_ALONE_HELLO) return &hello;
  return nullptr;
}

inline const PropDef *findPropAlone(uint8_t id) {
  static const PropDef question = PROP_DEF(S_QUESTION, true);
  if (id == PROP_QUESTION) return &question;
  return nullptr;
}

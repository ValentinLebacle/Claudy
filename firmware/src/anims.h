// Animations intégrées au firmware (ADR-027).
// Les identifiants seront générés depuis schema/registry.yaml ; ils sont écrits à la main en attendant.
// Ordre des valeurs de Pose : eyeOpen, pupilX, pupilY, browTilt, mouthCurve, mouthOpen.
#pragma once

#include <stddef.h>
#include "props.h"
#include "reaction.h"

enum AnimId : uint8_t {
  ANIM_NONE = 0,
  ANIM_ACK = 1,       // accusé d'appui sur le bouton (clignement bref)
  ANIM_SURPRISE = 2,
  ANIM_ALERT = 3,
  ANIM_JOY = 4,
  ANIM_PILOT = 5,     // un avion traverse l'écran, Claudy le suit des yeux et met sa casquette
  ANIM_INCOGNITO = 6, // le déguisement lui tombe dessus, il regarde à droite et à gauche, l'air louche
  ANIM_FIRST_WAKE = 7, // premier réveil après la sortie d'usine : il découvre le monde, ravi (ADR-035)
  ANIM_SIXSEVEN = 8,  // « 67 » (mode Gen Z) : deux mains qui montent et descendent en alternance
  ANIM_COUNT
};

// Bandeau plein écran (ADR-043) : le texte de la note défile en grosses lettres et cache
// le visage tant que la note est affichée. Pas d'entrée dans la table : rien à jouer,
// c'est l'écran qui le dessine (display.h, drawMarquee).
static const uint8_t ANIM_MARQUEE = 13;

static const ReactionKey K_ACK[] = {
    {80, Pose{0.0f, 0.0f, 0.0f, 0.0f, 0.2f, 0.0f}},
    {200, Pose{1.0f, 0.0f, 0.0f, 0.0f, 0.2f, 0.0f}},
};

static const ReactionKey K_SURPRISE[] = {
    {150, Pose{1.0f, 0.0f, 0.0f, 0.0f, 0.0f, 0.8f}},
    {1200, Pose{1.0f, 0.0f, 0.0f, 0.0f, 0.0f, 0.8f}},
    {1500, Pose{1.0f, 0.0f, 0.0f, 0.0f, 0.2f, 0.0f}},
};

static const ReactionKey K_ALERT[] = {
    {120, Pose{1.0f, 0.0f, -0.3f, -0.4f, -0.2f, 0.3f}},
    {1500, Pose{1.0f, 0.0f, -0.3f, -0.4f, -0.2f, 0.3f}},
    {1800, Pose{1.0f, 0.0f, 0.0f, 0.0f, 0.2f, 0.0f}},
};

static const ReactionKey K_JOY[] = {
    {200, Pose{0.7f, 0.0f, 0.0f, 0.0f, 0.8f, 0.3f}},
    {1200, Pose{0.7f, 0.0f, 0.0f, 0.0f, 0.8f, 0.3f}},
    {1500, Pose{1.0f, 0.0f, 0.0f, 0.0f, 0.2f, 0.0f}},
};

// Réveil endormi (bouton pressé pendant le sommeil, ADR-029), environ 11,5 s :
// il se réveille doucement, observe lentement autour de lui, puis lutte un peu
// contre le sommeil et se rendort. Interne au firmware, pas d'identifiant dans le protocole.
static const ReactionKey K_PEEK[] = {
    // Réveil doux
    {700, Pose{0.12f, 0.0f, 0.0f, 0.0f, 0.0f, 0.0f}},    // les paupières s'entrouvrent
    {1500, Pose{0.45f, 0.0f, 0.0f, 0.0f, 0.0f, 0.0f}},
    {1800, Pose{0.3f, 0.0f, 0.0f, 0.0f, 0.0f, 0.0f}},    // clignement lourd
    {2400, Pose{0.7f, 0.0f, 0.0f, 0.0f, 0.0f, 0.0f}},    // yeux ouverts, encore ensommeillés
    // Observation lente
    {3600, Pose{0.7f, -0.9f, 0.0f, 0.0f, 0.0f, 0.0f}},   // regarde à gauche
    {4800, Pose{0.7f, -0.9f, 0.0f, 0.0f, 0.0f, 0.0f}},
    {4900, Pose{0.05f, -0.9f, 0.0f, 0.0f, 0.0f, 0.0f}},  // clignement
    {5050, Pose{0.7f, -0.9f, 0.0f, 0.0f, 0.0f, 0.0f}},
    {6400, Pose{0.7f, 0.9f, 0.0f, 0.0f, 0.0f, 0.0f}},    // regarde à droite
    {7500, Pose{0.7f, 0.9f, 0.0f, 0.0f, 0.0f, 0.0f}},
    {8300, Pose{0.65f, 0.0f, 0.0f, 0.0f, 0.0f, 0.0f}},   // revient au centre
    {8900, Pose{0.65f, 0.0f, 0.0f, 0.0f, 0.0f, 0.0f}},
    // Rendormissement
    {9700, Pose{0.3f, 0.0f, 0.0f, 0.0f, 0.0f, 0.0f}},    // paupières qui tombent
    {10200, Pose{0.45f, 0.0f, 0.0f, 0.0f, 0.0f, 0.0f}},  // lutte un instant
    {11000, Pose{0.1f, 0.0f, 0.0f, 0.0f, 0.0f, 0.0f}},
    {11600, Pose{0.0f, 0.0f, 0.0f, -0.1f, 0.0f, 0.03f}}, // se rendort
};

// Un œil ouvert pendant le sommeil (rare, ADR-029), environ 5 s : un seul œil
// s'entrouvre lentement, jette un regard, puis se referme. Deux versions, une par œil.
// Les autres valeurs restent celles du sommeil (sourcils -0,1, bouche entrouverte).
#define ONE_EYE_KEYS(S)                                                     \
  {                                                                         \
    {700, Pose{0.0f, 0.0f, 0.0f, -0.1f, 0.0f, 0.03f, (S) * 0.15f}},         \
    {1500, Pose{0.0f, 0.0f, 0.0f, -0.1f, 0.0f, 0.03f, (S) * 0.55f}},        \
    {2500, Pose{0.0f, (S) * 0.7f, 0.0f, -0.1f, 0.0f, 0.03f, (S) * 0.55f}},  \
    {3600, Pose{0.0f, (S) * 0.7f, 0.0f, -0.1f, 0.0f, 0.03f, (S) * 0.55f}},  \
    {4200, Pose{0.0f, 0.0f, 0.0f, -0.1f, 0.0f, 0.03f, (S) * 0.3f}},         \
    {5200, Pose{0.0f, 0.0f, 0.0f, -0.1f, 0.0f, 0.03f, 0.0f}},               \
  }
static const ReactionKey K_ONE_EYE_R[] = ONE_EYE_KEYS(1.0f);
static const ReactionKey K_ONE_EYE_L[] = ONE_EYE_KEYS(-1.0f);
#undef ONE_EYE_KEYS

// Aviateur (avions, ADR-030) : un petit avion traverse le haut de l'écran de gauche
// à droite, Claudy le suit des yeux, bouche bée, puis sourit et met sa casquette,
// qu'il garde tant que la notification de l'avion est affichée.
static const ReactionKey K_PILOT[] = {
    {250, Pose{1.0f, -1.0f, -0.4f, 0.3f, 0.0f, 0.0f}},   // regarde en haut à gauche
    {2600, Pose{1.0f, 1.0f, -0.4f, 0.3f, 0.0f, 0.4f}},   // suit l'avion, bouche bée
    {3000, Pose{1.0f, 1.0f, -0.4f, 0.3f, 0.0f, 0.4f}},
    {3500, Pose{1.0f, 0.0f, 0.0f, 0.0f, 0.6f, 0.0f}},    // recentre, sourire
    {4300, Pose{1.0f, 0.0f, 0.0f, 0.0f, 0.6f, 0.0f}},
    {4800, Pose{1.0f, 0.0f, 0.0f, 0.0f, 0.2f, 0.0f}},
};
static const PropTrack T_PILOT[] = {
    {PROP_PLANE, 150, 2900, -14, 8, 80, 2},  // traverse en montant légèrement
};

// Incognito (navigation privée, ADR-033) : chapeau, lunettes et moustache tombent
// d'en haut sur son visage ; il plisse les yeux et jette des regards en coin,
// puis garde le déguisement tant que la fenêtre privée est ouverte.
static const ReactionKey K_INCOGNITO[] = {
    {500, Pose{1.0f, 0.0f, -0.6f, 0.0f, 0.2f, 0.0f}},   // regarde ce qui tombe
    {800, Pose{0.7f, 0.0f, 0.0f, 0.0f, 0.2f, 0.0f}},    // atterrissage : plisse les yeux
    {1400, Pose{0.6f, -1.0f, 0.2f, 0.0f, 0.2f, 0.0f}},  // coup d'œil louche à gauche
    {2200, Pose{0.6f, -1.0f, 0.2f, 0.0f, 0.2f, 0.0f}},
    {2800, Pose{0.6f, 1.0f, 0.2f, 0.0f, 0.2f, 0.0f}},   // puis à droite
    {3600, Pose{0.6f, 1.0f, 0.2f, 0.0f, 0.2f, 0.0f}},
    {4200, Pose{0.75f, 0.0f, 0.0f, 0.0f, 0.2f, 0.0f}},
    {4800, Pose{1.0f, 0.0f, 0.0f, 0.0f, 0.2f, 0.0f}},
};
static const PropTrack T_INCOGNITO[] = {
    {PROP_DISGUISE, 0, 700, 0, -40, 0, 0},  // tombe d'en haut sur le visage
};

// Premier réveil (sortie d'usine, ADR-035), environ 7,8 s : les yeux s'ouvrent d'un
// coup, sourcils levés, grand sourire ; il regarde partout très vite, fait trois petits
// sauts (FIRST_WAKE_HOP_*, calculés dans main.cpp) entouré d'étincelles, plisse les yeux
// de bonheur, puis se calme.
static const ReactionKey K_FIRST_WAKE[] = {
    {150, Pose{1.0f, 0.0f, -0.1f, 0.5f, 0.3f, 0.35f}},  // yeux grands ouverts d'un coup
    {700, Pose{1.0f, 0.0f, -0.1f, 0.5f, 0.3f, 0.35f}},
    {1000, Pose{1.0f, 0.0f, 0.0f, 0.4f, 0.9f, 0.0f}},   // grand sourire
    {1400, Pose{1.0f, 0.0f, 0.0f, 0.4f, 0.9f, 0.0f}},
    {1550, Pose{1.0f, -1.0f, 0.0f, 0.3f, 0.8f, 0.0f}},  // regards rapides : gauche…
    {1850, Pose{1.0f, -1.0f, 0.0f, 0.3f, 0.8f, 0.0f}},
    {2000, Pose{1.0f, 1.0f, -0.2f, 0.3f, 0.8f, 0.0f}},  // …droite…
    {2300, Pose{1.0f, 1.0f, -0.2f, 0.3f, 0.8f, 0.0f}},
    {2450, Pose{1.0f, -0.7f, -0.6f, 0.3f, 0.8f, 0.0f}}, // …en haut…
    {2750, Pose{1.0f, -0.7f, -0.6f, 0.3f, 0.8f, 0.0f}},
    {2900, Pose{1.0f, 0.8f, 0.3f, 0.3f, 0.8f, 0.0f}},   // …partout
    {3150, Pose{1.0f, 0.8f, 0.3f, 0.3f, 0.8f, 0.0f}},
    {3400, Pose{1.0f, 0.0f, 0.0f, 0.4f, 1.0f, 0.25f}},  // ravi, bouche ouverte : les sauts
    {5200, Pose{1.0f, 0.0f, 0.0f, 0.4f, 1.0f, 0.25f}},
    {5600, Pose{0.2f, 0.0f, 0.0f, 0.2f, 1.0f, 0.0f}},   // yeux plissés de bonheur
    {6800, Pose{0.2f, 0.0f, 0.0f, 0.2f, 1.0f, 0.0f}},
    {7300, Pose{1.0f, 0.0f, 0.0f, 0.0f, 0.4f, 0.0f}},   // retour au calme
    {7800, Pose{1.0f, 0.0f, 0.0f, 0.0f, 0.2f, 0.0f}},
};
// Sauts : trois rebonds de 600 ms, le visage monte de 4 pixels de grille.
static const uint16_t FIRST_WAKE_HOP_T0 = 3400, FIRST_WAKE_HOP_MS = 600;
static const uint8_t FIRST_WAKE_HOPS = 3;
static const float FIRST_WAKE_HOP_PX = 4.0f;
// Étincelles qui scintillent : allumées 300 ms, décalées d'une image à l'autre.
static const PropTrack T_FIRST_WAKE[] = {
    {PROP_SPARKLES, 3400, 3700, 0, 0, 0, 0},  {PROP_SPARKLES, 3850, 4150, 1, -1, 1, -1},
    {PROP_SPARKLES, 4300, 4600, 0, 0, 0, 0},  {PROP_SPARKLES, 4750, 5050, 1, -1, 1, -1},
    {PROP_SPARKLES, 5200, 5500, 0, 0, 0, 0},  {PROP_SPARKLES, 5650, 5950, 1, -1, 1, -1},
    {PROP_SPARKLES, 6100, 6400, 0, 0, 0, 0},
};
// « 67 » (mode Gen Z, ADR-036), 4,8 s (la note dure 5 s) : deux grandes mains de chaque
// côté du visage montent et descendent en opposition, 300 ms par mouvement ; Claudy
// sourit et regarde la main qui monte.
#define SS_LOOK(t) {(t), Pose{1.0f, -0.6f, 0.0f, 0.0f, 0.6f, 0.0f}}, {(t) + 300, Pose{1.0f, 0.6f, 0.0f, 0.0f, 0.6f, 0.0f}}
static const ReactionKey K_SIXSEVEN[] = {
    SS_LOOK(150), SS_LOOK(750), SS_LOOK(1350), SS_LOOK(1950),
    SS_LOOK(2550), SS_LOOK(3150), SS_LOOK(3750), SS_LOOK(4350),
    {4800, Pose{1.0f, 0.0f, 0.0f, 0.0f, 0.3f, 0.0f}},
};
#undef SS_LOOK
// Main gauche à x 1, droite à x 66 (hors des yeux, x 18 à 62) ; haut y 30, bas y 46
// (le bandeau de texte commence à y 63). Une main monte pendant que l'autre descend.
#define HAND_BEAT(t)                               \
  {PROP_HAND, (t), (t) + 300, 1, 46, 1, 30},       \
  {PROP_HAND, (t), (t) + 300, 66, 30, 66, 46},     \
  {PROP_HAND, (t) + 300, (t) + 600, 1, 30, 1, 46}, \
  {PROP_HAND, (t) + 300, (t) + 600, 66, 46, 66, 30}
static const PropTrack T_SIXSEVEN[] = {
    HAND_BEAT(0),    HAND_BEAT(600),  HAND_BEAT(1200), HAND_BEAT(1800),
    HAND_BEAT(2400), HAND_BEAT(3000), HAND_BEAT(3600), HAND_BEAT(4200),
};
#undef HAND_BEAT

struct AnimDef {
  const ReactionKey *keys;
  size_t count;
  const PropTrack *tracks;      // accessoires animés (facultatif)
  uint8_t track_count;
  uint8_t costume;              // accessoire gardé tant que la note est affichée (PROP_NONE sinon)
  uint16_t costume_from;        // ms après le début de l'animation
  uint8_t features;             // éléments que l'animation peut montrer (FT_*, ADR-019)
};

#define ANIM_DEF(k, ft) {k, sizeof(k) / sizeof(k[0]), nullptr, 0, PROP_NONE, 0, ft}
#define ANIM_DEF_PROPS(k, t, costume, from, ft) \
  {k, sizeof(k) / sizeof(k[0]), t, (uint8_t)(sizeof(t) / sizeof(t[0])), costume, from, ft}

inline const AnimDef *findAnimOverdrive(uint8_t id);  // overdrive.h (ADR-041)
inline const AnimDef *findAnimClaude(uint8_t id);     // claude.h (ADR-045)
inline const AnimDef *findAnimMusic(uint8_t id);      // music.h (ADR-044)
inline const AnimDef *findAnimAlone(uint8_t id);      // alone.h (ADR-039)

// Retourne l'animation, ou nullptr si l'identifiant est inconnu ou nul.
inline const AnimDef *findAnim(uint8_t id) {
  if (const AnimDef *d = findAnimOverdrive(id)) return d;
  if (const AnimDef *d = findAnimClaude(id)) return d;
  if (const AnimDef *d = findAnimMusic(id)) return d;
  if (const AnimDef *d = findAnimAlone(id)) return d;
  static const AnimDef table[ANIM_COUNT] = {
      {nullptr, 0, nullptr, 0, PROP_NONE, 0, FT_EYES},
      // Chaque animation dit quels éléments elle peut montrer : les yeux par défaut,
      // bouche et sourcils seulement quand l'émotion en a besoin (ADR-019).
      ANIM_DEF(K_ACK, FT_EYES),
      ANIM_DEF(K_SURPRISE, FT_EYES | FT_MOUTH),
      ANIM_DEF(K_ALERT, FT_EYES | FT_BROWS | FT_MOUTH),
      ANIM_DEF(K_JOY, FT_EYES | FT_MOUTH),
      // Aviateur : les yeux et la casquette suffisent.
      ANIM_DEF_PROPS(K_PILOT, T_PILOT, PROP_PILOT_CAP, 3200, FT_EYES),
      // Incognito : yeux seulement, la moustache tient lieu de bouche.
      ANIM_DEF_PROPS(K_INCOGNITO, T_INCOGNITO, PROP_DISGUISE, 700, FT_EYES),
      // Premier réveil : tout le visage, sans costume.
      ANIM_DEF_PROPS(K_FIRST_WAKE, T_FIRST_WAKE, PROP_NONE, 0, FT_EYES | FT_BROWS | FT_MOUTH),
      // « 67 » : yeux et sourire, les mains font le reste.
      ANIM_DEF_PROPS(K_SIXSEVEN, T_SIXSEVEN, PROP_NONE, 0, FT_EYES | FT_MOUTH),
  };
  if (id == ANIM_NONE || id >= ANIM_COUNT) return nullptr;
  return &table[id];
}

#include "overdrive.h"  // animation 12 et accessoire 8 (ADR-041)
#include "claude.h"     // animations 16, 17 et accessoires 11, 12 (ADR-045)
#include "music.h"      // animation 14 et accessoire 9 (ADR-044)
#include "alone.h"      // animations 18 à 20 et accessoire 13 (ADR-039)

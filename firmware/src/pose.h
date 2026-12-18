// Pose du visage : un jeu de paramètres (voir docs/PACK_FORMAT.md §4).
#pragma once

#include <stdint.h>

struct Pose {
  float eyeOpen;     // 0 = fermés, 1 = ouverts
  float pupilX;      // -1 .. 1
  float pupilY;      // -1 .. 1
  float browTilt;    // -1 .. 1
  float mouthCurve;  // -1 (triste) .. 1 (sourire)
  float mouthOpen;   // 0 .. 1
  // Asymétrie des yeux (-1 .. 1) : ouverture ajoutée à un seul œil, >0 l'œil droit,
  // <0 l'œil gauche. Vaut 0 quand il n'est pas précisé (initialisation à 6 valeurs).
  float eyeSide;
  // Grands yeux (0 .. 1) : jusqu'à 30 % plus grands, en largeur et en hauteur (joie
  // sans bouche, ADR-039). Vaut 0 quand il n'est pas précisé.
  float eyeBig;
};

// Facteur de taille des yeux.
inline float eyeScale(const Pose &p) { return 1.0f + 0.3f * p.eyeBig; }

// Ouverture de chaque œil, asymétrie comprise, bornée à [0, 1].
inline float eyeOpenLeft(const Pose &p) {
  float v = p.eyeOpen + (p.eyeSide < 0 ? -p.eyeSide : 0.0f);
  return v > 1.0f ? 1.0f : v;
}
inline float eyeOpenRight(const Pose &p) {
  float v = p.eyeOpen + (p.eyeSide > 0 ? p.eyeSide : 0.0f);
  return v > 1.0f ? 1.0f : v;
}

// Éléments du visage à dessiner (ADR-019).
static const uint8_t FT_EYES = 1, FT_BROWS = 2, FT_MOUTH = 4;

// Éléments que la pose utilise vraiment : sourcils inclinés, bouche ouverte ou
// courbée nettement. Évite qu'un élément apparaisse d'un coup alors qu'il est neutre.
inline uint8_t expressiveFeatures(const Pose &p) {
  uint8_t f = FT_EYES;
  if (p.browTilt > 0.15f || p.browTilt < -0.15f) f |= FT_BROWS;
  if (p.mouthOpen > 0.05f || p.mouthCurve > 0.35f || p.mouthCurve < -0.1f) f |= FT_MOUTH;
  return f;
}

inline float lerpf(float a, float b, float k) { return a + (b - a) * k; }

inline Pose lerpPose(const Pose &a, const Pose &b, float k) {
  return Pose{
      lerpf(a.eyeOpen, b.eyeOpen, k),
      lerpf(a.pupilX, b.pupilX, k),
      lerpf(a.pupilY, b.pupilY, k),
      lerpf(a.browTilt, b.browTilt, k),
      lerpf(a.mouthCurve, b.mouthCurve, k),
      lerpf(a.mouthOpen, b.mouthOpen, k),
      lerpf(a.eyeSide, b.eyeSide, k),
      lerpf(a.eyeBig, b.eyeBig, k),
  };
}

// Interpolation douce (smoothstep) : départ et arrivée en douceur.
inline float easeInOut(float k) {
  if (k <= 0.0f) return 0.0f;
  if (k >= 1.0f) return 1.0f;
  return k * k * (3.0f - 2.0f * k);
}

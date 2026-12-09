// Pose du visage : un jeu de paramètres (voir docs/PACK_FORMAT.md §4).
#pragma once

struct Pose {
  float eyeOpen;     // 0 = fermés, 1 = ouverts
  float pupilX;      // -1 .. 1
  float pupilY;      // -1 .. 1
  float browTilt;    // -1 .. 1
  float mouthCurve;  // -1 (triste) .. 1 (sourire)
  float mouthOpen;   // 0 .. 1
};

inline float lerpf(float a, float b, float k) { return a + (b - a) * k; }

inline Pose lerpPose(const Pose &a, const Pose &b, float k) {
  return Pose{
      lerpf(a.eyeOpen, b.eyeOpen, k),
      lerpf(a.pupilX, b.pupilX, k),
      lerpf(a.pupilY, b.pupilY, k),
      lerpf(a.browTilt, b.browTilt, k),
      lerpf(a.mouthCurve, b.mouthCurve, k),
      lerpf(a.mouthOpen, b.mouthOpen, k),
  };
}

// Interpolation douce (smoothstep) : départ et arrivée en douceur.
inline float easeInOut(float k) {
  if (k <= 0.0f) return 0.0f;
  if (k >= 1.0f) return 1.0f;
  return k * k * (3.0f - 2.0f * k);
}

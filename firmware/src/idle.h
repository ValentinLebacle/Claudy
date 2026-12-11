// Vie au repos (ADR-028) : clignements irréguliers, coups d'œil, léger flottement.
// Tout est calculé sur la carte, avec des intervalles aléatoires et lents
// pour que Claudy ne paraisse ni figé ni mécanique.
#pragma once

#include <Arduino.h>
#include <math.h>

#include "pose.h"

class IdleLife {
 public:
  void begin(unsigned long now) {
    randomSeed(esp_random());
    next_blink_ = now + randRange(2000, 4000);
    next_glance_ = now + randRange(6000, 12000);
  }

  // Ajoute clignement et coup d'œil à la pose. `free` = aucune réaction en cours :
  // sinon les événements prévus sont reportés pour ne pas gêner la réaction.
  // `calm` (0..1, mode chill, ADR-032) : clignements plus lents et plus espacés,
  // parfois un long clignement de contentement.
  void apply(Pose &p, unsigned long now, bool free, bool glances = true, float calm = 0.0f) {
    if (!glances) {
      // Le regard est déjà piloté ailleurs (surveillance) : seulement les clignements.
      if (now >= next_glance_) next_glance_ = now + randRange(3000, 6000);
      glance_start_ = 0;
    }
    if (!free) {
      if (now >= next_blink_) next_blink_ = now + randRange(800, 2000);
      if (now >= next_glance_) next_glance_ = now + randRange(3000, 6000);
      blink_start_ = 0;
      glance_start_ = 0;
      return;
    }

    // Clignement : fermeture 70 ms, maintien 40 ms, ouverture 90 ms.
    if (blink_start_ == 0 && now >= next_blink_) {
      blink_start_ = now;
      // Durées du clignement : vif normalement, alangui en mode chill.
      bool slow = calm > 0.5f && random(3) == 0;  // long clignement de contentement
      b_close_ = slow ? 450 : (unsigned long)lerpf(70, 220, calm);
      b_hold_ = slow ? 900 : (unsigned long)lerpf(40, 160, calm);
      b_open_ = slow ? 700 : (unsigned long)lerpf(90, 320, calm);
      // Un clignement sur six est double (pas en chill).
      bool twice = calm < 0.5f && random(6) == 0;
      next_blink_ = now + (twice ? 280 : randRange(lerpf(2500, 4500, calm), lerpf(7000, 12000, calm)));
    }
    if (blink_start_ != 0) {
      unsigned long t = now - blink_start_;
      float closed;
      if (t < b_close_) closed = easeInOut(t / (float)b_close_);
      else if (t < b_close_ + b_hold_) closed = 1.0f;
      else if (t < b_close_ + b_hold_ + b_open_) closed = 1.0f - easeInOut((t - b_close_ - b_hold_) / (float)b_open_);
      else { closed = 0.0f; blink_start_ = 0; }
      p.eyeOpen *= 1.0f - closed;
    }

    // Coup d'œil : déplacement 400 ms, regard tenu 0,8 à 2,2 s, retour 500 ms.
    if (glance_start_ == 0 && now >= next_glance_) {
      glance_start_ = now;
      float side = random(2) ? 1.0f : -1.0f;
      gx_ = side * randRange(55, 100) / 100.0f;
      gy_ = random(3) == 0 ? -randRange(30, 60) / 100.0f : randRange(-15, 25) / 100.0f;
      hold_ = randRange(800, 2200);
      next_glance_ = now + randRange(8000, 18000);
    }
    if (glance_start_ != 0) {
      unsigned long t = now - glance_start_;
      float k;
      if (t < 400) k = easeInOut(t / 400.0f);
      else if (t < 400 + hold_) k = 1.0f;
      else if (t < 900 + hold_) k = 1.0f - easeInOut((t - 400 - hold_) / 500.0f);
      else { k = 0.0f; glance_start_ = 0; }
      p.pupilX += gx_ * k;
      p.pupilY += gy_ * k;
    }
  }

  // Flottement vertical du visage, en pixels de la grille 80×80.
  // Lent (7 s) éveillé, plus lent et plus ample endormi, comme une respiration.
  // En mode chill (`calm`), le flottement s'amplifie un peu, même rythme.
  float bobY(unsigned long now, bool asleep, float calm = 0.0f) const {
    float period = asleep ? 9000.0f : 7000.0f;
    float amp = asleep ? 1.6f : lerpf(1.1f, 1.5f, calm);
    return amp * sinf(2.0f * (float)M_PI * (float)(now % (unsigned long)period) / period);
  }

 private:
  static long randRange(long lo, long hi) { return random(lo, hi + 1); }

  unsigned long next_blink_ = 0, blink_start_ = 0;
  unsigned long b_close_ = 70, b_hold_ = 40, b_open_ = 90;
  unsigned long next_glance_ = 0, glance_start_ = 0, hold_ = 0;
  float gx_ = 0, gy_ = 0;
};

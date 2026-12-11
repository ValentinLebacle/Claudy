// Surveillance (PC verrouillé, ADR-020 / ADR-029) : sourcils froncés, yeux plissés,
// regard qui balaie lentement de droite à gauche, avec des arrêts au centre pour fixer
// l'intrus et de temps en temps un coup d'œil brusque. Intervalles aléatoires.
#pragma once

#include <Arduino.h>

#include "pose.h"

class WatchLook {
 public:
  void start(unsigned long now) {
    from_x_ = 0.0f;
    to_x_ = random(2) ? 1.0f : -1.0f;
    seg_t0_ = now;
    move_ms_ = 1200;
    hold_ms_ = randRange(1200, 2400);
    stare_ = false;
  }

  Pose update(unsigned long now) {
    unsigned long t = now - seg_t0_;
    if (t >= move_ms_ + hold_ms_) {
      next(now);
      t = 0;
    }
    float k = t < move_ms_ ? easeInOut((float)t / (float)move_ms_) : 1.0f;
    float x = lerpf(from_x_, to_x_, k);
    // Arrêt au centre : les yeux se plissent encore pour fixer.
    float squint = stare_ ? 0.2f * k : 0.0f;
    // Yeux mi-clos, sourcils froncés, bouche serrée légèrement tombante.
    return Pose{0.55f - squint, x, 0.1f, -0.9f, -0.25f, 0.0f};
  }

 private:
  static long randRange(long lo, long hi) { return random(lo, hi + 1); }

  void next(unsigned long now) {
    from_x_ = to_x_;
    seg_t0_ = now;
    stare_ = false;
    if (from_x_ != 0.0f && random(4) == 0) {
      // Retour au centre : il fixe droit devant.
      to_x_ = 0.0f;
      stare_ = true;
      move_ms_ = 700;
      hold_ms_ = randRange(1800, 2800);
      return;
    }
    // Balayage vers l'autre côté (depuis le centre : côté au hasard).
    if (from_x_ == 0.0f) to_x_ = random(2) ? 1.0f : -1.0f;
    else to_x_ = -from_x_;
    // Un balayage sur cinq est un coup d'œil brusque.
    move_ms_ = random(5) == 0 ? 280 : randRange(1000, 1500);
    hold_ms_ = randRange(1100, 2600);
  }

  float from_x_ = 0.0f, to_x_ = 0.0f;
  unsigned long seg_t0_ = 0, move_ms_ = 1200, hold_ms_ = 1500;
  bool stare_ = false;
};

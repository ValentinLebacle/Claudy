// Animation de démarrage : Claudy dort, puis se réveille quand le firmware est prêt.
// Pure logique (pas d'écran, pas de matériel) : testable sur la carte via le port série.
#pragma once

#include <math.h>
#include "pose.h"

enum class BootStage : unsigned char { SLEEP, WAKE, DONE };

class BootAnim {
 public:
  // Démarre la séquence (le visage dort).
  void start(unsigned long now) {
    t0_ = now;
    stage_ = BootStage::SLEEP;
    ready_ = false;
  }

  // Le firmware est opérationnel. Le réveil ne commence qu'après la durée minimale de sommeil,
  // pour que l'animation reste lisible même si l'init est très rapide.
  void markReady() { ready_ = true; }

  // Rendormir Claudy (PC en veille) : retour au sommeil, sans réveil tant que
  // markReady() n'est pas rappelé. Le réveil rejoue la même séquence qu'au démarrage.
  void sleep(unsigned long now) { start(now); }

  // Réveil immédiat, sans bâillement (premier réveil après la sortie d'usine, ADR-035).
  void wakeNow() {
    ready_ = true;
    stage_ = BootStage::DONE;
  }

  BootStage stage() const { return stage_; }

  // Pose à l'instant `now` (en millisecondes).
  Pose update(unsigned long now) {
    if (stage_ == BootStage::SLEEP) {
      unsigned long elapsed = now - t0_;
      Pose p = sleepPose(now);
      if (ready_ && elapsed >= MIN_SLEEP_MS) {
        stage_ = BootStage::WAKE;
        wake_t0_ = now;
        sleep_at_wake_ = p;
      }
      return p;
    }
    if (stage_ == BootStage::WAKE) {
      unsigned long t = now - wake_t0_;
      if (t >= WAKE_MS) {
        stage_ = BootStage::DONE;
        return neutralPose();
      }
      return wakePose(t);
    }
    return neutralPose();
  }

 private:
  static constexpr unsigned long MIN_SLEEP_MS = 2500;
  static constexpr unsigned long WAKE_MS = 1400;

  unsigned long t0_ = 0;
  unsigned long wake_t0_ = 0;
  bool ready_ = false;
  BootStage stage_ = BootStage::SLEEP;
  Pose sleep_at_wake_{};

  static Pose neutralPose() {
    return Pose{1.0f, 0.0f, 0.0f, 0.0f, 0.2f, 0.0f};
  }

  // Sommeil : yeux fermés, respiration lente sur la bouche.
  static Pose sleepPose(unsigned long now) {
    float breath = sinf((float)now / 900.0f);
    return Pose{0.0f, 0.0f, 0.0f, -0.1f, 0.0f, 0.03f + 0.02f * breath};
  }

  // Réveil en 1,4 s : bâillement, ouverture des yeux, sourcils surpris, sourire.
  // Chaque piste part de la dernière pose de sommeil et passe par des clés.
  Pose wakePose(unsigned long t) const {
    struct Key {
      unsigned long t;
      Pose pose;
    };
    static const Key keys_tail[] = {
        {400, Pose{0.4f, 0.0f, 0.0f, 0.2f, 0.0f, 0.6f}},    // bâillement
        {800, Pose{0.25f, 0.0f, 0.0f, 0.1f, 0.0f, 0.5f}},   // fin du bâillement, paupières mi-closes
        {1000, Pose{1.0f, 0.5f, 0.0f, 0.3f, 0.0f, 0.0f}},   // yeux ouverts, petit regard, surprise
        {1250, Pose{1.0f, 0.0f, 0.0f, 0.0f, 0.5f, 0.0f}},   // recentre, sourire
        {1400, Pose{1.0f, 0.0f, 0.0f, 0.0f, 0.2f, 0.0f}},  // neutre
    };
    Pose prev_pose = sleep_at_wake_;
    unsigned long prev_t = 0;
    for (const Key &k : keys_tail) {
      if (t <= k.t) {
        float span = (float)(k.t - prev_t);
        float local = span > 0 ? (float)(t - prev_t) / span : 1.0f;
        return lerpPose(prev_pose, k.pose, easeInOut(local));
      }
      prev_pose = k.pose;
      prev_t = k.t;
    }
    return neutralPose();
  }
};

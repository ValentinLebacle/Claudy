// Réaction ponctuelle (couche « reaction ») : une suite de clés, puis retour à la pose de base.
// Même logique que le réveil de boot_anim.h, en plus générique.
#pragma once

#include <stddef.h>
#include "pose.h"

struct ReactionKey {
  unsigned long t;  // ms depuis le début de la réaction
  Pose pose;
};

class Reaction {
 public:
  void play(const ReactionKey *keys, size_t count, Pose from, unsigned long now) {
    keys_ = keys;
    count_ = count;
    from_ = from;
    t0_ = now;
    active_ = count > 0;
  }

  bool active() const { return active_; }

  Pose update(unsigned long now) {
    if (!active_) return from_;
    unsigned long t = now - t0_;
    Pose prev = from_;
    unsigned long prev_t = 0;
    for (size_t i = 0; i < count_; i++) {
      const ReactionKey &k = keys_[i];
      if (t <= k.t) {
        float span = (float)(k.t - prev_t);
        float local = span > 0 ? (float)(t - prev_t) / span : 1.0f;
        return lerpPose(prev, k.pose, easeInOut(local));
      }
      prev = k.pose;
      prev_t = k.t;
    }
    active_ = false;
    return prev;
  }

 private:
  const ReactionKey *keys_ = nullptr;
  size_t count_ = 0;
  Pose from_{};
  unsigned long t0_ = 0;
  bool active_ = false;
};

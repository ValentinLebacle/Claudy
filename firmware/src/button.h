// Bouton physique (ADR-023) : contact entre la broche et la masse, pull-up interne.
// En attendant le bouton définitif, on utilise le bouton BOOT de la Super Mini (GPIO9).
#pragma once

#include <Arduino.h>

class Button {
 public:
  static constexpr int DEFAULT_PIN = 9;  // bouton BOOT ; à remplacer par la broche du bouton définitif
  static constexpr unsigned long DEBOUNCE_MS = 30;

  explicit Button(int pin = DEFAULT_PIN) : pin_(pin) {}

  void begin() {
    pinMode(pin_, INPUT_PULLUP);
    // Si le bouton est déjà enfoncé au démarrage, on ne compte pas d'appui.
    last_raw_ = stable_ = (digitalRead(pin_) == LOW);
  }

  // Retourne true une seule fois par appui (enfoncement stable après anti-rebond).
  bool pressed(unsigned long now) {
    bool raw = (digitalRead(pin_) == LOW);
    if (raw != last_raw_) {
      last_raw_ = raw;
      changed_at_ = now;
    }
    if (last_raw_ != stable_ && now - changed_at_ >= DEBOUNCE_MS) {
      stable_ = last_raw_;
      return stable_;
    }
    return false;
  }

 private:
  int pin_;
  bool last_raw_ = false;
  bool stable_ = false;
  unsigned long changed_at_ = 0;
};

// Bouton physique (ADR-023) : contact entre la broche et la masse, pull-up interne.
// Bouton externe sur GPIO1 (DISPLAY.md). Le bouton BOOT de la Super Mini (GPIO9) marche
// aussi, une fois la carte démarrée : les deux comptent comme le même bouton.
#pragma once

#include <Arduino.h>

class Button {
 public:
  static constexpr int DEFAULT_PIN = 1;  // bouton externe
  static constexpr int BOOT_PIN = 9;     // bouton BOOT de la carte
  static constexpr unsigned long DEBOUNCE_MS = 30;

  explicit Button(int pin = DEFAULT_PIN) : pin_(pin) {}

  void begin() {
    pinMode(pin_, INPUT_PULLUP);
    pinMode(BOOT_PIN, INPUT_PULLUP);
    // Si le bouton est déjà enfoncé au démarrage, on ne compte pas d'appui.
    last_raw_ = stable_ = down();
  }

  // Retourne true une seule fois par appui (enfoncement stable après anti-rebond).
  bool pressed(unsigned long now) {
    bool raw = down();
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
  bool down() const { return digitalRead(pin_) == LOW || digitalRead(BOOT_PIN) == LOW; }

  int pin_;
  bool last_raw_ = false;
  bool stable_ = false;
  unsigned long changed_at_ = 0;
};

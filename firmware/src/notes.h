// Notifications (ADR-026) : une note affichée, une seule en attente (ADR-009).
// Pure logique, sans matériel.
#pragma once

#include <stdint.h>

struct Note {
  bool valid = false;
  uint16_t ref = 0;
  uint8_t prio = 0;
  unsigned long expires_at = 0;  // millis() absolu : la durée court dès la réception
  uint8_t anim = 0;              // 0 = pas d'animation
  bool act = false;              // un appui sur le bouton a un effet
  char text[41] = {0};           // 40 caractères au plus
};

class NoteQueue {
 public:
  // Ajoute une note. Retourne true si la note affichée a changé.
  // Priorité supérieure : interrompt la note affichée, qui passe en attente (si elle est
  // au moins aussi prioritaire que l'attente actuelle) et reviendra après.
  // Sinon : remplace la note en attente.
  // Même référence qu'une note présente : mise à jour sur place (texte, durée), sans
  // rejouer l'animation ni changer d'ordre (le cœur la demande avec `update`, ADR-044).
  bool push(const Note &n) {
    if (current_.valid && n.ref == current_.ref) {
      current_ = n;
      return false;
    }
    if (pending_.valid && n.ref == pending_.ref) {
      pending_ = n;
      return false;
    }
    if (!current_.valid || n.prio > current_.prio) {
      if (current_.valid && (!pending_.valid || current_.prio >= pending_.prio)) pending_ = current_;
      current_ = n;
      return true;
    }
    pending_ = n;
    return false;
  }

  // Fait expirer les notes et promeut la note en attente. Retourne true si la note affichée a changé.
  bool update(unsigned long now) {
    bool changed = false;
    if (pending_.valid && expired(pending_, now)) pending_.valid = false;
    if (current_.valid && expired(current_, now)) {
      current_.valid = false;
      changed = true;
    }
    if (!current_.valid && pending_.valid) {
      current_ = pending_;
      pending_.valid = false;
      changed = true;
    }
    return changed;
  }

  // Retire une note affichée ou en attente. Retourne true si la note affichée a été retirée.
  bool clear(uint16_t ref) {
    if (pending_.valid && pending_.ref == ref) pending_.valid = false;
    if (current_.valid && current_.ref == ref) {
      current_.valid = false;
      return true;
    }
    return false;
  }

  // Appui sur le bouton : référence de la note actionnable affichée (0 sinon).
  // La note est alors considérée comme lue et retirée.
  uint16_t press() {
    if (current_.valid && current_.act) {
      uint16_t r = current_.ref;
      current_.valid = false;
      return r;
    }
    return 0;
  }

  const Note &current() const { return current_; }

 private:
  static bool expired(const Note &n, unsigned long now) { return (long)(now - n.expires_at) >= 0; }

  Note current_;
  Note pending_;
};

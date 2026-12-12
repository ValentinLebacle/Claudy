# Idées de plugins et de fonctions (non codées)

Réserve d'idées notées au fil du projet. Rien ici n'est décidé ni développé : une
idée retenue devient un ADR dans [DECISIONS.md](DECISIONS.md) au moment de la coder.

---

## Plugin rendez-vous (Teams, calendrier)

Classique à prévoir : une notification avant une réunion Teams ou un rendez-vous
du calendrier, le bouton ouvrant la réunion (lien Teams) ou l'événement.

Points à régler : la source (Outlook / Microsoft 365, Google Agenda), le délai
d'avance (5 min ?), la connexion au compte (autorisation, jeton gardé où ?).

## Autres idées en attente

- **Animations fournies par les plugins** : direction retenue, voir l'ADR-034 (mode hybride).
  Le plugin rendez-vous en serait un premier utilisateur naturel (le « 67 » du mode Gen Z, ADR-036, a été intégré au firmware).

- **Humeur « seul »** (2026-12-11) : sans aucun message du PC pendant environ 15 s
  (PC éteint, planté, app fermée), la carte prend d'elle-même une humeur « seul »
  (s'endort ou reste en chill) au lieu de garder la dernière humeur, par exemple la
  surveillance. Elle reprend l'humeur envoyée par le PC dès son retour.
- **Plugin Grafana** : alerte critique → animation d'alerte, bouton → tableau de bord
  (déjà prévu dans le concept de départ ; correspondance des champs décrite dans l'ADR-026).

# Idées de plugins et de fonctions (non codées)

Réserve d'idées notées au fil du projet. Rien ici n'est décidé ni développé : une
idée retenue devient un ADR dans [DECISIONS.md](DECISIONS.md) au moment de la coder.

---

## Plugin « mode Gen Z »

Idées de l'utilisateur (2026-12-11). Des clins d'œil courts, comme le déguisement
incognito (ADR-033) : quelques secondes, pas un affichage permanent.

| Déclencheur | Réaction de Claudy |
|---|---|
| Un message très long tapé au clavier depuis un moment | Affiche « BOOOORING » |
| Les lettres q, u, o, i tapées d'affilée (« quoi ») | Affiche « FEUR » |
| « 67 » tapé au clavier, ou batterie à 67 % | Claudy fait un « 67 » |

Points à régler avant de le coder :

- **Clavier et confidentialité** : il faut écouter le clavier de tout le PC (crochet
  clavier Windows). Le plugin ne doit garder que le strict nécessaire en mémoire
  (les 4 derniers caractères, une durée de frappe continue), ne rien enregistrer ni
  journaliser, ne rien envoyer, et ignorer les champs de mot de passe si c'est
  détectable. À écrire noir sur blanc dans l'ADR.
- **« Message trop long »** : à définir. Par exemple, frappe presque continue
  pendant plus de N secondes ou plus de N caractères sans pause.
- **Batterie** : seulement sur un PC portable. Sur un fixe, pas de batterie, ce
  déclencheur est sans effet.
- **Rendu du « 67 »** : texte, animation dédiée (le geste « six-seven »), ou les deux.
  À dessiner.
- **Fréquence** : un délai minimum entre deux clins d'œil, pour ne pas lasser.

## Plugin rendez-vous (Teams, calendrier)

Classique à prévoir : une notification avant une réunion Teams ou un rendez-vous
du calendrier, le bouton ouvrant la réunion (lien Teams) ou l'événement.

Points à régler : la source (Outlook / Microsoft 365, Google Agenda), le délai
d'avance (5 min ?), la connexion au compte (autorisation, jeton gardé où ?).

## Autres idées en attente

- **Animations fournies par les plugins** : direction retenue, voir l'ADR-034 (mode hybride).
  Les plugins « Gen Z » et rendez-vous en seraient les premiers utilisateurs naturels.

- **Humeur « seul »** (2026-12-11) : sans aucun message du PC pendant environ 15 s
  (PC éteint, planté, app fermée), la carte prend d'elle-même une humeur « seul »
  (s'endort ou reste en chill) au lieu de garder la dernière humeur, par exemple la
  surveillance. Elle reprend l'humeur envoyée par le PC dès son retour.
- **Plugin Grafana** : alerte critique → animation d'alerte, bouton → tableau de bord
  (déjà prévu dans le concept de départ ; correspondance des champs décrite dans l'ADR-026).

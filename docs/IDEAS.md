# Idées de plugins et de fonctions (non codées)

Réserve d'idées notées au fil du projet. Rien ici n'est décidé ni développé : une
idée retenue devient un ADR dans [DECISIONS.md](DECISIONS.md) au moment de la coder.

---

## Plugin rendez-vous (Teams, calendrier)

Classique à prévoir : une notification avant une réunion Teams ou un rendez-vous
du calendrier, le bouton ouvrant la réunion (lien Teams) ou l'événement.

> Bonus après la V1 (décision du 2026-12-17) : une version Outlook classique existe sur la
> branche `claude/meetings-plugin-e457cf` (ADR-037), à reprendre quand il y aura un
> agenda à brancher.

Points à régler : la source (Outlook / Microsoft 365, Google Agenda), le délai
d'avance (5 min ?), la connexion au compte (autorisation, jeton gardé où ?).

## Nouvelles pistes triées (2026-12-14)

Idées proposées en conversation, triées avec les retours de l'utilisateur.

**Principe produit rappelé** : Claudy est **dans l'instant**. L'utilisateur cible
travaille en multitâche intense (plusieurs Claude, plusieurs sessions, beaucoup de PR en
parallèle). Une idée qui demande de suivre beaucoup de choses à la fois ne lui convient
pas, contrairement à un événement net et ponctuel.

### Retenues

- **Gestes du bouton, avec des animations embarquées par défaut** : appui long, double
  appui, etc. déclenchent une variété d'animations **intégrées au firmware**, qui
  marchent donc sans PC. Raison : sur batterie externe, Claudy se résume aujourd'hui à
  dormir et à se réveiller 10 s quand on appuie ; ces animations lui donnent de la vie
  hors ligne.
  Remarque de l'utilisateur (2026-12-17) : branché à rien, Claudy vit normalement, mais
  un appui ne déclenche qu'un **clignement unique**, c'est trop léger. Un appui simple
  devrait déjà donner une vraie réaction (surprise, joie, petit saut, regard vers
  l'utilisateur…), tirée au hasard pour ne pas lasser.
- **Musique en cours** : Windows donne nativement les infos du lecteur (titre, lecture
  ou pause). Claudy se transforme en disque qui tourne sur lui-même, ou en variantes ;
  le **double appui passe au morceau suivant**. → Fait (ADR-044) : CD qui tourne, puis
  casque tant que la musique joue ; appui simple sur la note en attendant le double appui.
  Reste à faire :
  - **fluidité du CD** (remarque de l'utilisateur, 2026-12-17) : la rotation n'est pas
    très fluide. Mesurer d'abord les images par seconde pendant le CD. Si la cadence
    tient, c'est la grille 80×80 qui fait sauter les pixels : faire tourner le disque en
    240×240. Sinon, n'envoyer que la zone du disque ;
  - le bouton ne fait rien pendant le casque (il pourrait passer au morceau suivant).

- **Optimiser le plugin avions** (demande de l'utilisateur, 2026-12-14) : à faire, quoi
  optimiser reste à préciser. Points déjà connus : rayon passé de 30 km (tests) à
  10 km (choix de l'utilisateur, 2026-12-18) ; interrogation toutes les 90 s quelle que soit l'heure
  (budget de 480 requêtes par jour sur 12 h) ; une nouvelle notification d'un même avion
  rejoue l'animation (le cœur retire l'ancienne et en crée une nouvelle) ; le service adsb.lol est parfois lent (délai TLS, relances).
- **Bouton : un appui coupe souvent l'animation en cours sans rien faire** (remarque de
  l'utilisateur, 2026-12-14). → Corrigé (`main.cpp`) : l'accusé de réception ne coupe une
  animation en cours que si l'appui vise une note actionnable ; sinon l'animation finit.

### À cadrer (intéressant, mais fonctionnement non confirmé)

- **Connecteur Claude Code** (voir l'ADR-010, à valider) : Claudy réagit à Claude
  (réfléchit, fini, attend une permission). Contexte : la cible utilise **plusieurs Claude
  en même temps, sur plusieurs sessions**. Il faudra décider comment Claudy résume
  plusieurs sessions à la fois. Partir d'un premier plugin simple ; le détail n'est pas
  encore défini. → En cours : ADR-045, branche `feature/claude-code`.
- **Visio (micro et caméra en cours d'utilisation) et rendez-vous** : le fonctionnement
  dans l'environnement de la cible n'est pas confirmé. À vérifier avant de s'engager.

### Écartées pour l'instant

- **PR et CI GitHub** : trop d'événements en parallèle, alors que Claudy vit dans
  l'instant.
- **Luminosité de l'écran selon l'heure** : complexe, rien ne permet vraiment de la
  piloter correctement.

### Pas encore discutées

- **Pomodoro et concentration** : appui long pour lancer 25 min, notes non urgentes
  bloquées, fête à la pause.
- **Costumes de saison** : bonnet en décembre, citrouille fin octobre, chapeau
  d'anniversaire ; intégrés à la carte, donc sans PC.

## Autres idées en attente

- **Animations fournies par les plugins** : direction retenue, voir l'ADR-034 (mode hybride).
  Le plugin rendez-vous en serait un premier utilisateur naturel (le « 67 » du mode Gen Z, ADR-036, a été intégré au firmware).

- **Humeur « seul »** (2026-12-11) : sans aucun message du PC pendant environ 15 s
  (PC éteint, planté, app fermée), la carte prend d'elle-même une humeur « seul »
  (s'endort ou reste en chill) au lieu de garder la dernière humeur, par exemple la
  surveillance. Elle reprend l'humeur envoyée par le PC dès son retour.
  → Codé : ADR-039, firmware 0.0.11, à vérifier sur la carte (il cherche, « ? », se résigne ; joie
  au retour du PC ou à un appui).
- **Plugin Grafana** : alerte critique → animation d'alerte, bouton → tableau de bord
  (déjà prévu dans le concept de départ ; correspondance des champs décrite dans l'ADR-026).
  Bonus après la V1 (décision du 2026-12-17) : code sur la branche
  `claude/youthful-kare-605622` (ADR-038), à reprendre quand il y aura un Grafana à brancher.

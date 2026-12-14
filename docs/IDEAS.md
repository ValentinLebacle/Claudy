# Idées de plugins et de fonctions (non codées)

Réserve d'idées notées au fil du projet. Rien ici n'est décidé ni développé : une
idée retenue devient un ADR dans [DECISIONS.md](DECISIONS.md) au moment de la coder.

---

## Plugin rendez-vous (Teams, calendrier)

Classique à prévoir : une notification avant une réunion Teams ou un rendez-vous
du calendrier, le bouton ouvrant la réunion (lien Teams) ou l'événement.

Points à régler : la source (Outlook / Microsoft 365, Google Agenda), le délai
d'avance (5 min ?), la connexion au compte (autorisation, jeton gardé où ?).

## Chapeau à LED (après la V1)

Idée de l'utilisateur (2026-12-14). Pas pour la V1 : ce sera une mise à jour du firmware
et un nouveau chapeau, sans changer la carte ni les chapeaux existants.

**Aujourd'hui** : le chapeau est relié par 2 fils, GPIO0 et GND. Seule sa résistance passe
dans le chapeau ; la résistance de tirage est côté Claudy, et GPIO0 lit la tension.

> La reconnaissance des chapeaux est sur la branche `feature/hats`, pas encore fusionnée.
> Les conditions ci-dessous seront à revoir avec ses valeurs de résistances au moment de
> coder le chapeau à LED.

**Idée** : garder ces 2 fils et ajouter une LED (avec sa propre résistance) en parallèle
de la résistance du chapeau.

```
GPIO0 ──┬── R_chapeau ──┐
        └── R_led ─ LED ┴── GND
```

- **Lecture** : GPIO0 en entrée, comme aujourd'hui. Tant que la tension lue reste sous le
  seuil de la LED, la LED ne conduit pas et ne fausse pas la mesure.
- **Allumage** : GPIO0 en sortie à 3,3 V, la LED s'allume.
- **Partage du temps** : la LED reste allumée et la carte relit la résistance une fraction
  de milliseconde de temps en temps (par exemple une fois par seconde), invisible à l'œil.
  L'intensité peut varier (PWM) : la lecture se fait pendant une phase éteinte.
- La carte reconnaît un chapeau à LED par sa résistance. Un chapeau sans LED se lit et se
  comporte exactement comme aujourd'hui.

**Conditions à vérifier**, avec les vraies valeurs (tirage côté Claudy, résistances des
chapeaux) :

- tension de lecture du chapeau à LED **sous environ 1,2 à 1,5 V**, sous le seuil de la LED
  (environ 1,8 V pour une rouge, 2,6 V pour une blanche ou bleue, qui laisse plus de marge) ;
- résistance du chapeau **d'au moins 1 kΩ environ**, pour limiter le courant quand GPIO0
  passe à 3,3 V (3,3 mA pour 1 kΩ) ;
- résistance en série avec la LED, **100 à 220 Ω**, côté chapeau.

**Usages possibles** : respiration au repos, éteinte en sommeil, clignotement quand une
note attend un appui, flash avec l'avion ou les flammes, ou pilotage par un plugin.

**Alternative écartée** : une 3e liaison (GPIO dédiée, par exemple GPIO20) pour la LED. Plus
simple côté code, mais elle ajoute un contact entre Claudy et le chapeau.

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
- **Musique en cours** : Windows donne nativement les infos du lecteur (titre, lecture
  ou pause). Claudy se transforme en disque qui tourne sur lui-même, ou en variantes ;
  le **double appui passe au morceau suivant**. → En cours : ADR-044, branche
  `feature/music` (appui simple sur la note en attendant le double appui).

- **Optimiser le plugin avions** (demande de l'utilisateur, 2026-12-14) : à faire, quoi
  optimiser reste à préciser. Points déjà connus : rayon encore réglé à 30 km pour les
  tests (5 km en usage normal) ; interrogation toutes les 90 s quelle que soit l'heure
  (budget de 480 requêtes par jour sur 12 h) ; une nouvelle notification d'un même avion
  rejoue l'animation (le cœur retire l'ancienne et en crée une nouvelle) ; le service adsb.lol est parfois lent (délai TLS, relances).
- **Bouton : un appui coupe souvent l'animation en cours sans rien faire** (remarque de
  l'utilisateur, 2026-12-14) : à corriger. Un appui interrompt la réaction en cours même
  quand il ne déclenche aucune action (pas de note actionnable, ou une note sans effet). Piste : ne
  couper l'animation que si l'appui sert à quelque chose, sinon la laisser finir.

### À cadrer (intéressant, mais fonctionnement non confirmé)

- **Connecteur Claude Code** (voir l'ADR-010, à valider) : Claudy réagit à Claude
  (réfléchit, fini, attend une permission). Contexte : la cible utilise **plusieurs Claude
  en même temps, sur plusieurs sessions**. Il faudra décider comment Claudy résume
  plusieurs sessions à la fois. Partir d'un premier plugin simple ; le détail n'est pas
  encore défini.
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
- **Plugin Grafana** : alerte critique → animation d'alerte, bouton → tableau de bord
  (déjà prévu dans le concept de départ ; correspondance des champs décrite dans l'ADR-026).

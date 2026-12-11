# Claude Companion — Architecture

Version : 0.1 (spécification de départ)
Statut : à valider avant d'écrire le code.

## 1. Principes directeurs

Ces règles tranchent les conflits. Quand une décision est difficile, on applique la règle la plus haute.

1. **Le visage vit seul.** L'ESP32 rend et anime sans jamais attendre le PC. Une déconnexion ne doit jamais se voir à l'écran autrement qu'en un changement d'humeur doux.
2. **Le PC envoie des événements, jamais des images ni des animations.** La frontière est un petit ensemble de messages courts.
3. **Données plutôt que code.** Les animations et les règles de réaction sont des fichiers de données (YAML puis binaire). Le code n'est nécessaire que pour les connecteurs.
4. **Un seul endroit par information.** Chaque nom d'événement, chaque version de format, chaque paramètre de pose est défini une fois, dans un schéma partagé. Le reste est généré.
5. **Le cœur ne connaît aucune application.** Claude, Google ou VS Code sont des connecteurs. Le cœur ne voit que des événements génériques.
6. **Pas d'attente, pas de scrutation.** Tout est piloté par événements. Aucune boucle ne tourne plus souvent que nécessaire.
7. **Chaque format est versionné.** Protocole, format de pack et API des connecteurs ont chacun un numéro de version majeure. Un écart de version est refusé avec un message clair, jamais deviné.

## 2. Vue d'ensemble

```
┌────────────────────────── PC Windows ──────────────────────────┐
│                                                                 │
│  Connecteurs (processus séparés, un par intégration)           │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐                       │
│  │ claude   │  │ google   │  │ ...      │   ← stdio, JSON ligne │
│  └────┬─────┘  └────┬─────┘  └────┬─────┘                       │
│       └─────────────┼─────────────┘                             │
│                     ▼                                           │
│  ┌──────────────── Cœur (companion.exe) ───────────────┐        │
│  │ bus d'événements → règles → sélection d'animation   │        │
│  │ chargeur de packs · gestion USB · supervision        │        │
│  └──────────────────────────┬───────────────────────────┘        │
└─────────────────────────────┼───────────────────────────────────┘
                              │ USB série (protocole texte, §4 de PROTOCOL.md)
┌─────────────────────────────┼───────────────── ESP32-C3 ────────┐
│  ┌────────────┐   ┌─────────▼──┐   ┌──────────┐   ┌──────────┐  │
│  │ liaison    │→  │ machine à  │→  │ moteur   │→  │ écran    │  │
│  │ USB/parse  │   │ états      │   │ d'anim.  │   │ ST7789   │  │
│  └────────────┘   └────────────┘   └────┬─────┘   └──────────┘  │
│                                        │                        │
│                        packs en flash (LittleFS)                │
└────────────────────────────────────────────────────────────────┘
```

## 3. Côté ESP32 (firmware)

### 3.1 Modules

| Module | Rôle | Ne fait pas |
|---|---|---|
| `link` | Lit et écrit les lignes USB, vérifie les sommes, décode les commandes | Aucune logique d'animation |
| `state` | Machine à états (BOOT, IDLE, REACT, SLEEP, DISCONNECTED) et humeur | Aucun dessin |
| `anim` | Joue les animations : interpolation des poses, couches, durées | Ne connaît pas le nom des événements, seulement les identifiants |
| `pose` | Représente un visage comme un jeu de paramètres | Aucun accès à l'écran |
| `render` | Dessine la grille 80×80, agrandit ×3 vers l'écran, ne redessine que les zones modifiées. Dessine aussi le bandeau de texte (ADR-022) | Aucune logique de jeu |
| `input` | Lit le bouton, anti-rebond, envoie `INPUT` (ADR-023) | Ne sait pas à quoi sert le bouton |
| `store` | Lit et écrit les packs en flash, vérifie leur intégrité | N'interprète pas les animations |
| `display` | Pilote le ST7789 (SPI) | Ne sait pas ce qu'il affiche |

Règle de dépendance : `state` dépend de `anim`, `anim` dépend de `pose`, `render` dépend de `pose`. Aucun module de bas niveau ne dépend d'un module de haut niveau. `display` ne dépend de rien d'autre que le matériel.

### 3.2 Machine à états

| État | Entrée | Comportement |
|---|---|---|
| BOOT | Démarrage | Affiche le logo, charge le pack par défaut |
| IDLE | Fin de boot, ou fin d'une réaction | Joue l'humeur courante et des animations d'idle choisies au hasard, pondérées |
| REACT | Événement reçu avec priorité suffisante | Joue l'animation liée, puis revient à IDLE |
| SLEEP | Inactivité longue (délai configurable) | Joue l'animation de sommeil, réveil à l'événement suivant |
| DISCONNECTED | Pas de PING reçu depuis le délai de perte | Reste en IDLE, l'humeur glisse vers « neutre » lentement. Aucune animation de « déconnexion » |

Il n'y a pas d'état « ERROR » visible. Une erreur de protocole est journalisée et ignorée, le visage ne change pas.

### 3.3 Priorités et interruptions

Chaque animation a une priorité entière. Règle unique :

- Une animation de priorité **supérieure** interrompt l'animation en cours.
- Une animation de priorité **égale ou inférieure** est mise en file, avec une limite de **1 élément** : une seule réaction en attente. Une nouvelle réaction en attente remplace l'ancienne.
- Un événement dont la durée de vie (`ttl`) est dépassée avant d'être joué est abandonné.

Échelle de référence :

| Priorité | Usage |
|---|---|
| 0 | Idle (humeur et micro-mouvements) |
| 10 | Réactions sans importance |
| 30 | Réactions normales (réflexion, succès) |
| 60 | Alertes (erreur, rappel, notification) |
| 90 | Système (démarrage, perte de connexion) |

La couche de clignement tourne en permanence et ne bloque jamais une réaction.

### 3.4 Couches

Un visage est la superposition de couches. Chaque couche écrit seulement certains paramètres.

| Couche | Paramètres écrits | Exemple |
|---|---|---|
| base | Tous | Humeur (joie, neutre…) |
| regard | `pupil` | Regard qui dérive |
| clignement | `eyes.open` | Clignements aléatoires |
| réaction | Selon l'animation | Clin d'œil, surprise |

Une couche n'écrit que ses paramètres. Les autres restent ceux de la couche inférieure. C'est ce qui permet de combiner des comportements sans créer de nouvelles animations.

### 3.5 Budget ressources (à mesurer sur matériel)

Ces chiffres sont des cibles. Ils seront vérifiés sur la carte réelle avant d'être figés.

| Ressource | Cible | Remarque |
|---|---|---|
| Framebuffer 80×80, 1 octet par pixel | ~6,4 Ko | Agrandissement ×3 à l'envoi vers l'écran |
| Pack compilé | ≤ 256 Ko | À confirmer selon la flash réelle de la carte |
| Mémoire dynamique | Allocation unique au démarrage | Pas d'allocation dans la boucle de rendu |
| Cadence de rendu | 25 à 30 images/s | Via redessin par zones modifiées |
| Tampon de réception USB | 512 octets | Une ligne par message, messages courts |

## 4. Côté PC (Windows)

### 4.1 Choix technique

**Langage du cœur : Go** (recommandation). Un seul exécutable, quelques Mo, pas de runtime à installer, démarrage immédiat, bonne gestion de la concurrence pour les connecteurs. Alternative : C# en Native AOT, si vous le connaissez déjà. Python est écarté pour le cœur : trop lourd à distribuer et plus lent à démarrer.

La bibliothèque série et l'intégration de l'icône de barre des tâches seront choisies après vérification de leur documentation et de leur maintenance.

### 4.2 Composants

| Composant | Rôle |
|---|---|
| `companion.exe` (cœur) | Bus d'événements, règles, chargement des packs, USB, supervision des connecteurs |
| Connecteurs | Un exécutable par intégration. Ils émettent des événements normalisés. |
| Packs (hôte) | Règles de réaction en YAML, et les animations à envoyer à l'ESP32 |
| `cfc` (compilateur) | Transforme les sources YAML d'un pack en binaire (voir PACK_FORMAT.md). Utilisé à l'installation et par les auteurs. |

### 4.3 Cœur : responsabilités strictes

Le cœur fait exactement ceci :

1. lancer les connecteurs et superviser leur santé (redémarrage limité en cas de plantage) ;
2. recevoir les événements, vérifier qu'ils sont déclarés dans le manifeste du connecteur ;
3. appliquer les règles du pack actif pour choisir une animation ;
4. envoyer les commandes à l'ESP32, gérer la reconnexion USB ;
5. téléverser un pack vers l'ESP32 sur demande.

Il ne parle à aucun service externe et ne connaît aucune application.

### 4.4 Événements

Les événements sont **namespacés** : `source.catégorie.action`.

```
claude.thinking.start
claude.thinking.end
claude.response.ok
claude.response.error
google.calendar.soon
system.idle.long
```

Le registre complet vit dans `schema/registry.yaml`. Il est la **seule** source de vérité. Un script de génération produit à partir de ce fichier les constantes pour le cœur et les identifiants numériques envoyés à l'ESP32. Un événement absent du registre est rejeté.

Structure d'un événement (ligne JSON, voir §5) :

```json
{"type":"event","name":"claude.thinking.start","ts":1733760000000,"data":{}}
```

`ts` est l'horodatage de l'émission. Il sert à calculer le `ttl`.

### 4.5 Règles de réaction

Les règles appartiennent au pack, pas au cœur. Elles sont déclaratives :

```yaml
# packs/claude-default/rules.yaml
rules:
  - when: claude.thinking.start
    play: thinking
    priority: 30
    ttl: 3s

  - when: claude.response.error
    play: error
    priority: 60
    ttl: 5s
    cooldown: 10s      # ne se déclenche pas plus d'une fois par 10 s

  - when: system.idle.long
    mood: sleepy       # change l'humeur de base plutôt que de jouer une animation
```

Trois actions seulement en v1 : `play` (animation ponctuelle), `mood` (humeur de base), `ignore`. Cela suffit pour la plupart des cas et reste simple à maintenir. Les conditions complexes seront ajoutées plus tard, sous forme de champ optionnel, sans casser les règles existantes.

## 5. Connecteurs : contrat

### 5.1 Manifeste

Chaque connecteur a un dossier contenant un manifeste `plugin.yaml` :

```yaml
id: claude
version: 0.1.0
api: 1                      # version de l'API des connecteurs
command: ["./claude-connector.exe"]
events:                     # liste fermée : tout autre événement est rejeté
  - claude.thinking.start
  - claude.thinking.end
  - claude.response.ok
  - claude.response.error
permissions: []             # ex. network, filesystem:read, credentials
listens: []                 # optionnel (ADR-024) : événements reçus du cœur, ex. device.button.press
```

Un connecteur peut aussi poser un `anims.yaml` à côté de son manifeste : ses propres animations et accessoires, envoyés à la carte par le cœur (ADR-040, [PACK_FORMAT.md](PACK_FORMAT.md) §13).

Le cœur n'autorise que les événements déclarés. Les `permissions` sont affichées à l'installation. Elles documentent l'intention, elles ne sont pas un bac à sable en v1.

### 5.2 Protocole

Échange sur l'entrée et la sortie standard, une ligne JSON par message.

- Cœur → connecteur : `{"type":"hello","api":1}` au démarrage, puis `{"type":"stop"}` à l'arrêt.
- Connecteur → cœur : `{"type":"hello","id":"claude","version":"0.1.0"}` puis `{"type":"event", ...}`.
- Cœur → connecteur (ADR-024) : les événements déclarés dans `listens`, au même format, par exemple `{"type":"event","name":"device.button.press","ts":1733760000000,"data":{}}`.
- Connecteur → cœur (ADR-026) : notification et retrait.
  - `{"type":"notify","key":"AFR1234","anim":"plane","text":"AFR1234|A320","ttl":20,"priority":60,"action":true}`
  - `{"type":"clear","key":"AFR1234"}`
  - Le cœur attribue une référence, applique la priorité configurée pour cette source si elle existe, et envoie `NOTE` ou `CLEAR` à la carte. `key` est choisie par le connecteur et n'est jamais envoyée à la carte.
- Cœur → connecteur (ADR-026) : `{"type":"action","key":"AFR1234"}` quand le bouton est pressé pendant que cette notification est affichée. Seul le connecteur qui l'a créée la reçoit. Il décide de l'action, par exemple ouvrir un lien `https` dans le navigateur par défaut.

Un connecteur qui ne répond pas à `hello` est arrêté et signalé. Un connecteur qui plante est redémarré au plus 3 fois par heure, puis désactivé avec un message.

### 5.3 Avantages

- Un connecteur peut être écrit dans n'importe quel langage.
- Un plantage reste confiné au connecteur.
- Un connecteur n'ayant rien à dire ne consomme rien : il attend des événements de son propre système.

## 6. Packs : structure

Un pack est un dossier. Détail dans PACK_FORMAT.md.

```
packs/claude-default/
  pack.yaml        identité, version du format, version de protocole requise
  rules.yaml       règles de réaction (côté PC)
  poses.yaml       jeux de paramètres nommés
  anims/*.yaml     animations
  idle.yaml        pondération des animations d'idle par humeur
```

Séparation importante : `rules.yaml` est lu par le PC, les fichiers d'animation sont compilés et envoyés à l'ESP32. L'ESP32 n'a jamais besoin de connaître les règles.

## 7. Règles d'évolution

Ce sont les règles qui maintiennent le projet dans le temps.

### 7.1 Ajouter une intégration

1. Créer le dossier du connecteur avec son `plugin.yaml`.
2. Déclarer ses événements dans `schema/registry.yaml`.
3. Écrire l'exécutable du connecteur (protocole §5.2).
4. Ajouter un pack d'animations ou des règles si nécessaire.

Aucune modification du cœur ni du firmware n'est nécessaire. Si c'est le cas, c'est un signe de mauvaise séparation et il faut revoir la conception avant de coder.

### 7.2 Ajouter une animation

Ajouter un fichier dans `anims/`, la référencer dans `idle.yaml` ou `rules.yaml`, lancer `cfc`. Pas de recompilation du firmware.

### 7.3 Ajouter un paramètre de pose ou un type de couche

C'est une évolution du format : elle exige une nouvelle version du format de pack et un firmware mis à jour. Ces changements sont rares et planifiés.

### 7.4 Versions

| Élément | Versionné par | Politique |
|---|---|---|
| Protocole USB | `proto` dans `HELLO` | Majeure = incompatible. Le cœur refuse un firmware qui ne parle pas sa version. |
| Format de pack | `format` dans `pack.yaml` | Le firmware refuse un pack d'un format qu'il ne lit pas. |
| API connecteur | `api` dans `plugin.yaml` et `hello` | Même règle. |
| Registre d'événements | Généré depuis `schema/registry.yaml` | Ajouter un événement est compatible. Renommer ou supprimer ne l'est pas. |

Règle : **on n'ajoute jamais un champ obligatoire à une version existante.** Un champ nouveau est optionnel avec une valeur par défaut.

## 8. Sécurité et confiance

- Les packs sont des **données**. Ils ne contiennent aucun code exécutable, ni côté ESP ni côté PC.
- Les connecteurs sont du **code**. Ils sont installés explicitement par l'utilisateur, pas par un pack.
- Les secrets (jetons OAuth, par exemple Google) sont stockés dans le gestionnaire d'identifiants Windows, jamais dans un pack ni dans le dépôt.
- Le téléversement de pack vers l'ESP32 vérifie la somme CRC32 avant d'activer le nouveau pack. Un pack corrompu n'est jamais activé.

## 9. Ce qui n'est pas dans la V1

Décision explicite, pour garder le périmètre maîtrisable :

- Pas de Wi-Fi ni de Bluetooth.
- Pas de scripts utilisateur sur l'ESP32.
- Pas de bac à sable pour les connecteurs (seulement une déclaration de permissions).
- Pas de conditions complexes dans les règles (uniquement `play`, `mood`, `ignore`).
- Pas de génération procédurale d'animations à la volée sur l'ESP32. La génération se fait à la création du pack, sur le PC.
- Pas de magasin ou de partage de packs.

## 10. Feuille de route

Alignée sur la section 11 du document de vision :

1. **Prototype graphique.** Firmware seul. Un visage qui cligne, un regard, une bouche. Valide le rendu et le budget mémoire.
2. **Machine à états et couches.** Idle, réactions, priorités. Tests sans PC, avec des événements simulés depuis le port série.
3. **Liaison PC.** Protocole USB, cœur minimal, un connecteur `system` (inactivité). Premier événement réel de bout en bout.
4. **Connecteur Claude Code.** Hooks → connecteur → cœur → ESP32. Premier vrai usage.
5. **Packs et compilateur `cfc`.** Format figé en v1, chargement de packs, téléversement USB.
6. **Connecteurs supplémentaires.** Google, autres selon les besoins.

Chaque étape doit être utilisable seule. Aucune étape ne doit dépendre d'une étape ultérieure pour fonctionner.

## 11. Questions ouvertes

- ~~Confirmer Go pour le cœur (ou choisir C#).~~ **Décidé : Go** (validé par l'utilisateur).
- Confirmer le nombre d'événements idle et leur délai (`system.idle.long`).
- Mesurer la flash réelle de la carte pour fixer la limite de pack.

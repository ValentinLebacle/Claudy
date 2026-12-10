# Claude Companion — Journal des décisions

Ce document recense **toutes les décisions de conception** prises, dans l'ordre, avec leur raison et leurs conséquences. Il sert à :

- savoir pourquoi les choses sont comme elles sont, des mois plus tard ;
- éviter de reprendre une discussion déjà tranchée ;
- voir d'un coup d'œil ce qui est accepté, ce qui reste à valider.

## Comment l'utiliser

Format inspiré des *Architecture Decision Records* (ADR). Chaque décision a un identifiant `ADR-NNN` qui ne change jamais.

| Champ | Contenu |
|---|---|
| **Statut** | `Accepté`, `À valider`, `Remplacé par ADR-XXX`, `Abandonné` |
| **Contexte** | Le problème et les contraintes |
| **Décision** | Ce qui est retenu |
| **Conséquences** | Ce que ça implique, positif comme négatif |

Règles :
1. On n'efface jamais une décision. Si elle change, on ajoute une nouvelle ADR qui remplace l'ancienne, et on met à jour le statut de l'ancienne.
2. Une décision qui touche plusieurs documents renvoie vers le document de référence (`ARCHITECTURE.md`, `PROTOCOL.md`, `PACK_FORMAT.md`).
3. Une décision est enregistrée **avant** le code qui la met en œuvre.

---

## Index

| ID | Sujet | Statut |
|---|---|---|
| ADR-001 | Carte ESP32-C3 Super Mini | Accepté |
| ADR-002 | Liaison USB série en texte avec CRC-8 | Accepté |
| ADR-003 | Visage paramétrique, grille 80×80 agrandie ×3 | Accepté |
| ADR-004 | Animations stockées sur la carte, le PC n'envoie que des événements | Accepté |
| ADR-005 | Packs : source YAML compilé en binaire `.cface` | Accepté |
| ADR-006 | Cœur Windows en Go | Accepté |
| ADR-007 | Connecteurs en processus séparés, protocole JSON par ligne | Accepté |
| ADR-008 | Registre d'événements unique (`schema/events.yaml`) | Accepté |
| ADR-009 | Priorités d'animation et file d'attente à un élément | Accepté |
| ADR-010 | Détection de Claude Code par hooks, sans appel à l'API | À valider |
| ADR-011 | Firmware en PlatformIO avec le framework Arduino | Accepté |
| ADR-012 | Règles de versionnement des formats | Accepté |
| ADR-013 | Packs = données, secrets dans le gestionnaire d'identifiants Windows | Accepté |
| ADR-014 | Périmètre exclu de la V1 | Accepté |
| ADR-015 | Compilation par étapes : prototype firmware avant le reste | Accepté |
| ADR-016 | Test de liaison avant tout affichage | Accepté |
| ADR-017 | Yeux carrés pour le Claudy mini | Accepté |
| ADR-018 | Palette orange avec traits noirs | À valider |
| ADR-019 | Éléments du visage à la demande selon l'émotion | À valider |
| ADR-020 | Déclencheurs : veille, processus, présence | À valider (veille et processus) / Présence reportée |
| ADR-021 | Capteur de présence PIR sur la carte | Abandonné pour la V1 (aucun capteur sur la carte) |
| ADR-022 | Texte court affiché sur l'écran (commande `SAY`) | À valider |
| ADR-023 | Bouton physique sur la carte, envoyé au PC | À valider |
| ADR-024 | Les connecteurs peuvent écouter des événements (`listens`) | À valider |
| ADR-025 | Événements de stats PC, rares et adaptés à l'usage | À valider |

---

## ADR-001 — Carte ESP32-C3 Super Mini

- **Statut** : Accepté (validé par l'utilisateur)
- **Contexte** : Il faut un microcontrôleur petit, peu coûteux, avec une liaison USB pour le PC et de quoi piloter un écran TFT 240×240. Pas besoin de Wi-Fi ni de Bluetooth en V1.
- **Décision** : ESP32-C3 Super Mini, plutôt que l'ESP32 classique.
- **Conséquences** :
  - USB natif : pas de puce pont, la liaison série est directe.
  - Un seul cœur : rendu et communication partagent le processeur. Acceptable, car le rendu est léger.
  - Mesuré : 160 MHz, 4 Mo de flash, ~331 Ko de RAM utilisables côté Arduino.
  - Si un besoin de deux cœurs apparaît, un passage à l'ESP32 classique reste possible, car la couche d'affichage est presque identique.

## ADR-002 — Liaison USB série en texte avec CRC-8

- **Statut** : Accepté
- **Contexte** : Le lien doit être simple à déboguer, à faible débit, et robuste aux messages coupés.
- **Décision** : Une commande par ligne, au format `COMMANDE args*CRC8`. CRC-8 polynôme 0x07. Ligne maximale de 128 octets. Détail dans [PROTOCOL.md](PROTOCOL.md).
- **Conséquences** :
  - Lisible dans n'importe quel moniteur série.
  - Le binaire n'est prévu que si le transfert de pack devient trop lent (protocole 2).
  - Une version de protocole est vérifiée à chaque `HELLO`.

## ADR-003 — Visage paramétrique, grille 80×80 agrandie ×3

- **Statut** : Accepté
- **Contexte** : L'utilisateur n'est pas artiste, et il veut une grande variété d'expressions sans stocker une image pour chacune.
- **Décision** : Le visage est un jeu de paramètres (ouverture des yeux, position de la pupille, courbe de la bouche, etc.), dessiné en code à partir de formes simples. Dessin interne en 80×80, agrandi ×3 vers 240×240. Détail dans [PACK_FORMAT.md](PACK_FORMAT.md) §4.
- **Conséquences** :
  - Aucun sprite à dessiner, et des packs petits.
  - Le rendu dépend fortement du réglage des formes : la phase de test visuel sera importante.
  - Le format doit rester extensible (nouveaux paramètres en fin de liste, ADR-012).

## ADR-004 — Animations stockées sur la carte, le PC n'envoie que des événements

- **Statut** : Accepté
- **Contexte** : Le compagnon ne doit jamais se figer ni saccader parce que le PC est lent, occupé ou déconnecté.
- **Décision** : Les animations sont sur la carte. Le PC envoie des événements courts (`EVT`). La carte gère l'idle, les réactions et l'humeur seule.
- **Conséquences** :
  - Le visage reste vivant même sans PC.
  - Les événements arrivés en retard sont jetés (ADR-009).
  - Toute logique de réaction doit être exprimable en événement + animation, sans logique côté carte.

## ADR-005 — Packs : source YAML compilé en binaire `.cface`

- **Statut** : Accepté
- **Contexte** : Il faut un format lisible pour l'auteur et compact pour la carte. Les packs doivent pouvoir être mis à jour sans reflasher le firmware.
- **Décision** :
  - Source en YAML (dossier de fichiers), référence de vérité.
  - Compilé par l'outil `cfc` en binaire déterministe.
  - `rules.yaml` reste côté PC et n'est jamais compilé.
  - Téléversement par USB, avec CRC32 avant activation.
- **Conséquences** :
  - Compilateur à écrire et à tester (messages d'erreur précis).
  - Le firmware ne lit que le binaire, donc peu de code.

## ADR-006 — Cœur Windows en Go

- **Statut** : Accepté (validé par l'utilisateur)
- **Contexte** : Il faut un programme très léger, en arrière-plan, extensible, sans runtime à installer.
- **Décision** : Go, un seul exécutable. Python écarté pour le cœur (lourd à distribuer, démarrage lent). C# restait une option.
- **Conséquences** :
  - Exécutable de quelques Mo, démarrage immédiat.
  - Il faudra choisir une bibliothèque série et une bibliothèque d'icône de barre des tâches, après vérification.
  - `cfc` peut être écrit dans le même langage pour partager le code de format.

## ADR-007 — Connecteurs en processus séparés, protocole JSON par ligne

- **Statut** : Accepté
- **Contexte** : Chaque intégration (Claude, Google, VS Code…) doit pouvoir être ajoutée sans modifier le cœur, et un plantage ne doit pas tout arrêter.
- **Décision** : Chaque connecteur est un exécutable avec un manifeste `plugin.yaml`. Il parle au cœur sur stdin/stdout, une ligne JSON par message. Les événements émis doivent être déclarés dans le manifeste.
- **Conséquences** :
  - Un connecteur peut être écrit dans n'importe quel langage.
  - Redémarrage limité en cas de plantage (3 par heure).
  - Les permissions déclarées sont informatives en V1 : pas de bac à sable.

## ADR-008 — Registre d'événements unique

- **Statut** : Accepté
- **Contexte** : Les noms d'événements sont utilisés par le cœur, les connecteurs, les règles et le firmware. Une divergence serait silencieuse.
- **Décision** : `schema/events.yaml` est la seule source. Un script génère les constantes côté PC et les identifiants numériques pour la carte. Un événement absent du registre est rejeté.
- **Conséquences** :
  - Ajouter un événement = une ligne dans le registre, puis génération.
  - Un identifiant numérique retiré reste réservé, pour ne pas mélanger deux événements.
  - **Pas encore créé** : le fichier `schema/events.yaml` et le script de génération sont à écrire.

## ADR-009 — Priorités d'animation et file d'attente à un élément

- **Statut** : Accepté
- **Contexte** : Plusieurs réactions peuvent arriver en même temps, certaines sont plus importantes que d'autres, et une réaction trop ancienne n'a plus de sens.
- **Décision** :
  - Une animation de priorité supérieure interrompt l'animation en cours.
  - Une animation de priorité égale ou inférieure attend dans une file d'un seul élément. Une nouvelle réaction remplace l'attente.
  - Un événement périmé (`ttl` dépassé) est abandonné.
  - Échelle : 0 idle, 10 neutre, 30 normal, 60 alerte, 90 système.
- **Conséquences** :
  - Simple à implémenter et à tester sans matériel.
  - Pas d'historique de réactions : c'est voulu.

## ADR-010 — Détection de Claude Code par hooks, sans appel à l'API

- **Statut** : À valider (le comportement exact des hooks dans l'onglet Code de l'application reste à confirmer dans la documentation officielle)
- **Contexte** : Il n'existe pas d'API publique pour savoir que Claude « réfléchit » dans le chat. Les quotas d'abonnement n'ont pas d'API publique documentée.
- **Décision** :
  - Utiliser les hooks de Claude Code (début de prompt, outil, fin, notification) pour envoyer des événements au connecteur.
  - Le hook est une commande locale qui n'appelle ni le modèle ni une API, et ne produit pas de sortie injectée dans la conversation.
  - Pas d'affichage de quotas à partir d'une requête payante. La saisie manuelle reste la solution V1.
- **Conséquences** :
  - Aucun token consommé par la détection.
  - Couverture limitée à Claude Code. Le chat de l'application n'est pas couvert.

## ADR-011 — Firmware en PlatformIO avec le framework Arduino

- **Statut** : Accepté
- **Contexte** : Il faut une chaîne de compilation et de téléversement simple sous Windows, sans installer ESP-IDF à la main.
- **Décision** : PlatformIO Core en ligne de commande (installé par pip), plateforme `espressif32`, carte `esp32-c3-devkitm-1`, framework Arduino. USB CDC activé au démarrage.
- **Conséquences** :
  - Premier build long (environ 5 minutes), ensuite rapide.
  - Problème rencontré : vérification SSL échouée sur le registre PlatformIO. Contournement sans désactiver la vérification : un wrapper qui utilise le magasin de certificats Windows (`truststore`). Ce wrapper vit hors du dépôt, dans le dossier temporaire de la session.
  - À reconsidérer si la performance du framework Arduino devient un problème.

## ADR-012 — Règles de versionnement des formats

- **Statut** : Accepté
- **Contexte** : Protocole, format de pack, API connecteur et registre d'événements évolueront séparément.
- **Décision** :
  - Chaque format a un numéro de version majeure, vérifié à l'usage. Un écart est refusé avec un message clair.
  - Ajouter un champ optionnel est compatible. Rendre obligatoire un champ existant ne l'est pas.
  - Un identifiant d'événement ou de commande retiré n'est jamais réutilisé.
- **Conséquences** : Pas de migration silencieuse. Les mises à jour de firmware sont explicites.

## ADR-013 — Packs = données, secrets dans le gestionnaire d'identifiants Windows

- **Statut** : Accepté
- **Contexte** : Un pack partagé ne doit pas pouvoir exécuter de code ni transporter de secret.
- **Décision** :
  - Un pack ne contient que des données (YAML, binaire).
  - Le code n'est fourni que par les connecteurs, installés explicitement.
  - Les jetons (OAuth Google, etc.) sont stockés dans le gestionnaire d'identifiants Windows.
- **Conséquences** : La signature des packs partagés est reportée (hors V1).

## ADR-014 — Périmètre exclu de la V1

- **Statut** : Accepté
- **Contexte** : Le projet peut vite grossir. La V1 doit rester livrable.
- **Décision** : Exclus de la V1 : Wi-Fi et Bluetooth, scripts utilisateur sur la carte, bac à sable des connecteurs, conditions complexes dans les règles, génération procédurale embarquée, magasin ou partage de packs.
- **Conséquences** : Chaque élément exclu a une place prévue dans les documents. Les ajouter demandera une ADR dédiée.

## ADR-015 — Compilation par étapes : prototype firmware avant le reste

- **Statut** : Accepté
- **Contexte** : Le rendu visuel est le risque principal. Inutile de construire le protocole ou le cœur avant d'avoir un visage qui plaît.
- **Décision** : Suivre la feuille de route de [ARCHITECTURE.md](ARCHITECTURE.md) §10 : prototype graphique d'abord, puis machine à états, puis liaison PC.
- **Conséquences** : Le visage peut être validé seul, sur la carte, avant toute écriture côté PC.

## ADR-016 — Test de liaison avant tout affichage

- **Statut** : Accepté
- **Contexte** : Il faut valider la liaison USB indépendamment de l'écran, pour séparer les problèmes de câblage des problèmes de logiciel.
- **Décision** : Un firmware de test répond aux commandes du protocole sans écran. Le script de test vérifie chaque réponse. Résultat : validé sur la carte.
- **Conséquences** : Le firmware de test est dans `firmware/`. Il sera conservé comme base du firmware final.

## ADR-017 — Yeux carrés pour le Claudy mini

- **Statut** : Accepté (demande de l'utilisateur)
- **Contexte** : Le compagnon est un mini Claude. Des yeux carrés, plus pixelisés, collent mieux au style 8-bit et se lisent bien sur une grille 80×80.
- **Décision** : La forme des yeux est un réglage de style du pack, `style.eye_shape`, avec les valeurs `square` ou `round`. La valeur par défaut est `round`, pour rester compatible avec les packs existants. Le pack du Claudy mini met `square`. Les paramètres de pose ne changent pas.
- **Conséquences** :
  - Un style différent se fait sans toucher au moteur de pose.
  - La prévisualisation [tools/preview/face.html](E:\Code\Superclaude\tools\preview\face.html) affiche des yeux carrés.
  - **Sans pupilles** (demande de l'utilisateur, `style.pupils: false`) : le regard décale le bloc de l'œil au lieu de déplacer un point. Les animations de regard restent lisibles sans modifier les packs.
  - Le firmware devra implémenter les deux formes lors du rendu écran.

## ADR-018 — Palette orange avec traits noirs

- **Statut** : À valider (idée de l'utilisateur, rendu à confirmer sur l'écran réel)
- **Contexte** : Le Claudy mini serait entièrement orange, avec les traits du visage (yeux, sourcils, bouche) en noir. La palette ambre/noir de la vision initiale reste possible.
- **Décision proposée** : Palette `orange` comme réglage de style du pack, à côté de `ambre`. Le moteur de pose ne change pas : seule la couleur de fond et celle des traits changent.
- **Conséquences** :
  - Le contraste noir sur orange est fort et lisible sur un écran LCD, même en petit.
  - Un orange très saturé peut paraître agressif sur une grande surface : un orange légèrement adouci est à tester sur l'écran réel.
  - Le firmware doit gérer une palette à deux couleurs (fond et traits). Peu de mémoire supplémentaire.
  - La prévisualisation [tools/preview/face.html](E:\Code\Superclaude\tools\preview\face.html) permet de comparer les deux palettes avant l'achat ou le réglage.

## ADR-019 — Éléments du visage à la demande selon l'émotion

- **Statut** : À valider (idée de l'utilisateur)
- **Contexte** : Le visage de base est minimal : les yeux seuls. Les sourcils, la bouche et d'autres éléments n'apparaissent que lorsqu'une émotion les demande. Cela rend chaque expression plus lisible sur un petit écran.
- **Décision proposée** : Chaque pose déclare les éléments visibles (`features`, par exemple `eyes`, `brows`, `mouth`). Les éléments absents ne sont pas dessinés. Exemple : sommeil = yeux seuls ; joie = yeux et bouche ; tristesse = yeux, sourcils et bouche.
- **Conséquences** :
  - Expressions plus contrastées, moins de détails à dessiner à chaque image.
  - Les transitions entre éléments qui apparaissent ou disparaissent doivent être adoucies, sinon le visage « saute ».
  - Le format de pack devra accepter une liste d'éléments par pose. À ajouter à [PACK_FORMAT.md](E:\Code\Superclaude\docs\PACK_FORMAT.md) si la décision est retenue.
  - La prévisualisation [tools/preview/face.html](E:\Code\Superclaude\tools\preview\face.html) comporte désormais des boutons d'émotions.
- **Correction associée** : le sens du paramètre `brows.tilt` dans l'aperçu est aligné sur [PACK_FORMAT.md](E:\Code\Superclaude\docs\PACK_FORMAT.md) : négatif = colère, positif = tristesse.

## ADR-020 — Déclencheurs : veille, processus, présence

- **Statut** : À valider (idées de l'utilisateur, à trier). Le comportement V1 par état du PC est décrit ci-dessous.

**Comportement V1 selon l'état du PC** (demande de l'utilisateur) :

| État du PC | Événement | Réaction de Claudy |
|---|---|---|
| Mise en veille | `system.power.sleep` | Claudy s'endort (séquence de sommeil) |
| Réveil | `system.power.wake` | Séquence de réveil, comme au démarrage |
| Verrouillage | `system.session.locked` | Claudy surveille : regard méfiant (réaction `reaction.h`) |
| Déverrouillage | `system.session.unlocked` | Retour à l'état normal |
| Élément notable | Événement d'un connecteur, par exemple un échec de build | Alerte de priorité 60 (ADR-009) |

Le regard méfiant est donc déclenché par le verrouillage du PC, et non plus par une présence détectée sur la carte (ADR-021 abandonnée).
- **Contexte** : Le compagnon doit réagir à plus que Claude : à l'état du PC, à l'activité, et à la présence de quelqu'un.
- **Décision proposée** : Trois familles de déclencheurs, chacune avec sa source.

| Famille | Exemples d'événements | Source | Remarque |
|---|---|---|---|
| Veille du PC | `system.power.sleep`, `system.power.wake`, `system.session.locked`, `system.session.unlocked` | Cœur Windows (notifications système) | Le PC doit prévenir **avant** de se mettre en veille, sinon la carte ne voit qu'une perte de liaison |
| Activité | `system.idle.long`, `dev.build.start`, `dev.build.end`, `media.play` | Connecteurs | Le connecteur ne transmet que des **catégories**, jamais le nom des processus |
| Présence | `device.presence.near`, `device.presence.far` | Capteur sur la carte (par exemple PIR) | Traitement entièrement local, sans caméra |

Principes associés :
- **Le sommeil est signalé, pas deviné.** Quand le PC annonce sa mise en veille, la carte passe en sommeil. Une perte de liaison seule ne suffit pas : elle reste en DISCONNECTED (ARCHITECTURE.md §3.2).
- **Les processus restent sur le PC.** Le connecteur associe un processus à une catégorie, et seule la catégorie sort de la machine. Une liste de correspondance modifiable évite d'exposer des noms de programmes.
- **La présence ne passe pas par la caméra.** Un capteur de mouvement sur la carte suffit pour un regard méfiant. Il ne transmet rien au PC et ne demande aucune permission particulière. Reconnaissance faciale exclue.
- **Le regard méfiant est une réaction locale.** La présence est détectée par la carte, donc la réaction fonctionne même si le PC est éteint ou verrouillé.

Conséquences :
- Ajouter un capteur demande une nouvelle broche et un pilote simple côté firmware.
- Les nouveaux événements doivent être ajoutés à `schema/events.yaml` (ADR-008) avant usage.
- Les déclencheurs de présence et de veille sont à tester sur matériel avant d'être figés.

## ADR-021 — Capteur de présence PIR sur la carte, traitement local

- **Statut** : Abandonné pour la V1. La carte ne porte aucun capteur pour l'instant. Un bouton d'action pourra être ajouté plus tard ; il ne fait pas partie de cette décision.
- **Contexte** : Le compagnon doit réagir à une personne qui approche (regard méfiant), sans caméra et sans dépendre du PC. Le capteur avait été accepté, puis retiré du périmètre par l'utilisateur.
- **Conséquence du retrait** : le déclencheur « méfiant » n'est pas disponible sur la carte en V1. Il pourra venir d'un événement PC (par exemple un écran verrouillé) ou d'un futur capteur, à décider alors.
- **Décision** :
  - Capteur infrarouge passif (PIR) branché sur une broche de la carte. Modèle conseillé : **AM312**, alimenté en 3,3 V, plus adapté à l'ESP32-C3 qu'un HC-SR501 (5 V). À confirmer à l'achat.
  - Broche par défaut : **GPIO4**, à confirmer sur le schéma de la carte Super Mini.
  - Anti-rebond de 300 ms. La réaction « méfiant » est une animation de la couche réaction, jouée par la carte.
  - Une commande de test `PRESENCE 0|1` existe uniquement dans le build de prévisualisation, pour simuler le capteur sans matériel.
- **Conséquences** :
  - La réaction fonctionne même si le PC est éteint ou verrouillé.
  - Aucune donnée de présence ne sort de la carte.
  - Le capteur réagit aussi aux animaux et aux mouvements d'air : le comportement réel sera à régler sur matériel (durée, sensibilité).

## ADR-022 — Texte court affiché sur l'écran de Claudy

- **Statut** : À valider (demande de l'utilisateur : afficher le nom d'un avion qui survole une zone)
- **Contexte** : Certaines intégrations doivent afficher une information courte que le visage seul ne peut pas exprimer, par exemple l'indicatif et le type d'un avion. Jusqu'ici, `EVT <id> [arg]` ne transporte qu'un entier, et le firmware ne dessine que le visage.
- **Décision proposée** :
  - Nouvelle commande `SAY <ttl-s> <prio> <texte>`, ajout compatible au protocole 1. Détail dans [PROTOCOL.md](PROTOCOL.md) §4.7.
  - Texte ASCII imprimable, 40 caractères au plus, `|` pour un retour à la ligne (2 lignes au plus).
  - Rendu : un bandeau en bas de la grille 80×80, police pixel 4×6 intégrée au firmware (environ 19 caractères par ligne). Le visage reste animé au-dessus. Le texte ne recouvre jamais les yeux.
  - Écran confirmé par l'utilisateur : LCD TFT IPS 1,54 pouce, 240×240, pilote ST7789V, en SPI. Après agrandissement ×3, un caractère mesure 12×18 pixels réels, soit environ 2 mm de large.
  - Le texte suit les priorités et la file à un élément de l'ADR-009. Il disparaît à la fin de son `ttl`.
  - Un avion est un événement rare et spontané : son texte et sa réaction utilisent la priorité **60** (alerte). Il interrompt donc les réactions normales, mais pas les événements système (90). Choix de l'utilisateur.
  - Le texte est une donnée de présentation, ni une image ni une animation : le principe 2 d'[ARCHITECTURE.md](ARCHITECTURE.md) §1 est respecté. Le cœur relaie le texte sans l'interpréter.
- **Conséquences** :
  - Une police d'environ 300 octets (ASCII 32 à 126) est ajoutée au firmware.
  - Pas d'accents : les connecteurs doivent les retirer avant l'envoi.
  - Un firmware qui ne connaît pas `SAY` répond `ERR UNKNOWN_CMD`. Le cœur l'ignore, et l'événement associé joue quand même sa réaction.
  - Resservira pour d'autres intégrations (rappel d'agenda, résultat de build).

## ADR-023 — Bouton physique sur la carte, envoyé au PC

- **Statut** : À valider (idée de l'utilisateur ; c'est le bouton évoqué dans l'ADR-021). Précisé par l'utilisateur : un seul bouton, simple contact.
- **Contexte** : L'utilisateur veut appuyer sur un bouton de Claudy pour déclencher une action sur le PC, par exemple afficher le détail de l'avion affiché.
- **Décision proposée** :
  - **Un seul bouton**, contact simple entre une broche GPIO et la masse, avec pull-up interne. Broche à choisir sur le schéma de la Super Mini, en évitant les broches de démarrage (GPIO2, GPIO8, GPIO9).
  - Anti-rebond de 30 ms. Un appui = un message. Pas d'appui long ni de double appui en V1. Ils pourront être ajoutés plus tard comme argument optionnel, sans casser le protocole (ADR-012).
  - Message spontané de la carte vers le PC : `INPUT btn=1`. Détail dans [PROTOCOL.md](PROTOCOL.md) §4.8.
  - Le cœur le traduit en événement générique `device.button.press`, déclaré dans `schema/events.yaml`. Le cœur ne sait pas à quoi sert le bouton.
  - Retour visuel local : la carte joue un petit clin d'œil à l'appui, même sans PC (principe 1).
- **Conséquences** :
  - Premier message spontané de la carte hors `STATUS` et `HELLO` : le cœur doit lire les lignes non sollicitées.
  - Les connecteurs reçoivent cet événement grâce à l'ADR-024.

## ADR-024 — Les connecteurs peuvent écouter des événements

- **Statut** : À valider
- **Contexte** : Le cœur n'envoyait aux connecteurs que `hello` et `stop`. Pour réagir au bouton (ADR-023) ou à l'état du PC (ADR-020), un connecteur doit pouvoir recevoir des événements.
- **Décision proposée** :
  - Champ optionnel `listens` dans `plugin.yaml`, ajout compatible à l'API connecteur 1. Détail dans [ARCHITECTURE.md](ARCHITECTURE.md) §5.
  - Le cœur transmet ces événements sur l'entrée standard du connecteur, au même format que ceux qu'il émet.
  - Un connecteur ne reçoit que les événements qu'il a déclarés. Si plusieurs connecteurs écoutent le même événement, tous le reçoivent.
- **Conséquences** :
  - Le cœur reste sans connaissance des applications. Ce que fait le bouton est décidé dans le connecteur.
  - Premier usage prévu : le connecteur `planes` (avions au-dessus d'une zone). Sur appui du bouton, il ouvre la page Flightradar24 de l'avion affiché dans le navigateur par défaut. Il se met en pause quand la session est verrouillée.
  - **Pas d'interface de gestion** (choix de l'utilisateur) : tout se passe sur le PC Windows, le retour visuel côté PC renvoie vers un service existant (ici Flightradar24) plutôt qu'une fenêtre à nous. Les réglages restent dans des fichiers de configuration.

## ADR-025 — Événements de stats PC, rares et adaptés à l'usage

- **Statut** : À valider (demande de l'utilisateur : des événements tirés des stats du PC, qui restent des événements et pas une normalité ; seuils adaptés à l'usage réel, universel et purement logiciel)
- **Contexte** : RAM, CPU, GPU, disque, réseau… changent en permanence. Réagir à chaque variation transformerait Claudy en jauge qui s'agite sans arrêt, et un seuil fixe qui convient à un PC se déclenche tout le temps sur un autre. Il faut que Claudy ne réagisse qu'à ce qui est **inhabituel pour ce PC-là**, sans capteur ni pilote tiers, et sans boucle de réactions.
- **Décision proposée** :

**1. Un connecteur `sysstats`.** Processus séparé (ADR-007). Il lit uniquement des sources Windows standard, sans pilote ni logiciel tiers, et fonctionne sur n'importe quel PC Windows. Une source absente (pas de batterie, pas de GPU compatible) est désactivée toute seule. Le cœur ne sait rien des stats (principe 5). Lecture des compteurs toutes les **5 s**, pas plus ; tout ce qui peut être notifié par Windows (réseau, alimentation, journal d'événements) est écouté au lieu d'être scruté (principe 6).

**2. Sources de stats retenues** (toutes logicielles, disponibles sur tout Windows 10/11) :

| Source | Mesure | Origine Windows | Type |
|---|---|---|---|
| CPU | utilisation totale | compteur de performance « Processor Information » | scruté |
| CPU | bridage (fréquence limitée par la chauffe ou l'alimentation) | compteur « % Performance Limit » | scruté, à vérifier |
| Mémoire | RAM utilisée, mémoire engagée (commit) | `GlobalMemoryStatusEx`, compteur « Memory » | scruté |
| GPU | utilisation, mémoire vidéo dédiée | compteurs « GPU Engine » et « GPU Adapter Memory » (pilotes WDDM 2 et plus) | scruté |
| Disque | espace libre par volume fixe | `GetDiskFreeSpaceEx` | scruté (toutes les 5 min) |
| Disque | activité (temps occupé) | compteur « PhysicalDisk » | scruté |
| Réseau | connexion perdue / revenue | notifications de connectivité Windows | notifié |
| Réseau | débit reçu et envoyé | compteur « Network Interface » | scruté |
| Alimentation | niveau de batterie, chargeur branché | `GetSystemPowerStatus` et notifications d'alimentation | notifié, si batterie présente |
| Système | durée depuis le démarrage | `GetTickCount64` | scruté (toutes les heures) |
| Système | redémarrage demandé par Windows Update | clé de registre standard | scruté (toutes les heures) |
| Plantages | application qui plante, pilote graphique réinitialisé, arrêt brutal précédent | journal d'événements Windows (abonnement) | notifié |

Les plantages ne transmettent qu'une **catégorie**, jamais le nom de l'application (principe de l'ADR-020).

**3. Seuils adaptatifs : « inhabituel pour ce PC ».**
- Pour chaque mesure, le connecteur tient un **profil d'usage** : un histogramme des valeurs moyennées sur 60 s, avec un vieillissement exponentiel (demi-vie jusqu'à 7 jours, voir plus bas). Il pèse quelques Ko et est enregistré dans un fichier local, sur le PC uniquement.
- Seuil d'entrée = **percentile 99,5** du profil (la valeur dépassée environ 7 minutes par jour). Seuil de sortie = **percentile 95**.
- Chaque seuil adaptatif est borné par un **plancher** et un **plafond** fixes. Exemple CPU : jamais sous 60 %, jamais au-dessus de 95 %. Un PC presque toujours au repos ne réagit donc pas à 25 %, et un PC toujours chargé réagit quand même à la saturation.
- **Démarrage court, puis ajustement continu** (demande de l'utilisateur, comme la consommation moyenne d'une voiture) :
  - Pendant les **10 premières minutes** de mesure (premier lancement ou profil effacé), les événements adaptatifs sont muets. Seuls les seuils critiques fixes (point 4) fonctionnent. Une première moyenne est alors calculée.
  - Ensuite, le seuil part **prudent** et se rapproche peu à peu du profil mesuré : seuil = c × P99,5 + (1 − c) × plafond, où la confiance c = heures mesurées ÷ 24, limitée à 1. Au début, seules les grosses charges déclenchent un événement ; après une journée d'usage, le seuil suit entièrement le profil.
  - L'oubli s'allonge avec l'âge du profil : la demi-vie vaut la durée déjà mesurée, jusqu'à 7 jours. Les premières heures pèsent donc vite, puis le profil se stabilise et continue de s'ajuster en permanence.
- **Auto-régulation** : si un événement adaptatif dépasse son plafond quotidien 3 jours de suite, son percentile d'entrée monte d'un cran (99,5 → 99,8 → 99,9). Ce qui devient fréquent devient, par construction, la normalité.
- **Contextes** : le profil GPU est tenu séparément pendant un jeu (catégorie « jeu » de l'ADR-020). Un GPU à 100 % en jeu n'est donc pas comparé à un usage bureautique.

**4. Seuils critiques fixes.** Certaines situations sont un vrai problème, quelle que soit l'habitude : RAM ≥ 95 % pendant 20 s, disque système < 5 % ou < 10 Go, batterie ≤ 10 % sans chargeur. Elles gardent un seuil fixe et ne s'adaptent pas.

**5. Filtres anti-normalité, appliqués à chaque événement** :
1. **Durée de maintien** : la condition doit durer (en général 60 s, 20 s pour la RAM critique). Un pic court n'est rien.
2. **Hystérésis** : seuil de sortie plus bas que le seuil d'entrée, avec une durée de maintien en sortie aussi. Pas d'oscillation.
3. **Réarmement** : après un événement, retour sous le seuil de sortie **et** délai minimal avant de pouvoir le redéclencher.
4. **Plafond par jour** et par événement. Au-delà, l'événement est muet jusqu'au lendemain.
5. **Budget global** : 4 réactions « stats » par heure au plus, toutes sources confondues. Les événements critiques (prio 60) passent toujours.
6. **Grâce** : 2 minutes de silence après le démarrage, le réveil ou le déverrouillage, car tout est chargé à ce moment-là.
7. **Pause** quand la session est verrouillée ou en veille (`listens`, ADR-024).

**6. Un état = une humeur, une transition = une animation.** Une charge qui dure (CPU, GPU, disque) change l'humeur de base (`mood`) le temps qu'elle dure, via une paire d'événements `…high` / `…normal`. Seule l'entrée dans l'état joue une réaction. Claudy ne rejoue jamais une animation en boucle tant que l'état persiste.

**7. Liste des événements, classés par rareté.** Valeurs de départ, toutes modifiables dans le fichier de configuration.

| Rareté | Événement | Seuil | Sortie | Réarmement / plafond | Prio | Réaction suggérée |
|---|---|---|---|---|---|---|
| Rare | `system.ram.critical` | fixe : ≥ 95 % pendant 20 s | < 88 % | 30 min / 3 par jour | 60 | alerte |
| Rare | `system.disk.low` | fixe : volume système < 5 % ou < 10 Go | > 8 % | 1 par jour | 60 | alerte |
| Rare | `system.battery.critical` | fixe : ≤ 10 % sans chargeur | chargeur ou > 15 % | 1 par décharge | 60 | alerte |
| Rare | `system.crash.app` | une application a planté (journal) | — | 10 min / 5 par jour | 30 | surprise |
| Rare | `system.crash.gpu` | pilote graphique réinitialisé (journal) | — | 10 min | 60 | étourdi |
| Rare | `system.crash.unexpected` | le PC s'était arrêté brutalement (vu au démarrage) | — | 1 par démarrage | 30 | soulagé |
| Occasionnel | `system.cpu.high` / `.normal` | adaptatif, plancher 60 %, plafond 95 %, 60 s | P95 pendant 30 s | 20 min / 4 par jour | 30 | humeur « effort » |
| Occasionnel | `system.cpu.throttled` | bridage fort pendant 60 s (à vérifier sur matériel) | fin du bridage | 30 min / 2 par jour | 30 | a chaud |
| Occasionnel | `system.gpu.high` / `.normal` | adaptatif (profil par contexte), plancher 60 % | P95 pendant 30 s | 20 min / 4 par jour | 30 | humeur « effort » |
| Occasionnel | `system.vram.high` | adaptatif, plancher 80 % | P95 | 30 min / 3 par jour | 30 | petite réaction |
| Occasionnel | `system.ram.high` | adaptatif, plancher 75 %, plafond 92 % | P95 | 30 min / 3 par jour | 30 | petite réaction |
| Occasionnel | `system.disk.busy` / `.normal` | adaptatif, plancher 80 % occupé, 60 s | P95 pendant 30 s | 20 min / 4 par jour | 30 | humeur « effort » |
| Occasionnel | `system.net.lost` / `.back` | plus de réseau pendant 30 s | réseau revenu | 10 min | 30 | inquiet, puis soulagé |
| Occasionnel | `system.net.heavy` | débit adaptatif (gros téléchargement), 60 s | P95 | 30 min / 3 par jour | 10 | curieux |
| Clin d'œil | `system.uptime.long` | allumé depuis 7 jours | redémarrage | 1 par semaine | 10 | bâillement |
| Clin d'œil | `system.update.pending` | Windows demande un redémarrage depuis 24 h | redémarrage | 1 par jour | 10 | regard insistant |
| Clin d'œil | `system.power.plugged` / `.unplugged` | chargeur branché / débranché | — | 5 min | 10 | petit signe |
| Jamais | usage instantané, valeurs dans le profil habituel, pics courts | | | | — | aucun événement |

- L'argument de `EVT` (0 à 255) porte la valeur utile, par exemple 96 pour 96 %. Il est facultatif.
- Le connecteur fait la **détection** (seuils, hystérésis, plafonds). Le `rules.yaml` du pack décide seulement de la **présentation** (animation, humeur, `cooldown` d'affichage).
- **Pas d'interface de gestion** : seuils, planchers, plafonds et sources actives sont dans `connectors/sysstats/config.yaml`. Le profil d'usage est un fichier séparé, qu'on peut effacer pour relancer l'apprentissage.

- **Conséquences** :
  - Universel : aucun réglage n'est nécessaire. Claudy réagit après 10 minutes avec des seuils prudents, puis chaque PC affine sa propre normalité en continu. Les sources absentes se désactivent seules.
  - Claudy réagit à quelques événements par jour au plus, même sur un PC très sollicité.
  - Les températures ne font pas partie de la V1 : Windows ne les donne pas de façon fiable sans pilote tiers. Le bridage du CPU sert d'indicateur indirect de la chauffe.
  - Les 22 événements ci-dessus doivent être ajoutés à `schema/events.yaml` (ADR-008) avant usage.
  - Les données de profil et les mesures restent sur le PC. Rien n'est envoyé à la carte hors des événements.
  - Les valeurs (percentiles, planchers, durées) sont des valeurs de départ : à régler après quelques semaines d'usage réel.

---

## Questions ouvertes

| Question | Lié à |
|---|---|
| Vitesse réelle du SPI avec l'écran | ARCHITECTURE.md §3.5 |
| Taille de la partition réservée aux packs | ARCHITECTURE.md §3.5, PACK_FORMAT.md §12 |
| Comportement exact des hooks dans l'onglet Code | ADR-010 |
| Bibliothèques série et icône de barre des tâches pour Go | ADR-006 |
| Valeur de quantification finale (1/127 ou 1/100) | PACK_FORMAT.md §12 |
| Durée de l'inactivité avant `system.idle.long` | ARCHITECTURE.md §11 |
| Broche du bouton sur la Super Mini | ADR-023 |
| Lisibilité de la police 4×6 agrandie ×3 sur l'écran 1,54 pouce | ADR-022 |
| Format exact du lien Flightradar24 (par indicatif ou par immatriculation) | ADR-024 |
| Disponibilité réelle du compteur de bridage CPU (« % Performance Limit ») sur le PC | ADR-025 |
| Réglage des percentiles et planchers après quelques semaines d'usage | ADR-025 |

## Structure du développement

Organisation prévue du dépôt, à respecter dès le premier code :

```
Superclaude/
  docs/            spécifications et journal des décisions (ce dossier)
  firmware/        ESP32-C3, PlatformIO (src/main.cpp, platformio.ini)
  host/            cœur Windows en Go (à créer)
  tools/cfc/       compilateur de packs (à créer)
  schema/          events.yaml, source unique des identifiants (à créer)
  packs/           packs de démonstration, en YAML source (à créer)
  connectors/      connecteurs, un dossier par intégration (à créer)
```

Règle : **un changement de format ou de protocole commence par une ADR et une mise à jour de la spécification, avant le code.**

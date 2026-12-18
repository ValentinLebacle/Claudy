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
| ADR-005 | Packs : source YAML compilé en binaire `.cface` | Reporté après la V1, remplacé par ADR-027 |
| ADR-006 | Cœur Windows en Go | Accepté |
| ADR-007 | Connecteurs en processus séparés, protocole JSON par ligne | Accepté |
| ADR-008 | Registre d'événements unique (`schema/registry.yaml`) | Accepté |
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
| ADR-019 | Éléments du visage à la demande selon l'émotion | Accepté |
| ADR-020 | Déclencheurs : veille, processus, présence | À valider (veille et processus) / Présence reportée |
| ADR-021 | Capteur de présence PIR sur la carte | Abandonné pour la V1 (aucun capteur sur la carte) |
| ADR-022 | Texte court affiché sur l'écran (commande `SAY`) | Remplacé par ADR-026 (texte intégré à `NOTE`) |
| ADR-023 | Bouton physique sur la carte, envoyé au PC | Accepté, précisé par ADR-026 |
| ADR-024 | Les connecteurs peuvent écouter des événements (`listens`) | À valider |
| ADR-025 | Événements de stats PC, rares et adaptés à l'usage | À valider |
| ADR-026 | Notifications actionnables : `NOTE`, `CLEAR` et bouton lié à la notification affichée | Accepté |
| ADR-027 | V1 : animations intégrées au firmware, format `.cface` et `PACK` reportés | Accepté |
| ADR-028 | Vie au repos : clignements, coups d'œil, flottement | Accepté |
| ADR-029 | Humeurs selon l'état du PC : surveillance et sommeil | Accepté |
| ADR-030 | Composition légère (accessoires) et connecteur avions | Accepté |
| ADR-031 | Les notifications respectent l'humeur | Accepté |
| ADR-032 | Mode chill après un long calme | Accepté |
| ADR-033 | Connecteur incognito : déguisement pendant la navigation privée | Accepté |
| ADR-034 | Animations hybrides : intégrées au firmware + fournies par les plugins | Accepté (direction), à concevoir |
| ADR-036 | Connecteur « mode Gen Z » : FEUR, BOOOORING et « 67 » | Accepté |
| ADR-039 | Humeur « seul » quand le PC se tait | Accepté, vérifié sur la carte (firmware 0.0.12) |
| ADR-042 | Prénom du destinataire à la sortie d'usine | Accepté |
| ADR-043 | Bandeau plein écran : texte qui défile en grosses lettres | Accepté |
| ADR-044 | Connecteur musique : Claudy devient un disque qui tourne | Accepté, en développement (branche `feature/music`) |
| ADR-045 | Connecteur Claude Code : réfléchit, « ! » quand Claude attend, joie à la fin | Accepté, en développement (branche `feature/claude-code`) |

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
- **Décision** : Les animations sont sur la carte. Le PC envoie des ordres courts (`NOTE`, `MOOD`, voir ADR-026). La carte gère l'idle, les réactions et l'humeur seule.
- **Conséquences** :
  - Le visage reste vivant même sans PC.
  - Les événements arrivés en retard sont jetés (ADR-009).
  - Toute logique de réaction doit être exprimable en événement + animation, sans logique côté carte.

## ADR-005 — Packs : source YAML compilé en binaire `.cface`

- **Statut** : Reporté après la V1, remplacé par ADR-027 (animations intégrées au firmware)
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
- **Décision** : `schema/registry.yaml` est la seule source. Un script génère les constantes côté PC et les identifiants numériques pour la carte. Un événement absent du registre est rejeté.
- **Conséquences** :
  - Ajouter un événement = une ligne dans le registre, puis génération.
  - Un identifiant numérique retiré reste réservé, pour ne pas mélanger deux événements.
  - **Pas encore créé** : le fichier `schema/registry.yaml` et le script de génération sont à écrire.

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

- **Statut** : Accepté, mis en œuvre par l'ADR-045 (le comportement exact des hooks dans l'onglet Code de l'application reste à vérifier à l'usage)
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

- **Statut** : Accepté (2026-12-10)
- **Contexte** : Le visage de base est minimal : les yeux seuls. Les sourcils, la bouche et d'autres éléments n'apparaissent que lorsqu'une émotion les demande. Cela rend chaque expression plus lisible sur un petit écran.
- **Décision proposée** : Chaque pose déclare les éléments visibles (`features`, par exemple `eyes`, `brows`, `mouth`). Les éléments absents ne sont pas dessinés. Exemple : sommeil = yeux seuls ; joie = yeux et bouche ; tristesse = yeux, sourcils et bouche.
- **Conséquences** :
  - Expressions plus contrastées, moins de détails à dessiner à chaque image.
  - Les transitions entre éléments qui apparaissent ou disparaissent doivent être adoucies, sinon le visage « saute ».
  - Le format de pack devra accepter une liste d'éléments par pose. À ajouter à [PACK_FORMAT.md](E:\Code\Superclaude\docs\PACK_FORMAT.md) si la décision est retenue.
  - La prévisualisation [tools/preview/face.html](E:\Code\Superclaude\tools\preview\face.html) comporte désormais des boutons d'émotions.
- **Précisions de l'utilisateur (2026-12-10)** :
  - **Bouche cachée par défaut.** Au repos, Claudy n'affiche que les yeux. La bouche et les sourcils n'apparaissent que pendant le réveil, une réaction ou une émotion qui les demande.
  - **Pas d'apparition brutale en transition.** Chaque animation déclare les éléments qu'elle peut montrer (`features` dans `anims.h` : l'aviateur et l'accusé d'appui n'ont que les yeux). Et un élément autorisé n'est dessiné que lorsque la pose l'utilise vraiment (sourcils inclinés, bouche ouverte ou nettement courbée).
  - **Direction artistique « détaillée » abandonnée.** La variante avec paupière et reflet dans l'œil n'est pas retenue : les yeux restent des blocs pleins (ADR-017). Le bouton « DA » est retiré de l'aperçu et du simulateur.
- **Correction associée** : le sens du paramètre `brows.tilt` dans l'aperçu est aligné sur [PACK_FORMAT.md](E:\Code\Superclaude\docs\PACK_FORMAT.md) : négatif = colère, positif = tristesse.

## ADR-020 — Déclencheurs : veille, processus, présence

- **Statut** : À valider (idées de l'utilisateur, à trier). Le comportement V1 par état du PC est décrit ci-dessous.

**Comportement V1 selon l'état du PC** (demande de l'utilisateur) :

| État du PC | Événement | Réaction de Claudy |
|---|---|---|
| Mise en veille | `system.power.sleep` | Claudy s'endort (séquence de sommeil) |
| Réveil | `system.power.wake` | Séquence de réveil, comme au démarrage |
| Verrouillage | `system.session.locked` | Claudy surveille : regard menaçant (humeur `watch`, ADR-029) |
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
- Les nouveaux événements doivent être ajoutés à `schema/registry.yaml` (ADR-008) avant usage.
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

- **Statut** : Remplacé par ADR-026. Le rendu du texte (bandeau, police 4×6, 40 caractères, `|`) reste valable ; seule la commande `SAY` est fusionnée dans `NOTE`.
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
  - **Un seul bouton**, contact simple entre une broche GPIO et la masse, avec pull-up interne. Broche à choisir sur le schéma de la Super Mini, en évitant les broches de démarrage (GPIO2, GPIO8, GPIO9), les broches USB (GPIO18, GPIO19) et celles de l'écran.
  - **Matériel** : un bouton poussoir momentané quelconque (bouton tactile 6×6 mm, ou bouton plus gros pour un objet de bureau). Deux fils, aucun autre composant grâce au pull-up interne.
  - **Test sans attendre le bouton** : la Super Mini a un bouton BOOT relié à GPIO9. Il peut être lu comme entrée une fois la carte démarrée (l'appuyer pendant un reset fait passer la carte en mode téléversement). Il sert à valider la logique `INPUT` dès maintenant ; le bouton définitif ira sur une broche libre. À vérifier sur la carte.
  - Anti-rebond de 30 ms. Un appui = un message. Pas d'appui long ni de double appui en V1. Ils pourront être ajoutés plus tard comme argument optionnel, sans casser le protocole (ADR-012).
  - Message spontané de la carte vers le PC : `INPUT btn=1`. Détail dans [PROTOCOL.md](PROTOCOL.md) §4.8.
  - Le cœur le traduit en événement générique `device.button.press`, déclaré dans `schema/registry.yaml`. Le cœur ne sait pas à quoi sert le bouton.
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

- La valeur utile, par exemple 96 %, peut être affichée dans le texte de la `NOTE` (ADR-026). Elle est facultative.
- Le connecteur fait la **détection** (seuils, hystérésis, plafonds). La configuration du cœur (`config/`) décide seulement de la **présentation** (animation, humeur, `cooldown` d'affichage).
- **Pas d'interface de gestion** : seuils, planchers, plafonds et sources actives sont dans `connectors/sysstats/config.yaml`. Le profil d'usage est un fichier séparé, qu'on peut effacer pour relancer l'apprentissage.

- **Conséquences** :
  - Universel : aucun réglage n'est nécessaire. Claudy réagit après 10 minutes avec des seuils prudents, puis chaque PC affine sa propre normalité en continu. Les sources absentes se désactivent seules.
  - Claudy réagit à quelques événements par jour au plus, même sur un PC très sollicité.
  - Les températures ne font pas partie de la V1 : Windows ne les donne pas de façon fiable sans pilote tiers. Le bridage du CPU sert d'indicateur indirect de la chauffe.
  - Les 22 événements ci-dessus doivent être ajoutés à `schema/registry.yaml` (ADR-008) avant usage.
  - Les données de profil et les mesures restent sur le PC. Rien n'est envoyé à la carte hors des événements.
  - Les valeurs (percentiles, planchers, durées) sont des valeurs de départ : à régler après quelques semaines d'usage réel.

## ADR-026 — Notifications actionnables : `NOTE`, `CLEAR` et bouton lié à la notification affichée

- **Statut** : Accepté (cas concret de l'utilisateur : un avion dans une zone, une alerte critique Grafana)
- **Contexte** : Le cas d'usage type est : une source sur le PC détecte quelque chose, Claudy affiche une animation, un texte ou les deux, avec une priorité choisie à l'avance, et un appui sur le bouton ouvre le lien correspondant sur le PC. Trois trous existaient :
  1. Texte (`SAY`) et animation (`EVT`) étaient deux commandes, chacune dans sa file. L'une pouvait être jouée et l'autre attendre : l'affichage n'était pas cohérent.
  2. Le bouton envoyait `device.button.press` à **tous** les connecteurs qui l'écoutent. Avec un avion et une alerte Grafana, un appui aurait ouvert les deux liens, sans savoir lequel était à l'écran.
  3. Rien ne permettait de retirer une notification devenue fausse (avion sorti de la zone, alerte résolue).
- **Décision** :
  - **Une notification est une seule unité** : animation facultative, texte facultatif, priorité, durée, indicateur « action disponible ». Elle passe dans la file de l'ADR-009 en un seul bloc. Commande `NOTE`, détail dans [PROTOCOL.md](PROTOCOL.md) §4.2.
  - **Chaque notification porte une référence** (`ref`, entier 1 à 65535) attribuée par le cœur. La carte retient la référence de la notification **affichée**.
  - **Le bouton désigne ce qui est affiché** : `INPUT btn=1 ref=<n>`, ou `ref=0` si rien d'actionnable n'est à l'écran. Après l'appui, la notification est considérée comme lue et disparaît. La carte joue un clin d'œil local dans tous les cas.
  - **`CLEAR ref=<n>`** retire une notification affichée ou en attente. Utilisé quand l'avion sort de la zone ou quand l'alerte Grafana passe à `resolved`.
  - **L'action reste sur le PC.** La carte ne reçoit jamais d'URL : seulement une référence. Le cœur garde la table `ref → (connecteur, clé)` jusqu'à la fin du `ttl` plus 10 s de marge, puis l'oublie.
  - **Routage** : sur `INPUT` avec une référence connue, le cœur envoie `{"type":"action","key":…}` **au seul connecteur** qui a créé la notification. Avec `ref=0`, le cœur émet l'événement générique `device.button.press` (ADR-024).
  - **Priorité choisie à l'avance** : le connecteur propose une priorité ; le fichier de configuration du cœur peut la remplacer par source (choix de l'utilisateur, sans modifier le connecteur).
  - Le connecteur n'ouvre que des liens `http` ou `https`, dans le navigateur par défaut.
- **Exemples** :

| Source | Clé (`key`) | Notification | Retrait (`CLEAR`) | Action au bouton |
|---|---|---|---|---|
| Avion dans la zone | indicatif, par exemple `AFR1234` | animation « avion », texte `AFR1234\|A320`, prio 60 | l'avion quitte la zone | page de suivi de l'avion |
| Alerte Grafana | `fingerprint` de l'alerte | animation « alerte », texte du nom de l'alerte, prio 60 | webhook `status: resolved` | `dashboardURL`, `panelURL` ou à défaut `generatorURL` de l'alerte |

  Champs Grafana vérifiés dans la documentation du webhook d'alerte de Grafana (`status`, `fingerprint`, `dashboardURL`, `panelURL`, `generatorURL`).
- **Conséquences** :
  - `SAY` (ADR-022) et `EVT` sont remplacés par `NOTE` avant toute implémentation : aucun firmware existant n'est cassé.
  - Le connecteur Grafana doit recevoir un webhook, donc écouter sur un port local. Si Grafana tourne sur une autre machine, ce port doit être joignable et protégé (jeton partagé dans l'en-tête). À détailler à l'écriture du connecteur.
  - Les noms d'animations utilisés par les connecteurs (`plane`, `alert`…) doivent exister dans le firmware : registre commun avec les événements (ADR-008, ADR-027).

## ADR-027 — V1 : animations intégrées au firmware, format `.cface` et `PACK` reportés

- **Statut** : Accepté (l'utilisateur indique que le format `.cface` ne correspond peut-être plus au projet)
- **Contexte** : Toutes les animations sont embarquées sur la carte, et le PC n'envoie que des ordres et du texte. Le format `.cface`, le compilateur `cfc` et le téléversement `PACK` servaient à changer les animations sans reflasher. C'est beaucoup d'outillage pour un besoin qui n'existe pas encore en V1.
- **Décision** :
  - En V1, les animations sont des **tables de données C++ dans le firmware** (`firmware/src/anims/`), avec la même structure que [PACK_FORMAT.md](PACK_FORMAT.md) §4 et §5 : poses paramétriques, clés, couches, interpolation. On ajoute une animation en ajoutant une table, sans toucher au moteur.
  - Les noms des animations et des événements viennent d'un **registre unique** `schema/registry.yaml`. Un petit script génère l'en-tête C++ (identifiants) et les constantes Go. C'est l'ADR-008 étendue aux animations.
  - Le format `.cface`, `cfc` et la commande `PACK` sont **reportés** après la V1. Si le besoin revient (packs partagés, mise à jour sans reflasher), les tables C++ pourront être générées depuis du YAML sans changer le moteur.
- **Conséquences** :
  - Changer une animation demande de reflasher la carte. Acceptable : c'est fait depuis le PC en une commande.
  - Plus de partition de packs à dimensionner en V1.
  - `PACK_FORMAT.md` reste la référence de la **structure** des animations, pas d'un format de fichier.

## ADR-028 — Vie au repos : clignements, coups d'œil, flottement

- **Statut** : Accepté (2026-12-10, demande de l'utilisateur : « il est super statique »)
- **Contexte** : Au repos, le visage restait figé. L'utilisateur veut un Claudy vivant, mais avec une boucle lente et irrégulière pour ne pas lasser.
- **Décision** : La carte ajoute trois mouvements à la pose de repos (`firmware/src/idle.h`), calculés localement comme toutes les animations (ADR-027) :
  - **Clignement** : 200 ms (fermeture 70, maintien 40, ouverture 90), toutes les 2,5 à 7 s au hasard ; un sur six est double.
  - **Coup d'œil** : le bloc des yeux glisse sur le côté (parfois vers le haut) en 400 ms, reste 0,8 à 2,2 s, revient en 500 ms ; toutes les 8 à 18 s.
  - **Flottement** : tout le visage monte et descend en sinusoïde, ±1,1 pixel de grille sur 7 s ; endormi, ±1,6 sur 9 s, comme une respiration.
  - Clignements et coups d'œil sont suspendus pendant une réaction ou le démarrage, puis reprennent.
- **Conséquences** :
  - Le flottement est un décalage de tout le visage, pas un paramètre d'expression : il ne fait pas partie de la pose. Le moteur de rendu de l'écran devra l'appliquer à tous les éléments.
  - Les valeurs (durées, amplitudes) sont à ajuster sur le vrai écran.
  - Le miroir d'écran passe à 30 images/s pour qu'un clignement de 200 ms soit visible dans le simulateur.

## ADR-029 — Humeurs selon l'état du PC : surveillance et sommeil

- **Statut** : Accepté (2026-12-10, demande de l'utilisateur)
- **Contexte** : ADR-020 prévoyait que Claudy surveille quand le PC est verrouillé et dorme quand il est en veille. L'utilisateur précise : la surveillance doit être **menaçante** (regard de droite à gauche, sourcils froncés). Et endormi, un appui sur le bouton le réveille un instant : il regarde vite fait et se rendort.
- **Décision** :
  - La commande existante `MOOD` (PROTOCOL.md §4.3) porte trois humeurs : `normal`, `watch`, `sleep`. Les animations sont dans le firmware (`watch.h`, `K_PEEK` dans `anims.h`) ; le PC n'envoie que le nom.
  - **Surveillance** : yeux mi-clos, sourcils froncés, bouche cachée. Le regard balaie d'un côté à l'autre en 1 à 1,5 s, reste 1 à 2,6 s ; un balayage sur cinq est un coup d'œil brusque (280 ms) ; un sur quatre s'arrête au centre, yeux encore plus plissés, pour fixer. Les clignements continuent.
  - **Sommeil** : même séquence que le sommeil du démarrage ; le retour à `normal` ou `watch` rejoue le réveil.
  - **Réveil endormi** : un appui pendant le sommeil le réveille doucement (paupières qui s'entrouvrent, clignement lourd), il observe lentement à gauche puis à droite, revient au centre, puis ses paupières retombent, il lutte un instant et se rendort. Environ 11,5 s (la première version, 2,3 s, était trop courte). Il envoie `INPUT ref=0` et ne consomme aucune notification : on ne déclenche pas d'action sans voir ce qu'on valide.
  - **Un œil ouvert** : endormi, rarement (toutes les 45 à 150 s), il ouvre lentement un seul œil, au hasard, jette un regard de ce côté et le referme, en 5 s. La pose gagne un paramètre `eyeSide` (−1 à 1, ouverture ajoutée à un seul œil ; 0 par défaut).
  - **Côté PC** : une fenêtre cachée reçoit `WM_WTSSESSION_CHANGE` (verrouillage) et `WM_POWERBROADCAST` (veille, `host/internal/syswatch`). Le cœur en déduit l'humeur : veille > verrouillé > normal, et émet aussi `system.session.locked/unlocked` et `system.power.sleep/wake` aux connecteurs.
  - Le regard décale désormais le bloc de l'œil jusqu'à 3 pixels de grille (au lieu de 1,5), pour que le balayage se voie sur l'écran.
- **Conséquences** :
  - Ce PC utilise la veille S3 : Windows prévient avant de dormir, et le cœur envoie `MOOD sleep` à temps. Sur un PC en veille moderne (S0ix), ce message n'arrive pas toujours : il faudra alors suivre l'extinction de l'écran.
  - Si le port USB est coupé pendant la veille, la carte redémarre au réveil du PC et rejoue simplement la séquence de démarrage.
  - Le simulateur a des boutons pour imposer une humeur (tests), via `POST /mood` sur 127.0.0.1, protégé par un en-tête obligatoire.

## ADR-030 — Composition légère (accessoires) et connecteur avions

- **Statut** : Accepté (2026-12-10, demande de l'utilisateur : « une base flex pour faire des compositions tout en restant hyper lite »)
- **Contexte** : Premier vrai cas d'usage : un avion entre dans une zone, Claudy joue un « aviateur » et affiche l'indicatif ; le bouton ouvre la page de suivi. Il faut pouvoir ajouter des objets au visage (casquette, avion qui passe) sans moteur lourd.
- **Décision — carte** (`firmware/src/props.h`) :
  - Un **accessoire** est une liste de formes constantes sur la grille 80×80 : rectangle plein, rectangle « trou » (couleur du fond), trait. Il suit le visage (flottement) ou reste fixe dans l'écran. Quelques octets par forme, en flash.
  - Une **animation** = clés de pose (comme avant) + **pistes d'accessoires** facultatives (accessoire visible de t0 à t1, déplacé de A à B) + un **costume** facultatif, gardé tant que la notification est affichée.
  - Ajouter un accessoire ou une animation = ajouter des données ; le moteur ne change pas. Le simulateur reçoit les formes de la carte (`SCR shape`, `SCR props`) : il ne duplique aucune donnée.
  - Première animation : `pilot` (id 5). Un petit avion traverse le haut de l'écran, Claudy le suit des yeux bouche bée, sourit et met une casquette d'aviateur avec lunettes relevées, qu'il garde tant que l'avion est affiché.
- **Décision — PC** (`host/cmd/planes-connector`, `connectors/planes/`) :
  - Données : API publique **adsb.lol** (`GET /v2/point/{lat}/{lon}/{rayon_nm}`, licence ODbL). Sans clé : 500 requêtes par jour et par IP ; le connecteur répartit un budget quotidien (480 requêtes, marge comprise) sur les heures d'activité prévues (`active_hours`, 12 h par défaut) : une interrogation toutes les 90 s par zone. Rien n'est consommé PC verrouillé ou en veille ; le compteur du jour est gardé dans `budget.json` (redémarrages compris) et, budget épuisé, le connecteur attend le lendemain au lieu de se faire refuser (429). `poll_seconds` fixe reste possible pour les tests. Une clé gratuite (`api_key`) permet d'interroger plus souvent.
  - Zones dans `config.yaml` : centre, rayon en km, altitude maximale, priorité. Le filtrage final (distance réelle, altitude, avions au sol exclus) est fait par le connecteur.
  - Entrée dans une zone → `notify` (clé = adresse ICAO, animation `pilot`, texte « indicatif | type altitude », action). Sortie → `clear`. Pas de nouvelle alerte pour le même avion pendant 15 min.
  - Bouton → lien de suivi configurable (`{hex}`, `{flight}`, `{reg}`) ; par défaut la carte adsb.lol de l'avion, Flightradar24 possible par indicatif.
  - Pause pendant le verrouillage et la veille (ADR-024) : personne ne regarde, on économise le quota.
  - Option `-fake` : avion fictif toutes les 60 s, sans réseau, pour tester l'animation.
- **Conséquences** :
  - Avec 500 requêtes par jour, un avion qui traverse une petite zone en moins de 3 minutes peut être manqué. Pour une zone de quelques km, une clé API est recommandée.
  - La position des zones est envoyée à adsb.lol à chaque requête (inhérent au service).
  - Le champ `disabled: true` d'un `plugin.yaml` désactive un connecteur (le connecteur `demo` est désactivé).

## ADR-031 — Les notifications respectent l'humeur

- **Statut** : Accepté (2026-12-10, remarque de l'utilisateur : un Claudy menaçant en écran verrouillé avec la casquette et l'avion, « pas compatible »)
- **Décision** (firmware, `main.cpp`) :
  - Chaque humeur a un seuil de priorité : **normal** tout s'affiche ; **surveillance** (PC verrouillé) seulement les alertes, priorité 60 et plus ; **sommeil** seulement les messages système, 90 et plus (ADR-009).
  - Une note sous le seuil reste dans la file mais **invisible** : ni texte, ni animation, ni costume, et un appui sur le bouton ne la consomme pas. Au retour à l'humeur normale, si elle n'a pas expiré, elle réapparaît et rejoue son animation.
  - Le **costume** (casquette d'aviateur) n'existe qu'en humeur normale et éveillé. Une alerte en surveillance affiche son texte et son animation, sans costume.
  - Une note interrompue par une note plus prioritaire n'est plus perdue : elle passe en attente et revient ensuite (ADR-009, file à une note en attente).
- **Conséquences** : la règle est dans la carte, donc vraie pour tous les connecteurs, sans que chacun ait à la connaître. Le connecteur avions se met en plus en pause pendant le verrouillage (ADR-024), ce qui économise le quota.


---

## ADR-032 — Mode chill après un long calme

- **Statut** : Accepté (2026-12-11, demande de l'utilisateur : « un mode chill quand il se passe rien depuis longtemps »)
- **Décision** (firmware, `main.cpp` et `idle.h`) :
  - Après **10 minutes** sans rien (aucune note affichée, aucun appui, aucun changement d'humeur), en humeur normale et éveillé, Claudy passe en mode chill. Le délai se change à la compilation (`CHILL_AFTER_MS`).
  - Pose : paupières mi-closes (ouverture 0,5), regard qui dérive lentement et un peu vers le bas (deux sinus lents de 23 s et 9 s, pas de boucle visible), pas de coups d'œil vifs. Clignements plus lents et plus espacés (4,5 à 12 s), dont un sur trois est un long clignement de contentement (environ 2 s). Flottement un peu plus ample (±1,5 px).
  - Ni bouche ni sourcils : pas d'apparition brusque d'élément (ADR-019).
  - Entrée en fondu sur 5 s ; sortie en 0,6 s dès qu'il se passe quelque chose (note, bouton, humeur).
  - C'est un état de la carte, pas une humeur envoyée par le PC : le PC n'a rien à faire. Pour les tests, `MOOD chill` (bouton « Chill » du simulateur) l'impose tout de suite. Le miroir le signale par le champ `cl` (0 à 1) de `SCR pose`.
- **Conséquences** : le ping du cœur (toutes les 5 s) ne compte pas comme une activité, sinon le mode chill ne viendrait jamais.
---

## Questions ouvertes

| Question | Lié à |
|---|---|
| Vitesse réelle du SPI avec l'écran | ARCHITECTURE.md §3.5 |
| Brochage complet écran + bouton sur la Super Mini (proposition dans [hardware/DISPLAY.md](hardware/DISPLAY.md) §5) | ADR-023, écran ST7789V |
| Exposition du port webhook Grafana (local ou réseau, jeton) | ADR-026 |
| Comportement exact des hooks dans l'onglet Code | ADR-010 |
| Bibliothèques série et icône de barre des tâches pour Go | ADR-006 |
| Valeur de quantification finale (1/127 ou 1/100) | PACK_FORMAT.md §12 |
| Durée de l'inactivité avant `system.idle.long` | ARCHITECTURE.md §11 |
| Broche du bouton sur la Super Mini | ADR-023 |
| Lisibilité de la police 4×6 agrandie ×3 sur l'écran 1,54 pouce | ADR-022 |
| Lien de suivi préféré (adsb.lol par défaut, Flightradar24 par indicatif possible) et clé API adsb.lol | ADR-030 |
| Disponibilité réelle du compteur de bridage CPU (« % Performance Limit ») sur le PC | ADR-025 |
| Réglage des percentiles et planchers après quelques semaines d'usage | ADR-025 |
| Durée soutenue (4 s) et délai entre deux excitations (15 min) du connecteur stats PC | ADR-041 |

## Structure du développement

Organisation prévue du dépôt, à respecter dès le premier code :

```
Superclaude/
  docs/            spécifications et journal des décisions (ce dossier)
  firmware/        ESP32-C3, PlatformIO (src/main.cpp, platformio.ini)
  host/            cœur Windows en Go (à créer)
  tools/preview/   aperçu HTML du visage
  schema/          registry.yaml : événements et animations, source unique des identifiants (à créer)
  config/          réglages du cœur : priorités par source, animations par événement (à créer)
  connectors/      connecteurs, un dossier par intégration (à créer)
```

Règle : **un changement de format ou de protocole commence par une ADR et une mise à jour de la spécification, avant le code.**

---

## ADR-033 — Connecteur incognito : déguisement pendant la navigation privée

- **Statut** : Accepté (2026-12-11, demande de l'utilisateur : « un visage lunettes, chapeau et moustache quand on ouvre une navigation privée »)
- **Décision** :
  - **Connecteur** `connectors/incognito` (source `host/cmd/incognito-connector`), séparé du cœur comme les avions. Toutes les 2 s, il examine les fenêtres visibles des navigateurs :
    - Edge et Firefox : marque dans la fin du titre (« [InPrivate] », « Navigation privée », « Private Browsing ») ;
    - Chrome (et Brave) : aucune marque dans le titre, ni dans l'identité de la fenêtre (vérifié) ; le connecteur cherche le bouton « Navigation privée » / « Incognito » de la barre d'outils via UI Automation (Windows PowerShell, environ 0,6 s), **une seule fois par nouvelle fenêtre**, résultat gardé en cache.
  - **Un clin d'œil, pas un affichage** (précision de l'utilisateur) : à l'ouverture de la première fenêtre privée, une note `incognito` **sans texte**, de **20 s** (`-seconds` pour changer), priorité 20, non actionnable. Pas de renouvellement : le déguisement s'en va au bout de 20 s même si la fenêtre reste ouverte, et ne revient qu'après la fermeture de toutes les fenêtres privées. Fermée avant la fin : `clear`.
  - Un avion affiché (priorité 30) passe devant ; si le clin d'œil expire pendant ce temps, il est perdu, ce qui convient à un clin d'œil.
  - Une note sans texte n'affiche ni texte ni bandeau : seulement l'animation et le costume.
  - **Firmware** : accessoire `PROP_DISGUISE` (chapeau mou, lunettes rondes autour des yeux, moustache en guidon) et animation `ANIM_INCOGNITO` = 6 : le déguisement tombe d'en haut sur le visage, Claudy plisse les yeux et regarde à gauche puis à droite, puis garde le costume tant que la note est affichée. Yeux seulement : la moustache tient lieu de bouche.
  - **Confidentialité** : les titres des fenêtres (donc les pages visitées) ne sont ni gardés au-delà de la vérification, ni journalisés, ni envoyés ; rien ne sort du PC. Le journal indique seulement le nombre de fenêtres par navigateur.

---

## ADR-034 — Animations hybrides : intégrées au firmware + fournies par les plugins

- **Statut** : Accepté comme **direction** (2026-12-11, décision de l'utilisateur), **pas encore conçu ni codé**. Complète l'ADR-027 sans l'annuler.
- **Contexte** : Aujourd'hui toute animation est dans le firmware (ADR-004, ADR-027) ; un plugin la demande par son nom (`pilot`, `incognito`). Un plugin qui veut un visuel nouveau impose donc de modifier le firmware, de reflasher la carte et d'ajouter le nom dans le cœur. Avis de l'utilisateur : l'autonomie de la carte est « hyper importante », mais « on ne peut pas créer des plugins inédits si on doit tout avoir pré-fait ».
- **Décision (direction)** : un **mode hybride** pour les futurs plugins.
  - **Intégré, toujours** : tout ce qui fait vivre Claudy sans PC reste dans le firmware : démarrage, vie au repos, humeurs, chill, sommeil, réactions de base, et les animations des plugins de base (avions, incognito). La carte reste pleinement autonome (voir l'humeur « seul » dans [IDEAS.md](IDEAS.md)).
  - **Fourni par le plugin** : un plugin peut apporter ses propres animations et accessoires, décrits en données (clés de pose, pistes et formes d'accessoires, avec la structure de PACK_FORMAT.md §4 et §5 déjà utilisée par le firmware). Le cœur les transmet à la carte, qui les garde en mémoire vive et les joue localement comme les siennes (fluidité indépendante du câble).
  - **Repli** : si la carte n'a pas l'animation (pas encore reçue, mémoire pleine, ancienne carte), la note s'affiche quand même, texte seul, comme aujourd'hui pour une animation inconnue.
- **À concevoir au moment de le coder** : format du fichier d'animation d'un plugin et son validateur ; commande de protocole pour transmettre une définition (taille, CRC, réponse) ; identifiants dynamiques par plugin (pas de collision avec les animations intégrées) ; budget mémoire réservé sur la carte ; renvoi après reconnexion ou redémarrage de la carte ; limites (nombre de clés, de formes, durée) pour qu'un plugin ne puisse pas bloquer la carte.
- **Conséquences** : un plugin inédit s'installe sans reflasher la carte. Le firmware ne grossit qu'avec les animations de base. Le moteur d'animation actuel (clés + accessoires en données) est déjà compatible : seule la provenance des données change.


---

## ADR-035 — Mode « sortie d'usine » et premier réveil

- **Statut** : Accepté (2026-12-11, idée de l'utilisateur notée dans IDEAS.md, codée en autonomie : les choix marqués « choix » ci-dessous sont à valider)
- **Contexte** : L'utilisateur veut pouvoir offrir Claudy : le préparer branché à son PC, puis le donner. Le nouveau propriétaire le branche, Claudy dort sans aucun message, et au premier appui il « naît » : réveil d'un coup, très content, avec une animation jouée une seule fois. Le premier allumage peut se faire sans PC (batterie externe, chargeur).
- **Décision — carte** (`firmware/src/main.cpp`, `anims.h`, `props.h`, `boot_anim.h`) :
  - État gardé en **mémoire flash** (NVS, bibliothèque `Preferences`, espace `claudy`, clé `factory`) : il survit à la coupure de courant et aux mises à jour du firmware. Aucun PC n'est nécessaire au premier réveil.
  - Commande **`FACTORY`** (PROTOCOL.md §4.10) : la carte écrit l'état, répond `OK FACTORY` et s'endort tout de suite, pour qu'on voie que c'est pris en compte. **`FACTORY off`** efface l'état ; s'il dormait « dans sa boîte », il se réveille avec la séquence habituelle.
  - Au démarrage, état présent : il reste endormi, **sans** la séquence de réveil. Les ordres `MOOD` sont mémorisés mais ne le réveillent pas, aucune note ne s'affiche (elles restent en file) et il n'ouvre jamais un œil : il est « dans sa boîte ».
  - **Premier appui** : réveil immédiat, sans bâillement, puis l'animation `ANIM_FIRST_WAKE` = **7** (environ 7,8 s) : yeux grands ouverts et sourcils levés, grand sourire, regards rapides à gauche, à droite et en haut, trois petits sauts (le visage monte de 4 pixels de grille par saut), étincelles qui scintillent autour de la tête (nouvel accessoire `PROP_SPARKLES` = 4, cinq petites croix), yeux plissés de bonheur, puis retour au calme. La carte envoie `INPUT btn=1 ref=0` comme pour tout appui.
  - L'état est effacé **à la fin** de l'animation, pas à l'appui : si le courant est coupé au milieu, le premier réveil se rejoue au prochain démarrage. Jusque-là les notes restent masquées, et un nouvel appui n'interrompt pas l'animation.
  - Les sauts sont calculés dans `main.cpp` (décalage vertical du visage pendant l'animation 7), pas dans la pose : choix, pour ne pas ajouter un paramètre de pose pour une seule animation. L'animation 7 peut aussi être demandée par une `NOTE` (aperçu, tests), sauts compris.
  - `HELLO` et `STATUS` portent `factory=<0|1>` en fin de ligne (argument ajouté, compatible) : le PC sait que Claudy attend son premier réveil.
  - Choix : un `MOOD sleep` reçu pendant l'attente est mémorisé, mais le premier appui réveille quand même Claudy et le remet en humeur normale (sinon il se rendormirait aussitôt sur la batterie d'un nouveau propriétaire, sans PC pour le réveiller).
- **Décision — PC** (`host/`) :
  - Raccourci global **Ctrl+Alt+Maj+F** (`RegisterHotKey` sur la fenêtre cachée de `syswatch`) : le cœur envoie `FACTORY`. Choix : pas de demande de confirmation, la combinaison est déjà peu accidentelle et `FACTORY off` (ou un appui sur le bouton) annule. Si la combinaison est déjà prise par une autre application, le cœur le signale dans son journal et continue.
  - Simulateur : boutons « Sortie d'usine » et « Annuler » (`POST /factory?on=1|0`, même en-tête obligatoire que `/mood`).
- **Pas de combinaison au démarrage sur la carte** : le bouton BOOT (GPIO 9) tenu à la mise sous tension fait passer l'ESP32-C3 en mode téléversement.
- **Conséquences** :
  - Une écriture en flash par `FACTORY` et une par premier réveil : négligeable pour l'usure.
  - À vérifier avec la batterie utilisée : certaines batteries externes se coupent seules quand l'appareil consomme peu (Claudy : environ 50 à 100 mA avec l'écran). Rien n'est perdu, l'état n'étant effacé qu'après l'animation.
  - Plus tard peut-être : un micro-dialogue pour personnaliser un prénom (non retenu ici). → Fait dans l'ADR-042.

## ADR-041 — Connecteur stats PC : Claudy « s'excite » quand le PC est à fond

- **Statut** : Accepté (2026-12-11, demande de l'utilisateur : « il se met à aller à fond, ou il brûle […] mais il s'excite », en affichant la stat ; seuils appris sur l'usage habituel du PC, comme prévu par l'ADR-025). Choix faits sans l'utilisateur, à relire au bilan du soir.
- **Contexte** : L'ADR-025 décrit un futur connecteur `sysstats` complet (22 événements, profils, plafonds). Celui-ci en est la **première tranche** : CPU, GPU et RAM seulement, une seule réaction (l'excitation), et la version allégée des seuils adaptatifs de l'ADR-025 §3.
- **Décision** :

**1. Connecteur `connectors/pcstats`** (source `host/cmd/pcstats-connector`), processus séparé comme les autres (ADR-007). Mesure toutes les **2 s**, sans logiciel ni pilote tiers :

| Mesure | Source Windows | Sur ce PC (2026-12-11) |
|---|---|---|
| CPU | `GetSystemTimes` (écart entre deux mesures) | fonctionne |
| RAM | `GlobalMemoryStatusEx` (`dwMemoryLoad`, % de mémoire physique utilisée) | fonctionne |
| GPU | compteurs PDH « GPU Engine / Utilization Percentage », ajoutés par leur nom anglais (`PdhAddEnglishCounterW`, indépendant de la langue de Windows). Valeur = moteur le plus chargé, tous processus additionnés, comme le Gestionnaire des tâches | fonctionne (Intel UHD + RTX 3060 Laptop, 195 instances) |
| GPU, repli | `nvidia-smi --query-gpu=utilization.gpu` si PDH ne répond pas | présent, non utilisé (PDH suffit) |

Une source qui ne répond pas est désactivée et signalée une fois dans le journal ; les autres continuent.

**2. Seuils appris sur l'usage du PC** (ADR-025 §3, version allégée) :
- Chaque mesure a un **profil** : histogramme (0 à 100 %) des moyennes sur 60 s, avec oubli exponentiel ; demi-vie = durée déjà mesurée, entre 1 h et 7 jours. Enregistré dans `connectors/pcstats/profile.json` (toutes les 10 min et à l'arrêt) ; l'effacer relance l'apprentissage.
- **Seuil d'entrée** = c × P99,5 + (1 − c) × plafond, borné entre plancher et plafond ; confiance c = heures mesurées ÷ 24, au plus 1. Au premier lancement, le seuil est donc le plafond (prudent), puis il suit le profil en une journée. Le silence total des 10 premières minutes de l'ADR-025 n'est pas repris : un seuil au plafond le rend inutile.
- **Seuil de sortie** = seuil d'entrée − 10 points (au lieu du P95 de l'ADR-025 : plus simple, même effet d'hystérésis).
- Planchers et plafonds : CPU 60–95 %, GPU 60–95 %, RAM 75–92 % (ceux de l'ADR-025).
- **Charge soutenue** : au-dessus du seuil d'entrée pendant **4 s** d'affilée (d'abord 20 s, jugé pas assez réactif par l'utilisateur, 2026-12-14 ; le seuil appris et le délai de 15 min entre deux excitations limitent les fausses alertes ; l'ADR-025 dit 60 s pour une humeur, mais une excitation doit coller au moment).

**3. Anti-normalité** :
- **15 min au moins entre deux réactions**, toutes mesures confondues (soit 4 par heure au plus, le budget de l'ADR-025). Une mesure ne peut redéclencher qu'après être repassée sous son seuil de sortie.
- **Grâce** de 2 min après le démarrage du connecteur, le réveil et le déverrouillage (tout est chargé à ce moment-là).
- **Pause** pendant le verrouillage et la veille (`listens`, ADR-024).
- Le délai de 15 min s'applique entre deux épisodes, pas aux mesures qui rejoignent une note déjà affichée (point 4 bis).

**4. Note** : animation `overdrive`, une seule note de clé `load`, **priorité 25** (au-dessus du clin d'œil incognito à 20, sous les avions à 30 et les alertes à 60), **ttl 60 s** (précision de l'utilisateur : une réaction ponctuelle, mais qui dure un peu plus que 30 s), non actionnable. Texte = la stat au moment du déclenchement (`CPU 97 %`).

**4 bis. Plusieurs stats à fond : elles s'ajoutent une par une** (demande de l'utilisateur). Tant que la note est affichée, une autre mesure qui tient 4 s au-dessus de son seuil **rejoint** la note sans attendre le délai de 15 min : le connecteur renvoie la note avec le texte complété, Claudy rejoue l'excitation (il s'emballe un peu plus) et les 60 s repartent. Texte : `CPU 97 %` → `CPU 97 %|GPU 99 %` → `CPU 97% GPU 99%|RAM 93 %` (à trois, la première ligne est tassée pour tenir dans les 240 px de l'écran). Les mesures qui passent la même seconde entrent ensemble, la plus haute par rapport à son seuil en premier. Une mesure qui redescend reste affichée (renvoyer la note rejouerait l'excitation) ; la note est retirée quand **toutes** ses mesures sont repassées sous leur seuil de sortie, sinon elle s'en va au bout de 60 s.

**5. Rendu (firmware)** : animation `ANIM_OVERDRIVE` = **12**, accessoire `PROP_FLAMES` = **8** (numéros réservés pour cette branche).
- Environ 3 s : yeux écarquillés, sourcils levés, grand sourire bouche ouverte ; Claudy **tremble** (le regard vibre de gauche à droite toutes les 60 ms, ce qui fait trembler tout le bloc des yeux) ; trois **flammes** jaillissent du haut de la tête et vacillent (l'accessoire saute d'un pixel toutes les 120 ms).
- Ensuite les flammes restent en **costume** tant que la note est affichée.
- **Quand la charge redescend** (toutes les mesures de la note) sous le seuil de sortie, le connecteur envoie `clear` : les flammes s'éteignent et Claudy reprend sa vie au repos. Sinon la note s'en va seule au bout de 60 s, même si le PC reste chargé (c'est une réaction, pas une jauge ; l'ADR-025 §6 réserve l'état durable à une future humeur « effort »).
- Pour garder un petit diff pendant que d'autres branches remplissent les numéros 7 à 11 et 4 à 7, l'animation 12 et l'accessoire 8 sont déclarés dans un fichier à part (`firmware/src/overdrive.h`), et `findAnim` / `findProp` les cherchent avant leurs tables. À la fusion, on pourra les replier dans les tables.

**6. Confidentialité** : les mesures et le profil restent sur le PC ; seul le texte de la note (`CPU 97 %`) part vers la carte, par USB. Pas de réseau, aucun nom de processus lu ni journalisé.

- **Conséquences** :
  - Sur un PC très chargé tous les jours (jeux, rendus), le profil remonte le seuil vers le plafond : Claudy ne s'excite plus que pour l'exceptionnel, comme voulu par l'ADR-025.
  - Le nom `overdrive` est ajouté à la table `Anims` du cœur (`host/internal/core/router.go`), comme `pilot` et `incognito`.
  - Valeurs de départ, à régler après usage : durée soutenue, délai entre réactions, planchers, plafonds (`config.yaml`).

---

## ADR-036 — Connecteur « mode Gen Z » : FEUR, BOOOORING et « 67 »

- **Statut** : Accepté (2026-12-11, idée de l'utilisateur ; points ouverts tranchés par Claude en son absence, à revoir)
- **Contexte** : trois clins d'œil courts, dans l'esprit de l'incognito (ADR-033) : « quoi » tapé → « FEUR » ; un très long message tapé → « BOOOORING » ; « 67 » tapé ou batterie à 67 % → Claudy fait un « 67 ». Il faut écouter le clavier de tout le PC, donc la confidentialité passe avant tout.
- **Décision** :
  - **Connecteur** `connectors/genz` (source `host/cmd/genz-connector`), séparé du cœur.
  - **Activation sur commande** (2026-12-12, demande de l'utilisateur : « pour pas que ce soit relou ») : le mode est **éteint au démarrage**. Le raccourci global **Ctrl+Alt+Maj+G** (`RegisterHotKey`, même famille que Ctrl+Alt+Maj+F de l'ADR-035) l'allume ou l'éteint, avec une note de 3 s « GEN Z ON » (animation `joy`) ou « GEN Z OFF ». Éteint, le crochet clavier est **retiré** (`UnhookWindowsHookEx`) et la batterie à 67 % ne déclenche rien. L'état n'est pas mémorisé : chaque démarrage repart éteint, sauf avec l'option `-on`. La bascule ne compte pas dans le délai de 2 min.
  - **Clavier** : crochet clavier global de Windows (`SetWindowsHookExW`, `WH_KEYBOARD_LL`). Seuls les appuis comptent (pas les relâchements). Le rappel du crochet ne fait que transmettre la touche (code de touche virtuelle, sans texte) à la boucle de détection, sans attendre, puis rend la main à Windows.
  - **« quoi » → FEUR** : les 4 dernières lettres valent `quoi` (majuscules ou non). « pourquoi » déclenche aussi, c'est voulu. Toute autre touche (espace, chiffre, effacement, raccourci avec Ctrl ou Alt) compte comme un séparateur ; Maj seule est ignorée. Lettres lues par code de touche virtuelle, qui suit la disposition du clavier (AZERTY compris).
  - **« 67 »** : les touches 6 puis 7 (rangée du haut, avec ou sans Maj, ou pavé numérique), **à chaque fois**, même dans « 1967 », et sans compter dans le délai de 2 min (demande de l'utilisateur, 2026-12-12). Limite : en AZERTY sans Maj, ces touches donnent « -è », qui déclenche aussi ; lire le caractère produit (`ToUnicodeEx`) perturberait les touches mortes de l'utilisateur, d'où ce choix.
  - **« Message trop long » → BOOOORING** : frappe continue pendant **15 s** (45 s à l'origine) (`-long`), une pause de plus de **2 s** (`-gap`) entre deux touches remettant le compteur à zéro. Une fois déclenché, le compteur repart de zéro.
  - **Batterie à 67 %** : `GetSystemPowerStatus` toutes les 60 s. Déclenche quand le pourcentage **passe** à 67 (pas en restant à 67). Sur un PC fixe (pas de batterie système, ou état inconnu), ce déclencheur est sans effet.
  - **Rendu** : notes sans bouton (non actionnables), priorité 20 (sous les avions), **5 s** (`-seconds`) :
    - FEUR : bandeau plein écran `marquee` (ADR-043), comme BOOOORING (à l'origine : animation `joy` + texte) ;
    - BOOOORING : `BOOOORING` en bandeau plein écran qui défile (ADR-043) ;
    - 67 : animation dédiée `sixseven` = **8** + texte `67` : deux grandes mains, de chaque côté du visage, montent et descendent en opposition pendant 4,8 s (300 ms par mouvement), Claudy sourit et regarde la main qui monte. Accessoire `PROP_HAND` (main ouverte de 13 × 15, fixe dans l'écran).
  - **Fréquence** : au moins **2 min** (`-cooldown`) entre deux clins d'œil, tous déclencheurs confondus. Un clin d'œil pendant ce délai est perdu, pas mis en attente.
  - **Confidentialité, noir sur blanc** :
    - Le connecteur ne garde en mémoire que les **4 dernières touches** (sous forme de lettre, chiffre ou séparateur), l'**heure de la dernière touche** et l'**heure de début de la frappe continue**. Rien d'autre : ni texte, ni historique, ni fenêtre, ni application.
    - **Rien n'est enregistré** (aucun fichier), **rien n'est journalisé** (le journal ne contient que le démarrage, l'arrêt et les erreurs, jamais une touche ni le déclencheur reconnu), **rien n'est envoyé** hors du PC. Vers le cœur ne part que la note du clin d'œil (`FEUR`, `BOOOORING`, `67`).
    - **Champs de mot de passe** : à chaque touche, si le contrôle qui a le focus est un champ Windows de mot de passe (style `ES_PASSWORD`), la touche est remplacée par un séparateur et la frappe continue est interrompue. Limite : les navigateurs et la plupart des applications modernes ne l'exposent pas de cette façon ; leurs champs de mot de passe ne sont pas reconnus. Rien n'en est gardé au-delà des 4 touches de toute façon.
    - Les touches sur le bureau sécurisé (écran de verrouillage, Ctrl+Alt+Suppr, invites d'administrateur) ne passent pas par le crochet, par construction de Windows.
- **Conséquences** :
  - Firmware : `ANIM_SIXSEVEN` = 8 et `PROP_HAND` = 5 (le 4 est pris par les étincelles de l'ADR-035) ; le nom `sixseven` est déclaré dans le cœur.
  - Les seuils (15 s, 2 s, 2 min, 5 s) sont des options du connecteur, à régler à l'usage.
  - Un antivirus peut signaler un programme qui pose un crochet clavier global : le code source est dans le dépôt, à construire soi-même.

## ADR-042 — Prénom du destinataire à la sortie d'usine

- **Statut** : Accepté (2026-12-11, suite de l'ADR-035, codé en autonomie : les choix marqués « choix » ci-dessous sont à valider)
- **Contexte** : L'ADR-035 laissait de côté le prénom. Claudy s'appelle toujours Claudy ; celui qui l'offre veut qu'au premier réveil il salue **le nouveau propriétaire par son prénom**. Correction de l'utilisateur (2026-12-14) : la première version prenait ce prénom pour celui de Claudy. La carte n'a qu'un bouton : impossible d'y saisir un texte.
- **Décision — où et quand** : le prénom se saisit **sur le PC de celui qui prépare Claudy**, en même temps que `FACTORY`. Pas de dialogue sur le PC du nouveau propriétaire : il peut n'avoir aucun PC (premier réveil sur batterie, ADR-035), et il faudrait installer le cœur avant même que Claudy se présente.
- **Décision — protocole** (PROTOCOL.md §4.10) : argument facultatif **`FACTORY owner=<prénom du destinataire>`**. Pas de nouvelle commande : le prénom n'a de sens qu'avec la mise en boîte, et une seule ligne évite un état à moitié préparé.
  - Prénom : **1 à 12 caractères** `A-Z`, `a-z`, `0-9` et `-`. Pas d'espace (séparateur d'arguments), pas de `|`. 12 caractères : la ligne « Bonjour <prénom> ! » tient sur une ligne du bandeau (environ 25 caractères à l'écran).
  - Prénom invalide : `ERR BAD_FORMAT`, et rien ne change (ni état, ni prénom).
  - `FACTORY` sans prénom efface le prénom gardé : choix, pour que le prénom d'un ancien propriétaire ne réapparaisse pas chez le suivant. `FACTORY off` ne touche pas au prénom.
- **Décision — carte** (`firmware/src/main.cpp`) :
  - Prénom gardé en **NVS** (`Preferences`, espace `claudy`, clé `owner`), à côté de la clé `factory`. Il n'est **pas** effacé au premier réveil : c'est le prénom de son propriétaire. Il ne sert qu'au premier réveil pour l'instant.
  - **Affichage** : au premier appui, si un prénom est gardé, la carte affiche elle-même une note dans le bandeau, en même temps que l'animation 7 : `Bonjour <prénom> !|Je suis Claudy !`, pendant 12 s (l'animation dure environ 7,8 s). Sans prénom : aucune note, comme dans l'ADR-035.
  - Cette note locale passe par la file habituelle (ADR-009) avec la référence **65535**, réservée à la carte, et une priorité interne de 100 : au-dessus de toute note du PC (0 à 99) et visible malgré l'état « dans sa boîte », qui masque les notes jusqu'à la fin de l'animation. Elle n'est pas actionnable : un appui pendant l'affichage envoie `INPUT btn=1 ref=0`.
- **Décision — PC** (`host/`) :
  - Simulateur : un champ « Prénom » à côté du bouton « Sortie d'usine » (`POST /factory?on=1&owner=<prénom>`). Prénom refusé : réponse 400 et message sous les boutons.
  - Raccourci Ctrl+Alt+Maj+F : **une fenêtre demande le prénom** (demande de l'utilisateur, 2026-12-14 ; d'abord seulement l'option `-owner`). Petite fenêtre Windows Forms lancée par PowerShell (`host/cmd/claudy/ask.go`) : champ facultatif, « Mettre en boîte » ou « Annuler » (rien n'est envoyé). Prénom refusé : la fenêtre se rouvre avec l'explication. Une seule fenêtre à la fois. L'option **`-owner`** pré-remplit le champ. Le journal ne note pas le prénom, seulement s'il y en a un.
  - Le cœur **simplifie** le prénom avant envoi : accents retirés (`Félix` → `Felix`, `Zoé` → `Zoe`), espaces remplacés par `-`. Ce qui reste hors de l'alphabet permis est refusé côté PC, avec un message clair, avant d'atteindre la carte.
  - Le cœur n'attribue plus la référence 65535 aux notes des connecteurs.
- **Conséquences** :
  - Compatibilité (PROTOCOL.md §8) : argument ajouté, rien n'est cassé côté PC. Le firmware 0.0.6 (ADR-035, pas encore distribué) répond `ERR BAD_FORMAT` à `FACTORY owner=…` : il faut téléverser le nouveau firmware avant d'utiliser un prénom. Le cœur journalise l'erreur.
  - Une écriture en flash de plus par `FACTORY` : négligeable.
  - Plus tard peut-être : `HELLO` qui renvoie le prénom, ou Claudy qui appelle son propriétaire par son prénom de temps en temps (non retenu ici).

## ADR-043 — Bandeau plein écran : texte qui défile en grosses lettres

- **Statut** : Accepté (2026-12-12, demande de l'utilisateur : « un bandeau qui prend tout l'écran pour faire défiler un texte »).
- **Contexte** : le bandeau du bas (ADR-022) suffit pour une information, pas pour un clin d'œil qui doit se voir de loin, comme « BOOOORING » du mode Gen Z (ADR-036).
- **Décision** :
  - Nouvelle animation `marquee` = **13** (7 à 12 sont pris ou réservés par d'autres branches). Une note qui la demande n'est pas affichée dans le bandeau du bas : tant qu'elle est visible, l'écran entier lui appartient.
  - Rendu (`display.h`, `drawMarquee`) : tout l'écran en ambre, le texte en creux avec la police 3×5 agrandie ×13 (une lettre = 39 × 65 pixels de grille, soit 117 × 195 pixels réels, presque toute la hauteur), qui défile de droite à gauche à 120 pixels de grille par seconde, **une seule fois** ; ensuite le visage revient, sans texte, jusqu'à la fin de la note. Le mode Gen Z règle la durée de la note sur un passage (FEUR 3 s, BOOOORING 5 s). « BOOOORING » traverse l'écran en 4,6 s. (Premier essai : bande de 31 pixels au milieu et police ×3, jugée trop petite par l'utilisateur.) Le visage et les accessoires sont cachés ; `|` est lu comme un espace.
  - Rien à changer au protocole : c'est une animation comme les autres pour le cœur et les connecteurs (`anim: "marquee"`).
- **Conséquences** :
  - Mode Gen Z : BOOOORING utilise le bandeau (testé avec `-long 5s`, revenu ensuite à 45 s).
  - Le simulateur web ne connaît pas encore ce mode : il affiche la note dans le bandeau du bas.

## ADR-044 — Connecteur musique : Claudy devient un disque qui tourne

- **Statut** : Accepté, en développement sur la branche `feature/music` (2026-12-14). Idée retenue dans IDEAS.md (« Musique en cours »).
- **Contexte** : Quand de la musique passe sur le PC, Claudy pourrait le montrer, dans l'esprit « instant » du produit : un événement net (un morceau démarre), pas un affichage permanent.
- **Décision** :
  - **Source** : les contrôles multimédias de Windows (`GlobalSystemMediaTransportControlsSessionManager`, ceux du volume et de l'écran de verrouillage), que Spotify, les navigateurs, VLC, etc. renseignent. Un script PowerShell lancé par le connecteur les lit chaque seconde et n'écrit qu'aux changements ; il s'arrête avec le connecteur (PID du parent surveillé, et arrêt explicite sur `stop`).
  - **Quand** : un morceau passe en lecture (nouveau morceau, ou reprise après une pause) → note clé `music`, animation `music` = **14**, texte `titre|artiste` (20 caractères par ligne), **20 s** (`-seconds`), priorité **10** (tout le reste passe devant), actionnable. Pause ou arrêt → la note est retirée. Le même morceau qui continue ne relance rien.
  - **Animation** (`firmware/src/music.h`, même principe que `overdrive.h`) : Claudy plisse les yeux, sourit et se balance en rythme pendant 3,8 s, puis il est **imprimé sur un CD qui tourne** : disque ambre plein, deux yeux en rectangles sombres dessus (sans bouche, demande de l'utilisateur), trou central et anneau du moyeu, reflet fixe ; 25 tours/min tant que la note est affichée (accessoire `PROP_DISC` = **9**, dessiné par l'écran, `drawCd`). Avec du texte, le CD (rayon 30) remonte au-dessus du bandeau ; sans texte, il prend tout l'écran. (Premier essai : des sillons autour du visage, jugés peu parlants par l'utilisateur.) Le simulateur montre une forme fixe.
  - **Texte** : l'artiste tient sur une ligne (20 caractères), le titre prend le reste des 40 caractères. Une ligne trop longue pour l'écran **glisse lentement** (`drawNote` : 1,5 s immobile, 8 pixels de grille par seconde, 1,5 s immobile, et recommence), valable pour toutes les notes avec `|`.
  - **Casque** : tant que la musique joue, une deuxième note (clé `headphones`, animation **15**, sans texte, priorité **5**, donc sous le CD) habille Claudy d'un casque audio (accessoire `PROP_HEADPHONES` = **10**) : il apparaît quand le CD s'en va, descend sur sa tête, Claudy ferme les yeux de plaisir puis écoute. Renouvelée toutes les 9 min (une note dure 10 min au plus) ; retirée après **5 s** de pause, pour qu'un passage au morceau suivant ne le lui enlève pas. Demande de l'utilisateur : le CD ne dure qu'au début du morceau, le casque montre que la musique continue.
  - **Bouton** : un appui pendant la note → action → touche multimédia « morceau suivant ». Le double appui prévu dans IDEAS.md attendra les gestes du bouton.
  - **Confidentialité** : le titre n'est envoyé qu'à la carte, jamais journalisé.
- **Conséquences** : marche avec tout lecteur qui s'affiche dans les contrôles multimédias de Windows, sans clé ni réseau. PowerShell 5.1 (inclus dans Windows) est nécessaire.
- **Mise à jour (2026-12-18, demande de l'utilisateur)** : le CD n'apparaît qu'**au début d'une écoute** (premier morceau, ou reprise après plus de 5 s sans lecture) ; sinon une playlist le relancerait à chaque morceau. Un morceau suivant **pendant que le CD tourne** met seulement le titre à jour, sans relancer l'animation : `notify` avec `"update":true`, même référence côté carte (PROTOCOL.md §4.2). En casque, un nouveau morceau ne change rien à l'écran. Un appui qui consomme la note du casque le fait revenir au morceau suivant.
- **Reste à faire** : double appui ; éventuellement afficher pause/lecture ; régler la durée à l'usage ; pendant que Claude Code travaille, sa bulle (priorité 8) cache le casque (5), et l'appui ne passe alors pas au morceau suivant.
## ADR-045 — Connecteur Claude Code : réfléchit, « ! » quand Claude attend, joie à la fin

- **Statut** : Accepté, en développement sur la branche `feature/claude-code` (2026-12-14). Idée « à cadrer » d'IDEAS.md ; détection par hooks (ADR-010).
- **Contexte** : L'utilisateur fait tourner plusieurs sessions Claude Code en parallèle. Claudy doit montrer l'essentiel sans suivre chaque session : quelqu'un travaille, quelqu'un m'attend, quelqu'un a fini. Choix de l'utilisateur : les trois moments.
- **Décision — transport** :
  - Les hooks de Claude Code (`~/.claude/settings.json` ou réglages d'un projet) lancent `connectors/claudecode/claudecode.exe -hook`, en **`async: true`** : Claude n'attend jamais le hook. Bloc prêt à copier : `connectors/claudecode/hooks.json`.
  - En mode `-hook`, le programme lit l'événement sur son entrée et le transmet au connecteur par HTTP local (`POST 127.0.0.1:8767/event`, en-tête `X-Claudy: 1` obligatoire, comme le simulateur), en 1 s au plus ; Claudy absent, il quitte sans rien dire.
  - **Transmis** : nom de l'événement, identifiant de session, dossier courant, type de notification, nom de l'outil. **Jamais** le prompt, la réponse ni les commandes. Le connecteur ne garde que le nom du dossier (le projet).
- **Décision — états, par session** : `UserPromptSubmit`, `PreToolUse`, `PostToolUse(Failure)`, `SubagentStart` → travaille ; `PermissionRequest`, `Notification` `permission_prompt` ou `elicitation_dialog`, `PreToolUse` de l'outil `AskUserQuestion` → attend ; `Stop` → a fini ; `Notification` `idle_prompt`, `StopFailure`, `SessionEnd` → au repos. Une session muette depuis 15 min est oubliée (fermée sans `SessionEnd`).
- **Décision — ce que montre Claudy** (résumé de toutes les sessions) :
  - **Réfléchit** : au moins une session travaille → note `think`, animation **16**, sans texte, priorité **8** (sous le CD de la musique, au-dessus du casque). Claudy lève les yeux vers une bulle de pensée où trois points s'allument tour à tour (accessoire `PROP_THOUGHT` = **11**, dessiné par l'écran, `drawThought`). Retirée quand plus aucune session ne travaille.
  - **Attend** : au moins une session attend → note `wait`, animation **17**, priorité **45** (au-dessus des avions : Claude est bloqué), texte `Claude attend|<projets>` ou `Claude attend x2|<projets>`. Un **« ! » surgit d'un coup** au-dessus de sa tête avec un petit rebond, Claudy sursaute (demande de l'utilisateur : un point d'exclamation spontané ; premier essai : une main levée) ; le « ! » reste tant que la note est là (accessoire `PROP_EXCLAIM` = **12**). Le texte suit les sessions qui attendent ; retirée quand plus aucune n'attend.
  - **A fini** : `Stop` d'une session qui travaillait → note `done`, animation `joy`, `Fini !|<projet>`, 6 s, priorité 22.
  - Notes longues (`think`, `wait`) : 10 min, renouvelées toutes les 9 min.
  - Pas d'action au bouton pour l'instant (Claude Code n'offre pas de moyen simple de ramener la bonne fenêtre).
- **Conséquences** : un processus très court par événement Claude Code (beaucoup pendant les appels d'outils), en arrière-plan. Couverture limitée à Claude Code (ADR-010). Installer les hooks modifie les réglages Claude Code de l'utilisateur : à faire avec son accord.
- **Reste à faire** : vérifier que l'onglet Code de l'application déclenche bien tous ces hooks ; éventuellement une action au bouton.

## ADR-039 — Humeur « seul » quand le PC se tait

- **Statut** : Accepté, vérifié sur la carte avec le firmware 0.0.12 (2026-12-18). Les notes d'un PC muet sont masquées (pas supprimées) pour ne pas bloquer l'humeur. Remplace la première version de la branche `claude/agitated-davinci-55c22d` (2026-12-11), qui passait seulement en chill.
- **Contexte** : Sans PC (PC éteint, planté, appli fermée, Claudy sur batterie), la carte gardait la dernière humeur reçue, par exemple la surveillance. L'utilisateur trouve aussi qu'hors ligne un appui ne donne qu'un clignement, trop léger. Il veut une vraie humeur, visible, et pas de bouche : son visage habituel n'en a pas.
- **Décision — quand** : la carte le décide seule. Aucune ligne valide du PC pendant **15 s** (le cœur envoie `PING` toutes les 5 s) → Claudy est seul. Pas en sommeil (`MOOD sleep`), ni dans sa boîte (ADR-035), ni tant qu'une note est affichée. À la première ligne valide reçue, il ne l'est plus.
- **Décision — ce que montre Claudy** (maquettes validées par l'utilisateur) :
  - **Il remarque** (animation **18**, 7 s) : il regarde à gauche, à droite, sourcils inquiets ; un **« ? »** surgit au-dessus de sa tête avec le rebond du « ! » (accessoire `PROP_QUESTION` = **13**), il lève les yeux vers lui, cligne, puis baisse le regard.
  - **Résigné** (pose de base tant qu'il est seul) : regard bas, paupières lourdes, sourcils tristes, regard qui traîne ; toutes les 14 s, un coup d'œil plein d'espoir vers le haut.
  - **Le PC revient** (animation **19**) : sursaut, puis joie et un saut.
  - **Un appui quand il est seul** (animation **20**) : quelqu'un est là ! Même joie, trois petits sauts. Il vit ensuite normalement 1 min, puis, toujours sans PC, il recommence à chercher.
  - **Joie sans bouche** (variante B choisie par l'utilisateur) : **grands yeux** (+30 % en largeur et en hauteur) et **pas de sourcils**. Nouveau paramètre de pose `eyeBig` (0 à 1), envoyé au simulateur (`eb=` dans `SCR pose`).
- **Décision — test** : bouton « PC absent » du simulateur : le cœur se tait (plus de `PING` ni de commande) sans fermer le port ; « PC de retour » renvoie l'humeur et les notes.
- **Conséquences** : sur batterie, Claudy passe la plupart du temps résigné, et chaque appui le rend heureux une minute. Le mode chill (ADR-032) ne s'applique pas quand il est seul.
- **Reste à faire** : vérifier sur la carte ; éventuellement les yeux en arc « ^ ^ » (variante C) pour l'une des deux joies.

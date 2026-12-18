<p align="center">
  <img src="docs/images/hero.gif" width="240" alt="Claudy au repos : il cligne des yeux et jette un coup d'œil">
</p>

<h1 align="center">Claudy</h1>

<p align="center">
  Un petit compagnon de bureau : un visage animé sur un écran de 1,54 pouce,<br>
  branché en USB à un PC Windows, qui réagit à ce qui se passe autour de vous.
</p>

<p align="center"><b>Version 1 — prototype</b> · firmware 0.0.9 · protocole 1</p>

<p align="center">
  <img src="docs/images/boitier.jpg" width="300" alt="Claudy monté : un boîtier orange à pattes, l'écran noir et ses deux yeux ambre">
  <img src="docs/images/eclate.jpg" width="300" alt="Vue éclatée : coque, écran ST7789, carte ESP32-C3, bouton, oreilles et socle à pattes">
</p>

<p align="center"><i>Claudy monté, et sa vue éclatée : coque, écran, carte ESP32-C3, bouton et socle à pattes.</i></p>

---

## En bref

Claudy est un petit personnage en pixel art qui vit sur un écran de bureau. Il a sa
propre vie (il cligne des yeux, regarde autour de lui, s'ennuie, s'endort) et il réagit
à ce qui se passe sur le PC :

- un **avion** passe au-dessus de chez vous : il le suit des yeux et met sa casquette ;
- vous lancez une **musique** : il devient un disque qui tourne, puis garde un casque ;
- le **PC est à fond** : des flammes lui sortent de la tête ;
- **Claude Code** réfléchit : lui aussi ; Claude attend votre réponse : un « ! » surgit ;
- vous verrouillez le PC : il **surveille** ; le PC se met en veille : il **dort**.

Un **bouton** unique agit sur ce qu'il affiche : ouvrir le suivi de l'avion, passer au
morceau suivant…

**Comment c'est fait.** Une carte ESP32-C3 pilote l'écran et calcule **toutes les
animations**, à 30 images par seconde ; elle vit seule, même sans PC. Sur Windows, un
petit programme en Go (le cœur) lui envoie des ordres courts (« joue l'animation avion »,
« affiche ce texte ») par le câble USB. Chaque source d'événements est un **plugin**
séparé : on en ajoute un en déposant un dossier. **Pas de cloud ni de compte** : seul le
plugin avions interroge un service public (adsb.lol), et les titres de pages ou de
morceaux ne sont jamais journalisés.

## En action

<p align="center">
  <img src="docs/images/pilot.gif" width="240" alt="Un avion traverse l'écran, Claudy le suit des yeux puis met sa casquette de commandant">
</p>

<p align="center"><i>Un avion entre dans la zone surveillée : il traverse l'écran, Claudy le suit
des yeux, met sa casquette et affiche l'indicatif. Un appui ouvre le suivi du vol.</i></p>

## Ses humeurs

| | | |
|:---:|:---:|:---:|
| <img src="docs/images/idle.png" width="160"><br>**Au repos**<br>clignements, coups d'œil, léger flottement | <img src="docs/images/glance.png" width="160"><br>**Curieux**<br>un coup d'œil de temps en temps | <img src="docs/images/joy.png" width="160"><br>**Content**<br>réaction à un événement |
| <img src="docs/images/watch.png" width="160"><br>**Surveillance**<br>PC verrouillé : sourcils froncés, il scrute de droite à gauche | <img src="docs/images/sleep.png" width="160"><br>**Sommeil**<br>PC en veille ; un appui le réveille un instant | <img src="docs/images/chill.png" width="160"><br>**Chill**<br>après 10 min sans rien : paupières lourdes, regard qui dérive |

## Ses plugins

| | | |
|:---:|:---:|:---:|
| <img src="docs/images/plane.png" width="160"><br>**Avions** : un avion passe… | <img src="docs/images/pilot.png" width="160"><br>…casquette et indicatif ; le bouton ouvre le suivi | <img src="docs/images/incognito.png" width="160"><br>**Incognito** : clin d'œil de 20 s à l'ouverture d'une navigation privée |
| <img src="docs/images/overdrive.png" width="160"><br>**Stats PC** : le PC est à fond, Claudy s'excite | | |

- **Avions** (`connectors/planes`) : surveille une zone géographique avec les données
  publiques [adsb.lol](https://adsb.lol). Toutes altitudes, avions au sol ignorés.
  Budget de requêtes réparti sur les heures d'utilisation, pause quand le PC est
  verrouillé ou en veille.
- **Incognito** (`connectors/incognito`) : détecte une fenêtre de navigation privée
  (Chrome, Edge, Firefox). Rien ne sort du PC, les titres des pages ne sont ni gardés
  ni journalisés.
- **Stats PC** (`connectors/pcstats`) : CPU, GPU ou RAM au-dessus d'un seuil inhabituel
  pour ce PC pendant 4 s → Claudy tremble, des flammes lui sortent de la tête et il
  affiche la stat (« CPU 97 % ») pendant 60 s au plus ; si d'autres stats s'emballent,
  elles s'ajoutent une par une et il repart de plus belle. Les flammes s'éteignent
  quand la charge redescend. Le seuil
  est appris sur l'usage habituel du PC (`profile.json`), 15 min au moins entre deux
  réactions. Mesures Windows natives, rien ne sort du PC. Test : `pcstats.exe -once`.
- **Musique** (`connectors/music`) : un morceau démarre → Claudy devient un disque qui
  tourne, avec le titre et l'artiste pendant 20 s, puis garde un casque audio tant que
  la musique joue ; un appui sur son bouton passe au morceau suivant. Lu dans les contrôles multimédias de Windows (Spotify, navigateurs,
  VLC…), rien ne sort du PC.
- **Mode Gen Z** (`connectors/genz`), éteint par défaut, **Ctrl+Alt+Maj+G** pour l'allumer
  ou l'éteindre : clins d'œil de 5 s selon ce qui est tapé :
  « quoi » → **FEUR**, 15 s de frappe continue → **BOOOORING**, « 67 » tapé ou batterie
  qui passe à 67 % → Claudy fait le geste « 67 » des deux mains. Au moins 2 min entre
  deux clins d'œil. Crochet clavier global, mais seules les 4 dernières touches sont
  gardées en mémoire : rien n'est enregistré, journalisé ni envoyé (ADR-036).
- **Claude Code** (`connectors/claudecode`) : branché sur les hooks de Claude Code.
  Claude réfléchit → Claudy lève les yeux, une bulle de pensée au-dessus de la tête ;
  Claude attend une permission ou une réponse → un « ! » surgit avec le nom du projet ;
  Claude a fini → « Fini ! ». Seul le nom du dossier du projet est transmis, jamais les
  messages (ADR-045).

Les plugins sont des programmes séparés, ajoutés en déposant un dossier dans
`connectors/`. Ils parlent au cœur en JSON, une ligne par message.

## Sortie d'usine

| | |
|:---:|:---|
| <img src="docs/images/first_wake.png" width="160"><br>**Premier réveil** | Pour offrir Claudy : **Ctrl+Alt+Maj+F** (ou le bouton « Sortie d'usine » du simulateur) demande le prénom de la personne à qui on l'offre, puis le remet dans sa boîte. Il s'endort, et le reste même débranché et rebranché ailleurs, sans PC. Au premier appui sur son bouton, il se réveille d'un coup, ravi : regards partout, petits sauts, étincelles, puis « Bonjour &lt;prénom&gt; ! ». |

## Matériel

| Élément | Modèle |
|---|---|
| Carte | ESP32-C3 Super Mini (160 MHz, 4 Mo de flash, ~320 Ko de RAM) |
| Écran | LCD TFT IPS 1,54", 240 × 240, contrôleur ST7789V, SPI ([fiche](docs/hardware/DISPLAY.md)) |
| Bouton | bouton externe entre GPIO 1 et GND ; le bouton BOOT de la carte (GPIO 9) marche aussi |
| Liaison | USB-C : alimentation et port série vers le PC |
| Boîtier | coque, oreilles et socle à pattes (voir la vue éclatée en haut) |

**Câblage de l'écran** :

| Écran | GND | VCC | SCL | SDA | RES | DC | CS | BLK |
|---|---|---|---|---|---|---|---|---|
| ESP32-C3 | GND | 3V3 | GPIO 4 | GPIO 6 | GPIO 10 | GPIO 5 | GPIO 7 | non piloté |

Le firmware `c3-sim` envoie aussi l'image calculée au **simulateur d'écran** du PC, qui
la redessine à l'identique : pratique pour tester sans regarder la carte.

## Architecture

```
 PC Windows                                              ESP32-C3
┌──────────────────────────────────────────┐            ┌──────────────────────┐
│ plugins (un processus chacun)            │            │ vie au repos, humeurs│
│  avions · incognito · Gen Z · …          │            │ animations, costumes │
│        │ JSON (stdin/stdout)             │   USB      │ file de notes        │
│        ▼                                 │  série     │ bouton               │
│ cœur claudy.exe ─ routeur, humeurs du PC ├───────────►│ écran 240×240        │
│        │                                 │ texte+CRC  └──────────────────────┘
│        └─► simulateur http://127.0.0.1:8765/
└──────────────────────────────────────────┘
```

- **La carte est autonome** : sans PC, Claudy continue de vivre (repos, chill, bouton).
- **Le PC n'envoie que des ordres** : `NOTE`, `CLEAR`, `MOOD`… (voir [PROTOCOL.md](docs/PROTOCOL.md)).
- **L'état du PC** (verrouillage, veille) est détecté par le cœur et devient une humeur.

## Installer

Sur Windows 10 ou 11, sans droit administrateur :

1. Télécharger **`Claudy-Setup-vX.Y.Z.exe`** dans les [Releases](../../releases) et le lancer
   (ou le zip, puis `Installer.cmd`).
2. Répondre `O` pour brancher Claude Code.
3. Brancher la carte en USB : Claudy se réveille.

L'installateur copie Claudy dans `%LOCALAPPDATA%\Claudy`, le fait démarrer avec Windows,
et ajoute les hooks Claude Code dans `%USERPROFILE%\.claude\settings.json` (copie de
l'ancien fichier gardée à côté). Seul le nom du dossier du projet est transmis à Claudy.
Pour tout retirer : `%LOCALAPPDATA%\Claudy\Desinstaller.cmd`.

Une carte neuve se flashe depuis le navigateur, sans rien installer :
[esptool-js](https://espressif.github.io/esptool-js/), fichier `firmware\claudy-firmware-*.bin`
du zip à l'adresse `0x0`.

Les releases sont construites et publiées par GitHub Actions à chaque tag `vX.Y.Z`
([`release.yml`](.github/workflows/release.yml)). En local : `.\release\build.ps1 -Version 1.0.0`
(firmware compilé avant) produit le zip et le Setup dans `dist\`.

## Démarrer (développement)

Prérequis : [PlatformIO](https://platformio.org) pour le firmware, [Go](https://go.dev) 1.27 pour le PC.

**1. Firmware**, carte branchée en USB :

```powershell
cd firmware
pio run -e c3-sim -t upload
```

`c3-sim` envoie aussi l'image au simulateur ; `c3` est la version sans miroir.
Fermer l'app Claudy avant de téléverser : elle occupe le port série.

**2. Cœur et plugins** :

```powershell
cd host
go build -o bin/claudy.exe ./cmd/claudy
go build -o ../connectors/planes/planes.exe ./cmd/planes-connector
go build -o ../connectors/incognito/incognito.exe ./cmd/incognito-connector
go build -o ../connectors/pcstats/pcstats.exe ./cmd/pcstats-connector
go build -o ../connectors/music/music.exe ./cmd/music-connector
go build -o ../connectors/genz/genz.exe ./cmd/genz-connector
go build -o ../connectors/claudecode/claudecode.exe ./cmd/claudecode-connector
```

Pour le plugin Claude Code : `connectors\claudecode\claudecode.exe -install-hooks` (retrait :
`-uninstall-hooks`), ou copier à la main les hooks de
[`connectors/claudecode/hooks.json`](connectors/claudecode/hooks.json).

**3. Lancer**, depuis la racine du dépôt :

```powershell
.\host\bin\claudy.exe -connectors connectors
```

La carte est trouvée automatiquement. Le simulateur s'ouvre sur
<http://127.0.0.1:8765/> ; ses boutons imposent une humeur pour tester
(normal, verrouillé, en veille, chill).

**4. Régler la zone des avions** dans [`connectors/planes/config.yaml`](connectors/planes/config.yaml) :
centre (`lat`, `lon`), rayon (`radius_km`), heures d'utilisation par jour (`active_hours`).

## Documentation

| Document | Contenu |
|---|---|
| [ARCHITECTURE.md](docs/ARCHITECTURE.md) | principes et découpage du système |
| [PROTOCOL.md](docs/PROTOCOL.md) | protocole série PC ↔ carte |
| [DECISIONS.md](docs/DECISIONS.md) | toutes les décisions (ADR), avec leur raison |
| [PACK_FORMAT.md](docs/PACK_FORMAT.md) | structure des animations (poses, clés, couches) |
| [hardware/DISPLAY.md](docs/hardware/DISPLAY.md) | écran : caractéristiques, brochage, câblage proposé |
| [IDEAS.md](docs/IDEAS.md) | idées pas encore codées |

## Et ensuite

- Plugins : Grafana (alerte critique), rendez-vous Teams / calendrier.
- Animations fournies par les plugins, en plus de celles du firmware (ADR-034).
- Luminosité de l'écran pilotée (broche BLK), baissée quand Claudy dort.

Détails dans [IDEAS.md](docs/IDEAS.md).

---

<sub>Les images de ce README sont générées depuis les poses et accessoires du firmware :
`python tools/preview/render_readme.py`.</sub>

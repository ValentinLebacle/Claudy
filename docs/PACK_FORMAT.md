# Claude Companion — Format des packs

Format : **1**
Statut : **format de fichier reporté après la V1 (ADR-027).** En V1, les animations sont des tables C++ dans le firmware, plus celles que les plugins fournissent dans leur `anims.yaml` (§13, ADR-040). Les sections §4 (poses), §5 (animations, couches, clés) et §6 (humeurs) restent la référence de leur **structure**. Les sections sur le dossier source, le binaire `.cface` et `cfc` ne s'appliquent pas à la V1.

Un pack décrit l'apparence et le comportement du compagnon. Il existe sous deux formes :

- **Source** : un dossier de fichiers YAML, édité par un humain.
- **Binaire** : un fichier `.cface`, produit par le compilateur `cfc`, chargé dans l'ESP32.

Le source est la référence. Le binaire est toujours régénérable à partir du source, de façon identique.

## 1. Principes

1. **Lisible avant tout.** Un non-artiste doit pouvoir lire, modifier et comprendre un pack sans documentation annexe.
2. **Paramétrique.** Un visage est un jeu de valeurs, pas une image.
3. **Déterministe.** Le même source produit exactement le même binaire.
4. **Validé à la compilation.** Toute erreur est signalée avec le fichier et la ligne. Le firmware ne reçoit jamais un pack invalide.
5. **Petit.** Le binaire utilise des entiers compacts et des identifiants numériques, pas de texte à l'exécution.

## 2. Structure du dossier source

```
mon-pack/
  pack.yaml        identité et versions requises         (obligatoire)
  poses.yaml       poses nommées réutilisables           (obligatoire)
  anims/           une animation par fichier ou groupées (obligatoire, au moins une)
    *.yaml
  idle.yaml        animations d'idle selon l'humeur      (obligatoire)
  rules.yaml       règles de réaction, lues par le PC    (optionnel)
```

`rules.yaml` n'est **jamais** compilé dans le binaire. Il est lu par le cœur Windows. Le reste est pour l'ESP32.

## 3. `pack.yaml`

```yaml
id: claude-default          # minuscules, chiffres, tirets. Unique.
name: Claude par défaut     # libellé affichable
version: 0.1.0              # version du pack (semver)
format: 1                   # version du format de ce fichier
proto: 1                    # version du protocole USB requise
author: nom ou pseudo       # facultatif
style:                      # facultatif, valeurs par défaut entre parenthèses
  eye_shape: square         # square | round (round)
  pupils: false             # true | false (true)
```

Sans pupille (`pupils: false`), le paramètre `eyes.pupil` ne dessine pas de point : il décale le bloc de l'œil dans la direction du regard. Le regard reste donc visible.

`style` ne change pas les paramètres de pose : c'est un réglage de rendu du pack. Le pack du Claudy mini utilise `square` (ADR-017).

Le firmware refuse un pack dont `format` ou `proto` ne correspond pas à ce qu'il lit.

## 4. Pose : les paramètres du visage

Un pose décrit le visage à un instant donné. Tous les paramètres sont optionnels : un paramètre absent garde la valeur de la couche inférieure.

| Paramètre | Plage | Sens |
|---|---|---|
| `eyes.open` | 0.0 à 1.0 | 0 = fermés, 1 = grand ouverts |
| `eyes.size` | 0.5 à 1.5 | Taille relative des yeux |
| `eyes.pupil` | [-1.0, 1.0] × [-1.0, 1.0] | Position de la pupille (x, y) |
| `eyes.squint` | 0.0 à 1.0 | Paupière inférieure remontée (plissement) |
| `brows.tilt` | -1.0 à 1.0 | Inclinaison : négatif = colère, positif = tristesse ou curiosité |
| `brows.lift` | -1.0 à 1.0 | Hauteur des sourcils |
| `mouth.curve` | -1.0 à 1.0 | Négatif = triste, positif = sourire |
| `mouth.open` | 0.0 à 1.0 | Bouche fermée à ouverte |
| `mouth.width` | 0.0 à 1.0 | Largeur de la bouche |

Les valeurs sont décimales en YAML. Le compilateur les convertit en entiers sur 8 bits (quantification à 1/127 près), ce qui suffit pour un écran 80×80.

### 4.1 Poses nommées (`poses.yaml`)

```yaml
neutral:
  eyes: { open: 1.0, size: 1.0, pupil: [0.0, 0.0] }
  brows: { tilt: 0.0, lift: 0.0 }
  mouth: { curve: 0.0, open: 0.0, width: 0.4 }

joyful:
  eyes: { open: 0.7, squint: 0.4 }
  mouth: { curve: 0.8, open: 0.3 }

curious:
  eyes: { open: 1.0, size: 1.1, pupil: [0.6, -0.2] }
  brows: { tilt: 0.3, lift: 0.4 }
  mouth: { curve: 0.2, open: 0.0, width: 0.3 }
```

Une pose peut être référencée par son nom dans une animation, ou écrite en ligne.

## 5. Animation (`anims/*.yaml`)

```yaml
anims:
  - id: blink
    layer: blink             # voir §5.1
    duration: 180ms
    loop: false
    keys:
      - { t: 0ms,   eyes: { open: 1.0 } }
      - { t: 80ms,  eyes: { open: 0.0 } }
      - { t: 180ms, eyes: { open: 1.0 } }

  - id: look_around
    layer: gaze
    duration: 2000ms
    loop: false
    keys:
      - { t: 0ms,    pupil: [0.0, 0.0] }
      - { t: 400ms,  pupil: [0.8, 0.0], ease: out }
      - { t: 1200ms, pupil: [-0.8, 0.0], ease: in_out }
      - { t: 2000ms, pupil: [0.0, 0.0], ease: out }

  - id: joy
    layer: base
    duration: 1500ms
    loop: false
    keys:
      - { t: 0ms,    pose: neutral }
      - { t: 300ms,  pose: joyful, ease: out }
      - { t: 1500ms, pose: joyful }
```

### 5.1 Couches

| Couche | Rôle | Paramètres typiques |
|---|---|---|
| `base` | Humeur et expressions longues | Toute la pose |
| `gaze` | Regard | `eyes.pupil` |
| `blink` | Clignements | `eyes.open` |
| `reaction` | Réactions ponctuelles | Selon l'animation |

Chaque couche n'écrit que ses paramètres. Une animation de `gaze` ne modifie jamais la bouche.

### 5.2 Clés et interpolation

- `t` : instant de la clé, en millisecondes, depuis le début de l'animation. Doit croître strictement.
- `ease` : interpolation vers cette clé depuis la précédente. Valeurs : `linear` (défaut), `in`, `out`, `in_out`, `hold` (saut à la valeur, pas d'interpolation).
- Une clé peut contenir une `pose` nommée, ou directement des paramètres.
- Entre deux clés, l'ESP32 interpole chaque paramètre indépendamment.
- Un paramètre absent d'une clé n'est pas modifié à cette clé.

Limites :

| Élément | Limite v1 |
|---|---|
| Clés par animation | 32 |
| Durée d'une animation | 65 535 ms |
| Animations par pack | 256 |
| Poses nommées par pack | 64 |

Ces limites rendent le format compact. Elles sont à relever seulement si un vrai besoin apparaît.

## 6. Idle et humeurs (`idle.yaml`)

L'idle est ce que le visage fait quand rien ne se passe. Il est piloté par l'humeur courante.

```yaml
moods:
  neutral:
    base: neutral
    idle:                  # animations d'idle, avec poids relatifs
      - { anim: blink, weight: 10 }
      - { anim: look_around, weight: 3 }
    cycle: { min: 2000ms, max: 6000ms }   # délai entre deux choix d'idle

  sleepy:
    base: sleepy
    idle:
      - { anim: blink_slow, weight: 6 }
    cycle: { min: 3000ms, max: 8000ms }
```

- `base` : la pose de base de l'humeur (couche `base`).
- `idle` : animations choisies au hasard selon leur `weight`.
- `cycle` : délai aléatoire entre deux choix. Évite les répétitions trop rapprochées (principe 7 de la vision du projet).

Une humeur doit définir au moins une animation d'idle. Un pack sans humeur `neutral` est refusé, car c'est l'humeur de repli.

## 7. Règles de réaction (`rules.yaml`, côté PC)

```yaml
rules:
  - when: claude.thinking.start
    play: thinking
    priority: 30
    ttl: 3s
  - when: system.idle.long
    mood: sleepy
```

Actions : `play` (une animation par son `id`), `mood` (change l'humeur de base), `ignore`. Détail dans ARCHITECTURE.md §4.5.

Le compilateur vérifie que chaque `play` et chaque `mood` référence un élément existant du pack. Une référence cassée est une erreur de compilation.

## 8. Format binaire `.cface`

Ce fichier est écrit en little-endian, sans alignement particulier.

```
En-tête
  magic        4 octets   "CFP1"
  format       1 octet    1
  proto        1 octet    1
  pack_id_len  1 octet
  pack_id      n octets   ASCII
  nb_poses     2 octets
  nb_anims     2 octets
  nb_moods     1 octet
Table des poses         nb_poses × 10 octets (un octet signé par paramètre quantifié, 10 paramètres du §4)
Table des animations    nb_anims × (layer 1, durée 2, loop 1, nb_clés 1, offset 4)
Clés                    séquences de (t 2 octets, masque 2 octets, valeurs signées)
Table des humeurs       nb_moods × (pose de base, nb idle, liste pondérée)
Pied
  crc32        4 octets   sur tout ce qui précède
```

Points de conception :

- **Masque de paramètres** : chaque clé ne stocke que les paramètres qu'elle modifie. Une clé `pupil` coûte 2 octets de valeur, pas 9.
- **Identifiants numériques** : les noms (`blink`, `joy`) ne sont pas dans le binaire. Une table optionnelle de noms peut être ajoutée pour le débogage, sans être chargée à l'exécution.
- **Taille** : un pack typique de 30 animations tient en quelques kilo-octets. La limite de 256 Ko est une sécurité, à confirmer sur la carte.

## 9. Le compilateur `cfc`

Commande :

```
cfc build mon-pack/            produit mon-pack.cface
cfc check mon-pack/            valide sans produire de fichier
cfc info mon-pack.cface        affiche le résumé d'un binaire
```

Exigences :

- **Messages d'erreur précis** : fichier, ligne, nature de l'erreur. Par exemple : `anims/joy.yaml:12: clé à t=300ms non croissante (précédente: 400ms)`.
- **Déterministe** : même source, même octets. Permet de tester les packs par simple comparaison.
- **Pas de dépendance réseau** ni d'outil externe : un seul exécutable.
- **Tests** : chaque règle de validation a un test avec un source invalide attendu.

`cfc` est un composant séparé du cœur Windows. Il peut être utilisé en ligne de commande par un auteur de pack, sans installer le compagnon.

## 10. Versionnement

| Changement | Effet |
|---|---|
| Ajouter un paramètre optionnel de pose | Compatible si le firmware ignore les paramètres inconnus. Compatible ascendant seulement. |
| Ajouter une couche ou une action de règle | Nouveau `format`, firmware mis à jour. |
| Modifier la quantification ou le format binaire | Nouveau `format`. |

Règle : **un pack déclare le format qu'il utilise.** Le firmware et le cœur lisent le numéro et refusent les formats inconnus avec un message clair, jamais de lecture approximative.

## 11. Exemple complet minimal

```
packs/minimal/
  pack.yaml
  poses.yaml     → neutral
  anims/blink.yaml
  idle.yaml      → humeur neutral avec blink
```

Ce pack minimal suffit pour un premier test sur matériel : un visage qui cligne. C'est la cible du prototype graphique (étape 1 de la feuille de route).

## 12. Ce qui reste ouvert

- Valeur exacte de la quantification (1/127 ou 1/100) : à trancher au moment du compilateur, en fonction des tests visuels.
- Format de la génération de variantes (émotion × modificateur) : prévu comme extension, pas en v1.
- Mécanisme de signature des packs partagés : hors v1.

## 13. Animations fournies par un plugin (`anims.yaml`, ADR-040)

Un plugin peut apporter ses propres accessoires et animations dans un fichier `anims.yaml`, posé à côté de son `plugin.yaml`. Le cœur le valide au chargement, attribue des identifiants (64 à 79) et l'envoie à la carte (PROTOCOL.md §4.10). Le plugin les demande par leur nom dans `notify`, comme une animation intégrée.

```yaml
format: 1
props:
  - id: letter            # minuscules, chiffres, - et _ ; 24 caractères au plus
    face: false           # true : suit le flottement du visage ; false : fixe dans l'écran
    shapes:               # grille 80×80, entiers de -128 à 127
      - rect: [62, 3, 16, 11]   # rectangle plein : x, y, largeur, hauteur
      - hole: [63, 4, 14, 9]    # rectangle de la couleur du fond
      - line: [63, 4, 7, 5]     # trait de (x, y) à (x + l, y + h)
anims:
  - id: letter
    features: [eyes, mouth]     # éléments que l'animation peut montrer (ADR-019) ; yeux par défaut
    keys:                       # t en ms depuis le début, strictement croissant
      - { t: 250, eyes: { pupil: [0.9, -0.6] }, mouth: { open: 0.3 } }
      - { t: 1600, eyes: { pupil: [0, 0] }, mouth: { curve: 0.6, open: 0 } }
      - { t: 2900, mouth: { curve: 0.2 } }
    tracks:                     # accessoire visible de t0 à t1, déplacé de `from` à `to`
      - { prop: letter, t0: 0, t1: 600, from: [30, 0], to: [0, 0] }
    costume: { prop: letter, from: 600 }   # gardé tant que la note est affichée
```

Paramètres de pose acceptés (ceux que la carte dessine) :

| Paramètre | Plage | Défaut (pose neutre) |
|---|---|---|
| `eyes.open` | 0 à 1 | 1 |
| `eyes.pupil` | [-1, 1] × [-1, 1] | [0, 0] |
| `eyes.side` | -1 à 1 (ouverture ajoutée à un seul œil, >0 droit) | 0 |
| `brows.tilt` | -1 à 1 | 0 |
| `mouth.curve` | -1 à 1 | 0.2 |
| `mouth.open` | 0 à 1 | 0 |

Règles :

- Un paramètre absent d'une clé garde la valeur de la clé précédente ; la première clé part de la pose neutre. L'animation part de la pose affichée et va vers la première clé.
- Interpolation toujours douce (`in_out`), pas de couche : une animation de plugin est une réaction (§5.1), comme les animations intégrées des notes.
- Finir sur une pose proche de la pose neutre : à la fin, le visage reprend la vie au repos sans transition.
- Tout champ inconnu (`eyes.size`, `ease`, `layer`…) est une erreur : la carte ne saurait pas le jouer.
- Un nom d'animation du plugin passe avant une animation intégrée du même nom, pour ce plugin seulement.
- Limites : 4 animations et 4 accessoires par plugin, 32 clés et 8 pistes par animation, 48 formes par accessoire, 30 000 ms pour la dernière clé, la fin d'une piste et le début du costume.
- Fichier invalide : le plugin est lancé quand même, sans ses animations ; ses notes s'affichent en texte seul. L'erreur est dans le journal du cœur.

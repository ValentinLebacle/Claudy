# Claude Companion — Protocole USB série (PC ↔ ESP32)

Version du protocole : **1**
Statut : spécification de départ.

## 1. Objectif

Un protocole **texte**, une commande par ligne, avec une somme de contrôle. Choix délibéré :

- lisible dans un moniteur série pour déboguer ;
- volume faible (les événements sont rares) : le texte ne coûte rien en pratique ;
- simple à implémenter des deux côtés, sans bibliothèque lourde.

Pas de format binaire en V1 : le transfert de pack est reporté (ADR-027). Seules les animations et accessoires fournis par les plugins sont transmis, en petits blocs hexadécimaux (`DEF`, §4.10, ADR-040).

## 2. Format d'une ligne

```
<COMMANDE> <arguments…>*<CRC8>\n
```

- `*` suivi de **deux chiffres hexadécimaux** : CRC-8 (polynôme 0x07, init 0x00) calculé sur tout ce qui précède le `*`, y compris l'espace final éventuel.
- Fin de ligne `\n` (LF). Un `\r` éventuel est ignoré à la réception.
- Séparateur d'arguments : un espace.
- Longueur maximale d'une ligne : **128 octets**, somme de contrôle comprise. Une ligne plus longue est rejetée.
- Encodage : ASCII uniquement.

Exemple :

```
CLEAR ref=42*B7
```

## 3. Réponses

Toute commande reçue reçoit une réponse de l'un de ces trois types :

| Réponse | Signification |
|---|---|
| `OK <commande>` | Commande acceptée et exécutée |
| `ERR <code> [détail]` | Commande refusée. `code` est un mot court (voir §7). |
| `STATUS …` | Information envoyée par l'ESP32 de sa propre initiative (état, pong) |
| `INPUT …` | Action physique sur la carte, envoyée de sa propre initiative (§4.8). Le PC n'y répond pas. |

Les réponses suivent le même format de ligne et portent elles aussi un CRC.

## 4. Commandes

### 4.1 Poignée de main

Envoyée par le PC au démarrage et après toute reconnexion USB.

```
HELLO proto=1
```

Réponse de l'ESP32 :

```
HELLO fw=0.1.0 proto=1 pack=<version-des-animations> state=<ETAT>
```

En V1, `pack` désigne la version du jeu d'animations intégré au firmware (ADR-027).

Si `proto` ne correspond pas, l'ESP32 répond `ERR PROTO <version-attendue>` et n'accepte aucune autre commande. Le PC affiche alors un message clair et ne ré-essaie pas en boucle.

### 4.2 Notification (ADR-026)

Une notification est **une seule unité** : animation facultative, texte facultatif, priorité, durée, et un indicateur « action disponible ». Elle remplace les anciennes commandes `EVT` et `SAY`, jamais implémentées.

```
NOTE ref=<n> prio=<p> ttl=<s> anim=<id> act=<0|1> text=<texte>
```

| Argument | Valeur | Rôle |
|---|---|---|
| `ref` | 1 à 65535 | Référence attribuée par le cœur. Renvoyée par la carte lors d'un appui sur le bouton. |
| `prio` | 0 à 99 | Priorité, échelle d'ARCHITECTURE.md §3.3 (ADR-009). |
| `ttl` | 1 à 600 secondes | Durée d'affichage. Au-delà, la notification disparaît. |
| `anim` | identifiant, ou `0` | Animation à jouer : intégrée (1 à 63) ou fournie par un plugin (64 à 79, §4.10). `0` = pas d'animation. |
| `act` | `0` ou `1` | `1` : un appui sur le bouton a un effet. La carte affiche alors un petit indicateur. |
| `text` | **toujours en dernier**, le reste de la ligne | ASCII imprimable (32 à 126), 40 caractères au plus, `\|` pour un retour à la ligne (2 lignes au plus). Vide = pas de texte : ni texte ni trait de séparation, seulement l'animation et son costume (ADR-033), sauf si la note est actionnable (le triangle « appuyez » reste). |

- La notification entière suit les règles de priorité et la file à un élément (ADR-009) : l'animation et le texte sont toujours affichés ensemble.
- Réponse : `OK NOTE`, ou `ERR UNKNOWN_ANIM <id>`, `ERR TEXT_TOO_LONG`, `ERR BAD_FORMAT`.
- Une animation inconnue n'empêche pas l'affichage du texte : la carte répond l'erreur et affiche quand même le texte.

Exemple : `NOTE ref=42 prio=60 ttl=20 anim=7 act=1 text=AFR1234|A320*…`

#### Retrait d'une notification : `CLEAR`

```
CLEAR ref=<n>
```

Retire la notification si elle est affichée ou en attente. Réponse : toujours `OK CLEAR`, même si la référence est inconnue ou déjà expirée (commande idempotente).

Usage : l'avion sort de la zone, l'alerte Grafana passe à `resolved`.

### 4.3 Changement d'humeur

```
MOOD <nom>
```

Change l'humeur de base (couche `base`). Les noms d'humeur sont ceux du firmware, listés dans `schema/registry.yaml` (ADR-027). Réponse : `OK MOOD` ou `ERR UNKNOWN_MOOD <nom>`.

Humeurs de la V1 (ADR-029), envoyées par le cœur selon l'état du PC :

| Humeur | État du PC | Visage |
|---|---|---|
| `normal` | Session ouverte | Vie au repos (ADR-028) |
| `watch` | Session verrouillée | Sourcils froncés, yeux plissés, regard qui balaie de droite à gauche |
| `sleep` | Mise en veille | Séquence de sommeil ; `normal` ou `watch` le réveille avec la séquence de démarrage |
| `chill` | Tests (bouton « Chill » du simulateur) | Humeur normale en mode chill tout de suite, sans attendre les 10 min (ADR-032). Un appui ou une autre humeur l'en sort ; une note l'interrompt le temps de son affichage |

- Le changement se fait en fondu (600 ms). Le cœur renvoie l'humeur après chaque reconnexion.
- Les notes respectent l'humeur (ADR-031) : en `watch`, seules les priorités 60 et plus s'affichent ; en `sleep`, 90 et plus. Les autres restent en file, invisibles, et réapparaissent au retour à `normal` si elles n'ont pas expiré. `NOTE` répond `OK NOTE` dans tous les cas.
- Endormi, un appui sur le bouton le réveille doucement : il observe à gauche et à droite, puis se rendort (environ 11,5 s). La carte envoie `INPUT btn=1 ref=0` sans consommer de notification. Endormi, une note n'ouvre pas les yeux : seul son texte apparaît.

### 4.4 Battement de cœur

Le PC envoie `PING` toutes les **5 secondes** quand il est connecté. L'ESP32 répond `STATUS pong state=<ETAT> defs=<n>`.

`defs` est le nombre de définitions de plugins en mémoire (§4.10). S'il ne correspond plus à ce que la carte a accepté (carte redémarrée sans coupure USB), le PC refait tout l'envoi de connexion (§5).

Si l'ESP32 ne reçoit aucun `PING` pendant **15 secondes**, il passe en état DISCONNECTED (ARCHITECTURE.md §3.2). Il ne répond à rien et ne change pas d'apparence brutale.

Le PC n'envoie pas de `PING` plus souvent que nécessaire : c'est la seule activité régulière du lien.

### 4.5 Téléversement de pack — reporté après la V1 (ADR-027)

En V1, les animations sont intégrées au firmware : cette commande n'est pas implémentée, et la carte répond `ERR UNKNOWN_CMD`. La description ci-dessous est conservée pour une version ultérieure.

Un pack est transféré en trois temps. Le transfert est **atomique** : le nouveau pack n'est activé qu'après vérification complète.

```
PACK BEGIN <id-pack> <taille-octets> <crc32-hex>
PACK DATA <numéro-de-bloc> <base64>
PACK END
```

- `BEGIN` : l'ESP32 prépare un fichier temporaire et répond `OK PACK BEGIN` ou `ERR PACK_TOO_LARGE`.
- `DATA` : chaque bloc contient **48 octets** de données avant encodage base64, soit 64 caractères. Numéros de bloc à partir de 0, dans l'ordre. Un bloc hors ordre ou manquant produit `ERR PACK_SEQ <attendu>`. Le PC renvoie alors le bloc demandé.
- `END` : l'ESP32 vérifie la taille et le CRC32. Si tout est bon, il écrit le pack définitivement, l'active et répond `OK PACK END`. Sinon `ERR PACK_CRC`, et l'ancien pack reste actif.

Un `PACK BEGIN` en cours est annulé par un nouveau `PACK BEGIN`.

### 4.6 Commande d'état

```
STATUS
```

Réponse : `STATUS fw=… proto=1 pack=… state=… uptime=<secondes>`. Utile pour le diagnostic.

### 4.7 Texte affiché — fusionné dans `NOTE` (ADR-026)

La commande `SAY` n'existe plus : le texte est l'argument `text` de `NOTE` (§4.2). Le rendu ne change pas : un bandeau en bas de l'écran, qui ne bloque jamais l'animation du visage.

### 4.8 Entrées physiques (ADR-023)

Envoyé par l'ESP32 de sa propre initiative :

```
INPUT btn=<n> ref=<r>
```

- `btn` : numéro du bouton, à partir de 1. La V1 n'a qu'un bouton : `btn=1`.
- `ref` : référence de la notification **affichée** avec `act=1` au moment de l'appui (ADR-026), ou `0` s'il n'y en a pas.
- Un appui (après anti-rebond) produit une ligne. Un type d'appui (long, double) pourra être ajouté plus tard en argument optionnel.
- Après un appui avec `ref` non nulle, la carte retire la notification (elle est considérée comme lue).

Le PC ne répond pas. Avec une référence connue, le cœur transmet l'action au seul connecteur qui a créé la notification. Avec `ref=0`, il émet l'événement générique `device.button.press`. Un PC qui ne connaît pas `INPUT` ignore la ligne.

### 4.9 Miroir d'écran (build `c3-sim` uniquement)

Le firmware compilé avec `SCREEN_MIRROR` (environnement PlatformIO `c3-sim`) décrit ce qu'afficherait l'écran, pour le simulateur PC :

```
SCR pose st=<SLEEP|WAKE|IDLE> md=<normal|watch|sleep> rx=<0|1> ft=<masque> eo=<f> px=<f> py=<f> bt=<f> mc=<f> mo=<f> oy=<f> es=<f>
SCR note ref=<n> prio=<p> act=<0|1> anim=<id> text=<texte>
SCR note ref=0
SCR props <id>@<x>,<y> ...
SCR shape <id> face=<0|1> <type>,<x>,<y>,<l>,<h> ...
```

- `props` : accessoires visibles (ADR-030), au rythme des poses, et une fois vide quand ils disparaissent. `x`, `y` : décalage en pixels de la grille 80×80.
- `shape` : description d'un accessoire, envoyée à sa première apparition puis toutes les 5 s. `face=1` : il suit le flottement du visage. Types : 1 rectangle plein, 2 rectangle de la couleur du fond, 3 trait de (x, y) à (x + l, y + h).

- `pose` : 30 fois par seconde. `md` : humeur (§4.3). `rx=1` quand une réaction est en cours. `ft` : éléments à dessiner, choisis par la carte (1 yeux, 2 sourcils, 4 bouche ; ADR-019). `es` est l'asymétrie des yeux (ouverture ajoutée à un seul œil, >0 droit, <0 gauche ; ADR-029). `oy` est le flottement vertical de tout le visage, en pixels de la grille 80×80 (ADR-028). `cl` est le niveau du mode chill, de 0 à 1 (ADR-032). Les autres champs sont la pose (eyeOpen, pupilX, pupilY, browTilt, mouthCurve, mouthOpen), clignements et coups d'œil compris.
- `note` : à chaque changement, et une fois par seconde. `ref=0` : aucune note affichée.
- Le PC ne répond pas. Le cœur les transmet à la page `http://127.0.0.1:8765/` (option `-sim`) et ne les traite pas autrement.
- Ces lignes n'existent pas dans le build normal : c'est un outil de développement, en attendant l'écran (environ 2,7 Ko/s).

### 4.10 Définitions fournies par les plugins (ADR-040)

Un plugin peut apporter ses animations et accessoires ([PACK_FORMAT.md](PACK_FORMAT.md) §13). Le PC les transmet à la carte, qui les garde en mémoire vive et les joue comme les siennes.

```
DEF RESET
DEF BEGIN <anim|prop> <id> <taille> <crc32>
DEF DATA <n> <hex>
DEF END
```

- `RESET` : efface toutes les définitions. Envoyé au début de chaque connexion.
- `BEGIN` : annonce une définition. `id` de 64 à 79 (plage réservée aux plugins, pour les animations comme pour les accessoires). `taille` : 1 à 512 octets. `crc32` : 8 chiffres hexadécimaux, CRC-32 IEEE (celui de zlib) de la définition binaire. Un `BEGIN` annule une définition en cours.
- `DATA` : blocs de **48 octets** au plus, en hexadécimal (96 caractères), numérotés à partir de 0, dans l'ordre. La ligne la plus longue fait 111 octets.
- `END` : la carte vérifie taille et CRC-32, décode et revalide la définition, puis l'active.
- Chaque ligne reçoit `OK DEF` ou une erreur. Le PC attend la réponse avant d'envoyer la ligne suivante (1 s au plus).
- Un identifiant déjà défini est refusé : pour changer une définition, on efface tout et on renvoie tout.
- Les accessoires sont envoyés avant les animations qui les utilisent.

Erreurs : `ERR DEF_ID` (identifiant hors plage ou déjà pris), `ERR DEF_TOO_LARGE`, `ERR DEF_SEQ <attendu>` (bloc hors ordre, ou pas de `BEGIN`), `ERR DEF_CRC` (taille ou CRC faux), `ERR DEF_BAD` (contenu invalide : nombres, temps, accessoire inconnu), `ERR DEF_FULL` (réserve de la carte pleine), `ERR BAD_FORMAT`.

Définitions binaires (little-endian ; valeurs de pose quantifiées : `round(v × 127)`, octet signé) :

```
Accessoire  face u8 (1 = suit le visage), n u8 (1 à 48),
            n × (type u8 (1 rect, 2 trou, 3 trait), x i8, y i8, l i8, h i8)
Animation   ft u8 (1 yeux | 2 sourcils | 4 bouche), costume u8 (0 = aucun), costume_ms u16,
            nk u8 (1 à 32), np u8 (0 à 8),
            nk × (t u16, eyeOpen i8, pupilX i8, pupilY i8, browTilt i8, mouthCurve i8, mouthOpen i8, eyeSide i8),
            np × (accessoire u8, t0 u16, t1 u16, x0 i8, y0 i8, x1 i8, y1 i8)
```

Règles vérifiées par la carte : taille exacte, `t` strictement croissant et ≤ 30 000 ms, `t0 < t1 ≤ 30 000`, `costume_ms ≤ 30 000`, accessoires référencés existants, types de forme connus. Une animation absente ou refusée ne bloque rien : la `NOTE` qui la demande s'affiche en texte seul (`ERR UNKNOWN_ANIM`).

Réserve de la carte : 16 animations, 16 accessoires, 192 clés, 64 pistes, 384 formes au total (environ 10 Ko de RAM).

## 5. Ordre des opérations côté PC

1. Ouvrir le port série. Laisser à la carte le temps de démarrer après l'ouverture du port (court délai, ou attente d'une ligne `HELLO` non sollicitée de sa part).
2. Envoyer `HELLO proto=1`. Attendre la réponse, avec délai maximal de 2 secondes.
3. Si la réponse est correcte : définitions des plugins (`DEF`, §4.10), puis humeur et notes en cours, puis boucle normale (événements, `PING` toutes les 5 s).
4. Si la réponse est une erreur ou absente : fermer le port, signaler, réessayer avec un délai croissant (2 s, 4 s, 8 s, plafonné à 30 s).
5. Une erreur d'écriture ou de lecture ferme le port et relance l'étape 1.

## 6. Débit et limites

| Élément | Valeur | Raison |
|---|---|---|
| Ligne maximale | 128 octets | Tampon réception de 512 octets, marge confortable |
| `NOTE` la plus longue | ~95 octets avec 40 caractères de texte | Tient dans la limite de 128 octets |
| Fréquence `PING` | 5 s | Suffisant pour détecter une perte en 15 s |

## 7. Codes d'erreur

| Code | Signification |
|---|---|
| `PROTO <v>` | Version de protocole non supportée. `<v>` est la version attendue. |
| `BAD_CRC` | La somme de contrôle ne correspond pas. La ligne est ignorée. |
| `BAD_FORMAT` | Ligne mal formée ou trop longue. |
| `UNKNOWN_CMD` | Commande inconnue. |
| `UNKNOWN_ANIM <id>` | Animation absente du firmware. Le texte de la `NOTE` est quand même affiché. |
| `UNKNOWN_MOOD <nom>` | Humeur absente du firmware. |
| `BUSY` | Une opération longue est en cours. |
| `TEXT_TOO_LONG` | Texte de `NOTE` au-delà de 40 caractères ou de 2 lignes. |
| `DEF_ID`, `DEF_TOO_LARGE`, `DEF_SEQ <n>`, `DEF_CRC`, `DEF_BAD`, `DEF_FULL` | Définitions de plugins (§4.10). |
| `PACK_TOO_LARGE`, `PACK_SEQ`, `PACK_CRC` | Réservés pour le téléversement de pack, reporté (ADR-027). |

Règle : **une erreur n'arrête jamais l'animation.** Le visage continue de vivre quoi qu'il arrive sur le lien.

## 8. Compatibilité

- Ajouter une commande ou un code d'erreur est compatible.
- Ajouter un argument optionnel en fin de ligne est compatible : l'ancien firmware l'ignore.
- Changer la signification d'un argument, ou le rendre obligatoire, impose un nouveau numéro de protocole.
- Le numéro de protocole est vérifié à chaque `HELLO`. Pas d'accord implicite.

## 9. Exemple de session

```
PC  → HELLO proto=1*1B
ESP → HELLO fw=0.1.0 proto=1 pack=claude-default state=IDLE*…
PC  → PING*…
ESP → STATUS pong state=IDLE*…
PC  → NOTE ref=42 prio=60 ttl=20 anim=7 act=1 text=AFR1234|A320*…
ESP → OK NOTE*…
          (l'utilisateur appuie sur le bouton de Claudy)
ESP → INPUT btn=1 ref=42*…
          (le cœur transmet l'action au connecteur « avions », qui ouvre la page de suivi)
PC  → CLEAR ref=42*…
ESP → OK CLEAR*…
```

Les sommes `*…` sont à calculer par l'implémentation : les valeurs ci-dessus sont illustratives.

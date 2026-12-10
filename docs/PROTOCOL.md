# Claude Companion — Protocole USB série (PC ↔ ESP32)

Version du protocole : **1**
Statut : spécification de départ.

## 1. Objectif

Un protocole **texte**, une commande par ligne, avec une somme de contrôle. Choix délibéré :

- lisible dans un moniteur série pour déboguer ;
- volume faible (les événements sont rares) : le texte ne coûte rien en pratique ;
- simple à implémenter des deux côtés, sans bibliothèque lourde.

Le format binaire n'est envisagé que pour le transfert de pack, et seulement si le texte se révèle trop lent (voir §6).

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
EVT 12 2*A3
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
HELLO fw=0.1.0 proto=1 pack=<id-pack-actif> state=<ETAT>
```

Si `proto` ne correspond pas, l'ESP32 répond `ERR PROTO <version-attendue>` et n'accepte aucune autre commande. Le PC affiche alors un message clair et ne ré-essaie pas en boucle.

### 4.2 Événements

```
EVT <id> [arg]
```

- `<id>` : identifiant numérique de l'événement, généré depuis `schema/events.yaml`.
- `[arg]` : entier optionnel de 0 à 255, par exemple un niveau d'urgence. Facultatif.

L'ESP32 applique les règles de priorité décrites dans ARCHITECTURE.md §3.3. Il répond `OK EVT` ou `ERR UNKNOWN_EVENT <id>`.

Les identifiants numériques sont attribués dans l'ordre de `schema/events.yaml`. Ils ne doivent jamais être réutilisés après suppression : un identifiant retiré reste réservé.

### 4.3 Changement d'humeur

```
MOOD <nom>
```

Change l'humeur de base (couche `base`). Les noms d'humeur sont définis par le pack actif. Réponse : `OK MOOD` ou `ERR UNKNOWN_MOOD <nom>`.

### 4.4 Battement de cœur

Le PC envoie `PING` toutes les **5 secondes** quand il est connecté. L'ESP32 répond `STATUS pong state=<ETAT>`.

Si l'ESP32 ne reçoit aucun `PING` pendant **15 secondes**, il passe en état DISCONNECTED (ARCHITECTURE.md §3.2). Il ne répond à rien et ne change pas d'apparence brutale.

Le PC n'envoie pas de `PING` plus souvent que nécessaire : c'est la seule activité régulière du lien.

### 4.5 Téléversement de pack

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

### 4.7 Texte affiché (ADR-022)

```
SAY <ttl-s> <prio> <texte>
```

- `<ttl-s>` : durée d'affichage en secondes, de 1 à 60.
- `<prio>` : priorité, sur l'échelle de ARCHITECTURE.md §3.3. Un texte de priorité inférieure ou égale à celui affiché attend dans la file à un élément.
- `<texte>` : tout le reste de la ligne. ASCII imprimable (32 à 126), **40 caractères au plus**. `|` force un retour à la ligne, 2 lignes au plus.
- Réponse : `OK SAY`, `ERR TEXT_TOO_LONG` ou `ERR BAD_FORMAT`.

Exemple : `SAY 20 60 AFR1234|A320 F-GKXA*…`

Le texte s'affiche dans un bandeau en bas de l'écran et ne bloque jamais l'animation du visage. Un firmware sans cette commande répond `ERR UNKNOWN_CMD` : le PC continue sans texte.

### 4.8 Entrées physiques (ADR-023)

Envoyé par l'ESP32 de sa propre initiative :

```
INPUT btn=<n>
```

- `btn` : numéro du bouton, à partir de 1. La V1 n'a qu'un bouton : `btn=1`.
- Un appui (après anti-rebond) produit une ligne. Un type d'appui (long, double) pourra être ajouté plus tard en argument optionnel.

Le PC ne répond pas. Le cœur le traduit en événement `device.button.press`. Un PC qui ne connaît pas `INPUT` ignore la ligne.

## 5. Ordre des opérations côté PC

1. Ouvrir le port série. Laisser à la carte le temps de démarrer après l'ouverture du port (court délai, ou attente d'une ligne `HELLO` non sollicitée de sa part).
2. Envoyer `HELLO proto=1`. Attendre la réponse, avec délai maximal de 2 secondes.
3. Si la réponse est correcte : boucle normale (événements, `PING` toutes les 5 s).
4. Si la réponse est une erreur ou absente : fermer le port, signaler, réessayer avec un délai croissant (2 s, 4 s, 8 s, plafonné à 30 s).
5. Une erreur d'écriture ou de lecture ferme le port et relance l'étape 1.

## 6. Débit et limites

| Élément | Valeur | Raison |
|---|---|---|
| Ligne maximale | 128 octets | Tampon réception de 512 octets, marge confortable |
| Bloc de pack | 48 octets, 64 caractères encodés | Un bloc tient en une ligne, réception sans tampon intermédiaire complexe |
| Pack de 256 Ko | ~5 500 lignes `DATA` | À mesurer ; le transfert doit rester sous une minute |
| Fréquence `PING` | 5 s | Suffisant pour détecter une perte en 15 s |

Si le transfert de pack est trop lent en pratique, le passage au binaire est prévu comme **protocole 2**, sans changer le reste.

## 7. Codes d'erreur

| Code | Signification |
|---|---|
| `PROTO <v>` | Version de protocole non supportée. `<v>` est la version attendue. |
| `BAD_CRC` | La somme de contrôle ne correspond pas. La ligne est ignorée. |
| `BAD_FORMAT` | Ligne mal formée ou trop longue. |
| `UNKNOWN_CMD` | Commande inconnue. |
| `UNKNOWN_EVENT <id>` | Identifiant d'événement absent du firmware. |
| `UNKNOWN_MOOD <nom>` | Humeur absente du pack actif. |
| `PACK_TOO_LARGE` | Le pack dépasse la place disponible. |
| `PACK_SEQ <attendu>` | Bloc reçu hors ordre. |
| `PACK_CRC` | Pack corrompu. L'ancien pack reste actif. |
| `BUSY` | Une opération longue est en cours. |
| `TEXT_TOO_LONG` | Texte de `SAY` au-delà de 40 caractères ou de 2 lignes. |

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
PC  → EVT 12 2*A3
ESP → OK EVT*…
PC  → EVT 99 0*…
ESP → ERR UNKNOWN_EVENT 99*…
```

Les sommes `*…` sont à calculer par l'implémentation : les valeurs ci-dessus sont illustratives.

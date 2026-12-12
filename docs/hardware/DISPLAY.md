# Écran de Claudy — LCD TFT IPS 1,54 pouce, 240×240, ST7789V, SPI

Source : fiche produit et schémas fournis par l'utilisateur. Les valeurs marquées « à mesurer » ne sont pas vérifiées sur le module réel.

## 1. Caractéristiques

| Élément | Valeur |
|---|---|
| Diagonale | 1,54 pouce (3,91 cm) |
| Technologie | LCD TFT IPS, grand angle de vision |
| Résolution | 240 × 240 pixels, RGB |
| Contrôleur | ST7789 (ST7789V) |
| Interface | SPI 4 fils, **écriture seule** (pas de broche MISO) |
| Alimentation et logique | 3,3 V |
| Luminosité annoncée | 400 cd/m² (nits) |
| Rétroéclairage | Piloté par la broche BLK, via un transistor sur le module (U2) |
| Température de fonctionnement | −20 °C à 70 °C |
| Connecteur | 8 broches au pas de 2,54 mm |

## 2. Brochage (face avant, de gauche à droite)

| N° | Broche | Rôle | Remarque |
|---|---|---|---|
| 1 | GND | Masse | Pastille carrée |
| 2 | VCC | Alimentation 3,3 V | Ne pas brancher en 5 V |
| 3 | SCL | Horloge SPI (SCK) | Malgré le nom, ce n'est pas de l'I2C |
| 4 | SDA | Données SPI (MOSI) | Idem |
| 5 | RES | Réinitialisation du contrôleur | Active à l'état bas |
| 6 | DC | Sélection données / commande | |
| 7 | CS | Sélection de puce | Active à l'état bas |
| 8 | BLK | Contrôle du rétroéclairage | Peut recevoir une PWM pour régler la luminosité |

Attention : la sérigraphie **au dos** du module comporte des erreurs (« GNR », « REA », broches répétées). Se fier à la face avant et au tableau ci-dessus.

## 3. Dimensions (d'après le plan, en mm)

| Élément | Valeur |
|---|---|
| Circuit imprimé | 32 × 43,7 |
| Zone active de l'affichage | 27,72 × 27,72 |
| Polariseur | 29,72 × 30,12 |
| Rétroéclairage | 31,52 × 31,07 |
| Entraxe des 8 broches (1re à 8e) | 17,85, soit un pas de 2,54 |
| Trous de fixation | 4, rayon 1,77 (diamètre ≈ 3,5) |
| Épaisseur du circuit imprimé | ≈ 1,5 (à mesurer) |

Utile pour le futur boîtier : une ouverture de 28 × 28 mm laisse voir toute la zone active.

## 4. Conséquences pour Claudy

- **Échelle** : 240 px sur 27,72 mm, soit environ 0,115 mm par pixel. Un pixel de la grille 80×80 (ADR-003) fait 3 px réels, soit environ 0,35 mm. Un caractère de la police 4×6 agrandie ×3 (ADR-022) mesure environ 1,4 × 2,1 mm.
- **Couleurs** : le ST7789 accepte le RGB565 (16 bits). Les palettes ambre et orange (ADR-018) sont représentables directement.
- **Écriture seule** : pas de lecture de l'écran possible. Le firmware garde sa propre image en mémoire pour redessiner les zones modifiées.
- **Rétroéclairage** : BLK sur une broche PWM permet de baisser la luminosité quand Claudy dort ou que le PC est en veille.

## 5. Câblage proposé sur l'ESP32-C3 Super Mini (à valider)

Proposition, à vérifier sur la sérigraphie de la carte avant soudure. Elle évite les broches de démarrage (GPIO2, GPIO8, GPIO9) et USB (GPIO18, GPIO19).

| Écran | ESP32-C3 | Pourquoi |
|---|---|---|
| GND | GND | |
| VCC | 3V3 | |
| SCL | GPIO4 | Horloge SPI par défaut du framework Arduino sur ESP32-C3 (à vérifier) |
| SDA | GPIO6 | Données SPI par défaut (à vérifier) |
| CS | GPIO7 | Sélection de puce par défaut (à vérifier) |
| DC | GPIO5 | Libre : MISO n'est pas utilisé par cet écran |
| RES | GPIO10 | Libre |
| BLK | GPIO3 | Libre, PWM pour la luminosité |
| Bouton (ADR-023) | GPIO1 et GND | Libre ; le bouton BOOT (GPIO9) sert au test en attendant |

Les broches SPI par défaut du framework Arduino sur ESP32-C3 sont bien SCK = GPIO4, MOSI = GPIO6, MISO = GPIO5, SS = GPIO7. Le pilote n'utilise pas MISO, ce qui laisse GPIO5 libre pour DC.

Le pilote ([firmware/src/display.h](../../firmware/src/display.h)) est réglé par défaut pour ce câblage, sans BLK : le rétroéclairage reste à fond tant que BLK n'est pas relié. Pour piloter BLK, ajouter `-DLCD_BLK=3` dans `platformio.ini`.

**CS et RES ne doivent jamais rester en l'air.** Une broche flottante capte le bruit : l'écran se désélectionne ou se réinitialise au hasard. Symptômes observés au premier montage : une seule image affichée puis figée, ou écran noir. Si l'on veut économiser ces deux fils, CS va à GND (SPI en mode 3, `-DLCD_CS=-1 -DLCD_SPI_MODE=SPI_MODE3`) et RES à 3.3 (`-DLCD_RST=-1`). Ce montage reste fragile : un seul front parasite décale l'écran jusqu'à la prochaine coupure d'alimentation.

## 6. À mesurer sur le module réel

- Vitesse SPI maximale stable (pour la cadence d'affichage, ARCHITECTURE.md §3.5).
- Décalage éventuel de la zone d'affichage (certains modules ST7789 240×240 ont un décalage de lignes selon la rotation).
- Consommation avec le rétroéclairage au maximum et au minimum.

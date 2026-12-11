// Package proto implémente le format de ligne du protocole USB (docs/PROTOCOL.md §2).
package proto

import (
	"fmt"
	"strconv"
	"strings"
)

// MaxText est la longueur maximale du texte d'une NOTE (PROTOCOL.md §4.2).
const MaxText = 40

// CRC8 calcule le CRC-8 (polynôme 0x07, init 0x00).
func CRC8(b []byte) byte {
	var c byte
	for _, x := range b {
		c ^= x
		for i := 0; i < 8; i++ {
			if c&0x80 != 0 {
				c = c<<1 ^ 0x07
			} else {
				c <<= 1
			}
		}
	}
	return c
}

// Frame renvoie la ligne à envoyer : "<payload>*<CRC8 hex>\n".
func Frame(payload string) []byte {
	return []byte(fmt.Sprintf("%s*%02X\n", payload, CRC8([]byte(payload))))
}

// Parse vérifie une ligne reçue (sans '\n') et renvoie son contenu sans la somme.
func Parse(line string) (string, error) {
	line = strings.TrimRight(line, "\r")
	i := strings.LastIndexByte(line, '*')
	if i < 1 || len(line)-i != 3 {
		return "", fmt.Errorf("ligne mal formée : %q", line)
	}
	want, err := strconv.ParseUint(line[i+1:], 16, 8)
	if err != nil {
		return "", fmt.Errorf("somme illisible : %q", line)
	}
	payload := line[:i]
	if CRC8([]byte(payload)) != byte(want) {
		return "", fmt.Errorf("CRC invalide : %q", line)
	}
	return payload, nil
}

var accents = map[rune]string{
	'à': "a", 'â': "a", 'ä': "a", 'á': "a", 'é': "e", 'è': "e", 'ê': "e", 'ë': "e",
	'î': "i", 'ï': "i", 'í': "i", 'ô': "o", 'ö': "o", 'ó': "o", 'ù': "u", 'û': "u",
	'ü': "u", 'ú': "u", 'ç': "c", 'ñ': "n", 'À': "A", 'Â': "A", 'É': "E", 'È': "E",
	'Ê': "E", 'Î': "I", 'Ô': "O", 'Ù': "U", 'Û': "U", 'Ç': "C", 'œ': "oe", 'Œ': "OE",
}

// CleanText rend un texte acceptable par la carte : ASCII imprimable, accents retirés,
// une seule coupure de ligne '|', 40 caractères au plus.
func CleanText(s string) string {
	var b strings.Builder
	bars := 0
	for _, r := range s {
		switch {
		case r == '|':
			if bars == 0 {
				b.WriteRune(r)
			}
			bars++
		case r >= 32 && r <= 126:
			b.WriteRune(r)
		default:
			if a, ok := accents[r]; ok {
				b.WriteString(a)
			}
		}
	}
	out := b.String()
	if len(out) > MaxText {
		out = out[:MaxText]
	}
	return out
}

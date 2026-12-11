package defs

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"hash/crc32"
	"testing"
)

func TestDemoFile(t *testing.T) {
	f, err := Load("../../../connectors/demo")
	if err != nil || f == nil {
		t.Fatalf("anims.yaml du demo : %v", err)
	}
	na, np := FirstID, FirstID
	defs, names, err := f.Encode(&na, &np)
	if err != nil {
		t.Fatal(err)
	}
	if len(defs) != 2 || defs[0].Kind != "prop" || defs[1].Kind != "anim" || names["letter"] != 64 || na != 65 || np != 65 {
		t.Fatalf("attribution inattendue : %+v %v", defs, names)
	}
	// Accessoire : face=0, 4 formes de 5 octets.
	if p := defs[0].Blob; len(p) != 2+4*5 || p[0] != 0 || p[1] != 4 || p[2] != 1 || p[3] != 62 || p[17] != 3 || int8(p[20]) != -6 {
		t.Fatalf("accessoire mal encodé : %v", p)
	}
	a := defs[1].Blob
	if len(a) != 6+5*9+9 {
		t.Fatalf("taille de l'animation : %d", len(a))
	}
	// En-tête : yeux|bouche, costume 64 à 600 ms, 5 clés, 1 piste.
	if !bytes.Equal(a[:6], []byte{5, 64, 0x58, 0x02, 5, 1}) {
		t.Fatalf("en-tête : %v", a[:6])
	}
	// Clé 2 (t=1200, vide) : reprend la clé 1 ; eyeOpen et mouthCurve viennent de la pose neutre.
	k1, k2 := a[6:15], a[15:24]
	if !bytes.Equal(k1[2:], k2[2:]) || k2[0] != 0xB0 || k2[1] != 0x04 {
		t.Fatalf("héritage des paramètres : %v %v", k1, k2)
	}
	if k1[2] != 127 || int8(k1[3]) != 114 || int8(k1[4]) != -76 || k1[6] != 25 || k1[7] != 38 {
		t.Fatalf("quantification : %v", k1)
	}
	// Piste : accessoire 64, 0 → 600 ms, (30, 0) → (0, 0).
	if tr := a[51:]; !bytes.Equal(tr, []byte{64, 0, 0, 0x58, 0x02, 30, 0, 0, 0}) {
		t.Fatalf("piste : %v", tr)
	}
}

func TestLines(t *testing.T) {
	blob := make([]byte, 100)
	for i := range blob {
		blob[i] = byte(i)
	}
	l := Lines(Def{Kind: "anim", ID: 70, Blob: blob})
	if len(l) != 5 || l[0] != fmt.Sprintf("DEF BEGIN anim 70 100 %08X", crc32.ChecksumIEEE(blob)) {
		t.Fatalf("BEGIN : %q", l[0])
	}
	if l[1] != "DEF DATA 0 "+hex.EncodeToString(blob[:48]) || l[3] != "DEF DATA 2 "+hex.EncodeToString(blob[96:]) || l[4] != "DEF END" {
		t.Fatalf("blocs : %q", l)
	}
	for _, s := range l {
		if len(s)+3 > 128 { // + "*XX" ; la carte limite la ligne à 128 octets
			t.Fatalf("ligne trop longue : %d", len(s))
		}
	}
}

func TestInvalid(t *testing.T) {
	ok := "format: 1\nprops: [{id: p, shapes: [{rect: [0, 0, 1, 1]}]}]\nanims: [{id: a, keys: [{t: 100}]}]\n"
	if _, err := Parse([]byte(ok)); err != nil {
		t.Fatalf("fichier valide refusé : %v", err)
	}
	cases := map[string]string{
		"format":          "format: 2\n",
		"champ inconnu":   "format: 1\nanims: [{id: a, keys: [{t: 100, eyes: {size: 1}}]}]\n",
		"couche":          "format: 1\nanims: [{id: a, layer: base, keys: [{t: 100}]}]\n",
		"t non croissant": "format: 1\nanims: [{id: a, keys: [{t: 100}, {t: 100}]}]\n",
		"durée":           "format: 1\nanims: [{id: a, keys: [{t: 30001}]}]\n",
		"plage":           "format: 1\nanims: [{id: a, keys: [{t: 1, mouth: {open: -0.5}}]}]\n",
		"pupille":         "format: 1\nanims: [{id: a, keys: [{t: 1, eyes: {pupil: [0.5]}}]}]\n",
		"sans clé":        "format: 1\nanims: [{id: a, keys: []}]\n",
		"nom":             "format: 1\nanims: [{id: Grand, keys: [{t: 1}]}]\n",
		"doublon":         "format: 1\nanims: [{id: a, keys: [{t: 1}]}, {id: a, keys: [{t: 1}]}]\n",
		"élément":         "format: 1\nanims: [{id: a, features: [nose], keys: [{t: 1}]}]\n",
		"accessoire":      "format: 1\nanims: [{id: a, keys: [{t: 1}], tracks: [{prop: x, t0: 0, t1: 5, from: [0, 0], to: [0, 0]}]}]\n",
		"piste":           "format: 1\nprops: [{id: p, shapes: [{rect: [0, 0, 1, 1]}]}]\nanims: [{id: a, keys: [{t: 1}], tracks: [{prop: p, t0: 5, t1: 5, from: [0, 0], to: [0, 0]}]}]\n",
		"costume":         "format: 1\nanims: [{id: a, keys: [{t: 1}], costume: {prop: x, from: 0}}]\n",
		"deux formes":     "format: 1\nprops: [{id: p, shapes: [{rect: [0, 0, 1, 1], hole: [0, 0, 1, 1]}]}]\n",
		"forme int8":      "format: 1\nprops: [{id: p, shapes: [{line: [0, 0, 200, 1]}]}]\n",
		"trop d'anims":    "format: 1\nanims: [{id: a, keys: [{t: 1}]}, {id: b, keys: [{t: 1}]}, {id: c, keys: [{t: 1}]}, {id: d, keys: [{t: 1}]}, {id: e, keys: [{t: 1}]}]\n",
	}
	for name, src := range cases {
		if _, err := Parse([]byte(src)); err == nil {
			t.Errorf("%s : accepté à tort", name)
		}
	}
}

func TestIDRange(t *testing.T) {
	f, _ := Parse([]byte("format: 1\nanims: [{id: a, keys: [{t: 1}]}]\n"))
	na, np := LastID, FirstID
	if _, _, err := f.Encode(&na, &np); err != nil {
		t.Fatalf("dernier identifiant refusé : %v", err)
	}
	if _, _, err := f.Encode(&na, &np); err == nil {
		t.Fatal("identifiant hors plage accepté")
	}
}

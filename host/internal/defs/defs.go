// Package defs charge, valide et encode les animations et accessoires fournis par
// un plugin dans son anims.yaml (docs/PACK_FORMAT.md §13, ADR-040), et produit les
// lignes DEF qui les transmettent à la carte (docs/PROTOCOL.md §4.10).
package defs

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"hash/crc32"
	"math"
	"os"
	"path/filepath"
	"regexp"

	"gopkg.in/yaml.v3"
)

// Limites (ADR-040). Les mêmes sont revérifiées par la carte.
const (
	FirstID   = 64 // plage d'identifiants réservée aux plugins, animations comme accessoires
	LastID    = 79
	MaxAnims  = 4 // par plugin
	MaxProps  = 4 // par plugin
	MaxKeys   = 32
	MaxTracks = 8
	MaxShapes = 48
	MaxMs     = 30000
	chunk     = 48 // octets par ligne DEF DATA
)

// FileName est le nom du fichier lu dans le dossier d'un plugin.
const FileName = "anims.yaml"

// File est le contenu d'anims.yaml.
type File struct {
	Format int
	Props  []Prop
	Anims  []Anim
}

type Prop struct {
	ID     string
	Face   bool
	Shapes []Shape
}

// Shape : exactement un des trois champs, 4 entiers (x, y, l, h).
type Shape struct {
	Rect, Hole, Line []int
}

type Anim struct {
	ID       string
	Features []string
	Keys     []Key
	Tracks   []Track
	Costume  *Costume
}

type Key struct {
	T    int
	Eyes *struct {
		Open, Side *float64
		Pupil      []float64
	}
	Brows *struct{ Tilt *float64 }
	Mouth *struct{ Curve, Open *float64 }
}

type Track struct {
	Prop     string
	T0, T1   int
	From, To []int
}

type Costume struct {
	Prop string
	From int
}

// Def est une définition encodée, prête à envoyer.
type Def struct {
	Kind string // "anim" ou "prop"
	ID   int
	Name string
	Blob []byte
}

var nameRe = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,23}$`)

// Load lit et valide <dir>/anims.yaml. Pas de fichier : nil, nil.
func Load(dir string) (*File, error) {
	raw, err := os.ReadFile(filepath.Join(dir, FileName))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return Parse(raw)
}

// Parse décode et valide le contenu d'un anims.yaml.
func Parse(raw []byte) (*File, error) {
	var f File
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true) // un champ que la carte ne saurait pas jouer est une erreur
	if err := dec.Decode(&f); err != nil {
		return nil, fmt.Errorf("%s : %w", FileName, err)
	}
	if err := f.validate(); err != nil {
		return nil, fmt.Errorf("%s : %w", FileName, err)
	}
	return &f, nil
}

func (f *File) validate() error {
	if f.Format != 1 {
		return fmt.Errorf("format %d non pris en charge (attendu : 1)", f.Format)
	}
	if len(f.Props) > MaxProps || len(f.Anims) > MaxAnims {
		return fmt.Errorf("au plus %d accessoires et %d animations par plugin", MaxProps, MaxAnims)
	}
	props := map[string]bool{}
	for _, p := range f.Props {
		where := fmt.Sprintf("props[%s]", p.ID)
		if !nameRe.MatchString(p.ID) || props[p.ID] {
			return fmt.Errorf("%s : nom invalide ou en double", where)
		}
		props[p.ID] = true
		if len(p.Shapes) < 1 || len(p.Shapes) > MaxShapes {
			return fmt.Errorf("%s : 1 à %d formes", where, MaxShapes)
		}
		for i, s := range p.Shapes {
			if _, v := s.kind(); v == nil || len(v) != 4 || !allInt8(v) {
				return fmt.Errorf("%s.shapes[%d] : une seule forme (rect, hole ou line) de 4 entiers entre -128 et 127", where, i)
			}
		}
	}
	anims := map[string]bool{}
	for _, a := range f.Anims {
		where := fmt.Sprintf("anims[%s]", a.ID)
		if !nameRe.MatchString(a.ID) || anims[a.ID] {
			return fmt.Errorf("%s : nom invalide ou en double", where)
		}
		anims[a.ID] = true
		if _, err := features(a.Features); err != nil {
			return fmt.Errorf("%s : %w", where, err)
		}
		if len(a.Keys) < 1 || len(a.Keys) > MaxKeys {
			return fmt.Errorf("%s : 1 à %d clés", where, MaxKeys)
		}
		prev := -1
		for i, k := range a.Keys {
			if k.T <= prev || k.T > MaxMs {
				return fmt.Errorf("%s.keys[%d] : t=%d doit croître strictement et rester ≤ %d", where, i, k.T, MaxMs)
			}
			prev = k.T
			if err := k.check(); err != nil {
				return fmt.Errorf("%s.keys[%d] : %w", where, i, err)
			}
		}
		if len(a.Tracks) > MaxTracks {
			return fmt.Errorf("%s : %d pistes au plus", where, MaxTracks)
		}
		for i, t := range a.Tracks {
			if !props[t.Prop] {
				return fmt.Errorf("%s.tracks[%d] : accessoire %q inconnu", where, i, t.Prop)
			}
			if t.T0 < 0 || t.T0 >= t.T1 || t.T1 > MaxMs {
				return fmt.Errorf("%s.tracks[%d] : il faut 0 ≤ t0 < t1 ≤ %d", where, i, MaxMs)
			}
			if len(t.From) != 2 || len(t.To) != 2 || !allInt8(t.From) || !allInt8(t.To) {
				return fmt.Errorf("%s.tracks[%d] : from et to sont [x, y], entiers entre -128 et 127", where, i)
			}
		}
		if c := a.Costume; c != nil && (!props[c.Prop] || c.From < 0 || c.From > MaxMs) {
			return fmt.Errorf("%s.costume : accessoire connu et from entre 0 et %d", where, MaxMs)
		}
	}
	return nil
}

func (s Shape) kind() (byte, []int) {
	n, kind, v := 0, byte(0), []int(nil)
	if s.Rect != nil {
		n, kind, v = n+1, 1, s.Rect
	}
	if s.Hole != nil {
		n, kind, v = n+1, 2, s.Hole
	}
	if s.Line != nil {
		n, kind, v = n+1, 3, s.Line
	}
	if n != 1 {
		return 0, nil
	}
	return kind, v
}

func allInt8(v []int) bool {
	for _, x := range v {
		if x < math.MinInt8 || x > math.MaxInt8 {
			return false
		}
	}
	return true
}

func features(list []string) (byte, error) {
	ft := byte(1) // les yeux, toujours
	for _, s := range list {
		switch s {
		case "eyes":
		case "brows":
			ft |= 2
		case "mouth":
			ft |= 4
		default:
			return 0, fmt.Errorf("élément %q inconnu (eyes, brows, mouth)", s)
		}
	}
	return ft, nil
}

func in(v *float64, lo, hi float64) bool { return v == nil || (*v >= lo && *v <= hi) }

func (k Key) check() error {
	ok := true
	if e := k.Eyes; e != nil {
		ok = in(e.Open, 0, 1) && in(e.Side, -1, 1)
		if e.Pupil != nil {
			ok = ok && len(e.Pupil) == 2 && in(&e.Pupil[0], -1, 1) && in(&e.Pupil[1], -1, 1)
		}
	}
	if b := k.Brows; b != nil {
		ok = ok && in(b.Tilt, -1, 1)
	}
	if m := k.Mouth; m != nil {
		ok = ok && in(m.Curve, -1, 1) && in(m.Open, 0, 1)
	}
	if !ok {
		return errors.New("paramètre hors plage (voir PACK_FORMAT.md §13)")
	}
	return nil
}

// Pose neutre, ordre de la carte : eyeOpen, pupilX, pupilY, browTilt, mouthCurve, mouthOpen, eyeSide.
var neutral = [7]float64{1, 0, 0, 0, 0.2, 0, 0}

// apply : un paramètre absent garde la valeur de la clé précédente.
func (k Key) apply(p [7]float64) [7]float64 {
	set := func(i int, v *float64) {
		if v != nil {
			p[i] = *v
		}
	}
	if e := k.Eyes; e != nil {
		set(0, e.Open)
		set(6, e.Side)
		if e.Pupil != nil {
			p[1], p[2] = e.Pupil[0], e.Pupil[1]
		}
	}
	if k.Brows != nil {
		set(3, k.Brows.Tilt)
	}
	if m := k.Mouth; m != nil {
		set(4, m.Curve)
		set(5, m.Open)
	}
	return p
}

func q(v float64) byte { return byte(int8(math.Round(v * 127))) }

// Encode attribue les identifiants à partir de *nextProp et *nextAnim (avancés au passage)
// et encode les définitions, accessoires d'abord. Renvoie aussi nom → identifiant des animations.
func (f *File) Encode(nextAnim, nextProp *int) ([]Def, map[string]int, error) {
	if *nextProp+len(f.Props) > LastID+1 || *nextAnim+len(f.Anims) > LastID+1 {
		return nil, nil, fmt.Errorf("plus d'identifiants libres (%d à %d)", FirstID, LastID)
	}
	var out []Def
	propID := map[string]int{}
	for _, p := range f.Props {
		id := *nextProp
		*nextProp++
		propID[p.ID] = id
		b := []byte{0, byte(len(p.Shapes))}
		if p.Face {
			b[0] = 1
		}
		for _, s := range p.Shapes {
			kind, v := s.kind()
			b = append(b, kind, byte(int8(v[0])), byte(int8(v[1])), byte(int8(v[2])), byte(int8(v[3])))
		}
		out = append(out, Def{Kind: "prop", ID: id, Name: p.ID, Blob: b})
	}
	animID := map[string]int{}
	for _, a := range f.Anims {
		id := *nextAnim
		*nextAnim++
		animID[a.ID] = id
		ft, _ := features(a.Features)
		costume, from := 0, 0
		if a.Costume != nil {
			costume, from = propID[a.Costume.Prop], a.Costume.From
		}
		b := []byte{ft, byte(costume)}
		b = binary.LittleEndian.AppendUint16(b, uint16(from))
		b = append(b, byte(len(a.Keys)), byte(len(a.Tracks)))
		pose := neutral
		for _, k := range a.Keys {
			pose = k.apply(pose)
			b = binary.LittleEndian.AppendUint16(b, uint16(k.T))
			for _, v := range pose {
				b = append(b, q(v))
			}
		}
		for _, t := range a.Tracks {
			b = append(b, byte(propID[t.Prop]))
			b = binary.LittleEndian.AppendUint16(b, uint16(t.T0))
			b = binary.LittleEndian.AppendUint16(b, uint16(t.T1))
			b = append(b, byte(int8(t.From[0])), byte(int8(t.From[1])), byte(int8(t.To[0])), byte(int8(t.To[1])))
		}
		out = append(out, Def{Kind: "anim", ID: id, Name: a.ID, Blob: b})
	}
	return out, animID, nil
}

// Lines renvoie les lignes DEF BEGIN / DATA / END d'une définition (sans CRC-8 de ligne).
func Lines(d Def) []string {
	out := []string{fmt.Sprintf("DEF BEGIN %s %d %d %08X", d.Kind, d.ID, len(d.Blob), crc32.ChecksumIEEE(d.Blob))}
	for i := 0; i*chunk < len(d.Blob); i++ {
		part := d.Blob[i*chunk : min((i+1)*chunk, len(d.Blob))]
		out = append(out, fmt.Sprintf("DEF DATA %d %s", i, hex.EncodeToString(part)))
	}
	return append(out, "DEF END")
}

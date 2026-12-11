// Définitions fournies par les plugins (ADR-040, docs/PROTOCOL.md §4.10) : animations et
// accessoires reçus du PC par la commande DEF, gardés en RAM et joués par le moteur
// exactement comme les intégrés (findAnim / findProp y renvoient pour les identifiants 64 à 79).
//
// Mémoire : réserves statiques, pas d'allocation (environ 10 Ko). Pas d'effacement
// individuel : DEF RESET efface tout, le PC renvoie tout. Aucune fragmentation possible.
// Inclus par main.cpp seulement.
#pragma once

#include <Arduino.h>

#include "anims.h"

static const uint8_t DYN_SLOTS = 16;  // identifiants DYN_FIRST à DYN_FIRST + 15
static const size_t DYN_KEYS = 192, DYN_TRACKS = 64, DYN_SHAPES = 384, DYN_BLOB = 512;
static const uint16_t DYN_MAX_MS = 30000;
static const uint8_t DYN_MAX_KEYS = 32, DYN_MAX_TRACKS = 8, DYN_MAX_SHAPES = 48;

static AnimDef dyn_anims[DYN_SLOTS];  // keys == nullptr : emplacement libre
static PropDef dyn_props[DYN_SLOTS];  // shapes == nullptr : emplacement libre
static ReactionKey dyn_keys[DYN_KEYS];
static PropTrack dyn_tracks[DYN_TRACKS];
static Shape dyn_shapes[DYN_SHAPES];
static size_t dyn_nkeys = 0, dyn_ntracks = 0, dyn_nshapes = 0;
static uint8_t dyn_count = 0;  // définitions en mémoire (defs= du pong)

// Définition en cours de réception (BEGIN … END).
static uint8_t dyn_blob[DYN_BLOB];
static size_t dyn_size = 0, dyn_len = 0;
static uint32_t dyn_crc = 0;
static bool dyn_is_anim = false;
static uint8_t dyn_id = 0;
static int dyn_seq = -1;  // prochain bloc attendu ; -1 : aucun BEGIN

const AnimDef *dynAnim(uint8_t id) {
  uint8_t i = id - DYN_FIRST;
  return (id >= DYN_FIRST && i < DYN_SLOTS && dyn_anims[i].keys) ? &dyn_anims[i] : nullptr;
}

const PropDef *dynProp(uint8_t id) {
  uint8_t i = id - DYN_FIRST;
  return (id >= DYN_FIRST && i < DYN_SLOTS && dyn_props[i].shapes) ? &dyn_props[i] : nullptr;
}

static int dynCount() { return dyn_count; }

// CRC-32 IEEE (celui de zlib et de Go hash/crc32).
static uint32_t crc32ieee(const uint8_t *d, size_t n) {
  uint32_t c = 0xFFFFFFFFu;
  for (size_t i = 0; i < n; i++) {
    c ^= d[i];
    for (int b = 0; b < 8; b++) c = (c >> 1) ^ (0xEDB88320u & (0u - (c & 1u)));
  }
  return ~c;
}

static uint16_t rd16(const uint8_t *p) { return (uint16_t)(p[0] | (p[1] << 8)); }
static float unq(uint8_t v) { return (float)(int8_t)v / 127.0f; }

static int hexNib(char c) {
  if (c >= '0' && c <= '9') return c - '0';
  if (c >= 'a' && c <= 'f') return c - 'a' + 10;
  if (c >= 'A' && c <= 'F') return c - 'A' + 10;
  return -1;
}

// Accessoire : face u8, n u8, n × (type, x, y, l, h).
static const char *dynDecodeProp(const uint8_t *b, size_t size) {
  if (size < 2) return "DEF_BAD";
  uint8_t n = b[1];
  if (b[0] > 1 || n < 1 || n > DYN_MAX_SHAPES || size != 2 + 5u * n) return "DEF_BAD";
  for (uint8_t i = 0; i < n; i++)
    if (b[2 + 5 * i] < SH_RECT || b[2 + 5 * i] > SH_LINE) return "DEF_BAD";
  if (dyn_nshapes + n > DYN_SHAPES) return "DEF_FULL";
  Shape *s = &dyn_shapes[dyn_nshapes];
  for (uint8_t i = 0; i < n; i++) {
    const uint8_t *p = b + 2 + 5 * i;
    s[i] = Shape{p[0], (int8_t)p[1], (int8_t)p[2], (int8_t)p[3], (int8_t)p[4]};
  }
  dyn_nshapes += n;
  dyn_props[dyn_id - DYN_FIRST] = PropDef{s, n, b[0] == 1};
  return nullptr;
}

// Animation : ft, costume, costume_ms u16, nk, np, nk × (t u16, 7 × i8), np × (prop, t0 u16, t1 u16, 4 × i8).
static const char *dynDecodeAnim(const uint8_t *b, size_t size) {
  if (size < 6) return "DEF_BAD";
  uint8_t ft = b[0], costume = b[1], nk = b[4], np = b[5];
  uint16_t from = rd16(b + 2);
  if (!(ft & FT_EYES) || ft > 7 || nk < 1 || nk > DYN_MAX_KEYS || np > DYN_MAX_TRACKS || from > DYN_MAX_MS ||
      size != 6 + 9u * nk + 9u * np || (costume != PROP_NONE && !findProp(costume)))
    return "DEF_BAD";
  const uint8_t *k = b + 6, *tr = k + 9 * nk;
  long prev = -1;
  for (uint8_t i = 0; i < nk; i++) {
    uint16_t t = rd16(k + 9 * i);
    if ((long)t <= prev || t > DYN_MAX_MS) return "DEF_BAD";
    prev = t;
  }
  for (uint8_t i = 0; i < np; i++) {
    const uint8_t *p = tr + 9 * i;
    if (!findProp(p[0]) || rd16(p + 1) >= rd16(p + 3) || rd16(p + 3) > DYN_MAX_MS) return "DEF_BAD";
  }
  if (dyn_nkeys + nk > DYN_KEYS || dyn_ntracks + np > DYN_TRACKS) return "DEF_FULL";

  ReactionKey *keys = &dyn_keys[dyn_nkeys];
  for (uint8_t i = 0; i < nk; i++) {
    const uint8_t *p = k + 9 * i;
    keys[i] = ReactionKey{rd16(p), Pose{unq(p[2]), unq(p[3]), unq(p[4]), unq(p[5]), unq(p[6]), unq(p[7]), unq(p[8])}};
  }
  PropTrack *tracks = np ? &dyn_tracks[dyn_ntracks] : nullptr;
  for (uint8_t i = 0; i < np; i++) {
    const uint8_t *p = tr + 9 * i;
    tracks[i] = PropTrack{p[0], rd16(p + 1), rd16(p + 3), (int8_t)p[5], (int8_t)p[6], (int8_t)p[7], (int8_t)p[8]};
  }
  dyn_nkeys += nk;
  dyn_ntracks += np;
  dyn_anims[dyn_id - DYN_FIRST] = AnimDef{keys, nk, tracks, np, costume, from, ft};
  return nullptr;
}

// DEF RESET | DEF BEGIN <anim|prop> <id> <taille> <crc32> | DEF DATA <n> <hex> | DEF END
// Renvoie la réponse à envoyer ("OK DEF" ou "ERR …").
static String handleDef(const String &args) {
  if (args == "RESET") {
    // ponytail: une animation dynamique en cours garde ses pointeurs ; le renvoi qui suit
    // réécrit les mêmes octets. Arrêter la réaction ici si des plugins changent à chaud.
    memset(dyn_anims, 0, sizeof(dyn_anims));
    memset(dyn_props, 0, sizeof(dyn_props));
    dyn_nkeys = dyn_ntracks = dyn_nshapes = 0;
    dyn_count = 0;
    dyn_seq = -1;
    return "OK DEF";
  }
  if (args.startsWith("BEGIN ")) {
    char kind[6];
    unsigned id, size;
    unsigned long crc;
    char extra;
    dyn_seq = -1;  // un BEGIN annule la définition en cours
    if (sscanf(args.c_str() + 6, "%5s %u %u %lx %c", kind, &id, &size, &crc, &extra) != 4) return "ERR BAD_FORMAT";
    bool anim = strcmp(kind, "anim") == 0;
    if (!anim && strcmp(kind, "prop") != 0) return "ERR BAD_FORMAT";
    if (id < DYN_FIRST || id >= DYN_FIRST + DYN_SLOTS || (anim ? dynAnim(id) != nullptr : dynProp(id) != nullptr))
      return "ERR DEF_ID";
    if (size < 1 || size > DYN_BLOB) return "ERR DEF_TOO_LARGE";
    dyn_is_anim = anim;
    dyn_id = (uint8_t)id;
    dyn_size = size;
    dyn_crc = (uint32_t)crc;
    dyn_len = 0;
    dyn_seq = 0;
    return "OK DEF";
  }
  if (args.startsWith("DATA ")) {
    int sp = args.indexOf(' ', 5);
    if (sp < 0) return "ERR BAD_FORMAT";
    if (dyn_seq < 0 || args.substring(5, sp) != String(dyn_seq))
      return String("ERR DEF_SEQ ") + (dyn_seq < 0 ? 0 : dyn_seq);
    const char *h = args.c_str() + sp + 1;
    size_t n = strlen(h);
    if (n == 0 || n % 2 || n > 96 || dyn_len + n / 2 > dyn_size) return "ERR BAD_FORMAT";
    for (size_t i = 0; i < n; i += 2) {
      int hi = hexNib(h[i]), lo = hexNib(h[i + 1]);
      if (hi < 0 || lo < 0) return "ERR BAD_FORMAT";
      dyn_blob[dyn_len + i / 2] = (uint8_t)(hi << 4 | lo);
    }
    dyn_len += n / 2;
    dyn_seq++;
    return "OK DEF";
  }
  if (args == "END") {
    if (dyn_seq < 0) return "ERR DEF_SEQ 0";
    dyn_seq = -1;
    if (dyn_len != dyn_size || crc32ieee(dyn_blob, dyn_len) != dyn_crc) return "ERR DEF_CRC";
    const char *err = dyn_is_anim ? dynDecodeAnim(dyn_blob, dyn_len) : dynDecodeProp(dyn_blob, dyn_len);
    if (err) return String("ERR ") + err;
    dyn_count++;
    return "OK DEF";
  }
  return "ERR BAD_FORMAT";
}

"""Images du README : Claudy dans ses principaux états.

Même rendu que le simulateur d'écran (host/internal/sim/screen.html) : grille 80×80,
couleur ambre sur fond sombre, poses et accessoires repris du firmware
(firmware/src/anims.h, watch.h, props.h). À relancer si le visage change :

    python tools/preview/render_readme.py

Écrit docs/images/*.png (320 × 320, grille ×4).
"""

import os
import sys

from PIL import Image, ImageDraw, ImageFont

S = 4                      # pixels par case de la grille 80×80
SIZE = 80 * S
FG = (0xFF, 0xB0, 0x00)    # ambre
BG = (0x11, 0x10, 0x0D)
OUT = os.path.join(os.path.dirname(__file__), "..", "..", "docs", "images")
FONT = "C:/Windows/Fonts/consolab.ttf"

# Accessoires (firmware/src/props.h) : (type, x, y, w, h) ; 1 plein, 2 trou, 3 trait.
PILOT_CAP = [
    (1, 15, 2, 50, 6), (1, 19, 8, 42, 2), (1, 21, 10, 38, 4), (2, 21, 12, 38, 1),
    (1, 18, 14, 44, 3), (2, 37, 3, 6, 5), (1, 39, 4, 2, 3),
    (2, 26, 4, 10, 1), (2, 29, 5, 7, 1), (2, 31, 6, 5, 1),
    (2, 44, 4, 10, 1), (2, 44, 5, 7, 1), (2, 44, 6, 5, 1),
]
PLANE = [
    (1, 0, 4, 13, 3), (1, 13, 5, 1, 1), (3, 7, 4, -3, -4), (3, 7, 6, -3, 3),
    (1, 0, 1, 2, 3), (2, 8, 5, 1, 1), (2, 10, 5, 1, 1),
]
DISGUISE = [
    (1, 26, 3, 28, 9), (2, 37, 3, 6, 2), (2, 26, 9, 28, 1), (1, 14, 12, 52, 3),
    (1, 11, 10, 3, 3), (1, 66, 10, 3, 3),
    (3, 18, 27, 18, 0), (3, 18, 49, 18, 0), (3, 16, 29, 0, 18), (3, 38, 29, 0, 18),
    (3, 16, 29, 2, -2), (3, 36, 27, 2, 2), (3, 16, 47, 2, 2), (3, 36, 49, 2, -2),
    (3, 44, 27, 18, 0), (3, 44, 49, 18, 0), (3, 42, 29, 0, 18), (3, 64, 29, 0, 18),
    (3, 42, 29, 2, -2), (3, 62, 27, 2, 2), (3, 42, 47, 2, 2), (3, 62, 49, 2, -2),
    (3, 38, 32, 4, 0), (3, 16, 31, -4, -1), (3, 64, 31, 4, -1),
    (1, 31, 53, 18, 3), (2, 39, 53, 2, 1), (1, 27, 54, 4, 3), (1, 49, 54, 4, 3),
    (1, 24, 55, 3, 2), (1, 53, 55, 3, 2), (3, 23, 56, -2, -3), (3, 56, 56, 2, -3),
]

SPARKLES = [s for x, y in ((10, 12), (70, 9), (40, 5), (6, 42), (74, 38))
            for s in ((3, x - 2, y, 4, 0), (3, x, y - 2, 0, 4))]
FLAMES = [  # PC à fond (ADR-041, firmware/src/overdrive.h)
    (1, 40, 1, 1, 1), (1, 40, 2, 2, 2), (1, 39, 4, 3, 2), (1, 38, 6, 5, 3), (1, 37, 9, 7, 3), (1, 36, 12, 9, 4), (1, 37, 16, 7, 2), (1, 38, 18, 5, 1), (2, 39, 12, 3, 5), (2, 40, 10, 1, 2),
    (1, 16, 5, 1, 1), (1, 16, 6, 2, 2), (1, 17, 8, 3, 2), (1, 18, 10, 5, 3), (1, 18, 13, 7, 3), (1, 19, 16, 5, 2), (1, 20, 18, 3, 1), (2, 20, 13, 3, 4),
    (1, 63, 5, 1, 1), (1, 62, 6, 2, 2), (1, 60, 8, 3, 2), (1, 57, 10, 5, 3), (1, 55, 13, 7, 3), (1, 56, 16, 5, 2), (1, 57, 18, 3, 1), (2, 57, 13, 3, 4),
]


def pose(eo=1.0, px=0.0, py=0.0, bt=0.0, mc=0.2, mo=0.0):
    return dict(eo=eo, px=px, py=py, bt=bt, mc=mc, mo=mo)


def draw_face(d, p, brows=False, mouth=False):
    for x in (27, 53):
        cy = 38
        if p["eo"] < 0.08:  # yeux fermés : un trait
            d.line([((x - 6) * S, cy * S), ((x + 6) * S, cy * S)], fill=FG, width=2 * S)
            continue
        ry = max(1, 9 * p["eo"])
        x0, y0 = x - 6 + p["px"] * 3, cy - ry + p["py"]
        d.rectangle([x0 * S, y0 * S, (x0 + 12) * S - 1, (y0 + 2 * ry) * S - 1], fill=FG)
    if brows:
        for x, inward in ((27, 1), (53, -1)):
            d.line([((x - inward * 7) * S, (24 + p["bt"] * 2) * S),
                    ((x + inward * 7) * S, (24 - p["bt"] * 2) * S)], fill=FG, width=2 * S)
    if mouth:
        mx, my = 40, 56
        if p["mo"] > 0.05:
            h = max(1, 6 * p["mo"])
            d.ellipse([(mx - 5) * S, (my + 2 - h) * S, (mx + 5) * S, (my + 2 + h) * S], fill=FG)
        else:  # courbe de Bézier quadratique, comme le simulateur
            pts = []
            for i in range(21):
                t = i / 20
                x = (1 - t) ** 2 * (mx - 8) + 2 * (1 - t) * t * mx + t ** 2 * (mx + 8)
                y = (1 - t) ** 2 * my + 2 * (1 - t) * t * (my + p["mc"] * 8) + t ** 2 * my
                pts.append((x * S, y * S))
            d.line(pts, fill=FG, width=2 * S, joint="curve")


def draw_prop(d, shapes, ox=0, oy=0):
    for k, x, y, w, h in shapes:
        x, y = x + ox, y + oy
        if k in (1, 2):
            d.rectangle([x * S, y * S, (x + w) * S - 1, (y + h) * S - 1], fill=FG if k == 1 else BG)
        else:
            d.line([((x + 0.5) * S, (y + 0.5) * S), ((x + w + 0.5) * S, (y + h + 0.5) * S)],
                   fill=FG, width=S)


def draw_note(d, lines, act=False):
    k = S / 3  # le simulateur dessine le texte sur 240 px
    d.rectangle([0, 190 * k, SIZE, 192 * k - 1], fill=FG)
    font = ImageFont.truetype(FONT, int(17 * k))
    for i, line in enumerate(lines[:2]):
        d.text((120 * k, (207 + i * 21) * k), line, fill=FG, font=font, anchor="mm")
    if act:
        d.polygon([(222 * k, 10 * k), (232 * k, 16 * k), (222 * k, 22 * k)], fill=FG)


def render(name, p, brows=False, mouth=False, props=(), note=None, act=False):
    img = Image.new("RGB", (SIZE, SIZE), BG)
    d = ImageDraw.Draw(img)
    draw_face(d, p, brows, mouth)
    for shapes, ox, oy in props:
        draw_prop(d, shapes, ox, oy)
    if note:
        draw_note(d, note, act)
    img.save(os.path.join(OUT, name + ".png"), optimize=True)
    print("écrit", name)


def lerp_pose(a, b, k):
    k = k * k * (3 - 2 * k)  # départ et arrivée en douceur, comme le firmware
    return {key: a[key] + (b[key] - a[key]) * k for key in a}


def frames_from_keys(keys, fps):
    """keys : [(t_ms, pose)] → une pose par image."""
    out = []
    total = keys[-1][0]
    for i in range(int(total * fps / 1000) + 1):
        t = i * 1000 / fps
        for (t0, p0), (t1, p1) in zip(keys, keys[1:]):
            if t0 <= t <= t1:
                out.append(lerp_pose(p0, p1, (t - t0) / max(1, t1 - t0)))
                break
    return out


def gif(name, poses, fps, extra=None):
    """extra(i, draw) ajoute accessoires ou texte à l'image i. Le visage flotte (±1 case)."""
    import math
    imgs = []
    for i, p in enumerate(poses):
        img = Image.new("RGB", (SIZE, SIZE), BG)
        d = ImageDraw.Draw(img)
        bob = 1.1 * math.sin(2 * math.pi * i / len(poses))
        q = dict(p, py=p["py"] + bob)
        draw_face(d, q)
        if extra:
            extra(i, d, bob)
        imgs.append(img.convert("P", palette=Image.ADAPTIVE, colors=8))
    imgs[0].save(os.path.join(OUT, name + ".gif"), save_all=True, append_images=imgs[1:],
                 duration=int(1000 / fps), loop=0, optimize=True)
    print("écrit", name + ".gif")


def main():
    os.makedirs(OUT, exist_ok=True)
    render("idle", pose())
    render("glance", pose(px=0.9, py=-0.4))
    render("joy", pose(eo=0.7, mc=0.8), mouth=True)
    render("watch", pose(eo=0.45, px=-0.8, py=0.1, bt=-0.9), brows=True)   # PC verrouillé
    render("sleep", pose(eo=0.0))                                        # PC en veille
    render("chill", pose(eo=0.5, px=0.35, py=0.25))
    render("plane", pose(px=0.6, py=-0.4), props=[(PLANE, 52, 4)])        # l'avion passe
    render("pilot", pose(), props=[(PILOT_CAP, 0, 0)], note=["EZY24PA", "1070 m"], act=True)
    render("incognito", pose(eo=0.6, px=-1.0, py=0.2), props=[(DISGUISE, 0, 0)])
    # Premier réveil après la sortie d'usine (K_FIRST_WAKE, T_FIRST_WAKE) : ravi, étincelles.
    render("first_wake", pose(bt=0.4, mc=1.0), brows=True, mouth=True, props=[(SPARKLES, 0, 0)])
    render("overdrive", pose(px=0.5, bt=0.4, mc=0.9, mo=0.5), brows=True, mouth=True,
           props=[(FLAMES, 0, -1)], note=["CPU 97 %"])

    fps = 15
    # Vie au repos : clignement, coup d'œil, clignement double.
    n = pose()
    shut = pose(eo=0.0)
    look = pose(px=0.9, py=-0.4)
    idle_keys = [(0, n), (900, n), (970, shut), (1010, shut), (1100, n), (2000, n),
                 (2400, look), (3600, look), (4100, n), (5200, n), (5270, shut), (5310, shut),
                 (5400, n), (5680, n), (5750, shut), (5790, shut), (5880, n), (7000, n)]
    gif("hero", frames_from_keys(idle_keys, fps), fps)

    # Avion : il traverse, Claudy le suit des yeux, puis met sa casquette (K_PILOT, T_PILOT).
    pk = [(0, n), (250, pose(px=-1.0, py=-0.4)), (2600, pose(px=1.0, py=-0.4)),
          (3000, pose(px=1.0, py=-0.4)), (3500, n), (6500, n)]
    poses = frames_from_keys(pk, fps)

    def pilot_extra(i, d, bob):
        t = i * 1000 / fps
        if 150 <= t < 2900:
            u = (t - 150) / 2750
            draw_prop(d, PLANE, round(-14 + 94 * u), round(8 - 6 * u))
        if t >= 3200:
            draw_prop(d, PILOT_CAP, 0, bob)
            draw_note(d, ["EZY24PA", "1070 m"], act=True)
    gif("pilot", poses, fps, pilot_extra)
    return 0


if __name__ == "__main__":
    sys.exit(main())

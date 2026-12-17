#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic).

Reflects the real dark-violet body-map UI of ARA 1132 with the demo numbers:
14 days, streak 14, most affected Lower back (mean 7.17, persistent),
overall mean 4.76, reference date 2026-12-17.
"""
import math
import os

from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ASSETS = os.path.join(ROOT, "assets")

# region -> (mean discomfort, [(x, y), ...] on the silhouette, 300x560 box)
REGIONS = [
    ("Neck", 4.20, [(150, 96)]),
    ("Shoulders", 5.80, [(104, 130), (196, 130)]),
    ("Upper back", 3.50, [(150, 172)]),
    ("Lower back", 7.17, [(150, 254)]),
    ("Hips", 2.50, [(116, 304), (184, 304)]),
    ("Wrists", 3.33, [(60, 322), (240, 322)]),
    ("Knees", 2.00, [(122, 434), (178, 434)]),
]


def font(size, bold=False):
    name = "DejaVuSans-Bold.ttf" if bold else "DejaVuSans.ttf"
    path = "/usr/share/fonts/truetype/dejavu/" + name
    if os.path.exists(path):
        return ImageFont.truetype(path, size)
    return ImageFont.load_default()


def heat(v):
    stops = [(0, (124, 92, 214)), (3.5, (167, 139, 250)), (5, (232, 121, 249)),
             (7, (251, 113, 133)), (10, (244, 63, 94))]
    for i in range(1, len(stops)):
        if v <= stops[i][0]:
            a, b = stops[i - 1], stops[i]
            f = (v - a[0]) / (b[0] - a[0])
            return tuple(round(a[1][j] + (b[1][j] - a[1][j]) * f) for j in range(3))
    return stops[-1][1]


def body(d, ox, oy, s, pulse=0.0):
    """Draw the violet silhouette + heat points; (ox, oy) origin, s = scale."""
    def P(x, y):
        return (ox + x * s, oy + y * s)

    violet = (109, 40, 217)
    deep = (76, 29, 149)
    # arms and legs as thick strokes
    for pts, w in [([(102, 128), (66, 214), (60, 316)], 30),
                   ([(198, 128), (234, 214), (240, 316)], 30),
                   ([(126, 348), (120, 448), (122, 524)], 36),
                   ([(174, 348), (180, 448), (178, 524)], 36)]:
        d.line([P(x, y) for x, y in pts], fill=violet + (235,),
               width=max(2, int(w * s)), joint="curve")
        for x, y in (pts[0], pts[-1]):
            r = w * s / 2
            cx, cy = P(x, y)
            d.ellipse([cx - r, cy - r, cx + r, cy + r], fill=violet + (235,))
    # torso + hips
    d.polygon([P(96, 116), P(204, 116), P(197, 298), P(103, 298)], fill=violet + (240,))
    d.polygon([P(104, 294), P(196, 294), P(193, 350), P(107, 350)], fill=deep + (240,))
    d.rounded_rectangle([P(135, 82), P(165, 112)], radius=int(10 * s), fill=violet + (240,))
    cx, cy = P(150, 54)
    r = 36 * s
    d.ellipse([cx - r, cy - r, cx + r, cy + r], fill=(139, 92, 246, 245))
    for x in (118, 182):
        cx, cy = P(x, 538)
        d.ellipse([cx - 24 * s, cy - 10 * s, cx + 24 * s, cy + 10 * s], fill=deep + (240,))
    # heat points (glow + core), pulsing in the gif
    for _name, mean, points in REGIONS:
        col = heat(mean)
        for x, y in points:
            cx, cy = P(x, y)
            glow = (14 + mean * 2.6) * s * (1 + 0.16 * pulse)
            d.ellipse([cx - glow, cy - glow, cx + glow, cy + glow], fill=col + (95,))
            core = (6 + mean * 0.9) * s
            d.ellipse([cx - core, cy - core, cx + core, cy + core],
                      fill=col + (255,), outline=(255, 255, 255, 230), width=2)


def frame(t=0.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), (18, 8, 31))
    d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        d.line([(0, y), (W, y)], fill=(18 + int(14 * y / H), 8 + int(6 * y / H),
                                       31 + int(26 * y / H)))
    d.ellipse([-200, -240, 440, 300], fill=(124, 58, 237, 60))
    d.ellipse([820, 430, 1380, 920], fill=(192, 38, 211, 48))
    # header pills
    d.rounded_rectangle([48, 34, 470, 90], 28, fill=(255, 255, 255, 18),
                        outline=(196, 181, 253, 90))
    d.text((74, 49), "ARA 1132 · Posture Diary", font=font(25, True), fill=(243, 232, 255))
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 930 + i * 72
        d.rounded_rectangle([x, 34, x + 60, 90], 28,
                            fill=(167, 139, 250) if i == 0 else (255, 255, 255, 20))
        d.text((x + 15, 50), lab, font=font(20, True),
               fill=(46, 16, 101) if i == 0 else (221, 214, 254))
    d.text((52, 112), "Violet body map · discomfort per region", font=font(30, True),
           fill=(243, 232, 255))
    d.text((52, 150), "Personal record only — not a diagnosis. Persistent pain: see a health professional.",
           font=font(17), fill=(253, 164, 175))
    # hero card: body map
    d.rounded_rectangle([48, 196, 470, 712], 32, fill=(255, 255, 255, 14),
                        outline=(196, 181, 253, 80), width=2)
    pulse = math.sin(t * math.pi * 2)
    body(d, 48 + 61, 196 + 6, 0.9, pulse)
    # legend bar
    lx0, lx1, ly = 92, 426, 684
    for x in range(lx0, lx1):
        d.line([(x, ly), (x, ly + 10)], fill=heat((x - lx0) / (lx1 - lx0) * 10) + (255,))
    d.text((lx0, ly - 22), "0", font=font(15, True), fill=(196, 181, 253))
    d.text((lx1 - 24, ly - 22), "10", font=font(15, True), fill=(196, 181, 253))
    # KPI cards
    kpis = [("DAYS RECORDED", "14"), ("LONGEST STREAK", "14"),
            ("MOST AFFECTED", "Lower back"), ("OVERALL MEAN", "4.76")]
    for i, (label, value) in enumerate(kpis):
        x = 502 + (i % 2) * 330
        y = 196 + (i // 2) * 128
        d.rounded_rectangle([x, y, x + 314, y + 112], 24, fill=(255, 255, 255, 14),
                            outline=(196, 181, 253, 70), width=2)
        d.text((x + 22, y + 16), label, font=font(15, True), fill=(183, 166, 232))
        d.text((x + 22, y + 42), value, font=font(38, True), fill=(240, 171, 252))
    # persistence banner
    d.rounded_rectangle([502, 452, 1146, 516], 20, fill=(244, 63, 94, 42),
                        outline=(244, 63, 94, 170), width=2)
    d.text((526, 462), "⚠ Persistent: Lower back ≥7 on 5 days",
           font=font(19, True), fill=(254, 205, 211))
    d.text((526, 488), "Consider seeing a health professional — not a diagnosis.",
           font=font(16), fill=(253, 186, 196))
    # region mean bars
    d.text((502, 534), "Mean discomfort by region", font=font(19, True), fill=(243, 232, 255))
    ordered = sorted(REGIONS, key=lambda r: -r[1])
    for i, (name, mean, _pts) in enumerate(ordered[:4]):
        y = 566 + i * 36
        d.text((502, y), name, font=font(17), fill=(233, 213, 255))
        d.rounded_rectangle([652, y + 2, 1052, y + 24], 11, fill=(255, 255, 255, 22))
        w = mean / 10 * 400 * (0.35 + 0.65 * min(1.0, t * 1.6)) if t else mean / 10 * 400
        d.rounded_rectangle([652, y + 2, 652 + max(22, w), y + 24], 11, fill=heat(mean) + (255,))
        d.text((1064, y), "%.2f" % mean, font=font(17, True), fill=(255, 255, 255))
    return img


def main():
    os.makedirs(ASSETS, exist_ok=True)
    frame(0.0).save(os.path.join(ASSETS, "print.png"))
    frames = [frame(i / 16) for i in range(16)]
    frames[0].save(os.path.join(ASSETS, "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=110, loop=0)
    print("wrote assets/print.png and assets/demo.gif")


if __name__ == "__main__":
    main()

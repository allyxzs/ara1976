#!/usr/bin/env python3
"""Generate assets/print.png and assets/demo.gif (PIL, deterministic)."""
import math, os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ACC = (251, 146, 60)
BG, PANEL, LINE, TXT, MUT = (11,15,23), (22,32,47), (38,52,76), (232,237,245), (159,176,199)
TITLE = 'Edible Flowers Guide'
SUB = 'Petals on the plate — only confirmed, unsprayed, and in small amounts.'
STATS = [('Pieces total', 24), ('Per serving', 6), ('Servings', 4), ('Caution', 'low')]
N = 1976

def font(size, bold=False):
    name = "DejaVuSans-Bold.ttf" if bold else "DejaVuSans.ttf"
    for base in ("/usr/share/fonts/truetype/dejavu/", "/usr/share/fonts/"):
        p = base + name
        if os.path.exists(p):
            return ImageFont.truetype(p, size)
    return ImageFont.load_default()

def motif(d, cx, cy, s, phase=0.0):
    cols = [ACC, (244,114,182), (250,204,21), (167,139,250)]
    d.ellipse([cx-150*s, cy-110*s, cx+150*s, cy+110*s], fill=PANEL, outline=LINE, width=4)
    d.ellipse([cx-105*s, cy-76*s, cx+105*s, cy+76*s], fill=(13,20,32), outline=LINE, width=2)
    for i in range(8):
        a = math.radians(i*45+phase*14)
        px, py = cx+72*s*math.cos(a), cy+52*s*math.sin(a)
        d.ellipse([px-30*s, py-18*s, px+30*s, py+18*s], fill=cols[i % 4])
    d.ellipse([cx-26*s, cy-26*s, cx+26*s, cy+26*s], fill=(253,230,138))
    for dx, dy in [(-8, -6), (9, 2), (-2, 10)]:
        d.ellipse([cx+(dx-4)*s, cy+(dy-4)*s, cx+(dx+4)*s, cy+(dy+4)*s], fill=(180,83,9))

def frame(wpx, hpx, phase=0.0, full=True):
    img = Image.new("RGB", (wpx, hpx), BG)
    d = ImageDraw.Draw(img)
    for i in range(160):
        d.line([(wpx-i*3, 0), (wpx, i*2)], fill=tuple(int(BG[c]+(ACC[c]-BG[c])*0.10*(1-i/160)) for c in range(3)))
    d.text((48, 40), f"ara{N}", font=font(30, True), fill=ACC)
    d.text((48, 82), TITLE, font=font(44 if full else 34, True), fill=TXT)
    d.text((48, 140 if full else 128), SUB[:74], font=font(21), fill=MUT)
    for i, lab in enumerate(("EN", "PT", "ES")):
        x = wpx-250+i*66
        d.rounded_rectangle([x, 44, x+56, 84], radius=20, fill=ACC if i == 0 else PANEL, outline=LINE)
        d.text((x+14, 54), lab, font=font(19, True), fill=BG if i == 0 else MUT)
    motif(d, wpx//2, int(hpx*0.52), 1.45 if full else 1.05, phase)
    if full:
        cw = (wpx-96-3*16)//4
        for i, (lab, val) in enumerate(STATS[:4]):
            x = 48+i*(cw+16); y = hpx-168
            d.rounded_rectangle([x, y, x+cw, y+118], radius=18, fill=PANEL, outline=LINE, width=2)
            d.text((x+20, y+18), str(val), font=font(38, True), fill=ACC)
            d.text((x+20, y+72), lab.upper()[:26], font=font(16, True), fill=MUT)
    return img

def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(1280, 800).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(800, 500, phase=i*0.45, full=False) for i in range(14)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=110, loop=0)
    print("assets ok")

if __name__ == "__main__":
    main()

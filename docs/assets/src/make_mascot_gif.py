#!/usr/bin/env python3
"""Generate mascot-transform.gif: Android-like bot morphs into Linux/Tux-like penguin.
Original simple geometric art (no copied assets)."""
from PIL import Image, ImageDraw, ImageFont
import math, os

W,H = 900, 420
BG = (11,13,10)
PANEL = (20,24,20)
BORDER = (58,63,52)
AMBER = (255,176,32)
GREEN = (124,255,107)
TEXT = (230,235,221)
MUTED = (167,176,154)
CYAN = (127,231,214)
WHITE = (240,238,230)
BLACK = (20,20,20)

def font(size):
    for p in ["/usr/share/fonts/dejavu-sans-mono-fonts/DejaVuSansMono.ttf",
              "/usr/share/fonts/google-droid-sans-mono-fonts/DroidSansMono.ttf",
              "/usr/share/fonts/dejavu/DejaVuSansMono.ttf",
              "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"]:
        if os.path.exists(p):
            return ImageFont.truetype(p, size)
    return ImageFont.load_default()

F = font(18)
FS = font(14)
FB = font(24)

def lerp(a,b,t): return a + (b-a)*t
def lerp_color(c1,c2,t): return tuple(int(lerp(c1[i],c2[i],t)) for i in range(3))

def draw_phone(draw, cx, cy, phase):
    # phone shell
    pw,ph = 170, 250
    x0,y0 = cx-pw//2, cy-ph//2
    draw.rounded_rectangle([x0,y0,x0+pw,y0+ph], radius=28, fill=(18,20,18), outline=(120,126,114), width=3)
    draw.rounded_rectangle([x0+10,y0+12,x0+pw-10,y0+ph-12], radius=20, fill=(8,10,8))
    # glyphs
    draw.arc([cx-55,y0+35,cx+55,y0+95], 200,340, fill=(180,186,170), width=3)
    draw.arc([cx-35,y0+180,cx+35,y0+225], 20,160, fill=(120,126,114), width=2)
    draw.ellipse([cx-6,y0+20,cx+6,y0+32], fill=(50,54,48))
    draw.rounded_rectangle([cx-18,y0+ph-10,cx+18,y0+ph-5], radius=2, fill=(120,126,114))

    # screen area for mascot
    sx0,sy0,sx1,sy1 = x0+20,y0+70,x0+pw-20,y0+ph-35
    # glow
    glow = GREEN if phase < 0.5 else AMBER
    ga = int(40 + 30*math.sin(phase*math.pi))
    draw.ellipse([cx-70,cy-10,cx+70,cy+130], outline=glow, width=2)

    # android morph out (phase 0..1)
    a_alpha = max(0, min(1, 1 - (phase-0.25)/0.25)) if phase>0.25 else 1.0
    l_alpha = max(0, min(1, (phase-0.45)/0.25)) if phase>0.45 else 0.0

    # android
    if a_alpha > 0.01:
        c = lerp_color((30,40,30), GREEN, a_alpha)
        # head
        draw.rounded_rectangle([cx-40,cy-35,cx+40,cy-5], radius=18, fill=c)
        draw.rectangle([cx-40,cy-15,cx+40,cy-5], fill=c)
        # eyes
        ec = BLACK
        draw.ellipse([cx-20,cy-28,cx-12,cy-20], fill=ec)
        draw.ellipse([cx+12,cy-28,cx+20,cy-20], fill=ec)
        # antenna
        draw.line([cx-18,cy-35,cx-28,cy-52], fill=c, width=3)
        draw.line([cx+18,cy-35,cx+28,cy-52], fill=c, width=3)
        # body
        draw.rounded_rectangle([cx-40,cy,cx+40,cy+50], radius=8, fill=c)
        # arms
        draw.rounded_rectangle([cx-58,cy+5,cx-45,cy+40], radius=6, fill=c)
        draw.rounded_rectangle([cx+45,cy+5,cx+58,cy+40], radius=6, fill=c)
        # legs
        draw.rounded_rectangle([cx-25,cy+50,cx-12,cy+74], radius=6, fill=c)
        draw.rounded_rectangle([cx+12,cy+50,cx+25,cy+74], radius=6, fill=c)

    # linux penguin
    if l_alpha > 0.01:
        # soften by drawing over with slight transparency simulation via blend color
        bc = lerp_color((8,10,8), (26,29,26), l_alpha)
        wc = lerp_color((8,10,8), WHITE, l_alpha)
        oc = lerp_color((8,10,8), AMBER, l_alpha)
        out = lerp_color((8,10,8), (216,220,207), l_alpha)
        # body
        draw.ellipse([cx-38,cy-5,cx+38,cy+78], fill=bc, outline=out, width=2)
        draw.ellipse([cx-24,cy+8,cx+24,cy+68], fill=wc)
        # head
        draw.ellipse([cx-28,cy-52,cx+28,cy-2], fill=bc, outline=out, width=2)
        # eyes
        draw.ellipse([cx-18,cy-40,cx-4,cy-24], fill=wc)
        draw.ellipse([cx+4,cy-40,cx+18,cy-24], fill=wc)
        draw.ellipse([cx-13,cy-35,cx-7,cy-29], fill=BLACK)
        draw.ellipse([cx+7,cy-35,cx+13,cy-29], fill=BLACK)
        # beak
        draw.polygon([(cx-10,cy-20),(cx,cy-6),(cx+10,cy-20),(cx,cy-14)], fill=oc)
        # feet
        draw.ellipse([cx-34,cy+68,cx-4,cy+84], fill=oc)
        draw.ellipse([cx+4,cy+68,cx+34,cy+84], fill=oc)
        # flippers
        draw.arc([cx-60,cy+10,cx-20,cy+70], 110,260, fill=out, width=3)
        draw.arc([cx+20,cy+10,cx+60,cy+70], 280,70, fill=out, width=3)

    # label
    if phase < 0.45:
        label = "ANDROID 14"
        lc = GREEN
    elif phase < 0.6:
        label = "TRANSFORMING..."
        lc = AMBER
    else:
        label = "DROIDIAN LINUX"
        lc = AMBER
    bbox = draw.textbbox((0,0), label, font=FS)
    tw = bbox[2]-bbox[0]
    draw.text((cx-tw//2, y0+ph-58), label, fill=lc, font=FS)

def draw_terminal(draw, x, y, w, h, phase):
    draw.rounded_rectangle([x,y,x+w,y+h], radius=8, fill=PANEL, outline=BORDER, width=2)
    draw.rounded_rectangle([x,y,x+w,y+34], radius=8, fill=(26,32,26), outline=BORDER, width=1)
    draw.rectangle([x,y+20,x+w,y+34], fill=(26,32,26))
    for i,c in enumerate([(255,90,61),(255,176,32),(124,255,107)]):
        draw.ellipse([x+14+i*20,y+11,x+26+i*20,y+23], fill=c)
    draw.text((x+90,y+8), "BOOT TRACE / PACMAN", fill=MUTED, font=FS)

    lines = [
        ("$ ./scripts/40-flash.sh kernel", MUTED, 0.0),
        ("[dry] fastboot flash boot_a boot.img", AMBER, 0.12),
        ("[dry] fastboot flash vendor_boot_a ...", AMBER, 0.22),
        ("[ok ] slot A written, slot B recovery kept", GREEN, 0.35),
        ("[usb] rndis link up  192.168.2.15", CYAN, 0.55),
        ("[ok ] telnet shell  -> Gate 1 PASS", GREEN, 0.68),
        ("[ok ] ssh droidian@10.15.19.82 -> Gate 2", GREEN, 0.80),
        ("[ok ] Phosh on screen        -> Gate 3", GREEN, 0.90),
    ]
    ty = y+52
    for text, color, thresh in lines:
        if phase >= thresh:
            # typing effect
            t = min(1.0, (phase-thresh)/0.08)
            n = max(1,int(len(text)*t))
            draw.text((x+18,ty), text[:n], fill=color, font=FS)
        ty += 30
    # cursor
    if int(phase*20) % 2 == 0:
        draw.text((x+18, ty-6), "_", fill=AMBER, font=FS)

def make_frame(phase):
    img = Image.new('RGBA',(W,H),BG+(255,))
    d = ImageDraw.Draw(img)
    # grid
    for gx in range(0,W,28):
        d.line([(gx,0),(gx,H)], fill=(30,38,29), width=1)
    for gy in range(0,H,28):
        d.line([(0,gy),(W,gy)], fill=(30,38,29), width=1)
    # header
    d.text((40,26), "NOTHING PHONE (2A) / PACMAN", fill=AMBER, font=FS)
    d.text((40,50), "Android  →  Droidian Linux", fill=TEXT, font=FB)
    d.text((40,84), "mascot morph = stock Android base to Linux userspace bring-up", fill=MUTED, font=FS)

    draw_phone(d, 170, 255, phase)
    draw_terminal(d, 360, 120, 500, 270, phase)

    # bottom
    d.text((40,392), "Signal Amber theme · dry-run first · never touch preloader/lk", fill=MUTED, font=FS)
    return img.convert('P', palette=Image.Palette.ADAPTIVE, colors=96)

frames = []
durations = []
# hold start, morph, hold end
phases = [0.0]*10 + [i/20 for i in range(21)] + [1.0]*18
for p in phases:
    frames.append(make_frame(p))
    durations.append(90 if (p==0.0 or p==1.0) else 110)

out = os.path.join(os.path.dirname(__file__), '..', 'mascot-transform.gif')
os.makedirs(os.path.dirname(out), exist_ok=True)
frames[0].save(out, save_all=True, append_images=frames[1:], duration=durations, loop=0, optimize=True)
print('wrote', out, 'frames=', len(frames), 'size=', os.path.getsize(out))

#!/usr/bin/env python3
"""Draws the thank-you banner and heartbeat divider. Run from anywhere: python3 make.py"""
from pathlib import Path
HERE = Path(__file__).parent
PINK, ROSE, TEAL, GOLD, INK, WHITE = "#ff6fa8", "#ff3d7f", "#5eead4", "#ffd166", "#1b1030", "#fff7fb"
FONT = "font-family=\"'Trebuchet MS','Segoe UI',Verdana,sans-serif\""
HEART = "M0 6C-2 -4 -18 -4 -18 8c0 10 12 17 18 24 6-7 18-14 18-24C18 -4 2 -4 0 6Z"
ECG = "M0 0H150l14-14 16 14h26l12 20 20-92 20 112 16-40h30l18-22 22 22H500l14-14 16 14h26l12 20 20-92 20 112 16-40h30l18-22 22 22H850l14-14 16 14h26l12 20 20-92 20 112 16-40h30l18-22 22 22H1200"
CSS = """
  .ecg{stroke-dasharray:420 1600;animation:run 4s linear infinite}
  .beat{animation:beat 1.2s ease-in-out infinite;transform-box:fill-box;transform-origin:center}
  .float{animation:float 6s ease-in-out infinite}
  .twinkle{animation:tw 2.4s ease-in-out infinite;transform-box:fill-box;transform-origin:center}
  .bob{animation:bob 3.6s ease-in-out infinite}
  .shine{animation:shine 3s ease-in-out infinite}
  @keyframes run{from{stroke-dashoffset:2020}to{stroke-dashoffset:0}}
  @keyframes beat{0%,100%{transform:scale(1)}15%{transform:scale(1.22)}30%{transform:scale(1)}45%{transform:scale(1.12)}}
  @keyframes float{0%{transform:translateY(30px);opacity:0}20%,70%{opacity:.95}100%{transform:translateY(-90px);opacity:0}}
  @keyframes tw{0%,100%{opacity:.15;transform:scale(.6)}50%{opacity:1;transform:scale(1.15)}}
  @keyframes bob{0%,100%{transform:translateY(0)}50%{transform:translateY(-12px)}}
  @keyframes shine{0%,100%{fill:#fff7fb}50%{fill:#ffd166}}
  @media (prefers-reduced-motion:reduce){*{animation:none!important}}
"""

def heart(x, y, s, color, delay):
    return (f'<g transform="translate({x} {y}) scale({s})"><g class="float" style="animation-delay:-{delay}s">'
            f'<path d="{HEART}" fill="{color}"/></g></g>')

def spark(x, y, s, delay):
    return (f'<g transform="translate({x} {y}) scale({s})"><path class="twinkle" style="animation-delay:-{delay}s" '
            f'd="M0-14Q2-2 14 0Q2 2 0 14Q-2 2 -14 0Q-2-2 0-14Z" fill="{GOLD}"/></g>')

hearts = "".join(heart(*a) for a in [
    (70, 470, .8, PINK, 0), (200, 505, .5, TEAL, 2), (330, 62, .45, PINK, 4), (1000, 505, .6, ROSE, 1),
    (905, 95, .5, TEAL, 3), (1130, 470, .9, PINK, 5), (1050, 150, .4, GOLD, 2.5), (170, 130, .4, ROSE, 3.5)])
sparks = "".join(spark(*a) for a in [
    (300, 70, 1, 0), (880, 205, .7, .8), (300, 300, .6, 1.6), (1155, 70, 1.1, .4), (60, 270, .7, 1.2),
    (795, 62, .8, 2), (1145, 300, .6, .2), (95, 420, .7, 1.4)])

cap = f"""<g transform="translate(170 250)"><g class="bob">
  <path d="M-106 40L-84-46Q0-84 84-46L106 40Q0 8 -106 40Z" fill="{WHITE}" stroke="{PINK}" stroke-width="5"/>
  <path d="M-106 40Q0 8 106 40L100 66Q0 36 -100 66Z" fill="{PINK}"/>
  <g transform="translate(0 -34)"><path class="beat" d="{HEART}" fill="{ROSE}"/></g>
  <g transform="translate(0 -104) rotate(-6)"><path d="M-46 30L-54-14L-26 6L0-30L26 6L54-14L46 30Z" fill="{GOLD}"/>
    <circle cx="-54" cy="-18" r="7" fill="{TEAL}"/><circle cx="0" cy="-34" r="8" fill="{ROSE}"/><circle cx="54" cy="-18" r="7" fill="{TEAL}"/></g>
</g></g>"""

steth = f"""<g transform="translate(1030 225)"><g class="bob" style="animation-delay:-1.8s">
  <g fill="none" stroke="{TEAL}" stroke-width="11" stroke-linecap="round">
    <path d="M-62-84C-84 0 -60 56 -8 62C44 56 68 0 46-84"/>
    <path d="M-8 62C-8 134 40 160 82 128C106 108 100 78 96 66"/>
  </g>
  <circle cx="-62" cy="-90" r="12" fill="{WHITE}"/><circle cx="46" cy="-90" r="12" fill="{WHITE}"/>
  <circle cx="96" cy="44" r="36" fill="{INK}" stroke="{TEAL}" stroke-width="11"/>
  <g transform="translate(96 33) scale(.9)"><path class="beat" d="{HEART}" fill="{ROSE}"/></g>
</g></g>"""

bandage = f"""<g transform="translate(286 108) rotate(-24)"><g class="bob" style="animation-delay:-.9s">
  <rect x="-52" y="-18" width="104" height="36" rx="18" fill="#f6c99f"/><rect x="-18" y="-18" width="36" height="36" fill="#eab68a"/>
  <g fill="#c98f62"><circle cx="-6" cy="-6" r="2.5"/><circle cx="6" cy="-6" r="2.5"/><circle cx="-6" cy="6" r="2.5"/><circle cx="6" cy="6" r="2.5"/></g></g></g>"""

pill = f"""<g transform="translate(920 108) rotate(36)"><g class="bob" style="animation-delay:-2.6s">
  <rect x="-44" y="-18" width="88" height="36" rx="18" fill="{WHITE}"/><path d="M0-18H26a18 18 0 0 1 0 36H0Z" fill="{ROSE}"/></g></g>"""

banner = f"""<svg xmlns="http://www.w3.org/2000/svg" width="1200" height="560" viewBox="0 0 1200 560" role="img" aria-label="Queen Dee, Deemer_Beamer: you boot my heart">
<title>Queen Dee, Deemer_Beamer: you boot my heart</title>
<style>{CSS}</style>
<defs><linearGradient id="bg" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#2a1245"/><stop offset=".55" stop-color="{INK}"/><stop offset="1" stop-color="#3d0f33"/></linearGradient></defs>
<rect width="1200" height="560" rx="28" fill="url(#bg)"/>
<rect x="10" y="10" width="1180" height="540" rx="22" fill="none" stroke="{PINK}" stroke-width="3" stroke-dasharray="2 12" stroke-linecap="round"/>
{hearts}{sparks}{cap}{steth}{bandage}{pill}
<g text-anchor="middle" {FONT} font-weight="bold">
  <text x="600" y="92" font-size="27" font-family="'DejaVu Sans Mono','Cascadia Mono',Consolas,monospace" fill="{TEAL}">$ sudo thank --forever dee</text>
  <text class="shine" x="600" y="180" font-size="82" fill="{WHITE}">YOU BOOT</text>
  <text class="shine" x="600" y="266" font-size="82" fill="{WHITE}">MY HEART</text>
  <text x="600" y="330" font-size="46" fill="{PINK}">QUEEN DEE</text>
  <text x="600" y="372" font-size="26" fill="{GOLD}">&#8226; Deemer_Beamer &#8226;</text>
</g>
<g transform="translate(0 438)">
  <path d="{ECG}" fill="none" stroke="{TEAL}" stroke-opacity=".22" stroke-width="4" stroke-linejoin="round"/>
  <path class="ecg" d="{ECG}" fill="none" stroke="{TEAL}" stroke-width="5" stroke-linejoin="round" stroke-linecap="round"/>
</g>
<text x="600" y="530" text-anchor="middle" {FONT} font-size="22" fill="{WHITE}">UPTIME: FOREVER &#8226; CHEER: 100% &#8226; BUGS IN YOU: 0</text>
</svg>
"""

divider = f"""<svg xmlns="http://www.w3.org/2000/svg" width="1200" height="120" viewBox="0 0 1200 120" role="img" aria-label="heartbeat">
<style>{CSS}</style>
<g transform="translate(0 64) scale(1 .5)"><path d="{ECG}" fill="none" stroke="{PINK}" stroke-opacity=".3" stroke-width="5"/>
<path class="ecg" d="{ECG}" fill="none" stroke="{ROSE}" stroke-width="7" stroke-linecap="round"/></g>
<g transform="translate(1120 24)"><path class="beat" d="{HEART}" fill="{ROSE}"/></g>
</svg>
"""
(HERE / "thank-you-dee.svg").write_text(banner)
(HERE / "heartbeat.svg").write_text(divider)

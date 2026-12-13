#!/usr/bin/env python3
"""Draws the thank-you banner: a heart monitor with the message on screen. Run: python3 make.py"""
from pathlib import Path
PINK, ROSE, TEAL, GOLD, INK, WHITE = "#ff6fa8", "#ff3d7f", "#5eead4", "#ffd166", "#150d28", "#fff7fb"
SANS = "'Trebuchet MS','Segoe UI',Verdana,sans-serif"
MONO = "'DejaVu Sans Mono','Cascadia Mono',Consolas,monospace"
HEART = "M0 6C-2 -4 -18 -4 -18 8c0 10 12 17 18 24 6-7 18-14 18-24C18 -4 2 -4 0 6Z"
# one trace: a beat on each side, flat under the lettering
ECG = ("M14 190H52l10-12 12 12h14l9 16 16-112 18 142 14-46h18l14-20 16 20H262"
       "M938 190h20l10-12 12 12h14l9 16 16-112 18 142 14-46h18l14-20 16 20h57")

grid = "".join(f'<path d="M{x} 14V246"/>' for x in range(54, 1200, 40))
grid += "".join(f'<path d="M14 {y}H1186"/>' for y in range(50, 246, 40))

svg = f"""<svg xmlns="http://www.w3.org/2000/svg" width="1200" height="260" viewBox="0 0 1200 260" role="img" aria-label="Queen Dee, Deemer_Beamer: you boot my heart">
<title>Queen Dee, Deemer_Beamer: you boot my heart</title>
<style>
  .trace{{stroke-dasharray:260 800;animation:run 2.4s linear infinite}}
  .beat{{animation:beat 1.2s ease-in-out infinite;transform-box:fill-box;transform-origin:center}}
  @keyframes run{{from{{stroke-dashoffset:1060}}to{{stroke-dashoffset:0}}}}
  @keyframes beat{{0%,100%{{transform:scale(1)}}15%{{transform:scale(1.28)}}30%{{transform:scale(1)}}45%{{transform:scale(1.14)}}}}
  @media (prefers-reduced-motion:reduce){{*{{animation:none!important}}}}
</style>
<rect width="1200" height="260" rx="22" fill="{INK}"/>
<g stroke="{TEAL}" stroke-opacity=".08">{grid}</g>
<rect x="8" y="8" width="1184" height="244" rx="16" fill="none" stroke="{PINK}" stroke-width="3"/>
<g fill="none" stroke-linejoin="round" stroke-linecap="round">
  <path d="{ECG}" stroke="{TEAL}" stroke-opacity=".3" stroke-width="4"/>
  <path class="trace" d="{ECG}" stroke="{TEAL}" stroke-width="5"/>
</g>
<g text-anchor="middle" font-weight="bold">
  <text x="600" y="58" font-family="{MONO}" font-size="22" fill="{TEAL}">$ sudo thank --forever dee</text>
  <text x="600" y="142" font-family="{SANS}" font-size="62" fill="{WHITE}">YOU BOOT MY HEART</text>
  <text x="600" y="198" font-family="{SANS}" font-size="30" fill="{PINK}">QUEEN DEE <tspan fill="{GOLD}">&#8226; Deemer_Beamer</tspan></text>
</g>
<g transform="translate(600 212)"><path class="beat" d="{HEART}" fill="{ROSE}"/></g>
</svg>
"""
(Path(__file__).parent / "thank-you-dee.svg").write_text(svg)

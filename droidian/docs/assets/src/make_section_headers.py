#!/usr/bin/env python3
"""Generate cohesive Signal Amber section header strips (docs/assets/sec-*.svg)."""

import os
from xml.sax.saxutils import escape
from svg_portability import portable_svg

SECTIONS = [
    ("sec-stack", "01", "SOFTWARE STACK", "FIVE ROOTFS CHOICES · SHARED 5.15.104 BOOT STACK · FEDORA UNTESTED", "#FFB020", "#B56A00"),
    ("sec-gates", "02", "BRING-UP GATES", "EVIDENCE-GATED PROGRESSION · TELNET -> SSH -> PHOSH TOUCH", "#7CFF6B", "#1F7A3A"),
    ("sec-quickstart", "03", "QUICKSTART & PIPELINE", "DRY-RUN FIRST · BACKUP -> BUILD -> ADAPTATION -> FLASH", "#7FE7D6", "#1F7A74"),
    ("sec-flash", "04", "FLASH PATHS & A/B SLOTS", "DROIDIAN FLASH GUARDS · OTHER DISTRO SCRIPTS MODIFY IMAGES DIRECTLY", "#FF5A3D", "#C43D2A"),
    ("sec-agents", "05", "AGENT LANES & DOCS SUITE", "K / D / A TASK LANES · HUMAN STOP GATES · ZERO GUESSWORK", "#FFB020", "#B56A00"),
    ("sec-hardware", "06", "HARDWARE STATUS", "DROIDIAN SNAPSHOT · 2026-12-14 · KNOWN FAILURES AND UNTESTED HARDWARE", "#7FE7D6", "#1F7A74"),
    ("sec-recovery", "07", "RECOVERY & ESCAPE ROUTES", "FASTBOOT RESTORE · ORANGEFOX SLOT B · STOCK U2.6 ROLLBACK", "#7CFF6B", "#1F7A3A"),
]


def render_header(index: str, title: str, subtitle: str, dark_accent: str, light_accent: str) -> str:
    e_title = escape(title)
    e_sub = escape(subtitle)
    return f'''<svg xmlns="http://www.w3.org/2000/svg" width="1200" height="68" viewBox="0 0 1200 68" role="img" aria-label="{index} {e_title}: {e_sub}">
  <defs>
    <style>
      :root {{
        --bg:#0B0D0A; --panel:#141814; --border:#3A3F34; --grid:#1E261D;
        --text:#E6EBDD; --muted:#A7B09A; --accent:{dark_accent};
        --mono: "JetBrains Mono", ui-monospace, "SFMono-Regular", "DejaVu Sans Mono", Menlo, monospace;
        --sans: "Inter Display", "Inter", ui-sans-serif, system-ui, -apple-system, "Segoe UI", "DejaVu Sans", sans-serif;
      }}
      @media (prefers-color-scheme: light) {{
        :root {{
          --bg:#F6F4EC; --panel:#FBF9F2; --border:#CFC7B2; --grid:#DDD6C6;
          --text:#2B2F28; --muted:#5E6658; --accent:{light_accent};
        }}
      }}
      .tick {{ animation: tickPulse 3s ease-in-out infinite; }}
      @keyframes tickPulse {{ 0%, 100% {{ opacity: 0.35; }} 50% {{ opacity: 1; }} }}
      @media (prefers-reduced-motion: reduce) {{ .tick {{ animation: none; opacity: 0.85; }} }}
    </style>
  </defs>
  <rect width="1200" height="68" rx="8" fill="var(--panel)" stroke="var(--border)" stroke-width="1.4"/>
  <rect x="0" y="0" width="6" height="68" rx="3" fill="var(--accent)"/>
  <rect x="22" y="16" width="44" height="36" rx="6" fill="var(--bg)" stroke="var(--accent)" stroke-width="1.4"/>
  <text x="44" y="40" text-anchor="middle" font-family="var(--mono)" font-size="16" font-weight="800" fill="var(--accent)">{index}</text>
  <text x="82" y="34" font-family="var(--sans)" font-size="22" font-weight="800" fill="var(--text)" letter-spacing="-0.2">{e_title}</text>
  <text x="82" y="54" font-family="var(--mono)" font-size="11.5" font-weight="600" fill="var(--muted)" letter-spacing="1.2">{e_sub}</text>
  <g class="tick">
    <rect x="1142" y="27" width="8" height="14" rx="2" fill="var(--accent)"/>
    <rect x="1156" y="27" width="8" height="14" rx="2" fill="var(--accent)" opacity="0.5"/>
    <rect x="1170" y="27" width="8" height="14" rx="2" fill="var(--accent)" opacity="0.22"/>
  </g>
</svg>
'''


def main() -> None:
    out_dir = os.path.abspath(os.path.join(os.path.dirname(__file__), ".."))
    src_dir = os.path.abspath(os.path.dirname(__file__))
    for slug, idx, title, sub, da, la in SECTIONS:
        svg = portable_svg(render_header(idx, title, sub, da, la))
        for target in (os.path.join(src_dir, f"{slug}.svg"), os.path.join(out_dir, f"{slug}.svg")):
            with open(target, "w", encoding="utf-8") as f:
                f.write(svg)
    print(f"generated {len(SECTIONS)} section headers")


if __name__ == "__main__":
    main()

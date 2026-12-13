#!/usr/bin/env python3
"""Generate docs/assets/fedora-stack.gif: Phase 4 Fedora distrobox running on Droidian Phosh.

Renders antialiased SVG frames via CairoSVG (or rsvg-convert/resvg) and encodes
with 2-pass ffmpeg palettegen/paletteuse (with Pillow fallback).
"""

import math
import os
import shutil
import subprocess
import tempfile
from PIL import Image

try:
    import cairosvg
except ImportError:
    cairosvg = None

W, H = 960, 420

BG = "#0B0D0A"
PANEL = "#141814"
PANEL2 = "#1A201A"
BORDER = "#3A3F34"
GRID = "#192018"
TEXT = "#E6EBDD"
MUTED = "#A7B09A"
AMBER = "#FFB020"
GREEN = "#7CFF6B"
CYAN = "#7FE7D6"
FEDORA = "#51A2DA"
FEDORA_BG = "#102030"
RED = "#FF5A3D"

MONO = "JetBrains Mono, DejaVu Sans Mono, monospace"
SANS = "Inter Display, Inter, DejaVu Sans, sans-serif"

SHELL_LINES = [
    ("$ ", "./scripts/50-fedora-distrobox.sh", AMBER, TEXT, 0.04, 0.16),
    ("[ok ] ", "podman + distrobox active on Droidian trixie", GREEN, TEXT, 0.18, 0.30),
    ("[box] ", "distrobox create -n fedora quay.io/fedora/fedora", FEDORA, TEXT, 0.32, 0.46),
    ("[dnf] ", "dnf install -y git ripgrep neovim", FEDORA, TEXT, 0.48, 0.60),
    ("[exp] ", "distrobox-export --app -> ~/.local/share/applications", CYAN, TEXT, 0.62, 0.74),
    ("[ok ] ", "Fedora apps live in Phosh launcher on pacman", GREEN, CYAN, 0.76, 0.85),
]


def clamp(v: float, lo: float = 0.0, hi: float = 1.0) -> float:
    return max(lo, min(hi, v))


def ease_out_back(t: float) -> float:
    t = clamp(t)
    c1 = 1.70158
    c3 = c1 + 1.0
    return 1.0 + c3 * pow(t - 1.0, 3) + c1 * pow(t - 1.0, 2)


def lerp(a: float, b: float, t: float) -> float:
    return a + (b - a) * t


def hex_to_rgb(h: str) -> tuple[int, int, int]:
    h = h.lstrip("#")
    return (int(h[0:2], 16), int(h[2:4], 16), int(h[4:6], 16))


def lerp_hex(h1: str, h2: str, t: float) -> str:
    t = clamp(t)
    c1, c2 = hex_to_rgb(h1), hex_to_rgb(h2)
    r = int(round(lerp(c1[0], c2[0], t)))
    g = int(round(lerp(c1[1], c2[1], t)))
    b = int(round(lerp(c1[2], c2[2], t)))
    return f"#{r:02X}{g:02X}{b:02X}"


def xml_escape(s: str) -> str:
    return s.replace("&", "&amp;").replace("<", "&lt;").replace(">", "&gt;")


def build_frame_svg(p: float) -> str:
    # Phase transitions:
    #   0.00..0.32: Droidian Phosh base ready
    #   0.32..0.64: Fedora container spinning up (orbiting container ring + pull progress)
    #   0.64..0.92: App exported onto Phosh launcher grid + Fedora badge pops in!
    #   0.92..1.00: Smooth fade-out of new tile for clean seamless loop
    if p < 0.32:
        phase_label = "PHASE 04 · DROIDIAN PHOSH"
        phase_col, phase_bg = CYAN, "#102220"
        glyph_col = CYAN
        container_prog = 0.0
        app_pop = 0.0
    elif p < 0.64:
        u = (p - 0.32) / 0.32
        phase_label = "DISTROBOX · PULLING FEDORA"
        phase_col, phase_bg = AMBER, "#241908"
        glyph_col = lerp_hex(CYAN, FEDORA, u)
        container_prog = u
        app_pop = 0.0
    elif p < 0.92:
        u = clamp((p - 0.64) / 0.12)
        phase_label = "FEDORA LIVE · PHOSH EXPORT"
        phase_col, phase_bg = FEDORA, FEDORA_BG
        glyph_col = FEDORA
        container_prog = 1.0
        app_pop = ease_out_back(u)
    else:
        u = (p - 0.92) / 0.08
        phase_label = "PHASE 04 · DROIDIAN PHOSH"
        phase_col, phase_bg = CYAN, "#102220"
        glyph_col = lerp_hex(FEDORA, CYAN, u)
        container_prog = 1.0 - u
        app_pop = max(0.0, 1.0 - u)

    # Expanding arrival burst when Fedora tile pops into Phosh grid
    burst_svg = ""
    if 0.64 <= p < 0.78:
        bt = (p - 0.64) / 0.14
        br = lerp(14.0, 42.0, bt)
        bop = (1.0 - bt) * 0.8
        burst_svg = (
            f'<circle cx="206" cy="240" r="{br:.1f}" fill="none" stroke="{FEDORA}" '
            f'stroke-width="2" opacity="{bop:.2f}"/>'
        )

    # Fedora container spinning orbit angle
    orbit_deg = p * 360.0 * 2.0

    # Fedora tile geometry inside Phosh 2x3 app grid (slot 6 at cx=206, cy=240)
    fedora_tile_svg = ""
    if app_pop > 0.02:
        fedora_tile_svg = f'''
        <g transform="translate(206, 240) scale({app_pop:.3f}) translate(-206, -240)">
          <rect x="186" y="220" width="40" height="40" rx="10" fill="{FEDORA_BG}" stroke="{FEDORA}" stroke-width="1.6"/>
          <!-- Clean stylized geometric 'f' container badge -->
          <circle cx="206" cy="240" r="11" fill="none" stroke="{FEDORA}" stroke-width="2.2"/>
          <path d="M 203 246 V 237 C 203 234 205 233 208 233 H 210 M 200 240 H 208" fill="none" stroke="#E6F4FF" stroke-width="2.2" stroke-linecap="round"/>
        </g>
        <text x="206" y="272" text-anchor="middle" font-family="{MONO}" font-size="8.5" font-weight="700" fill="{FEDORA}" opacity="{clamp(app_pop):.2f}">Fedora</text>
        '''
    else:
        # Empty dashed target slot while container is being provisioned
        slot_stroke = AMBER if 0.32 <= p < 0.64 else "#2E382E"
        fedora_tile_svg = f'''
        <rect x="186" y="220" width="40" height="40" rx="10" fill="#0F140F" stroke="{slot_stroke}" stroke-width="1.3" stroke-dasharray="4 3"/>
        <circle cx="206" cy="240" r="8" fill="none" stroke="{slot_stroke}" stroke-width="1.3" stroke-dasharray="10 10" transform="rotate({orbit_deg:.1f} 206 240)"/>
        <text x="206" y="272" text-anchor="middle" font-family="{MONO}" font-size="8.5" fill="{MUTED}">distrobox</text>
        '''

    # Terminal lines with smooth typing
    term_parts = []
    char_w = 7.95
    base_y = 158
    row_h = 27
    cur_x, cur_y = 356.0, 147.0

    for idx, (tag, body, tag_col, body_col, t0, t1) in enumerate(SHELL_LINES):
        if p >= 0.94 or p < t0:
            break
        y = base_y + idx * row_h
        full = tag + body
        if p >= t1:
            n = len(full)
        else:
            frac = clamp((p - t0) / max(0.001, t1 - t0))
            n = max(1, int(round(len(full) * frac)))
        s_tag = tag[: min(len(tag), n)]
        s_body = body[: max(0, n - len(tag))]
        term_parts.append(
            f'<text x="356" y="{y}" font-family="{MONO}" font-size="12.8" font-weight="500">'
            f'<tspan fill="{tag_col}" font-weight="700">{xml_escape(s_tag)}</tspan>'
            f'<tspan fill="{body_col}">{xml_escape(s_body)}</tspan></text>'
        )
        cur_x = 356.0 + n * char_w + 4.0
        cur_y = y - 11.0

    if int(p * 22) % 2 == 0 and cur_x < 904:
        term_parts.append(
            f'<rect x="{cur_x:.1f}" y="{cur_y:.1f}" width="7.2" height="13.5" rx="1" fill="{AMBER}" opacity="0.92"/>'
        )
    term_svg = "\n    ".join(term_parts)

    # Bottom architecture pills inside right terminal
    c1_on = p >= 0.16 and p < 0.94
    c2_on = p >= 0.42 and p < 0.94
    c3_on = p >= 0.68 and p < 0.94

    def stage_pill(x: int, w: int, label: str, active: bool, col: str, abg: str) -> str:
        bg = abg if active else PANEL2
        st = col if active else BORDER
        tc = col if active else MUTED
        dot = col if active else "#3E453A"
        return (
            f'<rect x="{x}" y="340" width="{w}" height="28" rx="6" fill="{bg}" stroke="{st}" stroke-width="1.2"/>'
            f'<circle cx="{x + 14}" cy="354" r="3.8" fill="{dot}"/>'
            f'<text x="{x + 25}" y="358" font-family="{MONO}" font-size="11" font-weight="700" fill="{tc}">{label}</text>'
        )

    arch_strip = (
        stage_pill(356, 174, "HOST · DROIDIAN", c1_on, GREEN, "#112211")
        + stage_pill(542, 178, "PODMAN · FEDORA", c2_on, FEDORA, FEDORA_BG)
        + stage_pill(732, 176, "PHOSH · EXPORT", c3_on, CYAN, "#102220")
    )

    # Mini container bar width inside phone footer
    bar_w = container_prog * 110.0
    bar_col = FEDORA if container_prog >= 0.95 else AMBER

    return f'''<svg xmlns="http://www.w3.org/2000/svg" width="{W}" height="{H}" viewBox="0 0 {W} {H}">
  <defs>
    <linearGradient id="fgTop" x1="0" x2="0" y1="0" y2="1">
      <stop offset="0%" stop-color="{FEDORA}" stop-opacity="0.14"/>
      <stop offset="100%" stop-color="{FEDORA}" stop-opacity="0"/>
    </linearGradient>
    <radialGradient id="phoshBg" cx="50%" cy="35%" r="65%">
      <stop offset="0%" stop-color="#172424"/>
      <stop offset="100%" stop-color="#070A08"/>
    </radialGradient>
    <pattern id="fgGrid" x="0" y="0" width="28" height="28" patternUnits="userSpaceOnUse">
      <path d="M28 0H0V28" fill="none" stroke="{GRID}" stroke-width="1"/>
    </pattern>
    <clipPath id="clipPhosh">
      <rect x="103" y="114" width="146" height="248" rx="20"/>
    </clipPath>
  </defs>

  <rect width="{W}" height="{H}" fill="{BG}"/>
  <rect width="{W}" height="{H}" fill="url(#fgGrid)"/>
  <rect width="{W}" height="110" fill="url(#fgTop)"/>

  <!-- Corner brackets -->
  <g stroke="{AMBER}" stroke-width="1.8" fill="none" opacity="0.8">
    <path d="M18 40 L18 16 L42 16"/>
    <path d="M918 16 L942 16 L942 40"/>
    <path d="M18 380 L18 404 L42 404"/>
    <path d="M918 404 L942 404 L942 380"/>
  </g>

  <!-- Header -->
  <text x="36" y="36" font-family="{MONO}" font-size="11.5" font-weight="700" fill="{CYAN}" letter-spacing="2">PHASE 4 ENDGAME // ON-DEVICE CONTAINER USERSPACE</text>
  <text x="36" y="66" font-family="{SANS}" font-size="26" font-weight="800" fill="{TEXT}">Droidian Phosh</text>
  <text x="236" y="66" font-family="{SANS}" font-size="26" font-weight="800" fill="{AMBER}">+</text>
  <text x="262" y="66" font-family="{SANS}" font-size="26" font-weight="800" fill="{FEDORA}">Fedora Distrobox</text>
  <text x="36" y="86" font-family="{MONO}" font-size="11.5" fill="{MUTED}">native podman container on MT6886 · dnf packages exported straight to the Phosh home grid</text>

  <!-- Dynamic phase badge -->
  <rect x="684" y="32" width="240" height="32" rx="6" fill="{phase_bg}" stroke="{phase_col}" stroke-width="1.4"/>
  <circle cx="702" cy="48" r="4" fill="{phase_col}"/>
  <text x="716" y="52.5" font-family="{MONO}" font-size="11.5" font-weight="700" fill="{phase_col}" letter-spacing="0.7">{phase_label}</text>

  <!-- LEFT CHAMBER: Nothing Phone (2a) running Phosh + Fedora App Grid -->
  <rect x="36" y="98" width="280" height="284" rx="10" fill="{PANEL}" stroke="{BORDER}" stroke-width="1.5"/>

  <!-- Side buttons -->
  <rect x="90" y="158" width="4" height="22" rx="2" fill="#6E7668"/>
  <rect x="90" y="188" width="4" height="22" rx="2" fill="#6E7668"/>
  <rect x="258" y="172" width="4" height="30" rx="2" fill="{AMBER}" opacity="0.85"/>

  <!-- Phone chassis -->
  <rect x="94" y="106" width="164" height="264" rx="28" fill="#181C18" stroke="#767F70" stroke-width="2.2"/>
  <rect x="103" y="114" width="146" height="248" rx="20" fill="url(#phoshBg)"/>

  <g clip-path="url(#clipPhosh)">
    <!-- Subtle Phone 2a Glyph ring halo in background -->
    <g fill="none" stroke="{glyph_col}" stroke-width="2.5" stroke-linecap="round" opacity="0.28">
      <path d="M 122 184 A 58 58 0 0 1 168 140"/>
      <path d="M 184 140 A 58 58 0 0 1 230 198"/>
    </g>

    <!-- Phosh Top Status Bar -->
    <rect x="103" y="114" width="146" height="22" fill="#0B0F0C" opacity="0.88"/>
    <text x="115" y="129" font-family="{MONO}" font-size="9" font-weight="700" fill="{TEXT}">18:59</text>
    <circle cx="176" cy="124" r="3" fill="#1C221C" stroke="#364036" stroke-width="0.9"/>
    <text x="238" y="129" text-anchor="end" font-family="{MONO}" font-size="8.5" font-weight="700" fill="{GREEN}">USB · 94%</text>

    <!-- Phosh Label -->
    <text x="176" y="151" text-anchor="middle" font-family="{MONO}" font-size="9" font-weight="700" fill="{CYAN}" letter-spacing="1.4">PHOSH // PACMAN</text>

    <!-- 2x3 Phosh App Launcher Grid -->
    <!-- Row 1: Terminal, Files -->
    <rect x="126" y="162" width="40" height="40" rx="10" fill="#152016" stroke="{GREEN}" stroke-width="1.2"/>
    <text x="146" y="187" text-anchor="middle" font-family="{MONO}" font-size="14" font-weight="800" fill="{GREEN}">&gt;_</text>
    <text x="146" y="213" text-anchor="middle" font-family="{MONO}" font-size="8.5" fill="{MUTED}">Term</text>

    <rect x="186" y="162" width="40" height="40" rx="10" fill="#182018" stroke="{AMBER}" stroke-width="1.2"/>
    <rect x="196" y="175" width="20" height="14" rx="2.5" fill="none" stroke="{AMBER}" stroke-width="1.5"/>
    <path d="M 196 178 H 204 L 206 175 H 216" fill="none" stroke="{AMBER}" stroke-width="1.5"/>
    <text x="206" y="213" text-anchor="middle" font-family="{MONO}" font-size="8.5" fill="{MUTED}">Files</text>

    <!-- Row 2: Settings, FEDORA DISTROBOX TARGET -->
    <rect x="126" y="220" width="40" height="40" rx="10" fill="#141F1E" stroke="{CYAN}" stroke-width="1.2"/>
    <circle cx="146" cy="240" r="8" fill="none" stroke="{CYAN}" stroke-width="1.7" stroke-dasharray="3 2"/>
    <circle cx="146" cy="240" r="3" fill="{CYAN}"/>
    <text x="146" y="272" text-anchor="middle" font-family="{MONO}" font-size="8.5" fill="{MUTED}">Config</text>

    {burst_svg}
    {fedora_tile_svg}

    <!-- Container Status Card at bottom of Phosh screen -->
    <rect x="114" y="288" width="124" height="48" rx="9" fill="#0E1410" stroke="{BORDER}" stroke-width="1.1"/>
    <text x="124" y="304" font-family="{MONO}" font-size="8.5" font-weight="700" fill="{FEDORA}">DISTROBOX :: FEDORA</text>
    <text x="124" y="317" font-family="{MONO}" font-size="8" fill="{MUTED}">podman · dnf · aarch64</text>
    <rect x="122" y="324" width="108" height="4.5" rx="2.2" fill="#1C241D"/>
    <rect x="122" y="324" width="{bar_w * (108.0 / 110.0):.1f}" height="4.5" rx="2.2" fill="{bar_col}"/>

    <!-- Phosh bottom home pill -->
    <rect x="156" y="352" width="40" height="3" rx="1.5" fill="#6A7668" opacity="0.85"/>
  </g>

  <!-- RIGHT CHAMBER: SSH Container Session -->
  <rect x="336" y="98" width="588" height="284" rx="10" fill="{PANEL}" stroke="{BORDER}" stroke-width="1.5"/>
  <path d="M346 98 H914 Q924 98 924 108 V132 H336 V108 Q336 98 346 98 Z" fill="{PANEL2}" stroke="{BORDER}" stroke-width="1.5"/>
  <circle cx="356" cy="115" r="5" fill="{RED}" opacity="0.88"/>
  <circle cx="372" cy="115" r="5" fill="{AMBER}" opacity="0.88"/>
  <circle cx="388" cy="115" r="5" fill="{GREEN}" opacity="0.88"/>
  <text x="408" y="119" font-family="{MONO}" font-size="12" font-weight="700" fill="{MUTED}" letter-spacing="1.2">SSH // droidian@10.15.19.82</text>
  <text x="908" y="119" text-anchor="end" font-family="{MONO}" font-size="11.5" font-weight="700" fill="{FEDORA}">FEDORA CONTAINER</text>

  <g>
    {term_svg}
  </g>

  <line x1="356" y1="328" x2="908" y2="328" stroke="#242C22" stroke-width="1"/>
  {arch_strip}

  <!-- Footer -->
  <text x="36" y="401" font-family="{MONO}" font-size="11.5" fill="{MUTED}">Phase 4 runs on the phone after Gates 1-3 pass · reproducible via docs/assets/src/make_fedora_gif.py</text>
  <text x="924" y="401" text-anchor="end" font-family="{MONO}" font-size="11.5" fill="{FEDORA}">podman + distrobox</text>
</svg>'''


def render_svg_to_png_bytes(svg_str: str, tmpdir: str, idx: int) -> bytes:
    if cairosvg is not None:
        return cairosvg.svg2png(bytestring=svg_str.encode("utf-8"), output_width=W, output_height=H)
    svg_file = os.path.join(tmpdir, f"f_{idx:03d}.svg")
    png_file = os.path.join(tmpdir, f"f_{idx:03d}.png")
    with open(svg_file, "w", encoding="utf-8") as f:
        f.write(svg_str)
    if shutil.which("rsvg-convert"):
        subprocess.run(["rsvg-convert", "-w", str(W), "-h", str(H), svg_file, "-o", png_file], check=True)
    elif shutil.which("resvg"):
        subprocess.run(["resvg", "-w", str(W), "-h", str(H), svg_file, png_file], check=True)
    else:
        raise RuntimeError("Need cairosvg, rsvg-convert, or resvg to render frames")
    with open(png_file, "rb") as f:
        return f.read()


def main() -> None:
    out_gif = os.path.abspath(os.path.join(os.path.dirname(__file__), "..", "fedora-stack.gif"))
    os.makedirs(os.path.dirname(out_gif), exist_ok=True)

    n_frames = 80
    fps = 16

    with tempfile.TemporaryDirectory(prefix="pacman_fedora_") as tmpdir:
        png_paths = []
        for i in range(n_frames):
            p = i / n_frames
            png_bytes = render_svg_to_png_bytes(build_frame_svg(p), tmpdir, i)
            png_path = os.path.join(tmpdir, f"frame_{i:03d}.png")
            with open(png_path, "wb") as f:
                f.write(png_bytes)
            png_paths.append(png_path)

        ffmpeg = shutil.which("ffmpeg")
        if ffmpeg:
            palette_path = os.path.join(tmpdir, "palette.png")
            inp = os.path.join(tmpdir, "frame_%03d.png")
            subprocess.run(
                [
                    ffmpeg, "-y", "-v", "error",
                    "-framerate", str(fps), "-i", inp,
                    "-vf", "palettegen=max_colors=128:stats_mode=diff",
                    palette_path,
                ],
                check=True,
            )
            subprocess.run(
                [
                    ffmpeg, "-y", "-v", "error",
                    "-framerate", str(fps), "-i", inp, "-i", palette_path,
                    "-lavfi", "paletteuse=dither=bayer:bayer_scale=3:diff_mode=rectangle",
                    "-loop", "0",
                    out_gif,
                ],
                check=True,
            )
        else:
            frames = [
                Image.open(p).convert("RGB").quantize(colors=128, method=Image.Quantize.MEDIANCUT)
                for p in png_paths
            ]
            frames[0].save(
                out_gif,
                save_all=True,
                append_images=frames[1:],
                duration=int(1000 / fps),
                loop=0,
                optimize=True,
            )

    print(f"wrote {out_gif} frames={n_frames} fps={fps} size={os.path.getsize(out_gif)}")


if __name__ == "__main__":
    main()

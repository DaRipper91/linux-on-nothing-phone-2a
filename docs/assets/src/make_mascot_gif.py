#!/usr/bin/env python3
"""Generate docs/assets/mascot-transform.gif from clean antialiased vector frames.

Renders the Nothing Phone (2a) 'pacman' hardware-flash sequence:
  Phase 1 (Android 14)   -> Sculpted Android bot + green Glyph LEDs
  Phase 2 (Laser Flash)  -> Signal Amber scanline wipe + blueprint wireframe + sparks
  Phase 3 (Droidian OS)  -> Sculpted Tux penguin + cyan Glyph LEDs + Gates 1-3 PASS
  Phase 4 (Reset Sweep)  -> Seamless reverse wipe back to Android 14

Uses CairoSVG (or rsvg-convert/resvg) for crisp vector antialiasing and ffmpeg
palettegen/paletteuse (with Pillow fallback) for compact, artifact-free GIF output.
"""

import io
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

W, H = 960, 440

# Signal Amber dark tokens (mirrors docs/assets/palette.json)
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
RED = "#FF5A3D"

MONO = "JetBrains Mono, DejaVu Sans Mono, monospace"
SANS = "Inter Display, Inter, DejaVu Sans, sans-serif"

TRACE_LINES = [
    ("$ ", "./scripts/40-flash.sh kernel", AMBER, TEXT, 0.03, 0.13),
    ("[dry] ", "fastboot flash boot_a boot.img", AMBER, TEXT, 0.15, 0.25),
    ("[dry] ", "fastboot flash init_boot_a + vendor_boot_a", AMBER, TEXT, 0.27, 0.37),
    ("[ok ] ", "slot A written · slot B OrangeFox kept", GREEN, TEXT, 0.39, 0.49),
    ("[usb] ", "rndis link up -> 192.168.2.15 (telnet)", CYAN, TEXT, 0.52, 0.61),
    ("[ok ] ", "ssh droidian@10.15.19.82 -> Gate 2 PASS", GREEN, TEXT, 0.63, 0.70),
    ("[ok ] ", "Phosh UI + touch ready   -> Gate 3 PASS", GREEN, CYAN, 0.72, 0.79),
]

# Deterministic spark seeds along the scanline frontier: (x_offset_frac, speed, phase_off, radius)
SPARKS = [
    (0.14, 1.3, 0.0, 2.2),
    (0.24, 1.7, 0.4, 1.8),
    (0.35, 1.1, 0.8, 2.5),
    (0.46, 1.9, 0.2, 1.6),
    (0.55, 1.4, 0.6, 2.3),
    (0.67, 1.6, 0.1, 1.9),
    (0.76, 1.2, 0.5, 2.1),
    (0.86, 1.8, 0.9, 1.7),
]


def clamp(v: float, lo: float = 0.0, hi: float = 1.0) -> float:
    return max(lo, min(hi, v))


def ease_in_out_cubic(t: float) -> float:
    t = clamp(t)
    return 4 * t * t * t if t < 0.5 else 1 - pow(-2 * t + 2, 3) / 2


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
    """Build one complete vector SVG frame for normalized cycle phase p in [0, 1)."""
    # Determine wipe frontier y in canonical 200x200 mascot space (y=12..188)
    #   0.00..0.24: Android idle
    #   0.24..0.52: Forward laser flash sweep (top -> bottom)
    #   0.52..0.88: Droidian Tux idle + Gates 1..3 lit
    #   0.88..0.98: Reverse reset sweep (bottom -> top)
    #   0.98..1.00: Brief settle back into Android
    if p < 0.24:
        wipe_y = 0.0
        beam_alpha = 0.0
        flash_progress = 0.0
        mode = "android"
    elif p < 0.52:
        u = ease_in_out_cubic((p - 0.24) / 0.28)
        wipe_y = lerp(6.0, 194.0, u)
        beam_alpha = math.sin(clamp((p - 0.24) / 0.28) * math.pi)
        beam_alpha = clamp(beam_alpha * 2.2)
        flash_progress = u
        mode = "flash"
    elif p < 0.88:
        wipe_y = 200.0
        beam_alpha = 0.0
        flash_progress = 1.0
        mode = "linux"
    elif p < 0.98:
        u = ease_in_out_cubic((p - 0.88) / 0.10)
        wipe_y = lerp(194.0, 6.0, u)
        beam_alpha = clamp(math.sin(u * math.pi) * 2.0)
        flash_progress = 1.0 - u
        mode = "reset"
    else:
        wipe_y = 0.0
        beam_alpha = 0.0
        flash_progress = 0.0
        mode = "android"

    # Glyph LED color + glow transitions
    if p < 0.22:
        glyph_color = GREEN
        glyph_op = 0.62 + 0.15 * math.sin(p * 2 * math.pi * 4)
        glyph_bloom = 0.0
    elif p < 0.26:
        t = (p - 0.22) / 0.04
        glyph_color = lerp_hex(GREEN, AMBER, t)
        glyph_op = lerp(0.68, 0.98, t)
        glyph_bloom = lerp(0.0, 0.35, t)
    elif p < 0.52:
        glyph_color = AMBER
        glyph_op = 0.88 + 0.12 * math.sin((p - 0.26) * 40)
        glyph_bloom = 0.26 + 0.14 * math.sin((p - 0.26) * 40)
    elif p < 0.58:
        t = (p - 0.52) / 0.06
        glyph_color = lerp_hex(AMBER, CYAN, t)
        glyph_op = lerp(0.95, 0.78, t)
        glyph_bloom = lerp(0.30, 0.08, t)
    elif p < 0.88:
        glyph_color = CYAN
        glyph_op = 0.70 + 0.14 * math.sin(p * 2 * math.pi * 3)
        glyph_bloom = 0.08
    else:
        t = clamp((p - 0.88) / 0.10)
        glyph_color = lerp_hex(AMBER, GREEN, t)
        glyph_op = 0.82
        glyph_bloom = 0.22 * (1.0 - t)

    # Subtle mascot float + celebratory settle bounce when Tux finishes materializing
    float_y = -2.4 * math.sin(p * 2 * math.pi * 3)
    tux_scale = 1.0
    flipper_tilt = 0.0
    if 0.52 <= p < 0.62:
        u = (p - 0.52) / 0.10
        bounce = math.exp(-5.0 * u) * math.sin(u * math.pi * 2.5) * 0.045
        tux_scale = 1.0 + bounce
        flipper_tilt = -6.0 * math.sin(u * math.pi)
    elif 0.62 <= p < 0.88:
        flipper_tilt = -2.5 * math.sin((p - 0.62) * 14)

    # Natural eye blinks (Android blinks around p=0.12, Tux blinks around p=0.71)
    def blink_scale(center: float) -> float:
        d = abs(p - center)
        if d < 0.018:
            return lerp(0.12, 1.0, d / 0.018)
        return 1.0

    android_eye_sy = blink_scale(0.12)
    tux_eye_sy = blink_scale(0.71)

    # Antenna signal ping ring during Android hold
    ping_svg = ""
    if p < 0.24:
        ping_t = (p * 5.0) % 1.0
        pr = lerp(4.0, 18.0, ping_t)
        pop = (1.0 - ping_t) * 0.65
        ping_svg = (
            f'<circle cx="62" cy="28" r="{pr:.1f}" fill="none" stroke="{GREEN}" '
            f'stroke-width="1.3" opacity="{pop:.2f}"/>'
            f'<circle cx="138" cy="28" r="{pr:.1f}" fill="none" stroke="{GREEN}" '
            f'stroke-width="1.3" opacity="{pop:.2f}"/>'
        )

    # Completion burst ring right after Tux finishes flashing
    burst_svg = ""
    if 0.51 <= p < 0.64:
        bt = (p - 0.51) / 0.13
        br = lerp(42.0, 82.0, ease_in_out_cubic(bt))
        bop = (1.0 - bt) * 0.65
        burst_svg = (
            f'<circle cx="176" cy="238" r="{br:.1f}" fill="none" stroke="{CYAN}" '
            f'stroke-width="2.2" opacity="{bop:.2f}"/>'
        )

    # Rotating precision reticle angle
    reticle_deg = p * 120.0

    # Spark particles riding off the active laser scanline
    sparks_svg = ""
    if beam_alpha > 0.05:
        parts = []
        for xf, spd, poff, rad in SPARKS:
            st = (p * 7.0 * spd + poff) % 1.0
            sx = lerp(24.0, 176.0, xf) + math.sin(st * 8.0 + poff * 6.0) * 5.0
            sy = wipe_y - st * 26.0
            sop = (1.0 - st) * beam_alpha * 0.95
            col = "#FFE599" if st < 0.4 else AMBER
            parts.append(
                f'<circle cx="{sx:.1f}" cy="{sy:.1f}" r="{rad * (1.0 - 0.4 * st):.2f}" '
                f'fill="{col}" opacity="{sop:.2f}"/>'
            )
        sparks_svg = "".join(parts)

    # Header phase badge + OLED screen status pill
    if mode == "android":
        phase_label = "PHASE 01 · STOCK ANDROID"
        phase_col, phase_bg = GREEN, "#112211"
        pill_label = "ANDROID 14"
        pill_col, pill_bg = GREEN, "#102210"
    elif mode in ("flash", "reset"):
        phase_label = "PHASE 02 · FASTBOOT FLASH" if mode == "flash" else "CYCLE RESET · SLOT A"
        phase_col, phase_bg = AMBER, "#241908"
        pill_label = f"FLASHING {int(flash_progress * 100):02d}%"
        pill_col, pill_bg = AMBER, "#261A08"
    else:
        phase_label = "PHASE 03 · DROIDIAN LIVE"
        phase_col, phase_bg = CYAN, "#102220"
        pill_label = "DROIDIAN OS"
        pill_col, pill_bg = CYAN, "#102220"

    # Terminal lines with smooth typing and active block cursor at the exact cursor head
    term_svg_parts = []
    active_cursor_x = 356
    active_cursor_y = 160
    base_y = 162
    row_h = 26
    char_w = 8.10  # JetBrains Mono 13px advance in CairoSVG

    for idx, (tag, body, tag_col, body_col, t0, t1) in enumerate(TRACE_LINES):
        # Clear trace cleanly during reset sweep
        if p >= 0.93:
            break
        if p < t0:
            break
        y = base_y + idx * row_h
        full = tag + body
        if p >= t1:
            n_chars = len(full)
        else:
            frac = clamp((p - t0) / max(0.001, t1 - t0))
            n_chars = max(1, int(round(len(full) * frac)))

        shown_tag = tag[: min(len(tag), n_chars)]
        shown_body = body[: max(0, n_chars - len(tag))]
        term_svg_parts.append(
            f'<text x="356" y="{y}" font-family="{MONO}" font-size="13" font-weight="500">'
            f'<tspan fill="{tag_col}" font-weight="700">{xml_escape(shown_tag)}</tspan>'
            f'<tspan fill="{body_col}">{xml_escape(shown_body)}</tspan></text>'
        )
        active_cursor_x = 356 + n_chars * char_w + 4
        active_cursor_y = y - 11

    # Blink cursor cleanly at active line end (never outside terminal bounds)
    if int(p * 22) % 2 == 0 and active_cursor_x < 904:
        term_svg_parts.append(
            f'<rect x="{active_cursor_x:.1f}" y="{active_cursor_y}" width="7.5" height="14" '
            f'rx="1" fill="{AMBER}" opacity="0.92"/>'
        )
    term_svg = "\n    ".join(term_svg_parts)

    # Gate LED strip states inside terminal footer
    g1_on = 0.53 <= p < 0.93
    g2_on = 0.64 <= p < 0.93
    g3_on = 0.74 <= p < 0.93

    def gate_chip(x: int, label: str, active: bool, col: str, active_bg: str) -> str:
        bg = active_bg if active else PANEL2
        stroke = col if active else BORDER
        tc = col if active else MUTED
        dot = col if active else "#3E453A"
        return (
            f'<rect x="{x}" y="358" width="176" height="28" rx="6" fill="{bg}" stroke="{stroke}" stroke-width="1.2"/>'
            f'<circle cx="{x + 16}" cy="372" r="4" fill="{dot}"/>'
            f'<text x="{x + 28}" y="376.5" font-family="{MONO}" font-size="11.5" font-weight="700" fill="{tc}">{label}</text>'
        )

    gates_strip = (
        gate_chip(356, "GATE 1 · KERNEL", g1_on, GREEN, "#112211")
        + gate_chip(544, "GATE 2 · SSH", g2_on, AMBER, "#241908")
        + gate_chip(732, "GATE 3 · PHOSH", g3_on, CYAN, "#102220")
    )

    # Progress bar width inside phone chamber
    prog_w = max(0.0, min(142.0, flash_progress * 142.0))
    prog_col = AMBER if mode in ("flash", "reset") else (CYAN if mode == "linux" else GREEN)

    # Wireframe slice band centered around wipe_y
    wire_y = wipe_y - 16.0
    wire_op = beam_alpha * 0.95

    return f'''<svg xmlns="http://www.w3.org/2000/svg" width="{W}" height="{H}" viewBox="0 0 {W} {H}">
  <defs>
    <linearGradient id="topGlow" x1="0" x2="0" y1="0" y2="1">
      <stop offset="0%" stop-color="{AMBER}" stop-opacity="0.14"/>
      <stop offset="100%" stop-color="{AMBER}" stop-opacity="0"/>
    </linearGradient>
    <linearGradient id="scanGrad" x1="0" x2="0" y1="0" y2="1">
      <stop offset="0%" stop-color="{AMBER}" stop-opacity="0"/>
      <stop offset="68%" stop-color="{AMBER}" stop-opacity="0.36"/>
      <stop offset="94%" stop-color="#FFE499" stop-opacity="0.98"/>
      <stop offset="100%" stop-color="{AMBER}" stop-opacity="0"/>
    </linearGradient>
    <linearGradient id="androidGrad" x1="0.2" y1="0" x2="0.8" y2="1">
      <stop offset="0%" stop-color="#A6FF96"/>
      <stop offset="48%" stop-color="#6FE85B"/>
      <stop offset="100%" stop-color="#35A832"/>
    </linearGradient>
    <linearGradient id="tuxBodyGrad" x1="0.2" y1="0" x2="0.8" y2="1">
      <stop offset="0%" stop-color="#354035"/>
      <stop offset="48%" stop-color="#1A201A"/>
      <stop offset="100%" stop-color="#0D110D"/>
    </linearGradient>
    <linearGradient id="tuxBellyGrad" x1="0.5" y1="0" x2="0.5" y2="1">
      <stop offset="0%" stop-color="#FAF8F0"/>
      <stop offset="70%" stop-color="#EAE5D7"/>
      <stop offset="100%" stop-color="#D4CEBE"/>
    </linearGradient>
    <linearGradient id="tuxBeakGrad" x1="0.5" y1="0" x2="0.5" y2="1">
      <stop offset="0%" stop-color="#FFD466"/>
      <stop offset="55%" stop-color="{AMBER}"/>
      <stop offset="100%" stop-color="#D67E08"/>
    </linearGradient>
    <radialGradient id="oledBg" cx="50%" cy="44%" r="58%">
      <stop offset="0%" stop-color="#1B241B"/>
      <stop offset="100%" stop-color="#060806"/>
    </radialGradient>
    <pattern id="bgGrid" x="0" y="0" width="28" height="28" patternUnits="userSpaceOnUse">
      <path d="M28 0H0V28" fill="none" stroke="{GRID}" stroke-width="1"/>
    </pattern>

    <clipPath id="clipScreen">
      <rect x="103" y="124" width="146" height="248" rx="20"/>
    </clipPath>
    <clipPath id="clipAndroid">
      <rect x="0" y="{wipe_y:.2f}" width="200" height="{max(0.0, 205.0 - wipe_y):.2f}"/>
    </clipPath>
    <clipPath id="clipTux">
      <rect x="0" y="0" width="200" height="{max(0.0, wipe_y):.2f}"/>
    </clipPath>
    <clipPath id="clipWire">
      <rect x="0" y="{wire_y:.2f}" width="200" height="24"/>
    </clipPath>
  </defs>

  <!-- Canvas background -->
  <rect width="{W}" height="{H}" fill="{BG}"/>
  <rect width="{W}" height="{H}" fill="url(#bgGrid)"/>
  <rect width="{W}" height="120" fill="url(#topGlow)"/>

  <!-- Precision corner registration brackets -->
  <g stroke="{AMBER}" stroke-width="1.8" fill="none" opacity="0.8">
    <path d="M18 40 L18 16 L42 16"/>
    <path d="M918 16 L942 16 L942 40"/>
    <path d="M18 400 L18 424 L42 424"/>
    <path d="M918 424 L942 424 L942 400"/>
  </g>

  <!-- Header -->
  <text x="36" y="38" font-family="{MONO}" font-size="12" font-weight="700" fill="{AMBER}" letter-spacing="2">NOTHING PHONE (2A) · PACMAN // MT6886</text>
  <text x="36" y="70" font-family="{SANS}" font-size="28" font-weight="800" fill="{GREEN}">Android 14</text>
  <!-- Crisp vector arrow (zero tofu glyph risk) -->
  <g stroke="{AMBER}" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round" fill="none">
    <line x1="196" y1="60" x2="226" y2="60"/>
    <polyline points="219,53 227,60 219,67"/>
  </g>
  <text x="242" y="70" font-family="{SANS}" font-size="28" font-weight="800" fill="{TEXT}">Droidian Linux</text>
  <text x="36" y="90" font-family="{MONO}" font-size="11.5" fill="{MUTED}">stock Android vendor (API 33) underneath · custom 5.15 GKI kernel + Phosh userspace on slot A</text>

  <!-- Live dynamic phase pill (top right) -->
  <rect x="688" y="36" width="236" height="32" rx="6" fill="{phase_bg}" stroke="{phase_col}" stroke-width="1.4"/>
  <circle cx="706" cy="52" r="4" fill="{phase_col}"/>
  <text x="720" y="56.5" font-family="{MONO}" font-size="12" font-weight="700" fill="{phase_col}" letter-spacing="0.8">{phase_label}</text>

  <!-- LEFT CHAMBER: Nothing Phone (2a) Hardware + Kinetic Mascot Stage -->
  <rect x="36" y="106" width="280" height="292" rx="10" fill="{PANEL}" stroke="{BORDER}" stroke-width="1.5"/>

  <!-- Phone hardware side buttons -->
  <rect x="90" y="168" width="4" height="22" rx="2" fill="#6E7668"/>
  <rect x="90" y="198" width="4" height="22" rx="2" fill="#6E7668"/>
  <rect x="258" y="182" width="4" height="30" rx="2" fill="{AMBER}" opacity="0.85"/>

  <!-- Nothing Phone (2a) chassis -->
  <rect x="94" y="116" width="164" height="264" rx="28" fill="#181C18" stroke="#767F70" stroke-width="2.2"/>
  <rect x="97" y="119" width="158" height="258" rx="25" fill="none" stroke="#AAB4A3" stroke-width="0.7" opacity="0.35"/>

  <!-- OLED screen -->
  <rect x="103" y="124" width="146" height="248" rx="20" fill="url(#oledBg)"/>

  <g clip-path="url(#clipScreen)">
    <rect x="103" y="124" width="146" height="248" fill="url(#bgGrid)" opacity="0.45"/>

    <!-- Punch-hole selfie camera -->
    <circle cx="176" cy="134" r="3.4" fill="#1C221C" stroke="#364036" stroke-width="1"/>
    <circle cx="175" cy="133" r="1" fill="#526052"/>

    <!-- Subtle Phone (2a) horizontal dual-camera pill watermark -->
    <rect x="150" y="192" width="52" height="20" rx="10" fill="none" stroke="#343E34" stroke-width="1.1" opacity="0.30"/>
    <circle cx="165" cy="202" r="5" fill="none" stroke="#343E34" stroke-width="1" opacity="0.26"/>
    <circle cx="187" cy="202" r="5" fill="none" stroke="#343E34" stroke-width="1" opacity="0.26"/>

    <!-- Rotating precision reticle -->
    <circle cx="176" cy="238" r="58" fill="none" stroke="#344034" stroke-width="1" stroke-dasharray="3 8" transform="rotate({reticle_deg:.1f} 176 238)"/>

    <!-- Signature Nothing Phone (2a) 3 Glyph LED Strips -->
    <g fill="none" stroke-linecap="round">
      <g stroke="{glyph_color}" stroke-width="7" opacity="{glyph_bloom:.2f}">
        <path d="M 127 203 A 54 54 0 0 1 170 160"/>
        <path d="M 184 160 A 54 54 0 0 1 227 214"/>
        <path d="M 125 244 A 54 54 0 0 0 159 286"/>
      </g>
      <g stroke="{glyph_color}" stroke-width="3.2" opacity="{glyph_op:.2f}">
        <path d="M 127 203 A 54 54 0 0 1 170 160"/>
        <path d="M 184 160 A 54 54 0 0 1 227 214"/>
        <path d="M 125 244 A 54 54 0 0 0 159 286"/>
      </g>
    </g>

    {burst_svg}

    <!-- MASCOT STAGE: 200x200 canonical artboard mapped to (108, 166) at scale 0.68 -> 136x136 (y=166..302) -->
    <g transform="translate(108, {166 + float_y:.2f}) scale(0.68)">

      <!-- LAYER 1: Sculpted Android 14 Bot -->
      <g clip-path="url(#clipAndroid)">
        {ping_svg}
        <line x1="76" y1="48" x2="62" y2="28" stroke="{GREEN}" stroke-width="5.5" stroke-linecap="round"/>
        <line x1="124" y1="48" x2="138" y2="28" stroke="{GREEN}" stroke-width="5.5" stroke-linecap="round"/>
        <circle cx="62" cy="28" r="3.5" fill="#C4FFBC"/>
        <circle cx="138" cy="28" r="3.5" fill="#C4FFBC"/>
        <path d="M 59 76 A 41 37 0 0 1 141 76 Z" fill="url(#androidGrad)"/>
        <path d="M 65 73 A 35 31 0 0 1 135 73" fill="none" stroke="#FFFFFF" stroke-width="2.5" stroke-linecap="round" opacity="0.28"/>
        <g transform="translate(100, 60) scale(1, {android_eye_sy:.2f}) translate(-100, -60)">
          <circle cx="82" cy="60" r="5.2" fill="#0A100A"/>
          <circle cx="118" cy="60" r="5.2" fill="#0A100A"/>
          <circle cx="80.5" cy="58.5" r="1.6" fill="#C8FFC0" opacity="0.85"/>
          <circle cx="116.5" cy="58.5" r="1.6" fill="#C8FFC0" opacity="0.85"/>
        </g>
        <path d="M 59 83 H 141 V 126 Q 141 140 127 140 H 73 Q 59 140 59 126 Z" fill="url(#androidGrad)"/>
        <path d="M 66 90 H 134" stroke="#B8FFAC" stroke-width="1.5" stroke-linecap="round" opacity="0.45"/>
        <rect x="81" y="102" width="38" height="18" rx="4" fill="#1A421A" opacity="0.48"/>
        <text x="100" y="114.5" text-anchor="middle" font-family="{MONO}" font-size="10" font-weight="700" fill="#D2FFCC">API33</text>
        <rect x="41" y="83" width="13" height="44" rx="6.5" fill="url(#androidGrad)"/>
        <rect x="146" y="83" width="13" height="44" rx="6.5" fill="url(#androidGrad)"/>
        <rect x="73" y="136" width="15" height="31" rx="7.5" fill="url(#androidGrad)"/>
        <rect x="112" y="136" width="15" height="31" rx="7.5" fill="url(#androidGrad)"/>
      </g>

      <!-- LAYER 2: Sculpted Tux / Droidian Linux Penguin -->
      <g clip-path="url(#clipTux)">
        <g transform="translate(100, 100) scale({tux_scale:.4f}) translate(-100, -100)">
          <ellipse cx="100" cy="171" rx="44" ry="6" fill="{AMBER}" opacity="0.16"/>
          <g transform="rotate({flipper_tilt:.2f} 64 90)">
            <path d="M 64 85 C 45 97 37 121 43 140 C 46 147 54 146 58 136 C 62 125 64 109 67 96 Z" fill="url(#tuxBodyGrad)" stroke="#9AB09A" stroke-width="1.6"/>
          </g>
          <g transform="rotate({-flipper_tilt:.2f} 136 90)">
            <path d="M 136 85 C 155 97 163 121 157 140 C 154 147 146 146 142 136 C 138 125 136 109 133 96 Z" fill="url(#tuxBodyGrad)" stroke="#9AB09A" stroke-width="1.6"/>
          </g>
          <path d="M 100 30 C 123 30 135 46 134 67 C 134 78 141 88 145 105 C 150 125 147 148 133 156 C 122 162 112 164 100 164 C 88 164 78 162 67 156 C 53 148 50 125 55 105 C 59 88 66 78 66 67 C 65 46 77 30 100 30 Z" fill="url(#tuxBodyGrad)" stroke="#C6D4C2" stroke-width="2"/>
          <ellipse cx="94" cy="41" rx="18" ry="6" fill="#FFFFFF" opacity="0.10" transform="rotate(-8 94 41)"/>
          <path d="M 100 84 C 119 84 130 100 130 123 C 130 144 118 158 100 158 C 82 158 70 144 70 123 C 70 100 81 84 100 84 Z" fill="url(#tuxBellyGrad)"/>
          <circle cx="100" cy="100" r="3.4" fill="{CYAN}" opacity="0.88"/>
          <path d="M 79 152 C 66 153 56 158 55 164 C 55 168 61 170 67 167 C 69 171 75 171 79 168 C 83 171 90 170 92 165 C 94 160 89 153 79 152 Z" fill="url(#tuxBeakGrad)" stroke="#9A5804" stroke-width="1"/>
          <path d="M 121 152 C 134 153 144 158 145 164 C 145 168 139 170 133 167 C 131 171 125 171 121 168 C 117 171 110 170 108 165 C 106 160 111 153 121 152 Z" fill="url(#tuxBeakGrad)" stroke="#9A5804" stroke-width="1"/>
          <g transform="translate(100, 58) scale(1, {tux_eye_sy:.2f}) translate(-100, -58)">
            <ellipse cx="88" cy="58" rx="9" ry="11.2" transform="rotate(-6 88 58)" fill="#FAF8F0" stroke="#1A201A" stroke-width="1"/>
            <ellipse cx="112" cy="58" rx="9" ry="11.2" transform="rotate(6 112 58)" fill="#FAF8F0" stroke="#1A201A" stroke-width="1"/>
            <ellipse cx="90.5" cy="59.5" rx="4.4" ry="5.5" fill="#101410"/>
            <ellipse cx="109.5" cy="59.5" rx="4.4" ry="5.5" fill="#101410"/>
            <circle cx="88.8" cy="57.2" r="1.9" fill="#FFFFFF"/>
            <circle cx="107.8" cy="57.2" r="1.9" fill="#FFFFFF"/>
            <circle cx="92" cy="61.5" r="0.8" fill="{CYAN}" opacity="0.85"/>
            <circle cx="111" cy="61.5" r="0.8" fill="{CYAN}" opacity="0.85"/>
          </g>
          <path d="M 88 73 Q 100 88 112 73 Q 100 80 88 73 Z" fill="#C97306"/>
          <path d="M 84 71 Q 100 63 116 71 Q 107 80 100 82 Q 93 80 84 71 Z" fill="url(#tuxBeakGrad)"/>
          <path d="M 91 69.5 Q 100 66.5 109 69.5" fill="none" stroke="#FFF2C2" stroke-width="1.3" stroke-linecap="round" opacity="0.72"/>
        </g>
      </g>

      <!-- LAYER 3: Blueprint Wireframe Band at the Laser Frontier -->
      <g clip-path="url(#clipWire)" fill="none" stroke="{AMBER}" stroke-width="1.8" opacity="{wire_op:.2f}">
        <path d="M 100 30 C 123 30 135 46 134 67 C 134 78 141 88 145 105 C 150 125 147 148 133 156 C 122 162 112 164 100 164 C 88 164 78 162 67 156 C 53 148 50 125 55 105 C 59 88 66 78 66 67 C 65 46 77 30 100 30 Z"/>
        <path d="M 100 84 C 119 84 130 100 130 123 C 130 144 118 158 100 158 C 82 158 70 144 70 123 C 70 100 81 84 100 84 Z" stroke-dasharray="4 3"/>
        <line x1="36" y1="60" x2="164" y2="60" stroke-width="0.9" stroke-dasharray="3 4" opacity="0.65"/>
        <line x1="36" y1="110" x2="164" y2="110" stroke-width="0.9" stroke-dasharray="3 4" opacity="0.65"/>
        <line x1="100" y1="22" x2="100" y2="176" stroke-width="0.9" stroke-dasharray="3 4" opacity="0.65"/>
      </g>

      <!-- LAYER 4: Active Signal Amber Laser Beam + Sparks -->
      <g opacity="{beam_alpha:.2f}">
        <rect x="10" y="{wipe_y - 24:.2f}" width="180" height="24" fill="url(#scanGrad)"/>
        <line x1="8" y1="{wipe_y:.2f}" x2="192" y2="{wipe_y:.2f}" stroke="#FFE8A3" stroke-width="2.8" stroke-linecap="round"/>
        <circle cx="12" cy="{wipe_y:.2f}" r="2.8" fill="{AMBER}"/>
        <circle cx="188" cy="{wipe_y:.2f}" r="2.8" fill="{AMBER}"/>
        {sparks_svg}
      </g>
    </g>

    <!-- Clean OLED Status Pill (22px clear below mascot feet — ZERO overlap) -->
    <rect x="118" y="320" width="116" height="22" rx="11" fill="{pill_bg}" stroke="{pill_col}" stroke-width="1.2"/>
    <circle cx="131" cy="331" r="2.8" fill="{pill_col}"/>
    <text x="181" y="335" text-anchor="middle" font-family="{MONO}" font-size="10.2" font-weight="700" fill="{pill_col}" letter-spacing="0.8">{pill_label}</text>

    <!-- Micro flash progress bar inside screen bezel -->
    <rect x="125" y="350" width="102" height="3.5" rx="1.75" fill="#1E251E"/>
    <rect x="125" y="350" width="{prog_w * (102.0 / 142.0):.1f}" height="3.5" rx="1.75" fill="{prog_col}"/>

    <!-- Bottom home gesture indicator -->
    <rect x="156" y="362" width="40" height="3" rx="1.5" fill="#5A6356" opacity="0.75"/>
  </g>

  <!-- RIGHT CHAMBER: Boot Trace Terminal + Integrated 3-Gate LED Strip -->
  <rect x="336" y="106" width="588" height="292" rx="10" fill="{PANEL}" stroke="{BORDER}" stroke-width="1.5"/>
  <path d="M346 106 H914 Q924 106 924 116 V140 H336 V116 Q336 106 346 106 Z" fill="{PANEL2}" stroke="{BORDER}" stroke-width="1.5"/>
  <circle cx="356" cy="123" r="5" fill="{RED}" opacity="0.88"/>
  <circle cx="372" cy="123" r="5" fill="{AMBER}" opacity="0.88"/>
  <circle cx="388" cy="123" r="5" fill="{GREEN}" opacity="0.88"/>
  <text x="408" y="127" font-family="{MONO}" font-size="12" font-weight="700" fill="{MUTED}" letter-spacing="1.2">BOOT TRACE // PACMAN BRING-UP</text>
  <text x="908" y="127" text-anchor="end" font-family="{MONO}" font-size="11.5" font-weight="700" fill="{AMBER}">SLOT A · DRY_RUN=1</text>

  <!-- Live Boot Trace Lines -->
  <g>
    {term_svg}
  </g>

  <!-- Subtle rule separating trace log from gate status strip -->
  <line x1="356" y1="346" x2="908" y2="346" stroke="#242C22" stroke-width="1"/>
  {gates_strip}

  <!-- Footer -->
  <text x="36" y="421" font-family="{MONO}" font-size="11.5" fill="{MUTED}">Signal Amber · dry-run default · A/B slot guarded · reproducible from docs/assets/src/</text>
  <text x="924" y="421" text-anchor="end" font-family="{MONO}" font-size="11.5" fill="{AMBER}">no preloader / lk writes</text>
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
        raise RuntimeError("Need cairosvg, rsvg-convert, or resvg to render mascot frames")
    with open(png_file, "rb") as f:
        return f.read()


def main() -> None:
    out_gif = os.path.abspath(os.path.join(os.path.dirname(__file__), "..", "mascot-transform.gif"))
    os.makedirs(os.path.dirname(out_gif), exist_ok=True)

    # 84 frames at 16 fps = 5.25s silky-smooth seamless cycle
    n_frames = 84
    fps = 16

    with tempfile.TemporaryDirectory(prefix="pacman_mascot_") as tmpdir:
        png_paths = []
        for i in range(n_frames):
            p = i / n_frames
            svg_str = build_frame_svg(p)
            png_bytes = render_svg_to_png_bytes(svg_str, tmpdir, i)
            png_path = os.path.join(tmpdir, f"frame_{i:03d}.png")
            with open(png_path, "wb") as f:
                f.write(png_bytes)
            png_paths.append(png_path)

        ffmpeg = shutil.which("ffmpeg")
        if ffmpeg:
            palette_path = os.path.join(tmpdir, "palette.png")
            inp = os.path.join(tmpdir, "frame_%03d.png")
            # 2-pass optimal 128-color palette with subtle Bayer dithering for crisp flat+gradient vectors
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

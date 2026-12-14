#!/usr/bin/env python3
"""Render dated bring-up summaries as SVGs and slow, highlight-only GIFs.

These diagrams summarize repository evidence. They are neither command recordings
nor live device telemetry. All facts stay visible in every frame. Static SVG
companions carry the same information without animation.
"""

from pathlib import Path
from xml.sax.saxutils import escape
import io

import cairosvg
from PIL import Image

OUT = Path(__file__).resolve().parent.parent
WIDTH, HEIGHT = 1100, 480

# The evidence is a dated snapshot, not inferred hardware certification.
# Sources: arch/README.md, furios/README.md, sailfish/README.md,
# ubuntu-touch/README.md, REPORT.md and the five 2026-12-13/14 release posts.
CARDS = {
    "mascot-transform": (
        "FIVE DISTROS / ONE NOTHING PHONE (2A)",
        "Documented device sessions · pacman / MT6886 · snapshot 2026-12-14",
        [
            ("Droidian", "Phosh + touch + Wi-Fi; Plasma Mobile patched", "Compositor crashes; audio off; no verified complete rebuild"),
            ("Ubuntu Touch", "Lomiri + touch + GPU after manual fixes", "Published rootfs predates fixes; attached boot set boot-loops"),
            ("Sailfish OS", "Display + touch + Wi-Fi, including restart", "Sound / sensors off; mobile service untested"),
            ("FuriOS", "Phosh + touch + setup + Wi-Fi", "No sound, calls, texts or data; prepare upstream image first"),
            ("Arch Linux ARM", "Native boot + USB SSH + visible KMS color test", "No desktop or login screen; one panic; development paused"),
        ],
        "Sources: distro READMEs + device screenshots · UI evidence does not prove every subsystem",
    ),
    "fedora-stack": (
        "PATCHES / WHAT CHANGED ON THE PHONE",
        "Applied manual fixes are recorded in code; a complete rebuilt install remains unverified",
        [
            ("Display", "Matched kernel modules + Mali r38p1", "Droidian module loader skips audio drivers that panicked"),
            ("Android bridge", "odm mount + composer 2.3 overlay", "Vendor API 33 is required for the mobile display stack"),
            ("Input + radio", "Wayfire navigation / wvkbd fixes + Wi-Fi/BT drivers", "Plasma compositor instability and restart checks remain"),
            ("Other rootfs", "UT service fixes; FuriOS / Sailfish preparation", "Remove foreign flashing tools; preserve the adapted Android layer"),
            ("Fedora distrobox", "Optional script exists; execution UNTESTED", "No verified container launch, app export or acceleration result"),
        ],
        "Sources: common/sparse, droidian/device/plasma, distro overlays and preparation scripts · Fedora is a plan, not a boot result",
    ),
    "demo-dry-run": (
        "RELEASE ARTIFACTS / WHAT IS ACTUALLY PUBLISHED",
        "Illustrated inventory of GitHub prereleases · snapshot 2026-12-14 · not terminal output",
        [
            ("Droidian", "Eight prebuilt GPU / Wi-Fi / Bluetooth modules", "Kernel match: 5.15.104-nothing-pacman; no complete image attached"),
            ("Ubuntu Touch", "Older ubuntu.img.zst + historical boot set + checksums", "Do not flash the boot-looping boot set; retain Droidian boot images"),
            ("Sailfish OS", "Source archives with build / preparation scripts", "Supply community krypton rootfs; scripts not verified end to end"),
            ("FuriOS", "Source archives with extraction / preparation scripts", "Supply FLX1s payload; never boot it unprepared"),
            ("Arch Linux ARM", "Source archives with build / setup scripts", "Supply Arch aarch64 tarball; display integration paused"),
        ],
        "Sources: five release posts and their asset inventories · no new binaries or validated rebuilds implied",
    ),
}


def frame_svg(slug: str, focus: int = -1) -> str:
    """Keep the full snapshot legible while highlighting one row at a time."""
    title, subtitle, rows, footer = CARDS[slug]
    elements = []
    for index, (label, seen, limit) in enumerate(rows):
        top = 112 + index * 62
        color = "#7FE7D6" if index == focus else "#3A3F34"
        elements.append(f'''
  <rect x="28" y="{top}" width="1044" height="54" rx="7" fill="#141814" stroke="{color}" stroke-width="1.5"/>
  <text x="46" y="{top+23}" class="label">{escape(label)}</text>
  <text x="240" y="{top+22}" class="seen">{escape(seen)}</text>
  <text x="240" y="{top+42}" class="limit">{escape(limit)}</text>''')
    return f'''<svg xmlns="http://www.w3.org/2000/svg" width="{WIDTH}" height="{HEIGHT}" viewBox="0 0 {WIDTH} {HEIGHT}" role="img" aria-labelledby="title desc">
  <title id="title">{escape(title)}</title>
  <desc id="desc">{escape(subtitle + '. ' + ' '.join(label + ': ' + seen + '. ' + limit + '.' for label,seen,limit in rows))}</desc>
  <defs><style>
    text {{ font-family: "DejaVu Sans", sans-serif; }}
    .title {{ fill:#E6EBDD; font-size:27px; font-weight:800; }}
    .subtitle {{ fill:#A7B09A; font-size:14px; }}
    .label {{ fill:#FFB020; font-size:16px; font-weight:700; }}
    .seen {{ fill:#E6EBDD; font-size:15px; }}
    .limit {{ fill:#A7B09A; font-size:13px; }}
  </style>
  <pattern id="grid" width="28" height="28" patternUnits="userSpaceOnUse"><path d="M28 0H0V28" stroke="#1E261D" fill="none"/></pattern></defs>
  <rect width="1100" height="480" fill="#0B0D0A"/>
  <rect width="1100" height="480" fill="url(#grid)"/>
  <rect x="12" y="12" width="1076" height="456" rx="10" fill="none" stroke="#3A3F34"/>
  <path d="M12 46V12H46 M1054 12H1088V46 M12 434V468H46 M1054 468H1088V434" stroke="#FFB020" stroke-width="2" fill="none"/>
  <text x="28" y="51" class="title">{escape(title)}</text>
  <text x="28" y="79" class="subtitle">{escape(subtitle)}</text>
  <text x="28" y="100" fill="#7FE7D6" font-size="11" font-weight="700" letter-spacing="1">EVIDENCE SUMMARY · NOT LIVE TELEMETRY</text>
  {''.join(elements)}
  <text x="28" y="448" fill="#A7B09A" font-size="11">{escape(footer)}</text>
</svg>
'''


def write_animation(slug: str) -> None:
    """Build a deterministic palette and five slow frames; never execute commands."""
    static = "\n".join(line.rstrip() for line in frame_svg(slug).splitlines()) + "\n"
    for directory in (OUT, OUT / "src"):
        (directory / f"{slug}.svg").write_text(static)
    rgb_frames = [Image.open(io.BytesIO(cairosvg.svg2png(bytestring=frame_svg(slug, index).encode()))).convert("RGB") for index in range(5)]
    # A single shared palette prevents text colors shifting between frames.
    palette = rgb_frames[0].quantize(colors=128, method=Image.Quantize.MEDIANCUT)
    frames = [frame.quantize(palette=palette, dither=Image.Dither.NONE) for frame in rgb_frames]
    frames[0].save(OUT / f"{slug}.gif", save_all=True, append_images=frames[1:], duration=1800, loop=0, optimize=False, disposal=1)
    print(f"wrote {slug}.gif and static SVG companion: 5 frames, 9 seconds")


if __name__ == "__main__":
    for slug in CARDS:
        write_animation(slug)

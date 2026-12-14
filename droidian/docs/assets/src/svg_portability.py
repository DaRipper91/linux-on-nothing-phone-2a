"""Resolve the dark palette for SVG consumers without CSS custom properties.

GitHub/browser rendering and local PNG exporters should show the same labels.
The dark palette is fixed in distributable assets; decorative animations retain
prefers-reduced-motion handling. Palette definitions remain available as source.
"""

import re


def portable_svg(svg: str) -> str:
    root = re.search(r':root\s*\{(.*?)\}', svg, re.S)
    if root is None:
        return svg
    values = dict(re.findall(r'--([\w-]+):([^;]+);', root.group(1)))
    values['mono'] = 'DejaVu Sans Mono, monospace'
    values['sans'] = 'DejaVu Sans, sans-serif'
    svg = re.sub(r'var\(--([\w-]+)\)', lambda match: values[match.group(1)], svg)
    # Several static rasterizers do not parse the font shorthand consistently.
    svg = re.sub(r'font:\s*(\d+)\s+([\d.]+)px\s+([^;]+);', lambda match: f'font-weight:{match[1]};font-size:{match[2]}px;font-family:{match[3]};', svg)
    return svg


if __name__ == "__main__":
    from pathlib import Path
    for source in Path(__file__).resolve().parent.glob("*.svg"):
        source.write_text(portable_svg(source.read_text()))

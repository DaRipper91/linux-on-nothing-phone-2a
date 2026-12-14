#!/usr/bin/env python3
"""Render the complete handbook Markdown to PDF without running its commands.

Requires Python markdown/reportlab and fontconfig with Noto or DejaVu fonts.
Run from any directory; output is always beside HANDBOOK.md.
"""
from __future__ import annotations

from html import escape
from pathlib import Path
import re
import subprocess
from urllib.parse import urljoin
import xml.etree.ElementTree as ET

import markdown
from reportlab.lib import colors
from reportlab.lib.enums import TA_LEFT
from reportlab.lib.pagesizes import A4
from reportlab.lib.styles import ParagraphStyle, getSampleStyleSheet
from reportlab.pdfbase import pdfmetrics
from reportlab.pdfbase.ttfonts import TTFont
from reportlab.platypus import (
    HRFlowable, LongTable, Paragraph, Preformatted, SimpleDocTemplate, Spacer,
    TableStyle,
)

HERE = Path(__file__).resolve().parent
SOURCE = HERE / "HANDBOOK.md"
OUTPUT = HERE / "HANDBOOK.pdf"
DOC_URL = "https://github.com/DaRipper91/linux-on-nothing-phone-2a/blob/main/droidian/docs/"


def font_path(family: str, style: str = "Regular") -> str:
    """Ask fontconfig for the installed face rather than hardcoding a host path."""
    return subprocess.check_output(
        ["fc-match", "-f", "%{file}", f"{family}:style={style}"], text=True
    ).strip()


def plain_marks(text: str) -> str:
    """Keep the status meaning when a print font has no decorative emoji glyph."""
    replacements = {
        "🟩": "[works]", "🟥": "[broken]", "🟨": "[partial/assembled]",
        "⬜": "[untested]", "✅": "[proven]", "⚠️": "[caution]",
        "💡": "", "🧠": "", "🌌": "", "🧊": "", "🦄": "", "👾": "",
        "→": " -> ", "←": " <- ", "⇄": " <-> ",
    }
    for old, new in replacements.items():
        text = text.replace(old, new)
    return text


def inline(node: ET.Element) -> str:
    """Translate Markdown inline markup to ReportLab's supported paragraph tags."""
    result = escape(node.text or "")
    for child in node:
        value = inline(child)
        if child.tag in {"strong", "b"}:
            value = f"<b>{value}</b>"
        elif child.tag in {"em", "i"}:
            value = f"<i>{value}</i>"
        elif child.tag == "code":
            value = f'<font name="Mono" size="8">{value}</font>'
        elif child.tag == "a":
            target = child.get("href", "")
            if target and not target.startswith("#"):
                target = urljoin(DOC_URL, target)
                value = f'<link href="{escape(target, quote=True)}" color="#006078">{value}</link>'
        elif child.tag == "img":
            value = escape(child.get("alt", ""))
        elif child.tag == "br":
            value = "<br/>"
        result += value + escape(child.tail or "")
    return result


def render() -> None:
    for name, family, face in [
        ("Body", "DejaVu Sans", "Regular"),
        ("Body-Bold", "DejaVu Sans", "Bold"),
        ("Body-Italic", "DejaVu Sans", "Italic"),
        ("Body-BoldItalic", "DejaVu Sans", "Bold Italic"),
        ("Mono", "DejaVu Sans Mono", "Regular"),
    ]:
        pdfmetrics.registerFont(TTFont(name, font_path(family, face)))
    pdfmetrics.registerFontFamily(
        "Body", normal="Body", bold="Body-Bold", italic="Body-Italic", boldItalic="Body-BoldItalic"
    )
    styles = getSampleStyleSheet()
    styles.add(ParagraphStyle(
        "Text", fontName="Body", fontSize=9, leading=13, spaceAfter=7,
        alignment=TA_LEFT, splitLongWords=True,
    ))
    styles.add(ParagraphStyle("Cell", parent=styles["Text"], fontSize=7.5, leading=10, spaceAfter=0))
    styles.add(ParagraphStyle("CodePrint", fontName="Mono", fontSize=7, leading=9, spaceAfter=9))
    styles.add(ParagraphStyle("QuotePrint", parent=styles["Text"], leftIndent=12, textColor=colors.HexColor("#334155")))
    for level in range(1, 7):
        styles.add(ParagraphStyle(
            f"Title{level}", parent=styles["Text"], fontName="Body-Bold",
            fontSize={1: 19, 2: 14, 3: 11}.get(level, 10),
            leading={1: 24, 2: 18, 3: 15}.get(level, 14),
            spaceBefore=14, spaceAfter=8, keepWithNext=True,
        ))
    document = SimpleDocTemplate(
        str(OUTPUT), pagesize=A4, rightMargin=34, leftMargin=34,
        topMargin=38, bottomMargin=38, title="Droidian on Nothing Phone (2a): Master Handbook",
        author="DaRipper91", pageCompression=1, invariant=1,
    )
    html = markdown.markdown(plain_marks(SOURCE.read_text()), extensions=["tables", "fenced_code", "sane_lists"])
    tree = ET.fromstring("<root>" + html + "</root>")
    story = []

    def emit(node: ET.Element, style: str = "Text") -> None:
        tag = node.tag
        if re.fullmatch(r"h[1-6]", tag):
            story.append(Paragraph(inline(node), styles[f"Title{tag[1]}"]))
        elif tag == "p":
            story.append(Paragraph(inline(node), styles[style]))
        elif tag == "pre":
            code = "".join(node.itertext())
            story.append(Preformatted(code, styles["CodePrint"], maxLineLength=105))
        elif tag == "hr":
            story.append(HRFlowable(width="100%", thickness=0.5, color=colors.HexColor("#94a3b8")))
            story.append(Spacer(1, 8))
        elif tag == "blockquote":
            for child in node:
                emit(child, "QuotePrint")
        elif tag in {"ul", "ol"}:
            for index, item in enumerate(node, 1):
                label = f"{index}. " if tag == "ol" else "• "
                if any(child.tag in {"p", "ul", "ol", "pre", "blockquote", "table"} for child in item):
                    if item.text and item.text.strip():
                        story.append(Paragraph(label + escape(item.text), styles[style]))
                    for child in item:
                        if child.tag == "p":
                            story.append(Paragraph(label + inline(child), styles[style]))
                            label = ""
                        else:
                            emit(child, style)
                else:
                    story.append(Paragraph(label + inline(item), styles[style]))
        elif tag == "table":
            rows = [[Paragraph(inline(cell), styles["Cell"]) for cell in row] for row in node.iter("tr")]
            if rows:
                count = len(rows[0])
                # Commands in column one often need more room than state columns.
                widths = [document.width / count] * count
                table = LongTable(rows, colWidths=widths, repeatRows=1, hAlign="LEFT")
                table.setStyle(TableStyle([
                    ("BACKGROUND", (0, 0), (-1, 0), colors.HexColor("#e2e8f0")),
                    ("VALIGN", (0, 0), (-1, -1), "TOP"),
                    ("GRID", (0, 0), (-1, -1), 0.35, colors.HexColor("#94a3b8")),
                    ("LEFTPADDING", (0, 0), (-1, -1), 5),
                    ("RIGHTPADDING", (0, 0), (-1, -1), 5),
                    ("TOPPADDING", (0, 0), (-1, -1), 5),
                    ("BOTTOMPADDING", (0, 0), (-1, -1), 5),
                ]))
                story.extend([table, Spacer(1, 10)])
        else:
            for child in node:
                emit(child, style)

    for block in tree:
        emit(block)

    def footer(canvas, doc):
        canvas.saveState()
        canvas.setFont("Body", 7)
        canvas.drawString(34, 20, "Experimental port • Source: HANDBOOK.md • Documentation reconciled 2026-12-14")
        canvas.drawRightString(A4[0] - 34, 20, str(doc.page))
        canvas.restoreState()

    document.build(story, onFirstPage=footer, onLaterPages=footer)
    print(f"Generated {OUTPUT} from {SOURCE}")


if __name__ == "__main__":
    render()

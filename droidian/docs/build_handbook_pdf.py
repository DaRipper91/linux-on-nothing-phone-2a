#!/usr/bin/env python3
"""Render the complete handbook Markdown to PDF without running its commands.

Requires Python markdown-it-py (markdown_it), reportlab, and fontconfig with
Noto or DejaVu fonts. Run from any directory; output is always beside HANDBOOK.md.
"""
from __future__ import annotations

from html import escape
from pathlib import Path
import re
import subprocess
from urllib.parse import urljoin

from markdown_it import MarkdownIt
from markdown_it.token import Token
from reportlab.lib import colors
from reportlab.lib.enums import TA_LEFT
from reportlab.lib.pagesizes import A4
from reportlab.lib.styles import ParagraphStyle, getSampleStyleSheet
from reportlab.pdfbase import pdfmetrics
from reportlab.pdfbase.ttfonts import TTFont
from reportlab.platypus import (
    HRFlowable, LongTable, Paragraph, Preformatted, SimpleDocTemplate, Spacer,
    Table, TableStyle,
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
        "→": "->", "←": "<-", "⇄": "<->",
    }
    for old, new in replacements.items():
        text = text.replace(old, new)
    return text


def github_slug(heading: str, seen: dict[str, int]) -> str:
    """Match GitHub's heading anchor generation from raw Markdown heading text."""
    cleaned = re.sub(r"[`*_~]", "", heading).strip().lower()
    base = "".join(ch for ch in cleaned if ch.isalnum() or ch in {" ", "-", "_"})
    base = base.replace(" ", "-")
    count = seen.get(base, 0)
    seen[base] = count + 1
    return base if count == 0 else f"{base}-{count}"


class HandbookDocTemplate(SimpleDocTemplate):
    """SimpleDocTemplate subclass that registers PDF bookmarks and outline entries."""

    def __init__(self, *args, **kwargs):
        super().__init__(*args, **kwargs)
        self._last_outline_level = -1

    def afterFlowable(self, flowable) -> None:
        key = getattr(flowable, "_bookmark_key", None)
        if not key:
            return
        self.canv.bookmarkPage(key)
        requested = getattr(flowable, "_outline_level", 0)
        level = min(requested, self._last_outline_level + 1)
        self._last_outline_level = level
        title = getattr(flowable, "_outline_title", key)
        self.canv.addOutlineEntry(title, key, level=level, closed=False)


def render_inline(token: Token, valid_anchors: set[str]) -> str:
    """Translate a markdown-it inline token tree into ReportLab paragraph markup."""
    if not token.children:
        return escape(plain_marks(token.content))

    parts: list[str] = []
    link_stack: list[bool] = []
    for child in token.children:
        ttype = child.type
        if ttype == "text":
            parts.append(escape(plain_marks(child.content)))
        elif ttype == "code_inline":
            parts.append(f'<font name="Mono" size="8">{escape(plain_marks(child.content))}</font>')
        elif ttype == "strong_open":
            parts.append("<b>")
        elif ttype == "strong_close":
            parts.append("</b>")
        elif ttype == "em_open":
            parts.append("<i>")
        elif ttype == "em_close":
            parts.append("</i>")
        elif ttype == "softbreak":
            parts.append(" ")
        elif ttype == "hardbreak":
            parts.append("<br/>")
        elif ttype == "image":
            alt = child.content or child.attrGet("alt") or ""
            parts.append(escape(plain_marks(alt)))
        elif ttype == "link_open":
            href = str(child.attrGet("href") or "")
            if href.startswith("#"):
                dest = href[1:]
                if dest in valid_anchors:
                    parts.append(f'<link href="#{escape(dest, quote=True)}" color="#006078">')
                    link_stack.append(True)
                else:
                    link_stack.append(False)
            elif href:
                target = urljoin(DOC_URL, href)
                parts.append(f'<link href="{escape(target, quote=True)}" color="#006078">')
                link_stack.append(True)
            else:
                link_stack.append(False)
        elif ttype == "link_close":
            if link_stack and link_stack.pop():
                parts.append("</link>")
        elif ttype == "html_inline":
            if re.fullmatch(r"<br\s*/?>", child.content.strip(), re.I):
                parts.append("<br/>")
            else:
                parts.append(escape(plain_marks(child.content)))
        elif child.content:
            parts.append(escape(plain_marks(child.content)))
    return "".join(parts)


def make_code_block(code: str, style: ParagraphStyle, width: float, indent: float = 0.0) -> Table:
    """Wrap a Preformatted code block in a subtle bordered box preserving all line breaks."""
    cleaned = plain_marks(code).rstrip("\n")
    box_width = max(width - indent, 100.0)
    # 7pt DejaVu Sans Mono is ~4.2pt per glyph; leave comfortable padding.
    max_cols = max(int((box_width - 14) / 4.25), 60)
    pre = Preformatted(cleaned, style, maxLineLength=max_cols)
    table = Table([[pre]], colWidths=[box_width], hAlign="LEFT")
    table.setStyle(TableStyle([
        ("BACKGROUND", (0, 0), (-1, -1), colors.HexColor("#f8fafc")),
        ("BOX", (0, 0), (-1, -1), 0.5, colors.HexColor("#cbd5e1")),
        ("LEFTPADDING", (0, 0), (-1, -1), 7),
        ("RIGHTPADDING", (0, 0), (-1, -1), 7),
        ("TOPPADDING", (0, 0), (-1, -1), 5),
        ("BOTTOMPADDING", (0, 0), (-1, -1), 5),
    ]))
    if indent > 0:
        wrapper = Table([[Spacer(indent, 0), table]], colWidths=[indent, box_width], hAlign="LEFT")
        wrapper.setStyle(TableStyle([
            ("LEFTPADDING", (0, 0), (-1, -1), 0),
            ("RIGHTPADDING", (0, 0), (-1, -1), 0),
            ("TOPPADDING", (0, 0), (-1, -1), 0),
            ("BOTTOMPADDING", (0, 0), (-1, -1), 0),
        ]))
        return wrapper
    return table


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
        "Text", fontName="Body", fontSize=9, leading=13, spaceAfter=6,
        alignment=TA_LEFT, splitLongWords=True,
    ))
    styles.add(ParagraphStyle(
        "ListItem", parent=styles["Text"], leftIndent=14, firstLineIndent=-10, spaceAfter=4,
    ))
    styles.add(ParagraphStyle(
        "ListCont", parent=styles["Text"], leftIndent=14, spaceAfter=5,
    ))
    styles.add(ParagraphStyle("Cell", parent=styles["Text"], fontSize=7.5, leading=10, spaceAfter=0))
    styles.add(ParagraphStyle(
        "CellHead", parent=styles["Cell"], fontName="Body-Bold",
    ))
    styles.add(ParagraphStyle("CodePrint", fontName="Mono", fontSize=7, leading=9.5, spaceAfter=0))
    styles.add(ParagraphStyle(
        "QuotePrint", parent=styles["Text"], leftIndent=12, textColor=colors.HexColor("#334155"),
    ))
    for level in range(1, 7):
        styles.add(ParagraphStyle(
            f"Title{level}", parent=styles["Text"], fontName="Body-Bold",
            fontSize={1: 18, 2: 13.5, 3: 11}.get(level, 10),
            leading={1: 23, 2: 17.5, 3: 14.5}.get(level, 13.5),
            spaceBefore=12 if level <= 2 else 9, spaceAfter=6, keepWithNext=True,
        ))

    document = HandbookDocTemplate(
        str(OUTPUT), pagesize=A4, rightMargin=34, leftMargin=34,
        topMargin=38, bottomMargin=38, title="Droidian on Nothing Phone (2a): Master Handbook",
        author="DaRipper91", pageCompression=1, invariant=1,
    )

    raw_markdown = SOURCE.read_text(encoding="utf-8")
    md = MarkdownIt("commonmark").enable("table")
    tokens = md.parse(raw_markdown)

    # Pass 1: collect exact GitHub-compatible heading slugs for bookmarks and internal links.
    seen_slugs: dict[str, int] = {}
    heading_slugs: dict[int, str] = {}
    for idx, tok in enumerate(tokens):
        if tok.type == "heading_open" and idx + 1 < len(tokens):
            heading_slugs[idx] = github_slug(tokens[idx + 1].content, seen_slugs)
    valid_anchors = set(heading_slugs.values())

    # Pass 2: walk the token stream and build ReportLab flowables.
    story: list = []
    idx = 0
    in_blockquote = 0
    list_stack: list[dict] = []

    while idx < len(tokens):
        tok = tokens[idx]
        ttype = tok.type

        if ttype == "heading_open":
            level = int(tok.tag[1])
            inline_tok = tokens[idx + 1]
            slug = heading_slugs[idx]
            markup = render_inline(inline_tok, valid_anchors).strip()
            plain_title = re.sub(r"\s+", " ", plain_marks(inline_tok.content)).strip()
            para = Paragraph(markup, styles[f"Title{level}"])
            para._bookmark_key = slug
            para._outline_title = plain_title
            para._outline_level = max(level - 1, 0)
            story.append(para)
            idx += 3  # heading_open, inline, heading_close
            continue

        if ttype == "blockquote_open":
            in_blockquote += 1
            idx += 1
            continue

        if ttype == "blockquote_close":
            in_blockquote = max(in_blockquote - 1, 0)
            idx += 1
            continue

        if ttype == "ordered_list_open":
            start = int(tok.attrGet("start") or 1)
            list_stack.append({"kind": "ol", "next": start, "pending_label": None})
            idx += 1
            continue

        if ttype == "bullet_list_open":
            list_stack.append({"kind": "ul", "next": 0, "pending_label": None})
            idx += 1
            continue

        if ttype in {"ordered_list_close", "bullet_list_close"}:
            if list_stack:
                list_stack.pop()
            story.append(Spacer(1, 3))
            idx += 1
            continue

        if ttype == "list_item_open":
            if list_stack:
                top = list_stack[-1]
                if top["kind"] == "ol":
                    top["pending_label"] = f"{top['next']}. "
                    top["next"] += 1
                else:
                    top["pending_label"] = "• "
            idx += 1
            continue

        if ttype == "list_item_close":
            if list_stack:
                list_stack[-1]["pending_label"] = None
            idx += 1
            continue

        if ttype == "paragraph_open":
            inline_tok = tokens[idx + 1]
            markup = render_inline(inline_tok, valid_anchors).strip()
            if in_blockquote:
                style = styles["QuotePrint"]
                prefix = ""
            elif list_stack:
                top = list_stack[-1]
                if top["pending_label"]:
                    prefix = escape(top["pending_label"])
                    top["pending_label"] = None
                    style = styles["ListItem"]
                else:
                    prefix = ""
                    style = styles["ListCont"]
            else:
                prefix = ""
                style = styles["Text"]
            if markup or prefix:
                story.append(Paragraph(prefix + markup, style))
            idx += 3  # paragraph_open, inline, paragraph_close
            continue

        if ttype in {"fence", "code_block"}:
            indent = 14.0 if list_stack else (12.0 if in_blockquote else 0.0)
            story.append(make_code_block(tok.content, styles["CodePrint"], document.width, indent=indent))
            story.append(Spacer(1, 6))
            idx += 1
            continue

        if ttype == "hr":
            story.append(HRFlowable(width="100%", thickness=0.5, color=colors.HexColor("#94a3b8")))
            story.append(Spacer(1, 8))
            idx += 1
            continue

        if ttype == "table_open":
            rows: list[list[Paragraph]] = []
            current_row: list[Paragraph] = []
            in_header_cell = False
            idx += 1
            while idx < len(tokens) and tokens[idx].type != "table_close":
                sub = tokens[idx]
                if sub.type == "tr_open":
                    current_row = []
                elif sub.type == "tr_close":
                    if current_row:
                        rows.append(current_row)
                elif sub.type == "th_open":
                    in_header_cell = True
                elif sub.type == "td_open":
                    in_header_cell = False
                elif sub.type == "inline":
                    cell_style = styles["CellHead"] if in_header_cell else styles["Cell"]
                    current_row.append(Paragraph(render_inline(sub, valid_anchors), cell_style))
                idx += 1
            if rows:
                count = max(len(r) for r in rows)
                for r in rows:
                    while len(r) < count:
                        r.append(Paragraph("", styles["Cell"]))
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
                story.extend([table, Spacer(1, 9)])
            idx += 1  # consume table_close
            continue

        idx += 1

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

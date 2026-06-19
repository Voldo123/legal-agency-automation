import html
import json
import os
import re
import time
import traceback
from datetime import date
from pathlib import Path

import pika
from django.core.management.base import BaseCommand
from reportlab.lib import pagesizes
from reportlab.lib.units import mm
from reportlab.pdfbase import pdfmetrics
from reportlab.pdfbase.ttfonts import TTFont
from reportlab.pdfgen import canvas

# Соответствует backend: тип документа из запроса генерации
DOC_TYPE_TITLES = {
    "claim": "ИСКОВОЕ ЗАЯВЛЕНИЕ",
    "contract": "ДОГОВОР",
    "prejudice": "ПРЕТЕНЗИЯ (ДОСУДЕБНАЯ)",
    "motion": "ХОДАТАЙСТВО",
    "report": "О ВЫПОЛНЕНИИ ПОРУЧЕНИЯ",
    "info_request": "ЗАПРОС",
    "statement": "ЗАЯВЛЕНИЕ",
}

RU_MONTHS = (
    "января",
    "февраля",
    "марта",
    "апреля",
    "мая",
    "июня",
    "июля",
    "августа",
    "сентября",
    "октября",
    "ноября",
    "декабря",
)

# Официальная типографика (Times New Roman 14 pt — стандарт канцелярии и судов РФ)
OFFICIAL_FONT_NAME = "Times New Roman"
PT_BODY = 14.0
PT_TITLE = 14.0
PT_HEADER = 14.0
LINE_HEIGHT_BODY = 21.0
FIRST_INDENT_PT = 35.0
FIRST_INDENT_TWIPS = 709


def _flatten(prefix: str, obj, out: dict):
    if isinstance(obj, dict):
        for k, v in obj.items():
            key = f"{prefix}.{k}" if prefix else k
            _flatten(key, v, out)
    elif isinstance(obj, list):
        out[prefix or "list"] = json.dumps(obj, ensure_ascii=False)
    else:
        out[prefix] = "" if obj is None else str(obj)


def render_template(tpl: str, ctx: dict) -> str:
    flat = {}
    _flatten("", ctx, flat)
    out = tpl
    for k, v in sorted(flat.items(), key=lambda x: -len(x[0])):
        out = out.replace("{{ " + k + " }}", v)
        out = out.replace("{{" + k + "}}", v)
    out = re.sub(r"\{\{[^}]+\}\}", "", out)
    return out


def strip_leading_h1(s: str) -> str:
    """Убираем дублирование крупного заголовка — он уже на бланке."""
    return re.sub(r"(?is)<h1[^>]*>.*?</h1>\s*", "", s, count=1)


def html_to_blocks(s: str) -> list[dict]:
    """HTML тела → блоки с типом (heading / bold / para) для единой вёрстки."""
    s = strip_leading_h1(s)
    s = re.sub(r"(?is)<h2[^>]*>(.*?)</h2>", r"[[H:\1]]", s)
    s = re.sub(r"(?is)<h3[^>]*>(.*?)</h3>", r"[[H:\1]]", s)
    s = re.sub(r"(?is)<strong>(.*?)</strong>", r"[[B:\1]]", s)
    s = re.sub(r"(?i)<br\s*/?>", "\n", s)
    for tag in ("p", "div", "li", "tr", "section", "article"):
        s = re.sub(rf"</{tag}>", "\n", s, flags=re.I)
    s = re.sub(r"<[^>]+>", " ", s)
    s = html.unescape(s)

    blocks: list[dict] = []
    for raw in re.split(r"\n+", s):
        chunk = raw.strip()
        if not chunk:
            continue
        for part in re.split(r"(\[\[[HB]:[^\]]+\]\])", chunk):
            part = part.strip()
            if not part:
                continue
            if part.startswith("[[H:") and part.endswith("]]"):
                text = re.sub(r"<[^>]+>", "", part[4:-2])
                text = re.sub(r"\s+", " ", html.unescape(text)).strip()
                if text:
                    blocks.append({"kind": "heading", "text": text})
            elif part.startswith("[[B:") and part.endswith("]]"):
                text = re.sub(r"<[^>]+>", "", part[4:-2])
                text = re.sub(r"\s+", " ", html.unescape(text)).strip()
                if text:
                    blocks.append({"kind": "bold", "text": text})
            else:
                text = re.sub(r"\s+", " ", part).strip()
                if text:
                    blocks.append({"kind": "para", "text": text})
    return blocks


def html_to_paragraphs(s: str) -> list[str]:
    return [b["text"] for b in html_to_blocks(s)]


def enrich_official_blocks(ctx: dict, to_block: str, from_block: str) -> tuple[str, str]:
    """Подставляет шапку из данных дела, если поля формы пустые."""
    form = ctx.get("form") or {}
    if not isinstance(form, dict):
        form = {}
    case = ctx.get("case") or {}
    if not isinstance(case, dict):
        case = {}

    if not to_block.strip():
        court = str(form.get("court_name") or "").strip()
        if court:
            to_block = court if court.lower().startswith("в ") else f"В {court}"

    if not from_block.strip():
        lines: list[str] = []
        client = str(case.get("client_summary") or "").strip()
        defendant = str(case.get("defendant") or "").strip()
        amount = case.get("amount")
        if client:
            lines.append(f"Истец: {client}")
            lines.append("адрес: _________________________________________")
            lines.append("тел.: _________________________________________")
        if defendant:
            if lines:
                lines.append("")
            lines.append(f"Ответчик: {defendant}")
            lines.append("адрес: _________________________________________")
        if amount not in (None, "", "0", 0):
            if lines:
                lines.append("")
            lines.append(f"Цена иска: {amount} руб.")
        from_block = "\n".join(lines)

    return to_block.strip(), from_block.strip()


def claim_subtitle(ctx: dict) -> str:
    case = ctx.get("case") or {}
    if not isinstance(case, dict):
        return ""
    title = str(case.get("title") or "").strip()
    if not title:
        return ""
    low = title.lower()
    if low.startswith("о ") or low.startswith("об "):
        return title
    return f"о {low}"


def extract_tag_text(html_src: str, tag: str) -> str:
    m = re.search(rf"(?is)<{tag}[^>]*>(.*?)</{tag}>", html_src or "")
    if not m:
        return ""
    inner = m.group(1)
    inner = re.sub(r"<(?i)br\s*/?>", "\n", inner)
    inner = re.sub(r"</(?i)p>", "\n", inner)
    inner = re.sub(r"<[^>]+>", " ", inner)
    inner = html.unescape(inner)
    lines = []
    for ln in inner.splitlines():
        t = re.sub(r"[ \t\r\f\v]+", " ", ln).strip()
        if t:
            lines.append(t)
    return "\n".join(lines).strip()


def remove_tag_blocks(html_src: str, tags: tuple[str, ...]) -> str:
    out = html_src or ""
    for t in tags:
        out = re.sub(rf"(?is)<{t}[^>]*>.*?</{t}>", "", out)
    return out


def has_official_blocks(html_src: str) -> bool:
    if not html_src:
        return False
    return any(re.search(rf"(?is)<{t}[^>]*>", html_src) for t in ("to", "from", "title", "sign", "attachments"))


def resolve_font_path(ctx: dict) -> str:
    p = (ctx.get("pdf_font_path") or "").strip()
    if p and os.path.isfile(p):
        return p
    if p:
        cand = os.path.join("/usr/share/fonts/truetype/dejavu", os.path.basename(p))
        if os.path.isfile(cand):
            return cand
    envp = os.environ.get("DEJAVU_FONT", "").strip()
    if envp and os.path.isfile(envp):
        return envp
    for candidate in (
        "/usr/share/fonts/truetype/msttcorefonts/Times_New_Roman.ttf",
        "/usr/share/fonts/truetype/msttcorefonts/times.ttf",
        "/usr/share/fonts/truetype/liberation/LiberationSerif-Regular.ttf",
        "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf",
        "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
    ):
        if os.path.isfile(candidate):
            return candidate
    return ""


def resolve_bold_path(regular_path: str) -> str:
    if not regular_path:
        return ""
    d = os.path.dirname(regular_path)
    for name in ("DejaVuSans-Bold.ttf", "DejaVuSansBold.ttf"):
        cand = os.path.join(d, name)
        if os.path.isfile(cand):
            return cand
    return regular_path


def _safe_register_font(name: str, path: str) -> bool:
    try:
        pdfmetrics.registerFont(TTFont(name, path))
        return True
    except Exception:
        return False


def register_fonts(ctx: dict) -> tuple[str, str]:
    """Возвращает (имя_обычный, имя_жирный) для ReportLab."""
    path = resolve_font_path(ctx)
    if path and os.path.isfile(path):
        _safe_register_font("DocBody", path)
        bold_path = resolve_bold_path(path)
        if bold_path != path and os.path.isfile(bold_path):
            _safe_register_font("DocBold", bold_path)
        else:
            _safe_register_font("DocBold", path)
        names = pdfmetrics.getRegisteredFontNames()
        fr = "DocBody" if "DocBody" in names else "Helvetica"
        fb = "DocBold" if "DocBold" in names else "Helvetica-Bold"
        return fr, fb
    return "Helvetica", "Helvetica-Bold"


def wrap_to_width(text: str, font_name: str, font_size: float, max_width: float) -> list[str]:
    if not text.strip():
        return []
    words = text.split()
    lines: list[str] = []
    cur: list[str] = []
    for w in words:
        trial = " ".join(cur + [w]) if cur else w
        if pdfmetrics.stringWidth(trial, font_name, font_size) <= max_width:
            cur.append(w)
        else:
            if cur:
                lines.append(" ".join(cur))
                cur = [w]
            else:
                lines.append(w[:200])
                cur = []
    if cur:
        lines.append(" ".join(cur))
    return lines


def agency_lines(agency: dict) -> list[tuple[str, float]]:
    """Строки шапки (текст, размер шрифта)."""
    name = agency.get("agency_name") or agency.get("name") or "—"
    inn = agency.get("agency_inn") or agency.get("inn") or ""
    addr = agency.get("agency_address") or agency.get("address") or ""
    phone = agency.get("agency_phone") or agency.get("phone") or ""
    email = agency.get("agency_email") or agency.get("email") or ""
    lines: list[tuple[str, float]] = [(name, 11.0)]
    row2_parts = []
    if inn:
        row2_parts.append(f"ИНН {inn}")
    if phone:
        row2_parts.append(f"тел.: {phone}")
    if email:
        row2_parts.append(f"e-mail: {email}")
    if row2_parts:
        lines.append(("   ·   ".join(row2_parts), 8.5))
    if addr:
        lines.append((addr, 8.5))
    return lines


def draw_letterhead_first_page(
    cnv: canvas.Canvas,
    pw: float,
    ph: float,
    ml: float,
    mr: float,
    mt: float,
    agency: dict,
    case: dict,
    doc_title: str,
    template_name: str,
    font_r: str,
    font_b: str,
) -> float:
    """Рисует официальную шапку; возвращает координату Y (baseline) для начала текста."""
    y = ph - mt
    w = pw - ml - mr

    for text, size in agency_lines(agency):
        cnv.setFont(font_r, size)
        for line in wrap_to_width(text, font_r, size, w):
            cnv.drawString(ml, y, line)
            y -= size + 3

    y -= 4
    cnv.setLineWidth(1)
    cnv.line(ml, y, pw - mr, y)
    y -= 18

    cnv.setFont(font_b, 13)
    title_lines = wrap_to_width(doc_title, font_b, 13.0, w)
    for tl in title_lines:
        tw = pdfmetrics.stringWidth(tl, font_b, 13)
        cnv.drawString(ml + (w - tw) / 2, y, tl)
        y -= 16

    if template_name and template_name.strip() and template_name.upper() != doc_title:
        cnv.setFont(font_r, 9)
        sub = f"({template_name.strip()})"
        for sl in wrap_to_width(sub, font_r, 9.0, w):
            sw = pdfmetrics.stringWidth(sl, font_r, 9)
            cnv.drawString(ml + (w - sw) / 2, y, sl)
            y -= 11
        y -= 4

    cnv.setFont(font_r, 9)
    num = case.get("number") or "—"
    opened = case.get("opened_at") or ""
    meta = f"Учётный номер дела: {num}"
    if opened:
        meta += f"    открыто: {opened}"
    cnv.drawString(ml, y, meta[:140])
    y -= 12

    d = date.today()
    date_line = f"«{d.day:02d}» {RU_MONTHS[d.month - 1]} {d.year} г."
    cnv.drawRightString(pw - mr, y, date_line)
    y -= 14

    cnv.setLineWidth(0.3)
    cnv.line(ml, y, pw - mr, y)
    y -= 16
    return y


def draw_continuation_header(
    cnv: canvas.Canvas,
    pw: float,
    ph: float,
    ml: float,
    mr: float,
    mt: float,
    doc_title: str,
    case_number: str,
    page_num: int,
    font_r: str,
) -> float:
    y = ph - mt
    cnv.setFont(font_r, 8)
    line = f"{doc_title}  ·  дело № {case_number}  ·  стр. {page_num}"
    cnv.drawString(ml, y, line[:130])
    y -= 10
    cnv.setLineWidth(0.25)
    cnv.line(ml, y, pw - mr, y)
    return y - 14


def draw_footer(cnv: canvas.Canvas, pw: float, mb: float, ml: float, mr: float, page_num: int, font_r: str):
    if page_num < 2:
        return
    cnv.setFont(font_r, 9)
    cnv.setFillColorRGB(0.2, 0.2, 0.2)
    cnv.drawRightString(pw - mr, mb - 4, str(page_num))
    cnv.setFillColorRGB(0, 0, 0)


def draw_right_block(
    cnv: canvas.Canvas,
    pw: float,
    ml: float,
    mr: float,
    y: float,
    text: str,
    font_name: str,
    font_size: float,
    max_width: float,
    line_gap: float = 2.5,
) -> float:
    if not text.strip():
        return y
    cnv.setFont(font_name, font_size)
    for raw in text.splitlines():
        for ln in wrap_to_width(raw, font_name, font_size, max_width):
            cnv.drawRightString(pw - mr, y, ln)
            y -= font_size + line_gap
    return y


def draw_left_paragraph(
    cnv: canvas.Canvas,
    ml: float,
    y: float,
    para: str,
    font_name: str,
    font_size: float,
    max_width: float,
    line_height: float,
    first_line_indent: float = 0.0,
) -> tuple[float, list[str]]:
    cnv.setFont(font_name, font_size)
    if not para.strip():
        return y, []
    # лёгкий «канцелярский» отступ первой строки, но не для списков "1."/"-"/"•"
    p = para.strip()
    is_list = bool(re.match(r"^(\d+[.)]|[-•])\s+", p))
    indent = 0.0 if is_list else first_line_indent
    lines = wrap_to_width(p, font_name, font_size, max_width - indent)
    if not lines:
        return y, []
    # первая строка
    cnv.drawString(ml + indent, y, lines[0][:500])
    y -= line_height
    # остальные строки без отступа
    for ln in lines[1:]:
        cnv.drawString(ml, y, ln[:500])
        y -= line_height
    return y, lines


def prepare_document_content(html_text: str, ctx: dict) -> dict:
    """Единая структура документа для PDF, RTF и DOCX."""
    agency = ctx.get("agency") or {}
    if not isinstance(agency, dict):
        agency = {}
    case = ctx.get("case") or {}
    if not isinstance(case, dict):
        case = {}

    doc_type = (ctx.get("document_type") or "").strip()
    doc_title = DOC_TYPE_TITLES.get(doc_type, (ctx.get("template_name") or "ДОКУМЕНТ").upper())
    template_name = (ctx.get("template_name") or "").strip()

    official = has_official_blocks(html_text)
    to_block = extract_tag_text(html_text, "to") if official else ""
    from_block = extract_tag_text(html_text, "from") if official else ""
    title_block = extract_tag_text(html_text, "title") if official else ""
    sign_block = extract_tag_text(html_text, "sign") if official else ""
    attach_block = extract_tag_text(html_text, "attachments") if official else ""

    if official:
        body_html = extract_tag_text(html_text, "body")
        if not body_html:
            body_html = remove_tag_blocks(html_text, ("to", "from", "title", "sign", "attachments"))
    else:
        body_html = html_text

    paragraphs = html_to_paragraphs(body_html)
    body_blocks = html_to_blocks(body_html)
    if not body_blocks:
        body_blocks = [{"kind": "para", "text": "(текст документа отсутствует)"}]
        paragraphs = [body_blocks[0]["text"]]

    to_block, from_block = enrich_official_blocks(ctx, to_block, from_block)

    d = date.today()
    return {
        "official": official,
        "agency_header": agency_lines(agency),
        "case": case,
        "doc_title": doc_title,
        "template_name": template_name,
        "display_title": (title_block or doc_title or "").strip(),
        "subtitle": claim_subtitle(ctx) if doc_type == "claim" else "",
        "to_block": to_block,
        "from_block": from_block,
        "sign_block": sign_block,
        "attach_block": attach_block,
        "paragraphs": paragraphs,
        "body_blocks": body_blocks,
        "date_long": f"«{d.day:02d}» {RU_MONTHS[d.month - 1]} {d.year} г.",
        "date_short": f"{d.day:02d}.{d.month:02d}.{d.year}",
    }


def build_pdf(
    out_path: str,
    html_text: str,
    ctx: dict,
    margins: dict,
) -> None:
    ml = float(margins.get("left", 25)) * mm
    mr = float(margins.get("right", 15)) * mm
    mt = float(margins.get("top", 22)) * mm
    mb = float(margins.get("bottom", 22)) * mm

    font_r, font_b = register_fonts(ctx)
    doc = prepare_document_content(html_text, ctx)
    case = doc["case"]
    doc_title = doc["doc_title"]
    to_block = doc["to_block"]
    from_block = doc["from_block"]
    sign_block = doc["sign_block"]
    attach_block = doc["attach_block"]
    body_blocks = doc["body_blocks"]

    page = pagesizes.A4
    pw, ph = page
    cnv = canvas.Canvas(out_path, pagesize=page)

    body_size = PT_BODY
    line_height = LINE_HEIGHT_BODY
    w = pw - ml - mr
    page_num = 1

    # Шапка справа (как в иске: суд, истец, ответчик)
    y = ph - mt
    header_w = w * 0.72
    if to_block.strip():
        y = draw_right_block(cnv, pw, ml, mr, y, to_block, font_r, PT_HEADER, header_w, line_gap=3.0)
    if from_block.strip():
        y -= 14
        y = draw_right_block(cnv, pw, ml, mr, y, from_block, font_r, PT_HEADER, header_w, line_gap=3.0)
    y -= 28

    ttl = (doc["display_title"] or doc_title or "").strip()
    cnv.setFont(font_b, PT_TITLE)
    for tl in wrap_to_width(ttl.upper(), font_b, PT_TITLE, w):
        tw = pdfmetrics.stringWidth(tl, font_b, PT_TITLE)
        cnv.drawString(ml + (w - tw) / 2, y, tl)
        y -= LINE_HEIGHT_BODY
    sub = (doc.get("subtitle") or "").strip()
    if sub:
        cnv.setFont(font_r, PT_BODY)
        for sl in wrap_to_width(sub, font_r, PT_BODY, w):
            sw = pdfmetrics.stringWidth(sl, font_r, PT_BODY)
            cnv.drawString(ml + (w - sw) / 2, y, sl)
            y -= LINE_HEIGHT_BODY
    y -= 12

    def need_space(lines_count: int) -> bool:
        return y - lines_count * line_height < mb + 28

    def new_page():
        nonlocal y, page_num
        draw_footer(cnv, pw, mb, ml, mr, page_num, font_r)
        cnv.showPage()
        page_num += 1
        y = draw_continuation_header(
            cnv, pw, ph, ml, mr, mt, doc_title, str(case.get("number") or "—"), page_num, font_r
        )

    for bi, block in enumerate(body_blocks):
        kind = block.get("kind", "para")
        text = block.get("text", "")
        if not text.strip():
            continue
        if kind == "heading":
            cnv.setFont(font_b, PT_BODY)
            wrapped = wrap_to_width(text, font_b, PT_BODY, w)
            if need_space(len(wrapped) + 2):
                new_page()
            elif bi > 0:
                y -= 8
            for ln in wrapped:
                tw = pdfmetrics.stringWidth(ln, font_b, PT_BODY)
                cnv.drawString(ml + (w - tw) / 2, y, ln)
                y -= LINE_HEIGHT_BODY
            y -= 4
            continue
        font_use = font_b if kind == "bold" else font_r
        cnv.setFont(font_use, body_size)
        wrapped = wrap_to_width(text, font_use, body_size, w)
        if not wrapped:
            continue
        if need_space(len(wrapped) + 3):
            new_page()
            cnv.setFont(font_use, body_size)
        elif bi > 0:
            y -= 6
        if y < mb + 28:
            new_page()
        indent = 0.0 if kind == "bold" or re.match(r"^(\d+[.)]|[-•])\s+", text.strip()) else FIRST_INDENT_PT
        y, _ = draw_left_paragraph(
            cnv, ml, y, text, font_use, body_size, w, line_height, first_line_indent=indent
        )
        if y < mb + 28:
            new_page()

    if attach_block.strip():
        if y < mb + 80:
            new_page()
        y -= 10
        cnv.setFont(font_b, body_size)
        cnv.drawString(ml, y, "Приложения:")
        y -= LINE_HEIGHT_BODY
        for p in attach_block.splitlines():
            if not p.strip():
                continue
            if y < mb + 40:
                new_page()
            y, _ = draw_left_paragraph(
                cnv, ml, y, p.strip(), font_r, body_size, w, line_height, first_line_indent=0.0
            )

    if y < mb + 90:
        new_page()
    y -= 20
    cnv.setFont(font_r, body_size)
    cnv.drawString(ml, y, doc["date_long"])
    sign = sign_block.strip()
    sign_line = f"________________ / {sign}" if sign else "________________ / ________________"
    cnv.drawRightString(pw - mr, y, sign_line[:80])

    draw_footer(cnv, pw, mb, ml, mr, page_num, font_r)
    cnv.save()


def _rtf_encode(text: str) -> str:
    """Кириллица через cp1251 — корректно открывается в Word/LibreOffice."""
    out: list[str] = []
    for ch in text:
        if ch == "\\":
            out.append("\\\\")
        elif ch == "{":
            out.append("\\{")
        elif ch == "}":
            out.append("\\}")
        elif ch == "\t":
            out.append("\\tab ")
        else:
            try:
                for byte in ch.encode("cp1251"):
                    if 32 <= byte < 127 and chr(byte) not in "\\{}":
                        out.append(chr(byte))
                    else:
                        out.append(f"\\'{byte:02x}")
            except UnicodeEncodeError:
                out.append(f"\\u{ord(ch)}?")
    return "".join(out)


def _rtf_open() -> str:
    return (
        r"{\rtf1\ansi\ansicpg1251\deff0\uc1"
        r"{\fonttbl{\f0\froman\fcharset204 Times New Roman;}}"
        r"\viewkind4"
    )


def _rtf_par(
    text: str,
    align: str = "ql",
    size_pt: float = PT_BODY,
    bold: bool = False,
    first_indent_twips: int = 0,
    space_after: int = 0,
) -> str:
    fs = int(size_pt * 2)
    buf = [rf"\pard\{align}\f0\fs{fs}"]
    if first_indent_twips:
        buf.append(rf"\fi{first_indent_twips}")
    if space_after:
        buf.append(rf"\sa{space_after}")
    if bold:
        buf.append(r"\b")
    buf.append(_rtf_encode(text))
    if bold:
        buf.append(r"\b0")
    buf.append(r"\par")
    return "".join(buf)


def _rtf_right_block(text: str, size_pt: float = PT_HEADER) -> str:
    if not text.strip():
        return ""
    parts = [rf"\pard\qr\f0\fs{int(size_pt * 2)}"]
    lines = [ln.strip() for ln in text.splitlines() if ln.strip()]
    for i, line in enumerate(lines):
        if i:
            parts.append(r"\line ")
        parts.append(_rtf_encode(line))
    parts.append(r"\par")
    return "".join(parts)


def build_rtf(out_path: str, html_text: str, ctx: dict) -> None:
    """RTF: шапка справа → заголовок по центру → тело (Times New Roman 14 pt)."""
    doc = prepare_document_content(html_text, ctx)
    parts = [_rtf_open()]

    parts.append(_rtf_right_block(doc["to_block"]))
    if doc["from_block"].strip():
        parts.append(r"\par")
        parts.append(_rtf_right_block(doc["from_block"]))
    parts.append(r"\par\par")

    title = (doc["display_title"] or doc["doc_title"] or "ДОКУМЕНТ").strip().upper()
    parts.append(_rtf_par(title, "qc", PT_TITLE, bold=True, space_after=40))
    sub = (doc.get("subtitle") or "").strip()
    if sub:
        parts.append(_rtf_par(sub, "qc", PT_BODY, space_after=120))

    for block in doc["body_blocks"]:
        kind = block.get("kind", "para")
        text = block.get("text", "")
        if not text.strip():
            continue
        if kind == "heading":
            parts.append(_rtf_par(text, "qc", PT_BODY, bold=True, space_after=60))
        elif kind == "bold":
            parts.append(_rtf_par(text, "ql", PT_BODY, bold=True, space_after=40))
        else:
            is_list = bool(re.match(r"^(\d+[.)]|[-•])\s+", text.strip()))
            parts.append(
                _rtf_par(
                    text,
                    "ql",
                    PT_BODY,
                    first_indent_twips=0 if is_list else FIRST_INDENT_TWIPS,
                    space_after=60,
                )
            )

    if doc["attach_block"].strip():
        parts.append(_rtf_par("Приложения:", "ql", PT_BODY, bold=True, space_after=40))
        for line in doc["attach_block"].splitlines():
            if line.strip():
                parts.append(_rtf_par(line.strip(), "ql", PT_BODY, space_after=20))

    sign = doc["sign_block"].strip()
    sign_line = f"________________ / {sign}" if sign else "________________ / ________________"
    parts.append(r"\par\par")
    parts.append(
        r"\trowd\trgaph108\trleft0\cellx4800\cellx9600"
        r"\intbl\ql "
        + _rtf_encode(doc["date_long"])
        + r"\cell\qr "
        + _rtf_encode(sign_line)
        + r"\cell\row"
    )

    parts.append("}")
    with open(out_path, "w", encoding="utf-8") as f:
        f.write("".join(parts))


def _docx_set_font(run, size_pt: float, bold: bool = False) -> None:
    from docx.oxml.ns import qn
    from docx.shared import Pt

    run.font.name = OFFICIAL_FONT_NAME
    run.font.size = Pt(size_pt)
    run.bold = bold
    rpr = run._element.get_or_add_rPr()
    rfonts = rpr.get_or_add_rFonts()
    for attr in ("w:ascii", "w:hAnsi", "w:cs", "w:eastAsia"):
        rfonts.set(qn(attr), OFFICIAL_FONT_NAME)


def _docx_add_right_block(document, text: str, size_pt: float = PT_HEADER) -> None:
    from docx.enum.text import WD_ALIGN_PARAGRAPH
    from docx.shared import Pt

    for line in text.splitlines():
        if not line.strip():
            continue
        p = document.add_paragraph(line.strip())
        p.alignment = WD_ALIGN_PARAGRAPH.RIGHT
        p.paragraph_format.space_after = Pt(0)
        p.paragraph_format.line_spacing = LINE_HEIGHT_BODY / size_pt
        for run in p.runs:
            _docx_set_font(run, size_pt)


def build_docx(out_path: str, html_text: str, ctx: dict) -> None:
    from docx import Document
    from docx.enum.text import WD_ALIGN_PARAGRAPH
    from docx.shared import Mm, Pt

    doc_content = prepare_document_content(html_text, ctx)
    document = Document()
    section = document.sections[0]
    section.top_margin = Mm(20)
    section.bottom_margin = Mm(20)
    section.left_margin = Mm(30)
    section.right_margin = Mm(15)

    normal = document.styles["Normal"]
    normal.font.name = OFFICIAL_FONT_NAME
    normal.font.size = Pt(PT_BODY)

    if doc_content["to_block"].strip():
        _docx_add_right_block(document, doc_content["to_block"])
    if doc_content["from_block"].strip():
        document.add_paragraph()
        _docx_add_right_block(document, doc_content["from_block"])
    document.add_paragraph()

    title = (doc_content["display_title"] or doc_content["doc_title"] or "ДОКУМЕНТ").strip().upper()
    tp = document.add_paragraph()
    tp.alignment = WD_ALIGN_PARAGRAPH.CENTER
    tp.paragraph_format.space_before = Pt(6)
    tp.paragraph_format.space_after = Pt(6)
    tr = tp.add_run(title)
    _docx_set_font(tr, PT_TITLE, bold=True)

    sub = (doc_content.get("subtitle") or "").strip()
    if sub:
        sp = document.add_paragraph()
        sp.alignment = WD_ALIGN_PARAGRAPH.CENTER
        sp.paragraph_format.space_after = Pt(12)
        sr = sp.add_run(sub)
        _docx_set_font(sr, PT_BODY)

    for block in doc_content["body_blocks"]:
        kind = block.get("kind", "para")
        text = block.get("text", "")
        if not text.strip():
            continue
        p = document.add_paragraph(text)
        p.paragraph_format.line_spacing = 1.5
        p.paragraph_format.space_after = Pt(0)
        if kind == "heading":
            p.alignment = WD_ALIGN_PARAGRAPH.CENTER
        elif kind != "bold" and not re.match(r"^(\d+[.)]|[-•])\s+", text.strip()):
            p.paragraph_format.first_line_indent = Mm(12.5)
        for run in p.runs:
            _docx_set_font(run, PT_BODY, bold=(kind in ("heading", "bold")))

    if doc_content["attach_block"].strip():
        document.add_paragraph()
        ap = document.add_paragraph("Приложения:")
        for run in ap.runs:
            _docx_set_font(run, PT_BODY, bold=True)
        for line in doc_content["attach_block"].splitlines():
            if line.strip():
                lp = document.add_paragraph(line.strip())
                for run in lp.runs:
                    _docx_set_font(run, PT_BODY)

    document.add_paragraph()
    sign = doc_content["sign_block"].strip()
    sign_line = f"________________ / {sign}" if sign else "________________ / ________________"
    table = document.add_table(rows=1, cols=2)
    table.autofit = True
    left = table.rows[0].cells[0]
    right = table.rows[0].cells[1]
    left.text = doc_content["date_long"]
    right.text = sign_line
    for cell in (left, right):
        for para in cell.paragraphs:
            for run in para.runs:
                _docx_set_font(run, PT_BODY)
    right.paragraphs[0].alignment = WD_ALIGN_PARAGRAPH.RIGHT

    document.save(out_path)


def default_storage_root() -> str:
    """Тот же каталог, что у API: <repo>/storage (не worker/storage)."""
    env = os.environ.get("STORAGE_ROOT", "").strip()
    if env:
        return env
    repo_root = Path(__file__).resolve().parents[4]
    return str(repo_root / "storage")


class Command(BaseCommand):
    help = "RabbitMQ pdf_tasks consumer → ReportLab PDF (официальный бланк) → pdf_results"

    def handle(self, *args, **options):
        url = os.environ.get("RABBIT_URL", "amqp://guest:guest@localhost:5672/")
        q_tasks = os.environ.get("RABBIT_QUEUE_TASKS", "pdf_tasks")
        q_res = os.environ.get("RABBIT_QUEUE_RESULTS", "pdf_results")
        q_dlq = os.environ.get("RABBIT_QUEUE_DLQ", "pdf_tasks_dlq")
        storage = default_storage_root()
        os.makedirs(storage, exist_ok=True)

        conn = pika.BlockingConnection(pika.URLParameters(url))
        ch = conn.channel()
        ch.queue_declare(queue=q_dlq, durable=True)
        ch.queue_declare(
            queue=q_tasks,
            durable=True,
            arguments={
                "x-dead-letter-exchange": "",
                "x-dead-letter-routing-key": q_dlq,
            },
        )
        ch.queue_declare(queue=q_res, durable=True)

        self.stdout.write(f"Listening on {q_tasks}")
        self.stdout.write(f"STORAGE_ROOT={storage}")

        def on_message(ch_, method, properties, body):
            task_id = ""
            for attempt in range(1, 4):
                try:
                    msg = json.loads(body.decode("utf-8"))
                    task_id = msg["task_id"]
                    ctx = msg.get("context")
                    if isinstance(ctx, str):
                        ctx = json.loads(ctx)
                    tpl = ctx.get("template_html", "<p>Нет шаблона</p>")
                    text = render_template(tpl, ctx)

                    margins = ctx.get("pdf_margins_mm") or {}

                    out_fmt = (ctx.get("output_format") or "pdf").strip().lower()
                    if out_fmt not in ("pdf", "rtf", "docx"):
                        out_fmt = "pdf"

                    out_dir = os.path.join(storage, "pdf", task_id)
                    os.makedirs(out_dir, exist_ok=True)
                    ext = {"pdf": ".pdf", "rtf": ".rtf", "docx": ".docx"}[out_fmt]
                    out_path = os.path.join(out_dir, "document" + ext)

                    if out_fmt == "pdf":
                        build_pdf(out_path, text, ctx, margins)
                    elif out_fmt == "rtf":
                        build_rtf(out_path, text, ctx)
                    else:
                        build_docx(out_path, text, ctx)

                    rel = f"pdf/{task_id}/document{ext}"
                    res = {"task_id": task_id, "status": "completed", "file_url": rel, "error_message": None}
                    ch.basic_publish("", q_res, json.dumps(res, ensure_ascii=False).encode("utf-8"))
                    ch_.basic_ack(delivery_tag=method.delivery_tag)
                    return
                except Exception as e:  # noqa: BLE001
                    self.stderr.write(f"attempt {attempt}: {e}\n{traceback.format_exc()}")
                    if attempt < 3:
                        delay = min(60.0, float(2**attempt))
                        time.sleep(delay)
                    else:
                        try:
                            task_id = task_id or json.loads(body.decode("utf-8")).get("task_id", "")
                        except Exception:  # noqa: BLE001
                            task_id = ""
                        dlq = {"task_id": task_id, "error": str(e)}
                        ch.basic_publish("", q_dlq, json.dumps(dlq, ensure_ascii=False).encode("utf-8"))
                        res = {
                            "task_id": task_id,
                            "status": "failed",
                            "file_url": None,
                            "error_message": str(e),
                        }
                        ch.basic_publish("", q_res, json.dumps(res, ensure_ascii=False).encode("utf-8"))
                        ch_.basic_ack(delivery_tag=method.delivery_tag)

        ch.basic_qos(prefetch_count=1)
        ch.basic_consume(q_tasks, on_message, auto_ack=False)
        try:
            ch.start_consuming()
        finally:
            conn.close()

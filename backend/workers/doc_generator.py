import os
import sys
import json
import time
from datetime import datetime
from pathlib import Path
from typing import Optional, Dict, Any

from fastapi import FastAPI, HTTPException
from pydantic import BaseModel
import uvicorn

# ReportLab для генерации A4 PDF с кириллицей и факсимиле
from reportlab.lib.pagesizes import A4
from reportlab.lib import colors
from reportlab.platypus import SimpleDocTemplate, Paragraph, Spacer, Table, TableStyle, Image, KeepTogether
from reportlab.lib.styles import getSampleStyleSheet, ParagraphStyle
from reportlab.pdfbase import pdfmetrics, ttfonts

# python-docx для редактируемого Word
import docx
from docx.shared import Inches, Pt, RGBColor
from docx.enum.text import WD_ALIGN_PARAGRAPH
from docx.enum.table import WD_TABLE_ALIGNMENT

app = FastAPI(title="DocLogista Document Generator")

# Регистрация кириллических шрифтов
FONT_NAME = "Helvetica"
FONT_BOLD = "Helvetica-Bold"

for font_candidate in [
    ("Arial", "C:/Windows/Fonts/arial.ttf", "Arial-Bold", "C:/Windows/Fonts/arialbd.ttf"),
    ("Times", "C:/Windows/Fonts/times.ttf", "Times-Bold", "C:/Windows/Fonts/timesbd.ttf"),
    ("Calibri", "C:/Windows/Fonts/calibri.ttf", "Calibri-Bold", "C:/Windows/Fonts/calibrib.ttf"),
]:
    regular_name, regular_path, bold_name, bold_path = font_candidate
    if os.path.exists(regular_path):
        try:
            pdfmetrics.registerFont(ttfonts.TTFont(regular_name, regular_path))
            FONT_NAME = regular_name
            if os.path.exists(bold_path):
                pdfmetrics.registerFont(ttfonts.TTFont(bold_name, bold_path))
                FONT_BOLD = bold_name
            else:
                FONT_BOLD = regular_name
            break
        except Exception as e:
            print(f"Font register error {regular_name}: {e}")

# Pydantic модели
class CompanyProfile(BaseModel):
    name: Optional[str] = "ООО «Экспедиция»"
    inn: Optional[str] = ""
    kpp: Optional[str] = ""
    ogrn: Optional[str] = ""
    address: Optional[str] = ""
    director_title: Optional[str] = "Генеральный директор"
    director_name: Optional[str] = ""
    phone: Optional[str] = ""
    email: Optional[str] = ""
    bank_name: Optional[str] = ""
    bik: Optional[str] = ""
    corr_account: Optional[str] = ""
    curr_account: Optional[str] = ""

class DriverData(BaseModel):
    full_name: str
    phone: Optional[str] = ""
    passport_series: Optional[str] = ""
    passport_number: Optional[str] = ""
    passport_issued_by: Optional[str] = ""
    passport_issue_date: Optional[str] = ""
    passport_dept_code: Optional[str] = ""
    registration_address: Optional[str] = ""
    birth_date: Optional[str] = ""
    license_number: Optional[str] = ""

class VehicleData(BaseModel):
    type: Optional[str] = "tractor"
    make_model: Optional[str] = ""
    plate_number: Optional[str] = ""
    sts_number: Optional[str] = ""
    vin: Optional[str] = ""
    capacity_ton: Optional[float] = 20.0
    volume_m3: Optional[float] = 86.0

class OrderData(BaseModel):
    order_number: Optional[str] = ""
    order_date: Optional[str] = ""
    route_from: Optional[str] = ""
    route_to: Optional[str] = ""
    loading_date: Optional[str] = ""
    unloading_date: Optional[str] = ""
    cargo_name: Optional[str] = "ТНП"
    weight_ton: Optional[float] = 20.0
    volume_m3: Optional[float] = 86.0
    rate_rub: Optional[float] = 0.0
    rate_type: Optional[str] = "без НДС"
    payment_terms: Optional[str] = "в течение 5 банковских дней"

class GenerateContractRequest(BaseModel):
    doc_type: str = "order_agreement"
    company: CompanyProfile
    driver: DriverData
    tractor: Optional[VehicleData] = None
    trailer: Optional[VehicleData] = None
    order: Optional[OrderData] = None
    has_stamp: bool = True
    has_signature: bool = True
    stamp_path: Optional[str] = None
    signature_path: Optional[str] = None

class GenerateContractResponse(BaseModel):
    success: bool
    doc_type: str
    doc_number: str
    pdf_path: str
    docx_path: str
    pdf_size: int
    docx_size: int


def generate_pdf(req: GenerateContractRequest, doc_number: str, out_pdf_path: str):
    """Генерация юридически чистого A4 PDF документа с наложением факсимиле"""
    os.makedirs(os.path.dirname(out_pdf_path), exist_ok=True)
    
    doc = SimpleDocTemplate(
        out_pdf_path,
        pagesize=A4,
        leftMargin=36,
        rightMargin=36,
        topMargin=36,
        bottomMargin=36
    )

    styles = getSampleStyleSheet()
    
    title_style = ParagraphStyle(
        'DocTitle',
        parent=styles['Normal'],
        fontName=FONT_BOLD,
        fontSize=12,
        leading=15,
        alignment=1, # Center
        spaceAfter=6
    )
    
    subtitle_style = ParagraphStyle(
        'DocSubtitle',
        parent=styles['Normal'],
        fontName=FONT_NAME,
        fontSize=9,
        leading=12,
        alignment=1,
        spaceAfter=12
    )
    
    th_style = ParagraphStyle(
        'TableHeader',
        parent=styles['Normal'],
        fontName=FONT_BOLD,
        fontSize=8,
        leading=10,
        textColor=colors.HexColor('#1E293B')
    )
    
    cell_style = ParagraphStyle(
        'TableCell',
        parent=styles['Normal'],
        fontName=FONT_NAME,
        fontSize=8,
        leading=10,
        textColor=colors.HexColor('#0F172A')
    )

    cell_bold_style = ParagraphStyle(
        'TableCellBold',
        parent=styles['Normal'],
        fontName=FONT_BOLD,
        fontSize=8,
        leading=10,
        textColor=colors.HexColor('#0F172A')
    )

    elements = []

    # 1. Заголовок договора
    doc_title_text = "ДОГОВОР-ЗАЯВКА НА ОРГАНИЗАЦИЮ ПЕРЕВОЗКИ ГРУЗА"
    if req.doc_type == "labor_contract":
        doc_title_text = "ТРУДОВОЙ ДОГОВОР С ВОДИТЕЛЕМ-ЭКСПЕДИТОРОМ"
    elif req.doc_type == "vehicle_lease":
        doc_title_text = "ДОГОВОР АРЕНДЫ ТРАНСПОРТНОГО СРЕДСТВА С ЭКИПАЖЕМ"

    elements.append(Paragraph(f"<b>{doc_title_text} № {doc_number}</b>", title_style))
    
    now_str = req.order.order_date if (req.order and req.order.order_date) else datetime.now().strftime("%d.%m.%Y")
    city_str = req.company.address.split(",")[0] if (req.company.address and "," in req.company.address) else "г. Москва"
    elements.append(Paragraph(f"{city_str} &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; «{now_str}»", subtitle_style))

    # 2. Таблица условий перевозки
    table_data = []

    # Строка Экспедитор / Заказчик
    comp_info = f"<b>{req.company.name}</b><br/>ИНН: {req.company.inn} ОГРН: {req.company.ogrn}<br/>Адрес: {req.company.address}<br/>Тел: {req.company.phone} Email: {req.company.email}"
    table_data.append([
        Paragraph("1. Заказчик (Экспедитор)", th_style),
        Paragraph(comp_info, cell_style)
    ])

    # Строка Перевозчик / Водитель
    pass_info = f"{req.driver.passport_series} {req.driver.passport_number}" if (req.driver.passport_series or req.driver.passport_number) else "Заполнен в базе (152-ФЗ)"
    driver_info = f"<b>{req.driver.full_name}</b><br/>Паспорт: {pass_info}<br/>ВУ (права): {req.driver.license_number or '—'}<br/>Телефон: {req.driver.phone or '—'}<br/>Адрес: {req.driver.registration_address or 'РФ'}"
    table_data.append([
        Paragraph("2. Перевозчик (Водитель)", th_style),
        Paragraph(driver_info, cell_style)
    ])

    # Строка Транспорт
    trac_info = f"Тягач: {req.tractor.make_model or ''} госномер: {req.tractor.plate_number or '—'}" if req.tractor else "Тягач: согласно заявке"
    if req.tractor and req.tractor.sts_number:
        trac_info += f" (СТС: {req.tractor.sts_number})"
    trail_info = f"<br/>Полуприцеп: {req.trailer.make_model or ''} госномер: {req.trailer.plate_number or '—'}" if req.trailer else ""
    table_data.append([
        Paragraph("3. Транспортное средство", th_style),
        Paragraph(trac_info + trail_info, cell_style)
    ])

    # Строка Маршрут
    route_from = req.order.route_from if req.order else "По согласованию"
    route_to = req.order.route_to if req.order else "По согласованию"
    load_date = req.order.loading_date if (req.order and req.order.loading_date) else now_str
    unload_date = req.order.unloading_date if (req.order and req.order.unloading_date) else "согласно нормам пробега"
    route_info = f"<b>Погрузка:</b> {route_from} (дата: {load_date})<br/><b>Выгрузка:</b> {route_to} (дата: {unload_date})"
    table_data.append([
        Paragraph("4. Маршрут и даты", th_style),
        Paragraph(route_info, cell_style)
    ])

    # Строка Груз
    cargo_name = req.order.cargo_name if req.order else "ТНП"
    weight_val = f"{req.order.weight_ton:.1f} т" if (req.order and req.order.weight_ton) else "до 20 т"
    vol_val = f"{req.order.volume_m3:.0f} м³" if (req.order and req.order.volume_m3) else "до 86 м³"
    cargo_info = f"<b>{cargo_name}</b>, вес: {weight_val}, объём: {vol_val}"
    table_data.append([
        Paragraph("5. Характеристики груза", th_style),
        Paragraph(cargo_info, cell_style)
    ])

    # Строка Оплата
    rate_rub = req.order.rate_rub if req.order else 0.0
    rate_type = req.order.rate_type if req.order else "без НДС"
    pay_terms = req.order.payment_terms if req.order else "в течение 5 банковских дней по оригиналам ТТН"
    rate_str = f"<b>{rate_rub:,.0f} руб. ({rate_type})</b>".replace(",", " ") if rate_rub > 0 else "<b>По согласованию сторон</b>"
    pay_info = f"Ставка: {rate_str}<br/>Порядок расчетов: {pay_terms}"
    table_data.append([
        Paragraph("6. Стоимость и порядок оплаты", th_style),
        Paragraph(pay_info, cell_style)
    ])

    # Особые условия и штрафы
    terms_info = "Перевозчик обязуется доставить груз в целости и сохранности. Нормативный простой на погрузке/выгрузке: 24 часа. Сверхнормативный простой оплачивается по ставке 2 000 руб./сутки при наличии отметки в ТРН. Срыв погрузки по вине любой из сторон: штраф 10% от ставки."
    table_data.append([
        Paragraph("7. Особые условия", th_style),
        Paragraph(terms_info, cell_style)
    ])

    # Сборка таблицы
    t = Table(table_data, colWidths=[140, 380])
    t.setStyle(TableStyle([
        ('BACKGROUND', (0, 0), (0, -1), colors.HexColor('#F8FAFC')),
        ('GRID', (0, 0), (-1, -1), 0.5, colors.HexColor('#CBD5E1')),
        ('VALIGN', (0, 0), (-1, -1), 'TOP'),
        ('TOPPADDING', (0, 0), (-1, -1), 5),
        ('BOTTOMPADDING', (0, 0), (-1, -1), 5),
        ('LEFTPADDING', (0, 0), (-1, -1), 6),
        ('RIGHTPADDING', (0, 0), (-1, -1), 6),
    ]))
    elements.append(t)
    elements.append(Spacer(1, 14))

    # 3. Блок подписей и реквизитов с серверным наложением факсимиле
    # Проверяем наличие изображений печати и подписи
    stamp_img = None
    if req.has_stamp and req.stamp_path and os.path.exists(req.stamp_path):
        try:
            stamp_img = Image(req.stamp_path, width=80, height=80)
        except Exception as e:
            print(f"Stamp load error: {e}")

    sig_img = None
    if req.has_signature and req.signature_path and os.path.exists(req.signature_path):
        try:
            sig_img = Image(req.signature_path, width=70, height=35)
        except Exception as e:
            print(f"Signature load error: {e}")

    # Подписи сторон
    left_sign = [
        Paragraph("<b>ЗАКАЗЧИК (ЭКСПЕДИТОР):</b>", th_style),
        Paragraph(f"{req.company.name}", cell_bold_style),
        Paragraph(f"Р/с: {req.company.curr_account or '—'}", cell_style),
        Paragraph(f"Банк: {req.company.bank_name or '—'} БИК {req.company.bik or '—'}", cell_style),
        Spacer(1, 4),
        Paragraph(f"{req.company.director_title or 'Руководитель'}: ___________ / {req.company.director_name or 'Иванов И.И.'} /", cell_style),
    ]

    right_sign = [
        Paragraph("<b>ПЕРЕВОЗЧИК (ВОДИТЕЛЬ):</b>", th_style),
        Paragraph(f"{req.driver.full_name}", cell_bold_style),
        Paragraph(f"Паспорт: {pass_info}", cell_style),
        Paragraph(f"Тел: {req.driver.phone or '—'}", cell_style),
        Spacer(1, 4),
        Paragraph(f"Водитель: ___________ / {req.driver.full_name} /", cell_style),
    ]

    # Если есть факсимиле — добавляем его в блок Экспедитора
    if sig_img or stamp_img:
        facsimile_table_data = []
        row_items = []
        if sig_img:
            row_items.append(sig_img)
        if stamp_img:
            row_items.append(stamp_img)
        if row_items:
            left_sign.append(Spacer(1, 4))
            left_sign.append(Table([row_items], colWidths=[80] * len(row_items)))

    sign_table_data = [[
        left_sign,
        right_sign
    ]]

    sign_table = Table(sign_table_data, colWidths=[260, 260])
    sign_table.setStyle(TableStyle([
        ('VALIGN', (0, 0), (-1, -1), 'TOP'),
        ('LEFTPADDING', (0, 0), (-1, -1), 0),
        ('RIGHTPADDING', (0, 0), (-1, -1), 0),
        ('TOPPADDING', (0, 0), (-1, -1), 0),
        ('BOTTOMPADDING', (0, 0), (-1, -1), 0),
    ]))

    elements.append(KeepTogether([sign_table]))

    doc.build(elements)
    return os.path.getsize(out_pdf_path)


def generate_docx(req: GenerateContractRequest, doc_number: str, out_docx_path: str):
    """Генерация юридически чистого DOCX документа для MS Word"""
    os.makedirs(os.path.dirname(out_docx_path), exist_ok=True)
    doc = docx.Document()

    # Поля документа
    for section in doc.sections:
        section.top_margin = Inches(0.5)
        section.bottom_margin = Inches(0.5)
        section.left_margin = Inches(0.5)
        section.right_margin = Inches(0.5)

    # Заголовок
    title_p = doc.add_paragraph()
    title_p.alignment = WD_ALIGN_PARAGRAPH.CENTER
    title_run = title_p.add_run(f"ДОГОВОР-ЗАЯВКА НА ПЕРЕВОЗКУ ГРУЗА № {doc_number}")
    title_run.bold = True
    title_run.font.size = Pt(12)

    now_str = req.order.order_date if (req.order and req.order.order_date) else datetime.now().strftime("%d.%m.%Y")
    city_str = req.company.address.split(",")[0] if (req.company.address and "," in req.company.address) else "г. Москва"
    sub_p = doc.add_paragraph()
    sub_p.add_run(f"{city_str}\t\t\t\t\t\t\t\t\t«{now_str}»")

    # Таблица условий
    table = doc.add_table(rows=7, cols=2)
    table.alignment = WD_TABLE_ALIGNMENT.CENTER
    table.style = 'Table Grid'

    rows_data = [
        ("1. Заказчик (Экспедитор)", f"{req.company.name}\nИНН: {req.company.inn} ОГРН: {req.company.ogrn}\nАдрес: {req.company.address}\nТел: {req.company.phone} Email: {req.company.email}"),
        ("2. Перевозчик (Водитель)", f"{req.driver.full_name}\nПаспорт: {req.driver.passport_series} {req.driver.passport_number}\nВУ: {req.driver.license_number or '—'}\nТел: {req.driver.phone or '—'}"),
        ("3. Транспортное средство", (f"Тягач: {req.tractor.make_model or ''} {req.tractor.plate_number or ''}" if req.tractor else "Согласно заявке") + (f"\nПолуприцеп: {req.trailer.make_model or ''} {req.trailer.plate_number or ''}" if req.trailer else "")),
        ("4. Маршрут перевозки", f"Погрузка: {req.order.route_from if req.order else '—'}\nВыгрузка: {req.order.route_to if req.order else '—'}"),
        ("5. Груз и условия", f"{req.order.cargo_name if req.order else 'ТНП'}, вес: {req.order.weight_ton if req.order else 20} т, объём: {req.order.volume_m3 if req.order else 86} м³"),
        ("6. Ставка и оплата", f"{req.order.rate_rub if req.order else 0:,.0f} руб. ({req.order.rate_type if req.order else 'без НДС'})\n{req.order.payment_terms if req.order else 'в течение 5 банковских дней'}"),
        ("7. Особые условия", "Сверхнормативный простой: 2 000 руб./сутки. Срыв погрузки: 10% от суммы фрахта."),
    ]

    for idx, (label, val) in enumerate(rows_data):
        row = table.rows[idx]
        row.cells[0].width = Inches(2.2)
        row.cells[1].width = Inches(5.0)
        p0 = row.cells[0].paragraphs[0]
        r0 = p0.add_run(label)
        r0.bold = True
        r0.font.size = Pt(9)
        p1 = row.cells[1].paragraphs[0]
        r1 = p1.add_run(val)
        r1.font.size = Pt(9)

    doc.add_paragraph()

    # Подписи
    sign_table = doc.add_table(rows=1, cols=2)
    sign_table.alignment = WD_TABLE_ALIGNMENT.CENTER
    c_left = sign_table.rows[0].cells[0]
    c_right = sign_table.rows[0].cells[1]

    p_left = c_left.paragraphs[0]
    p_left.add_run(f"ЗАКАЗЧИК:\n{req.company.name}\nРуководитель: {req.company.director_name or 'Иванов И.И.'}\nМ.П. ___________________")
    
    # Вставка печати в DOCX если есть
    if req.has_stamp and req.stamp_path and os.path.exists(req.stamp_path):
        try:
            c_left.add_paragraph().add_run().add_picture(req.stamp_path, width=Inches(1.2))
        except Exception as e:
            print(f"DOCX stamp insert error: {e}")

    p_right = c_right.paragraphs[0]
    p_right.add_run(f"ПЕРЕВОЗЧИК:\n{req.driver.full_name}\nВодитель: {req.driver.full_name}\nПодпись: ___________________")

    doc.save(out_docx_path)
    return os.path.getsize(out_docx_path)


@app.post("/generate/contract", response_model=GenerateContractResponse)
def handle_generate_contract(req: GenerateContractRequest):
    """Эндпоинт генерации документа для вызова из Go бэкенда"""
    # Номер документа
    order_num = req.order.order_number if (req.order and req.order.order_number) else f"ДЗ-{datetime.now().strftime('%Y%m%d%H%M')}"
    if not order_num.startswith("ДЗ-") and not order_num.startswith("DL-"):
        doc_number = f"ДЗ-{order_num}"
    else:
        doc_number = order_num

    # Директория сохранения (storage/documents)
    base_dir = os.path.join(os.getcwd(), "storage", "documents")
    os.makedirs(base_dir, exist_ok=True)

    safe_num = "".join(c for c in doc_number if c.isalnum() or c in ("-", "_")).strip()
    pdf_filename = f"{req.doc_type}_{safe_num}.pdf"
    docx_filename = f"{req.doc_type}_{safe_num}.docx"

    pdf_full_path = os.path.join(base_dir, pdf_filename)
    docx_full_path = os.path.join(base_dir, docx_filename)

    try:
        pdf_size = generate_pdf(req, doc_number, pdf_full_path)
    except Exception as e:
        print(f"PDF generation error: {e}")
        raise HTTPException(status_code=500, detail=f"PDF generation error: {str(e)}")

    try:
        docx_size = generate_docx(req, doc_number, docx_full_path)
    except Exception as e:
        print(f"DOCX generation error: {e}")
        docx_size = 0

    return GenerateContractResponse(
        success=True,
        doc_type=req.doc_type,
        doc_number=doc_number,
        pdf_path=pdf_full_path,
        docx_path=docx_full_path,
        pdf_size=pdf_size,
        docx_size=docx_size,
    )


@app.get("/health")
def health_check():
    return {"status": "ok", "service": "doc_generator", "version": "1.0.0"}


if __name__ == "__main__":
    import argparse
    parser = argparse.ArgumentParser(description="DocLogista Document Generator")
    parser.add_argument("--cli", action="store_true", help="Run in CLI mode instead of HTTP server")
    parser.add_argument("--input", type=str, help="Path to input JSON request file")
    parser.add_argument("--output", type=str, help="Path to output JSON response file")
    parser.add_argument("--port", type=int, default=8081, help="Port for HTTP server mode")
    args = parser.parse_args()

    if args.cli and args.input:
        with open(args.input, "r", encoding="utf-8") as f:
            data = json.load(f)
        req = GenerateContractRequest(**data)
        resp = handle_generate_contract(req)
        out_dict = resp.model_dump() if hasattr(resp, "model_dump") else resp.dict()
        if args.output:
            with open(args.output, "w", encoding="utf-8") as f:
                json.dump(out_dict, f, ensure_ascii=False, indent=2)
        print(json.dumps(out_dict, ensure_ascii=False))
        sys.exit(0)

    port = int(os.environ.get("DOC_GENERATOR_PORT", args.port))
    print(f"Starting Document Generator Service on port {port}...")
    uvicorn.run(app, host="127.0.0.1", port=port, log_level="info")

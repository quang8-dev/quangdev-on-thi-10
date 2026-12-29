#!/usr/bin/env python3
"""Sinh hướng dẫn chi tiết QuangDev Ôn Thi 10 từ nguồn chung.

- Gộp data/guide-parts/part*.json -> data/guide.json (nguồn duy nhất cho
  Windows go:embed + Android assets).
- Sinh docs/Huong-dan-QuangDevOnThi10-chi-tiet.md
- Vẽ hình minh hoạ mô phỏng giao diện docs/images/*.png
- Sinh PDF docs/Huong-dan-QuangDevOnThi10-chi-tiet.pdf (PIL)
Kiểm tra: không lộ mật khẩu quản trị thật / API key trong nội dung.
"""
import glob
import json
import os
import re
import sys
import textwrap

ROOT = os.path.join(os.path.dirname(__file__), "..")
VERSION = "0.9.0"

parts = sorted(glob.glob(os.path.join(ROOT, "data/guide-parts/part*.json")))
sections = []
for p in parts:
    with open(p, encoding="utf-8") as f:
        sections.extend(json.load(f))

ids = [s["id"] for s in sections]
assert len(ids) == len(set(ids)), "trùng id mục hướng dẫn"
for s in sections:
    for k in ("id", "group", "title", "icon", "keywords", "body"):
        assert s.get(k), f"mục {s.get('id')} thiếu {k}"
    assert len(s["body"].split()) >= 250, f"mục {s['id']} quá ngắn"

blob = json.dumps(sections, ensure_ascii=False)
assert "QuangDev-Dev-2026" not in blob, "lộ mật khẩu quản trị thật"
assert not re.search(r"AQ\.Ab|AIza[0-9A-Za-z_-]{10,}", blob), "lộ API key"

doc = {"version": VERSION,
       "title": "Hướng dẫn sử dụng QuangDev Ôn Thi 10",
       "sections": sections}
with open(os.path.join(ROOT, "data/guide.json"), "w", encoding="utf-8") as f:
    json.dump(doc, f, ensure_ascii=False, indent=1)

# ---- Markdown ----
md = [f"# {doc['title']}\n",
      f"Phiên bản hướng dẫn: {VERSION} · QuangDev Ôn Thi 10 — ôn thi vào lớp 10: Toán, Ngữ văn, Tiếng Anh.\n",
      "## Mục lục\n"]
group = ""
for i, s in enumerate(sections, 1):
    if s["group"] != group:
        group = s["group"]
        md.append(f"\n**{group}**\n")
    md.append(f"{i}. {s['icon']} {s['title']}")
md.append("\n## Hình minh hoạ mô phỏng giao diện\n")
for name, cap in [("01-trang-chu", "Trang chủ và hồ sơ học sinh"),
                  ("02-luyen-tap", "Luyện theo chuyên đề, chấm ngay"),
                  ("03-thi-thu", "Thi thử bấm giờ"),
                  ("04-flashcard", "Flashcard học thuộc"),
                  ("05-phong-thi", "Phòng thi trực tuyến"),
                  ("06-huong-dan", "Mục Hướng dẫn trong app")]:
    md.append(f"![{cap}](images/{name}.png)\n\n*{cap}*\n")
for i, s in enumerate(sections, 1):
    md.append(f"\n---\n\n# {i}. {s['icon']} {s['title']}\n")
    md.append(s["body"].strip() + "\n")
md_text = "\n".join(md)
os.makedirs(os.path.join(ROOT, "docs/images"), exist_ok=True)
with open(os.path.join(ROOT, "docs/Huong-dan-QuangDevOnThi10-chi-tiet.md"),
          "w", encoding="utf-8") as f:
    f.write(md_text)

# ---- Hình minh hoạ mô phỏng giao diện ----
from PIL import Image, ImageDraw, ImageFont

FB = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf"
FR = "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
NAVY, NAVY2, SKY, INK, MUT, GOLD = (11, 31, 75), (20, 48, 110), (232, 238, 252), (22, 33, 60), (91, 107, 140), (245, 179, 1)


def mock(fname, title, sub, rows, footer):
    W, H = 900, 620
    img = Image.new("RGB", (W, H), (238, 242, 248))
    d = ImageDraw.Draw(img)
    d.rounded_rectangle([30, 30, W - 30, H - 30], 24, fill=(255, 255, 255), outline=(215, 224, 242), width=3)
    d.rounded_rectangle([30, 30, W - 30, 150], 24, fill=NAVY)
    d.rectangle([30, 120, W - 30, 150], fill=NAVY)
    d.text((60, 52), title, font=ImageFont.truetype(FB, 34), fill=(255, 255, 255))
    d.text((60, 102), sub, font=ImageFont.truetype(FR, 22), fill=(191, 209, 235))
    y = 180
    for label, kind in rows:
        fill = NAVY if kind == "primary" else SKY
        color = (255, 255, 255) if kind == "primary" else NAVY
        if kind == "card":
            d.rounded_rectangle([60, y, W - 60, y + 64], 14, fill=(255, 255, 255), outline=(215, 224, 242), width=2)
            d.text((84, y + 18), label, font=ImageFont.truetype(FR, 24), fill=INK)
        else:
            d.rounded_rectangle([60, y, W - 60, y + 58], 14, fill=fill)
            d.text((84, y + 15), label, font=ImageFont.truetype(FB, 24), fill=color)
        y += 76
    d.text((60, H - 78), footer, font=ImageFont.truetype(FR, 20), fill=MUT)
    img.save(os.path.join(ROOT, "docs/images", fname + ".png"))


mock("01-trang-chu", "QuangDev Ôn Thi 10", "Trang chủ • chọn hồ sơ học sinh",
     [("Xin chào Minh Anh! Đã làm 12 bài • TB 7,5/10", "card"),
      ("Luyện theo chuyên đề", "primary"), ("Test nhanh 15 phút", "ghost"),
      ("Ôn câu sai đến hạn hôm nay (5 câu)", "ghost")],
     "Kế hoạch ôn hôm nay hiện ngay dưới hồ sơ học sinh.")
mock("02-luyen-tap", "Luyện tập", "Toán • Phương trình bậc hai • Vận dụng",
     [("Câu 3/10 — Giải phương trình x² − 5x + 6 = 0", "card"),
      ("A. x = 2 hoặc x = 3", "primary"), ("B. x = −2 hoặc x = −3", "ghost"),
      ("Đúng! Lời giải: phân tích (x−2)(x−3)=0…", "card")],
     "Chấm ngay từng câu kèm giải thích, câu sai vào sổ tay.")
mock("03-thi-thu", "Thi thử", "Toán • 40 câu • còn 01:47:32",
     [("Câu 12 • đã làm 11 • đánh dấu 2 câu khó", "card"),
      ("1 2 3 4 5 6 7 8 9 10 11 12 …", "ghost"),
      ("Nộp bài", "primary")],
     "Bấm giờ đúng thời gian thật, nộp xong xem lời giải.")
mock("04-flashcard", "Flashcard", "Từ vựng Tiếng Anh • chủ đề Môi trường",
     [("environment  /ɪnˈvaɪrənmənt/", "card"),
      ("Bấm để lật thẻ xem nghĩa", "ghost"),
      ("✓ Đã thuộc", "primary"), ("↻ Chưa thuộc, ôn lại sau", "ghost")],
     "Ôn ngắt quãng 1 / 3 / 7 ngày cho đến khi thuộc hẳn.")
mock("05-phong-thi", "Phòng thi trực tuyến", "Mã phòng: K7QX2P • 24 học sinh đã vào",
     [("Quét QR hoặc nhập mã phòng để vào", "card"),
      ("Bắt đầu đồng loạt", "primary"),
      ("Bảng xếp hạng trực tiếp: 1. Minh Anh 90đ…", "card")],
     "Học sinh vào bằng điện thoại cùng Wi-Fi, không cần cài app.")
mock("06-huong-dan", "Hướng dẫn sử dụng", "Tìm kiếm không dấu: phong thi, ma lop…",
     [("🔎 Tìm trong hướng dẫn…", "card"),
      ("1. Cài đặt trên Windows  ✓ đã đọc", "ghost"),
      ("12. Phòng thi trực tuyến", "primary"),
      ("🖨 In / xuất PDF toàn bộ hướng dẫn", "ghost")],
     "Nút ❓ Trợ giúp mở đúng mục của màn hình đang xem.")

# ---- PDF ----
W, H, M = 1240, 1754, 90
f_title = ImageFont.truetype(FB, 46)
f_head = ImageFont.truetype(FB, 36)
f_sub = ImageFont.truetype(FB, 30)
f_body = ImageFont.truetype(FR, 24)

lines = []  # (kind, text)
for raw in md_text.split("\n"):
    t = raw.strip()
    if t.startswith("!["):
        continue
    t = t.replace("**", "").replace("`", "")
    if t.startswith("# "):
        lines.append(("head", t[2:]))
    elif t.startswith("## "):
        lines.append(("sub", t[3:]))
    elif t.startswith("### "):
        lines.append(("sub", t[4:]))
    elif t == "---":
        lines.append(("rule", ""))
    elif t:
        for part in textwrap.wrap(t, 80):
            lines.append(("body", part))
    else:
        lines.append(("blank", ""))

pages = []


def new_page():
    img = Image.new("RGB", (W, H), "white")
    d = ImageDraw.Draw(img)
    d.rectangle([0, 0, W, 72], fill=NAVY)
    d.text((M, 16), "QuangDev Ôn Thi 10 — Hướng dẫn chi tiết",
           font=ImageFont.truetype(FB, 30), fill=(255, 215, 94))
    d.text((W - M - 60, H - 60), str(len(pages) + 1),
           font=ImageFont.truetype(FR, 24), fill=MUT)
    pages.append(img)
    return img, d, 112


# Trang bìa + hình minh hoạ
img, d, y = new_page()
d.text((M, 220), "HƯỚNG DẪN SỬ DỤNG", font=f_title, fill=NAVY)
d.text((M, 290), "QuangDev Ôn Thi 10", font=f_title, fill=NAVY2)
d.text((M, 370), f"Phiên bản {VERSION} • Toán • Ngữ văn • Tiếng Anh",
       font=f_sub, fill=MUT)
d.text((M, 430), f"{len(sections)} mục hướng dẫn từng bước,",
       font=f_body, fill=INK)
d.text((M, 472), "người mới dùng lần đầu cũng làm được.",
       font=f_body, fill=INK)
cover = Image.open(os.path.join(ROOT, "docs/images/01-trang-chu.png"))
cover = cover.resize((W - 2 * M, int((W - 2 * M) * cover.height / cover.width)))
img.paste(cover, (M, 560))

for name, cap in [("02-luyen-tap", "Luyện theo chuyên đề, chấm ngay"),
                  ("03-thi-thu", "Thi thử bấm giờ"),
                  ("04-flashcard", "Flashcard học thuộc"),
                  ("05-phong-thi", "Phòng thi trực tuyến"),
                  ("06-huong-dan", "Mục Hướng dẫn trong app")]:
    img, d, y = new_page()
    d.text((M, y), "Hình minh hoạ mô phỏng giao diện", font=f_head, fill=NAVY)
    pic = Image.open(os.path.join(ROOT, "docs/images", name + ".png"))
    pic = pic.resize((W - 2 * M, int((W - 2 * M) * pic.height / pic.width)))
    img.paste(pic, (M, y + 90))
    d.text((M, y + 120 + pic.height), cap, font=f_sub, fill=NAVY2)

img, d, y = new_page()
for kind, text in lines:
    font, dy, color = {
        "head": (f_head, 56, NAVY), "sub": (f_sub, 48, NAVY2),
        "body": (f_body, 36, (30, 30, 30)),
    }.get(kind, (f_body, 24, INK))
    if kind == "blank":
        y += 20
        continue
    if kind == "rule":
        if y > H - M - 60:
            img, d, y = new_page()
        d.line([M, y + 10, W - M, y + 10], fill=(215, 224, 242), width=3)
        y += 34
        continue
    if y + dy > H - M:
        img, d, y = new_page()
    d.text((M, y), text, font=font, fill=color)
    y += dy

out = os.path.join(ROOT, "docs/Huong-dan-QuangDevOnThi10-chi-tiet.pdf")
# PDF nhe: moi trang nen JPEG (DCTDecode) thay vi anh tho cua PIL
import io
objs = []
def obj(body):
    objs.append(body if isinstance(body, bytes) else body.encode())
    return len(objs)
page_ids = []
for pg in pages:
    pg = pg.resize((800, int(800 * pg.height / pg.width)))
    buf = io.BytesIO()
    pg.save(buf, "JPEG", quality=66)
    jpg = buf.getvalue()
    img_id = obj(b"<< /Type /XObject /Subtype /Image /Width %d /Height %d "
                 b"/ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /DCTDecode "
                 b"/Length %d >>\nstream\n" % (pg.width, pg.height, len(jpg)) + jpg + b"\nendstream")
    content = ("q %d 0 0 %d 0 0 cm /Im Do Q" % (pg.width // 2, pg.height // 2)).encode()
    cont_id = obj(b"<< /Length %d >>\nstream\n" % len(content) + content + b"\nendstream")
    page_ids.append((img_id, cont_id, pg.width // 2, pg.height // 2))
pages_id_placeholder = len(objs) + len(page_ids) + 1
page_obj_ids = []
for img_id, cont_id, pw, ph in page_ids:
    page_obj_ids.append(obj(
        f"<< /Type /Page /Parent {pages_id_placeholder} 0 R /MediaBox [0 0 {pw} {ph}] "
        f"/Resources << /XObject << /Im {img_id} 0 R >> >> /Contents {cont_id} 0 R >>"))
kids = " ".join(f"{i} 0 R" for i in page_obj_ids)
pages_id = obj(f"<< /Type /Pages /Kids [{kids}] /Count {len(page_obj_ids)} >>")
assert pages_id == pages_id_placeholder
catalog_id = obj(f"<< /Type /Catalog /Pages {pages_id} 0 R >>")
with open(out, "wb") as f:
    f.write(b"%PDF-1.4\n")
    offsets = []
    for i, body in enumerate(objs, 1):
        offsets.append(f.tell())
        f.write(b"%d 0 obj\n" % i + body + b"\nendobj\n")
    xref = f.tell()
    f.write(b"xref\n0 %d\n0000000000 65535 f \n" % (len(objs) + 1))
    for off in offsets:
        f.write(b"%010d 00000 n \n" % off)
    f.write(b"trailer\n<< /Size %d /Root %d 0 R >>\nstartxref\n%d\n%%%%EOF\n"
            % (len(objs) + 1, catalog_id, xref))
words = sum(len(s["body"].split()) for s in sections)
print(f"sections={len(sections)} words={words} pdf_pages={len(pages)} -> {out}")

#!/usr/bin/env python3
"""Tạo PDF hướng dẫn ngắn từ Markdown bằng cách vẽ trang (PIL)."""
import textwrap
from PIL import Image, ImageDraw, ImageFont

SRC = "docs/Huong-dan-QuangDevOnThi10.md"
OUT = "dist/Huong-dan-QuangDevOnThi10.pdf"
W, H, M = 1240, 1754, 90
title = ImageFont.truetype("/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf", 44)
head = ImageFont.truetype("/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf", 34)
body = ImageFont.truetype("/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf", 27)

lines = []
for raw in open(SRC, encoding="utf-8"):
    raw = raw.rstrip().replace("**", "").replace("`", "")
    if raw.startswith("# "):
        lines.append(("title", raw[2:]))
    elif raw.startswith("## "):
        lines.append(("head", raw[3:]))
    elif raw.strip():
        for part in textwrap.wrap(raw, 72):
            lines.append(("body", part))
    else:
        lines.append(("blank", ""))

pages, img, draw, y = [], None, None, 0
def new_page():
    global img, draw, y
    img = Image.new("RGB", (W, H), "white")
    draw = ImageDraw.Draw(img)
    draw.rectangle([0, 0, W, 70], fill=(11, 30, 58))
    draw.text((M, 16), "QuangDev Ôn Thi 10", font=head, fill=(255, 215, 94))
    y = 110
    pages.append(img)

new_page()
for kind, text in lines:
    font, dy, color = (title, 64, (11, 30, 58)) if kind == "title" else \
        (head, 54, (29, 78, 216)) if kind == "head" else (body, 40, (30, 30, 30))
    if kind == "blank":
        y += 22
        continue
    if y + dy > H - M:
        new_page()
    draw.text((M, y), text, font=font, fill=color)
    y += dy

pages[0].save(OUT, save_all=True, append_images=pages[1:])
print(OUT, len(pages), "pages")

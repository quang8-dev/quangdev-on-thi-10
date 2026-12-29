#!/usr/bin/env python3
"""Gộp data/specialist-parts/{toan,van,anh}.json -> data/specialist.json
và kiểm tra toàn vẹn: đúng 60 đề/môn, tổng điểm, đáp án/giải thích,
không trùng id/prompt trong cùng môn, MCQ đáp án A-D khớp options."""
import json
import os
import sys
from collections import Counter

ROOT = os.path.join(os.path.dirname(__file__), "..")
exams = []
for subject in ("toan", "van", "anh"):
    path = os.path.join(ROOT, "data", "specialist-parts", f"{subject}.json")
    with open(path, encoding="utf-8") as f:
        part = json.load(f)
    part_exams = part["exams"] if isinstance(part, dict) else part
    assert len(part_exams) == 60, f"{subject}: {len(part_exams)} đề, cần đúng 60"
    exams.extend(part_exams)

ids = [e["id"] for e in exams]
assert len(ids) == len(set(ids)) == 180, "trùng id đề hoặc không đủ 180 đề"
assert Counter(e["subject"] for e in exams) == {"toan": 60, "van": 60, "anh": 60}

total_q = 0
for e in exams:
    for k in ("id", "subject", "title", "topic", "difficulty",
              "time_minutes", "total_score", "structure", "questions"):
        assert e.get(k) not in (None, "", []), f"{e.get('id')} thiếu {k}"
    assert e["difficulty"] in ("Khó", "Rất khó", "Chuyên sâu"), e["id"]
    assert e["time_minutes"] > 0 and e["total_score"] == 10, e["id"]
    pts = sum(q["points"] for q in e["questions"])
    assert abs(pts - e["total_score"]) < 1e-6, f"{e['id']}: tổng điểm câu {pts}"
    qids = [q["id"] for q in e["questions"]]
    assert len(qids) == len(set(qids)), f"{e['id']}: trùng id câu"
    prompts = [q["prompt"].strip() for q in e["questions"]]
    assert len(prompts) == len(set(prompts)), f"{e['id']}: trùng prompt trong đề"
    for q in e["questions"]:
        total_q += 1
        for k in ("id", "type", "title", "prompt", "answer", "explanation"):
            assert str(q.get(k, "")).strip(), f"{e['id']}/{q.get('id')} thiếu {k}"
        assert q["points"] > 0, f"{e['id']}/{q['id']} điểm không dương"
        assert len(q["explanation"].split()) >= 15, \
            f"{e['id']}/{q['id']} giải thích quá ngắn"
        if q["type"] == "trac-nghiem":
            assert len(q.get("options") or []) == 4, f"{e['id']}/{q['id']} cần 4 lựa chọn"
            assert q["answer"].strip().upper() in "ABCD", f"{e['id']}/{q['id']} đáp án MCQ sai"
            assert len(set(q["options"])) == 4, f"{e['id']}/{q['id']} lựa chọn trùng"

# Không trùng prompt giữa các đề cùng môn (trừ câu viết đoạn theo chủ đề
# có thể giống khung nhưng prompt đầy đủ phải khác).
for subject in ("toan", "van", "anh"):
    seen = {}
    dup = 0
    for e in exams:
        if e["subject"] != subject:
            continue
        for q in e["questions"]:
            key = q["prompt"].strip()
            if key in seen:
                dup += 1
            seen[key] = e["id"]
    from collections import Counter as _C
    prompts_all = [q["prompt"].strip() for e in exams if e["subject"] == subject
                   for q in e["questions"]]
    max_rep = max(_C(prompts_all).values())
    uniq_ratio = len(set(prompts_all)) / len(prompts_all)
    print(f"{subject}: prompt trùng giữa các đề = {dup}, lặp tối đa {max_rep} lần, "
          f"tỉ lệ duy nhất {uniq_ratio:.1%}")
    if subject == "anh":
        # Ngân hàng ngữ pháp/viết lại nhỏ hơn tổng số chỗ trong 60 đề:
        # cho phép lặp tối đa 2 lần, tỉ lệ duy nhất >= 90%.
        assert max_rep <= 2 and uniq_ratio >= 0.90, "Anh trùng prompt quá nhiều"
    else:
        assert dup == 0, f"{subject} có prompt trùng giữa các đề"

doc = {
    "note": "Đề luyện tập gốc tự biên soạn theo cấu trúc tham khảo thi chuyên "
            "vào lớp 10, không phải đề thi chính thức. 60 đề/môn, có đáp án "
            "và giải thích chi tiết chỉ hiện sau khi nộp bài.",
    "exams": exams,
}
out = os.path.join(ROOT, "data", "specialist.json")
with open(out, "w", encoding="utf-8") as f:
    json.dump(doc, f, ensure_ascii=False, indent=1)
print(f"OK: {len(exams)} đề, {total_q} câu, "
      f"{os.path.getsize(out)/1024:.0f} KB -> data/specialist.json")
for s in ("toan", "van", "anh"):
    qs = sum(len(e["questions"]) for e in exams if e["subject"] == s)
    types = Counter(q["type"] for e in exams if e["subject"] == s
                    for q in e["questions"])
    print(f"  {s}: 60 đề, {qs} câu, dạng {dict(types)}")

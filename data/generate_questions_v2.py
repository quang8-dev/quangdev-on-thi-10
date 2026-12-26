#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
Mở rộng ngân hàng câu hỏi QuangDev Ôn Thi 10 v0.2: 970 -> 1.930 câu.

- Giữ nguyên 970 câu cũ (TOAN-001..324, VAN-001..324, ANH-001..322) và ID cũ;
  ID mới tiếp nối số theo từng môn. Chạy lại script là idempotent: chỉ lấy
  phần gốc 970 câu làm nền rồi sinh lại phần mới theo seed cố định.
- Mọi câu hỏi/đoạn văn GỐC, tự biên soạn (mẫu tham số hoá + ngân hàng nội dung
  viết tay trong file này); không sao chép đề thi/tài liệu nguyên văn.
- Toán: đáp án do chương trình tính từ tham số (không gõ tay kết quả);
  đáp án nhiễu sinh từ lỗi thường gặp và được kiểm tra phân biệt.
- Schema mở rộng (field tuỳ chọn): passage, group_id, items[], rubric[].
  Dạng mới: dung-sai, ghep-noi, dien-khuyet, doc-hieu, thuc-te, viet-doan,
  viet-lai-cau, phat-am, trong-am, sap-xep (quy ước answer xem README.md).
- Chạy: python3 generate_questions_v2.py
  -> ghi questions.json, README.md (cùng thư mục) và đồng bộ bản sao sang
     ../android-app/app/src/main/assets/questions.json.
"""
import json, math, random, shutil
from collections import Counter, defaultdict
from fractions import Fraction
from itertools import combinations
from pathlib import Path

SEED = 20261228
rng = random.Random(SEED)
HERE = Path(__file__).resolve().parent
ANDROID_ASSETS = HERE.parent / "android-app" / "app" / "src" / "main" / "assets"
LEVELS = ["nhan-biet", "thong-hieu", "van-dung", "van-dung-cao"]
BASE_MAX = {"toan": 324, "van": 324, "anh": 322}   # số câu gốc v0.1 mỗi môn
PREFIX = {"toan": "TOAN", "van": "VAN", "anh": "ANH"}
ADD_PER_SUBJECT = 320

MATH_TOPICS = ["can-thuc", "ham-so", "he-phuong-trinh", "phuong-trinh-bac-hai-viete",
               "bat-dang-thuc", "duong-tron-goc", "tu-giac-noi-tiep",
               "hinh-khong-gian", "xac-suat-thong-ke-toan-thuc-te"]
VAN_TOPICS = ["doc-hieu", "tieng-viet", "nghi-luan-xa-hoi", "nghi-luan-van-hoc",
              "tac-pham-lop-9", "mo-ket-bai-tieu-chi-cham"]
ANH_TOPICS = ["thi-dong-tu", "dieu-kien-bi-dong", "menh-de-quan-he", "so-sanh",
              "gioi-tu-phrasal", "tu-vung-phat-am", "doc-hieu-viet-lai-cau"]

# ------------------------------------------------------------------ nền cũ
_all = json.loads((HERE / "questions.json").read_text(encoding="utf-8"))
BASE = [q for q in _all
        if int(q["id"].split("-")[1]) <= BASE_MAX[q["subject"]]]
assert len(BASE) == 970, f"Phần gốc phải là 970 câu, thấy {len(BASE)}"
TOPICS = json.loads((HERE / "topics.json").read_text(encoding="utf-8"))
TOPIC_SUBJECT = {t["id"]: t["subject"] for t in TOPICS}
TOPIC_NAME = {t["id"]: t["name"] for t in TOPICS}

NEW = []
_seen_q = {q["question"] for q in BASE}
_next_id = {s: BASE_MAX[s] + 1 for s in BASE_MAX}
_level_counter = Counter()          # luân phiên 4 mức độ cân bằng theo môn


def add(subject, topic, qtype, question, options, answer, explanation, **extra):
    """Thêm 1 câu mới; trả False nếu trùng nguyên văn câu hỏi đã có."""
    if question in _seen_q:
        return False
    _seen_q.add(question)
    q = {"id": f"{PREFIX[subject]}-{_next_id[subject]:03d}",
         "subject": subject, "topic": topic,
         "level": LEVELS[_level_counter[subject] % 4],
         "type": qtype, "question": question,
         "options": options, "answer": answer, "explanation": explanation}
    q.update(extra)
    _next_id[subject] += 1
    _level_counter[subject] += 1
    NEW.append(q)
    return True


def fill(subject, topic_cycle, qtype, count, gen):
    """Lấy `count` câu từ generator gen(i, topic) -> dict kwargs cho add()."""
    got, i = 0, 0
    while got < count:
        topic = topic_cycle[i % len(topic_cycle)] if topic_cycle else None
        try:
            kw = gen(i, topic)
        except AssertionError:
            kw = None          # tổ hợp tham số cho lựa chọn trùng -> bỏ qua
        i += 1
        assert i < count * 60 + 500, f"Generator cạn biến thể: {subject}/{qtype}"
        if kw is None:
            continue
        if add(subject, kw.pop("topic", topic), qtype, **kw):
            got += 1


_mcq_counter = [0]


def mcq(correct, distractors):
    """Trộn 4 lựa chọn phân biệt; vị trí đáp án đúng luân phiên A-D cho cân bằng."""
    wrong = [str(d) for d in distractors]
    assert len({str(correct), *wrong}) == 4, f"Lựa chọn trùng nhau: {correct}, {wrong}"
    rng.shuffle(wrong)
    pos = _mcq_counter[0] % 4
    _mcq_counter[0] += 1
    opts = wrong[:pos] + [str(correct)] + wrong[pos:]
    return opts, "ABCD"[pos]


def num_distractors(v, *cands):
    out = []
    for c in list(cands) + [v + 1, v - 1, v + 2, -v, v + 10]:
        if c != v and c not in out:
            out.append(c)
        if len(out) == 3:
            return out
    raise AssertionError("không đủ đáp án nhiễu")


def dec_alt(fr):
    """'|số thập phân' nếu phân số có biểu diễn thập phân hữu hạn, ngược lại ''."""
    fr = Fraction(fr)
    d = fr.denominator
    for p in (2, 5):
        while d % p == 0:
            d //= p
    if d != 1:
        return ""
    text = f"{fr.numerator / fr.denominator:.10f}".rstrip("0").rstrip(".")
    return "|" + text.replace(".", ",")


def frac_str(fr):
    fr = Fraction(fr)
    return str(fr.numerator) if fr.denominator == 1 else f"{fr.numerator}/{fr.denominator}"


def shuffled_pairs(pairs):
    """pairs=[(trái, phải đúng)] -> items, options đã trộn, answer hoán vị."""
    items = [p[0] for p in pairs]
    rights = [p[1] for p in pairs]
    assert len(set(items)) == len(items) and len(set(rights)) == len(rights), pairs
    order = list(range(len(pairs)))
    rng.shuffle(order)
    if order == list(range(len(pairs))):      # tránh để nguyên thứ tự đúng
        order = order[1:] + order[:1]
    options = [rights[j] for j in order]
    answer = ",".join(str(options.index(r)) for r in rights)
    return items, options, answer


def shuffled_order(parts):
    """parts theo thứ tự đúng -> options đã trộn, answer = chỉ số thứ tự đúng."""
    assert len(set(parts)) == len(parts), parts
    order = list(range(len(parts)))
    rng.shuffle(order)
    if order == list(range(len(parts))):      # tránh để nguyên thứ tự đúng
        order = order[1:] + order[:1]
    options = [parts[j] for j in order]
    answer = ",".join(str(options.index(p)) for p in parts)
    return options, answer


def true_false(statements):
    """statements=[(ý, đúng?, giải thích)] -> items, answer D/S, explanation."""
    idx = list(range(len(statements)))
    rng.shuffle(idx)
    items = [statements[j][0] for j in idx]
    answer = "".join("D" if statements[j][1] else "S" for j in idx)
    expl = " ".join(f"Ý {k+1} {'đúng' if statements[j][1] else 'sai'}: {statements[j][2]}"
                    for k, j in enumerate(idx))
    return items, answer, expl


NAMES = ["An", "Bình", "Chi", "Dũng", "Hà", "Hùng", "Lan", "Linh", "Mai", "Nam",
         "Ngọc", "Phúc", "Quân", "Sơn", "Thảo", "Trang", "Tuấn", "Vy", "Yến", "Đạt"]

# ================================================================== TOÁN
# Mọi đáp án dưới đây đều tính từ tham số bằng chương trình.

def math_mcq(i, topic):
    k = i // 9                      # vòng lặp của mẫu
    if topic == "can-thuc":
        a, m = 2 + k % 7, [2, 3, 5, 6, 7][k % 5]
        n = a * a * m
        opts, ans = mcq(f"{a}√{m}", [f"{a*a}√{m}", f"{m}√{a}", f"{a}√{a*m}"])
        return dict(question=f"Kết quả rút gọn của √{n} là số nào sau đây?",
                    options=opts, answer=ans,
                    explanation=f"√{n} = √({a*a}·{m}) = {a}√{m}.")
    if topic == "ham-so":
        a, b, x = 2 + k % 5, k % 7 - 3, 2 + k % 6
        if k % 2:
            a = -a
        v = a * x + b
        opts, ans = mcq(v, num_distractors(v, a * x - b, a + x + b))
        return dict(question=f"Cho hàm số y = {a}x {'+' if b >= 0 else '−'} {abs(b)}. "
                             f"Giá trị của hàm số tại x = {x} bằng bao nhiêu?",
                    options=opts, answer=ans,
                    explanation=f"Thay x = {x}: y = {a}·{x} {'+' if b >= 0 else '−'} {abs(b)} = {v}.")
    if topic == "he-phuong-trinh":
        x, y = 3 + k % 8, 2 + (k * 3) % 7
        s, d = x + y, x - y
        opts, ans = mcq(f"x = {x}, y = {y}",
                        [f"x = {y}, y = {x}", f"x = {x+1}, y = {y-1}", f"x = {x-1}, y = {y+1}"])
        return dict(question=f"Nghiệm của hệ phương trình x + y = {s} và x − y = {d} là cặp số nào?",
                    options=opts, answer=ans,
                    explanation=f"Cộng hai phương trình: 2x = {s+d} nên x = {x}; thay vào x + y = {s} được y = {y}.")
    if topic == "phuong-trinh-bac-hai-viete":
        r1, r2 = 1 + k % 6, 2 + (k * 2) % 7
        s, p = r1 + r2, r1 * r2
        v = s * s - 2 * p
        opts, ans = mcq(v, num_distractors(v, s * s + 2 * p, s * s - p))
        return dict(question=f"Phương trình x² − {s}x + {p} = 0 có hai nghiệm x₁, x₂. "
                             f"Giá trị của x₁² + x₂² bằng bao nhiêu?",
                    options=opts, answer=ans,
                    explanation=f"Theo Viète: x₁+x₂ = {s}, x₁x₂ = {p}. "
                                f"x₁²+x₂² = (x₁+x₂)² − 2x₁x₂ = {s*s} − {2*p} = {v}.")
    if topic == "bat-dang-thuc":
        a, c = 1 + k % 6, 2 + (k * 3) % 9
        if k % 2:
            a = -a
        b = -2 * a
        opts, ans = mcq(c, num_distractors(c, c + a * a, 0))
        sign = "+" if b >= 0 else "−"
        return dict(question=f"Giá trị nhỏ nhất của biểu thức x² {sign} {abs(b)}x + {a*a+c} bằng bao nhiêu?",
                    options=opts, answer=ans,
                    explanation=f"x² {sign} {abs(b)}x + {a*a+c} = (x {'−' if a >= 0 else '+'} {abs(a)})² + {c} ≥ {c}, "
                                f"dấu bằng khi x = {a}.")
    if topic == "duong-tron-goc":
        central = 40 + 10 * (k % 12)
        v = central // 2
        opts, ans = mcq(f"{v}°", [f"{central}°", f"{180-central}°", f"{90-v}°"])
        return dict(question=f"Góc ở tâm chắn cung AB của một đường tròn bằng {central}°. "
                             f"Góc nội tiếp cùng chắn cung AB (đỉnh nằm trên cung lớn) bằng bao nhiêu?",
                    options=opts, answer=ans,
                    explanation=f"Góc nội tiếp bằng nửa góc ở tâm cùng chắn một cung: {central}° : 2 = {v}°.")
    if topic == "tu-giac-noi-tiep":
        a = 55 + 5 * (k % 16)
        v = 180 - a
        opts, ans = mcq(f"{v}°", [f"{a}°", f"{90-a//2}°" if a < 180 else "30°", f"{v-20}°"])
        return dict(question=f"Tứ giác ABCD nội tiếp đường tròn có góc A bằng {a}°. Số đo góc C bằng bao nhiêu?",
                    options=opts, answer=ans,
                    explanation=f"Hai góc đối của tứ giác nội tiếp bù nhau: C = 180° − {a}° = {v}°.")
    if topic == "hinh-khong-gian":
        r, h = 2 + k % 6, 3 + (k * 2) % 8
        v = r * r * h
        opts, ans = mcq(f"{v}π", [f"{2*r*h}π", f"{r*h}π", f"{v//3 if v % 3 == 0 else v+3}π"])
        return dict(question=f"Hình trụ có bán kính đáy r = {r} cm và chiều cao h = {h} cm. "
                             f"Thể tích của hình trụ bằng bao nhiêu?",
                    options=opts, answer=ans,
                    explanation=f"V = πr²h = π·{r}²·{h} = {v}π (cm³).")
    # xac-suat-thong-ke-toan-thuc-te
    red, total = 2 + k % 7, 10 + 2 * (k % 6)
    fr = Fraction(red, total)
    wrong = [Fraction(red, total - red), Fraction(total - red, total), Fraction(red + 1, total)]
    opts, ans = mcq(frac_str(fr), [frac_str(w) for w in wrong])
    return dict(question=f"Một hộp có {total} viên bi giống hệt nhau, trong đó có {red} viên bi đỏ, "
                         f"còn lại là bi xanh. Lấy ngẫu nhiên 1 viên, xác suất lấy được bi đỏ là bao nhiêu?",
                options=opts, answer=ans,
                explanation=f"P = số bi đỏ / tổng số bi = {red}/{total} = {frac_str(fr)}.")


def math_fill(i, topic):
    k = i // 9
    if topic == "can-thuc":
        a, m = 3 + k % 6, [2, 3, 5][k % 3]
        return dict(question=f"Điền số thích hợp vào chỗ trống: √{a*a*m} = ____·√{m}.",
                    options=[], answer=str(a),
                    explanation=f"√{a*a*m} = √({a*a}·{m}) = {a}√{m}.")
    if topic == "ham-so":
        a, b = 2 + k % 6, 1 + k % 9
        return dict(question=f"Đồ thị hàm số y = {a}x + {b} cắt trục tung tại điểm có tung độ bằng ____.",
                    options=[], answer=str(b),
                    explanation=f"Cho x = 0 thì y = {b}; đó là tung độ gốc.")
    if topic == "he-phuong-trinh":
        x, y = 4 + k % 7, 1 + (k * 2) % 6
        return dict(question=f"Hệ x + y = {x+y}, x − y = {x-y} có nghiệm x = ____ (chỉ điền giá trị của x).",
                    options=[], answer=str(x),
                    explanation=f"Cộng hai phương trình được 2x = {2*x} nên x = {x} (y = {y}).")
    if topic == "phuong-trinh-bac-hai-viete":
        r1, r2 = 2 + k % 5, 3 + (k * 3) % 6
        return dict(question=f"Tổng hai nghiệm của phương trình x² − {r1+r2}x + {r1*r2} = 0 bằng ____.",
                    options=[], answer=str(r1 + r2),
                    explanation=f"Theo Viète, tổng hai nghiệm = {r1+r2} (hai nghiệm là {r1} và {r2}).")
    if topic == "bat-dang-thuc":
        a, c = 2 + k % 6, 1 + k % 8
        return dict(question=f"Biểu thức (x − {a})² + {c} đạt giá trị nhỏ nhất bằng ____.",
                    options=[], answer=str(c),
                    explanation=f"(x − {a})² ≥ 0 nên biểu thức ≥ {c}, dấu bằng khi x = {a}.")
    if topic == "duong-tron-goc":
        arc = 60 + 10 * (k % 10)
        return dict(question=f"Góc nội tiếp chắn cung có số đo {arc}° thì có số đo bằng ____ độ.",
                    options=[], answer=str(arc // 2),
                    explanation=f"Góc nội tiếp bằng nửa số đo cung bị chắn: {arc}° : 2 = {arc//2}°.")
    if topic == "tu-giac-noi-tiep":
        a = 60 + 5 * (k % 14)
        return dict(question=f"Tứ giác nội tiếp có một góc bằng {a}° thì góc đối diện với nó bằng ____ độ.",
                    options=[], answer=str(180 - a),
                    explanation=f"Hai góc đối bù nhau: 180° − {a}° = {180-a}°.")
    if topic == "hinh-khong-gian":
        a = 2 + k % 7
        return dict(question=f"Hình lập phương cạnh {a} cm có thể tích bằng ____ cm³.",
                    options=[], answer=str(a ** 3),
                    explanation=f"V = a³ = {a}³ = {a**3} cm³.")
    vals = [3 + k % 5, 5 + k % 4, 7 + (k * 2) % 6, 9 + k % 3]
    mean = Fraction(sum(vals), 4)
    return dict(question=f"Điểm kiểm tra của một bạn qua 4 lần là {', '.join(map(str, vals))}. "
                         f"Điểm trung bình của bạn đó bằng ____.",
                options=[], answer=frac_str(mean) + dec_alt(mean),
                explanation=f"Trung bình = ({' + '.join(map(str, vals))}) : 4 = {sum(vals)} : 4 = {frac_str(mean)}.")


def math_true_false(i, topic):
    k = i // 9
    if topic == "can-thuc":
        a, b = 3 + k % 8, 2 + (k * 3) % 7
        st = [(f"√({a}²) = {a}", True, f"√({a}²) = |{a}| = {a}."),
              (f"√({a}²) = −{a}", False, "Căn bậc hai số học luôn không âm."),
              (f"(√{b})² = {b}", True, f"Bình phương của √{b} bằng {b}."),
              (f"√{a} + √{b} = √{a+b}", False,
               f"Bình phương vế trái là {a+b} + 2√{a*b} ≠ {a+b}.")]
        ctx = f"Xét các nhận định về căn thức với các số {a} và {b}"
    elif topic == "ham-so":
        a, b = 2 + k % 5, 1 + k % 8
        st = [(f"Đồ thị y = {a}x + {b} cắt trục tung tại điểm (0; {b})", True,
               "Cho x = 0 thì y = b."),
              (f"Hàm số y = {a}x + {b} đồng biến trên R", True, f"Hệ số góc {a} > 0."),
              (f"Hàm số y = −{a}x + {b} đồng biến trên R", False,
               f"Hệ số góc −{a} < 0 nên hàm số nghịch biến."),
              (f"Đường thẳng y = {a}x + {b} song song với y = {a}x − {b}", True,
               "Cùng hệ số góc, tung độ gốc khác nhau.")]
        ctx = f"Xét các nhận định về hàm số bậc nhất với a = {a}, b = {b}"
    elif topic == "he-phuong-trinh":
        x, y = 2 + k % 7, 3 + (k * 2) % 6
        st = [(f"Cặp ({x}; {y}) là nghiệm của hệ x + y = {x+y}, x − y = {x-y}", True,
               f"{x}+{y} = {x+y} và {x}−{y} = {x-y}."),
              (f"Cặp ({y}; {x}) là nghiệm của hệ x + y = {x+y}, x − y = {x-y}", x == y,
               f"Thay vào phương trình thứ hai: {y}−{x} = {y-x}, cần bằng {x-y}."),
              ("Hệ hai phương trình bậc nhất hai ẩn luôn có đúng một nghiệm", False,
               "Hệ có thể vô nghiệm hoặc vô số nghiệm."),
              (f"Phương trình {x}x + {y}y = {x*x+y*y} nhận cặp ({x}; {y}) làm nghiệm", True,
               f"{x}·{x} + {y}·{y} = {x*x+y*y}.")]
        ctx = f"Xét các nhận định về hệ phương trình gắn với cặp số ({x}; {y})"
    elif topic == "phuong-trinh-bac-hai-viete":
        r1, r2 = 1 + k % 6, 2 + (k * 3) % 7
        s, p = r1 + r2, r1 * r2
        st = [(f"Phương trình x² − {s}x + {p} = 0 có hai nghiệm {r1} và {r2}", True,
               f"Tổng = {s}, tích = {p}."),
              (f"Tổng hai nghiệm của x² − {s}x + {p} = 0 bằng −{s}", False,
               f"Tổng = −b/a = {s}, không phải −{s}."),
              (f"Tích hai nghiệm của x² − {s}x + {p} = 0 bằng {p}", True, "Tích = c/a."),
              (f"Phương trình x² + {s}x + {p} = 0 có hai nghiệm dương", False,
               "Tổng hai nghiệm âm, tích dương nên hai nghiệm đều âm.")]
        ctx = f"Xét các nhận định về phương trình x² − {s}x + {p} = 0"
    elif topic == "bat-dang-thuc":
        a, c = 2 + k % 6, 1 + k % 9
        st = [(f"(x − {a})² + {c} ≥ {c} với mọi x", True, "Bình phương luôn không âm."),
              (f"(x − {a})² + {c} đạt giá trị nhỏ nhất tại x = −{a}", False,
               f"Dấu bằng khi x = {a}."),
              (f"Nếu x > {a} thì −{c}x < −{c*a}", True,
               "Nhân hai vế với số âm phải đổi chiều bất đẳng thức."),
              (f"Nếu x > {a} thì {c}x < {c*a}", False,
               f"Nhân với số dương {c} giữ nguyên chiều: {c}x > {c*a}.")]
        ctx = f"Xét các nhận định về bất đẳng thức với a = {a}, c = {c}"
    elif topic == "duong-tron-goc":
        central = 50 + 10 * (k % 11)
        st = [(f"Góc nội tiếp chắn cung {central}° bằng {central//2}°", True,
               "Bằng nửa số đo cung bị chắn."),
              (f"Góc ở tâm chắn cung {central}° bằng {central//2}°", False,
               f"Góc ở tâm bằng số đo cung bị chắn, tức {central}°."),
              ("Góc nội tiếp chắn nửa đường tròn là góc vuông", True,
               "Nửa đường tròn có số đo 180°, nửa của nó là 90°."),
              ("Tiếp tuyến của đường tròn song song với bán kính đi qua tiếp điểm", False,
               "Tiếp tuyến vuông góc với bán kính tại tiếp điểm.")]
        ctx = f"Xét các nhận định về góc với đường tròn, cung đang xét có số đo {central}°"
    elif topic == "tu-giac-noi-tiep":
        a = 65 + 5 * (k % 12)
        st = [(f"Tứ giác nội tiếp có một góc {a}° thì góc đối bằng {180-a}°", True,
               "Hai góc đối bù nhau."),
              (f"Tứ giác nội tiếp có một góc {a}° thì góc kề với nó cũng bằng {180-a}°", False,
               "Chỉ góc đối mới bù với góc đã cho, góc kề không nhất thiết."),
              ("Hình chữ nhật là tứ giác nội tiếp", True,
               "Bốn đỉnh nằm trên đường tròn đường kính là đường chéo."),
              ("Mọi hình thang đều nội tiếp được đường tròn", False,
               "Chỉ hình thang cân mới nội tiếp được.")]
        ctx = f"Xét các nhận định về tứ giác nội tiếp có một góc bằng {a}°"
    elif topic == "hinh-khong-gian":
        r, h = 2 + k % 5, 3 + k % 7
        st = [(f"Hình trụ r = {r}, h = {h} có thể tích {r*r*h}π", True, "V = πr²h."),
              (f"Hình nón r = {r}, h = {h} có thể tích {r*r*h}π", False,
               f"Thể tích hình nón bằng ⅓πr²h = {frac_str(Fraction(r*r*h,3))}π."),
              (f"Hình cầu bán kính {r} có diện tích mặt cầu {4*r*r}π", True, "S = 4πR²."),
              (f"Hình lập phương cạnh {r} có diện tích toàn phần {4*r*r}", False,
               f"Diện tích toàn phần là 6a² = {6*r*r}.")]
        ctx = f"Xét các nhận định về hình không gian với r = {r}, h = {h}"
    else:
        red, total = 3 + k % 6, 12 + 2 * (k % 5)
        fr = Fraction(red, total)
        st = [(f"Xác suất lấy bi đỏ trong hộp {total} bi có {red} bi đỏ là {frac_str(fr)}", True,
               f"P = {red}/{total} = {frac_str(fr)}."),
              (f"Xác suất lấy bi đỏ trong hộp {total} bi có {red} bi đỏ là {frac_str(Fraction(total-red,total))}",
               False, "Đó là xác suất lấy bi không đỏ."),
              ("Xác suất của một biến cố luôn nằm trong khoảng từ 0 đến 1", True,
               "Số kết quả thuận lợi không vượt quá tổng số kết quả."),
              (f"Giảm giá {red*5}% rồi tăng giá {red*5}% thì giá trở về ban đầu", False,
               "Hai lần tính phần trăm trên hai giá gốc khác nhau.")]
        ctx = f"Xét các nhận định về xác suất và phần trăm với hộp {total} viên bi, {red} viên đỏ"
    items, ans, expl = true_false(st)
    return dict(question=f"{ctx}. Hãy xét tính đúng (Đ) / sai (S) của từng nhận định sau:",
                options=[], items=items, answer=ans, explanation=expl)


def math_match(i, topic):
    k = i // 9
    if topic == "can-thuc":
        pairs = [(f"√{a*a*m}", f"{a}√{m}") for a, m in
                 [(2 + k % 4, 2), (3 + k % 3, 3), (2 + (k+1) % 5, 5), (4 + k % 3, 6)]]
        q = "Ghép mỗi biểu thức căn ở cột trái với kết quả rút gọn đúng ở cột phải:"
    elif topic == "ham-so":
        a, b = 2 + k % 4, 1 + k % 6
        pairs = [(f"Giá trị của y = {a}x + {b} tại x = {x}", str(a * x + b)) for x in (0, 1, 2, 3)]
        q = f"Ghép mỗi giá trị x với giá trị tương ứng của hàm số y = {a}x + {b}:"
    elif topic == "he-phuong-trinh":
        pairs = []
        for j in range(4):
            x, y = 2 + (k + j) % 7, 1 + (2 * k + j) % 6
            pairs.append((f"Hệ x + y = {x+y}, x − y = {x-y}", f"x = {x}, y = {y}"))
        q = "Ghép mỗi hệ phương trình ở cột trái với nghiệm đúng ở cột phải:"
    elif topic == "phuong-trinh-bac-hai-viete":
        pairs = []
        for j in range(4):
            r1, r2 = 1 + (k + j) % 5, 3 + (k + 2 * j) % 6
            pairs.append((f"x² − {r1+r2}x + {r1*r2} = 0", f"Nghiệm {r1} và {r2}"))
        q = "Ghép mỗi phương trình bậc hai ở cột trái với cặp nghiệm đúng ở cột phải:"
    elif topic == "bat-dang-thuc":
        pairs = [(f"Giá trị nhỏ nhất của (x − {a})² + {c}", str(c))
                 for a, c in [(1 + k % 4, 2 + k % 5), (3 + k % 3, 5 + k % 4),
                              (2 + (k+1) % 5, 1 + (k+2) % 6), (5 + k % 2, 8 + k % 3)]]
        q = "Ghép mỗi biểu thức ở cột trái với giá trị nhỏ nhất đúng ở cột phải:"
    elif topic == "duong-tron-goc":
        pairs = [(f"Góc nội tiếp chắn cung {arc}°", f"{arc//2}°")
                 for arc in (60 + 20 * (k % 3), 90 + 10 * (k % 4), 120 + 10 * (k % 3), 160 - 10 * (k % 4))]
        q = "Ghép mỗi góc nội tiếp ở cột trái với số đo đúng ở cột phải:"
    elif topic == "tu-giac-noi-tiep":
        pairs = [(f"Góc đối của góc {a}° trong tứ giác nội tiếp", f"{180-a}°")
                 for a in (50 + 10 * (k % 3), 75 + 5 * (k % 4), 95 + 5 * (k % 3), 120 - 10 * (k % 4))]
        q = "Ghép mỗi góc của tứ giác nội tiếp ở cột trái với góc đối đúng ở cột phải:"
    elif topic == "hinh-khong-gian":
        pairs = [(f"Hình trụ r = {r}, h = {h}", f"V = {r*r*h}π")
                 for r, h in [(2, 3 + k % 4), (3, 2 + k % 5), (1 + k % 3, 6), (4, 1 + k % 4)]]
        q = "Ghép mỗi hình trụ ở cột trái với thể tích đúng ở cột phải:"
    else:
        pairs = []
        for j in range(4):
            red, total = 2 + (k + j) % 6, 10 + 2 * j + (k % 2)
            pairs.append((f"Hộp {total} bi có {red} bi đỏ",
                          f"P(đỏ) = {frac_str(Fraction(red, total))}"))
        q = "Ghép mỗi hộp bi ở cột trái với xác suất lấy được bi đỏ đúng ở cột phải:"
    items, opts, ans = shuffled_pairs(pairs)
    expl = "; ".join(f"{a} → {b}" for a, b in pairs) + "."
    return dict(question=q + f" (bộ số {i+1})", options=opts, items=items,
                answer=ans, explanation=expl)


def math_cloze(i, topic):
    k = i // 9
    if topic == "can-thuc":
        a, m = 2 + k % 6, [2, 3, 5, 7][k % 4]
        return dict(question=f"Điền vào chỗ trống: √{a*a*m} = ____√{m} và (√{m})² = ____.",
                    options=[], items=[f"Hệ số sau khi đưa thừa số chính phương {a*a} ra ngoài căn",
                                       "Bình phương của một căn bậc hai"],
                    answer=f"{a};;{m}",
                    explanation=f"√{a*a*m} = {a}√{m}; (√{m})² = {m}.")
    if topic == "ham-so":
        a, b = 2 + k % 5, 1 + k % 8
        return dict(question=f"Cho y = {a}x + {b}. Điền vào chỗ trống: hệ số góc bằng ____; "
                             f"đồ thị cắt trục tung tại điểm (0; ____).",
                    options=[], items=["Hệ số của x", "Tung độ gốc"],
                    answer=f"{a};;{b}",
                    explanation=f"Hệ số góc là {a}; cho x = 0 được y = {b}.")
    if topic == "he-phuong-trinh":
        x, y = 3 + k % 7, 2 + (k * 2) % 6
        return dict(question=f"Hệ x + y = {x+y}, x − y = {x-y} có nghiệm x = ____, y = ____.",
                    options=[], items=["Cộng hai phương trình để khử y", "Thay x vào phương trình đầu"],
                    answer=f"{x};;{y}",
                    explanation=f"2x = {2*x} nên x = {x}; y = {x+y} − {x} = {y}.")
    if topic == "phuong-trinh-bac-hai-viete":
        r1, r2 = 2 + k % 5, 3 + (k * 3) % 6
        return dict(question=f"Phương trình x² − {r1+r2}x + {r1*r2} = 0 có tổng hai nghiệm bằng ____ "
                             f"và tích hai nghiệm bằng ____.",
                    options=[], items=["Tổng = −b/a", "Tích = c/a"],
                    answer=f"{r1+r2};;{r1*r2}",
                    explanation=f"Theo Viète: tổng = {r1+r2}, tích = {r1*r2} (nghiệm {r1} và {r2}).")
    if topic == "bat-dang-thuc":
        a, c = 2 + k % 6, 1 + k % 8
        return dict(question=f"Biểu thức (x − {a})² + {c} đạt giá trị nhỏ nhất bằng ____ khi x = ____.",
                    options=[], items=["Giá trị nhỏ nhất", "Điểm đạt dấu bằng"],
                    answer=f"{c};;{a}",
                    explanation=f"(x − {a})² ≥ 0, bằng 0 khi x = {a}; giá trị nhỏ nhất là {c}.")
    if topic == "duong-tron-goc":
        central = 60 + 10 * (k % 10)
        return dict(question=f"Góc ở tâm chắn cung AB bằng {central}° thì cung AB có số đo ____ độ "
                             f"và góc nội tiếp cùng chắn cung AB bằng ____ độ.",
                    options=[], items=["Góc ở tâm bằng số đo cung bị chắn",
                                       "Góc nội tiếp bằng nửa góc ở tâm"],
                    answer=f"{central};;{central//2}",
                    explanation=f"Cung AB = {central}°; góc nội tiếp = {central}° : 2 = {central//2}°.")
    if topic == "tu-giac-noi-tiep":
        a, b = 60 + 5 * (k % 10), 70 + 5 * ((k * 2) % 8)
        return dict(question=f"Tứ giác ABCD nội tiếp có góc A = {a}°, góc B = {b}°. "
                             f"Điền vào chỗ trống: góc C = ____ độ, góc D = ____ độ.",
                    options=[], items=["C đối diện A", "D đối diện B"],
                    answer=f"{180-a};;{180-b}",
                    explanation=f"C = 180° − {a}° = {180-a}°; D = 180° − {b}° = {180-b}°.")
    if topic == "hinh-khong-gian":
        r, h = 2 + k % 5, 3 + k % 6
        return dict(question=f"Hình trụ r = {r} cm, h = {h} cm có diện tích xung quanh bằng ____π cm² "
                             f"và thể tích bằng ____π cm³ (điền hệ số của π).",
                    options=[], items=["Sxq = 2πrh", "V = πr²h"],
                    answer=f"{2*r*h};;{r*r*h}",
                    explanation=f"Sxq = 2π·{r}·{h} = {2*r*h}π; V = π·{r}²·{h} = {r*r*h}π.")
    red, total = 3 + k % 6, 10 + 2 * (k % 5)
    fr, fr2 = Fraction(red, total), Fraction(total - red, total)
    return dict(question=f"Hộp có {total} viên bi, {red} viên đỏ, còn lại xanh. "
                         f"Xác suất lấy bi đỏ là ____, xác suất lấy bi xanh là ____ (viết dạng phân số tối giản).",
                options=[], items=["Số bi đỏ chia tổng số bi", "Số bi xanh chia tổng số bi"],
                answer=f"{frac_str(fr)};;{frac_str(fr2)}",
                explanation=f"P(đỏ) = {red}/{total} = {frac_str(fr)}; "
                            f"P(xanh) = {total-red}/{total} = {frac_str(fr2)}.")


def math_reading():
    """6 đoạn dữ liệu thực tế, mỗi đoạn 4 câu doc-hieu chung group_id."""
    made = 0
    for g in range(6):
        name = NAMES[g * 3 % len(NAMES)]
        if g % 3 == 0:      # cửa hàng
            price, qty, disc = 120 + 20 * g, 3 + g, 10 + 5 * (g % 3)
            total = price * qty
            paid = total * (100 - disc) // 100
            passage = (f"Cửa hàng của {name} bán một loại vở với giá {price} nghìn đồng một quyển. "
                       f"Trong đợt khuyến mãi, khách mua từ 3 quyển trở lên được giảm {disc}% trên tổng hóa đơn. "
                       f"Một lớp học mua {qty} quyển vở trong đợt khuyến mãi này.")
            qs = [(f"Tổng tiền {qty} quyển vở ở cửa hàng của {name} trước khi giảm giá là bao nhiêu?",
                   f"{total} nghìn đồng", [f"{total-price} nghìn đồng", f"{total+price} nghìn đồng",
                                            f"{price+qty} nghìn đồng"],
                   f"{price} × {qty} = {total} nghìn đồng."),
                  (f"Số tiền lớp học phải trả ở cửa hàng của {name} sau khi giảm {disc}% là bao nhiêu?",
                   f"{paid} nghìn đồng", [f"{total-disc} nghìn đồng", f"{total-paid} nghìn đồng",
                                           f"{paid+disc} nghìn đồng"],
                   f"{total} × (100−{disc})/100 = {paid} nghìn đồng."),
                  (f"Số tiền được giảm trong hóa đơn mua vở ở cửa hàng của {name} là bao nhiêu?",
                   f"{total-paid} nghìn đồng", [f"{disc} nghìn đồng", f"{paid} nghìn đồng",
                                                 f"{total-paid+10} nghìn đồng"],
                   f"{total} − {paid} = {total-paid} nghìn đồng."),
                  (f"Điều kiện để được giảm giá ở cửa hàng của {name} theo đoạn văn là gì?",
                   "Mua từ 3 quyển vở trở lên", ["Mua đúng 1 quyển vở", "Mua vào cuối tuần",
                                                   "Là khách quen của cửa hàng"],
                   "Đoạn văn nêu rõ: mua từ 3 quyển trở lên được giảm giá.")]
            topic = "xac-suat-thong-ke-toan-thuc-te"
        elif g % 3 == 1:    # vườn hình chữ nhật
            w, extra = 8 + 2 * g, 4 + g
            length = w + extra
            per, area = 2 * (length + w), length * w
            passage = (f"Gia đình {name} có một mảnh vườn hình chữ nhật rộng {w} m, "
                       f"chiều dài hơn chiều rộng {extra} m. Gia đình dự định rào xung quanh vườn "
                       f"bằng lưới thép và trồng rau trên toàn bộ diện tích vườn.")
            qs = [(f"Chiều dài của mảnh vườn nhà {name} là bao nhiêu?",
                   f"{length} m", [f"{w-extra} m", f"{length+2} m", f"{2*w} m"],
                   f"{w} + {extra} = {length} m."),
                  (f"Chu vi mảnh vườn nhà {name} (độ dài lưới thép cần dùng) là bao nhiêu?",
                   f"{per} m", [f"{per//2} m", f"{area} m", f"{per+4} m"],
                   f"2 × ({length} + {w}) = {per} m."),
                  (f"Diện tích trồng rau của mảnh vườn nhà {name} là bao nhiêu?",
                   f"{area} m²", [f"{per} m²", f"{area-w} m²", f"{length+w} m²"],
                   f"{length} × {w} = {area} m²."),
                  (f"Nếu mỗi mét lưới thép giá 50 nghìn đồng thì tiền lưới rào vườn nhà {name} là bao nhiêu?",
                   f"{per*50} nghìn đồng", [f"{area*50} nghìn đồng", f"{per*5} nghìn đồng",
                                             f"{(per-2)*50} nghìn đồng"],
                   f"{per} × 50 = {per*50} nghìn đồng.")]
            topic = "he-phuong-trinh"
        else:               # bể nước / hàm số
            start, rate, hours = 200 + 50 * g, 30 + 5 * g, 3 + g % 4
            left = start - rate * hours
            passage = (f"Một bể chứa {start} lít nước. {name} mở vòi cho nước chảy ra đều với tốc độ "
                       f"{rate} lít mỗi giờ để tưới cây. Lượng nước còn lại trong bể sau t giờ "
                       f"được biểu diễn bởi một hàm số bậc nhất theo t.")
            qs = [(f"Sau {hours} giờ, lượng nước còn lại trong bể của {name} là bao nhiêu?",
                   f"{left} lít", [f"{start-rate} lít", f"{left+rate} lít", f"{rate*hours} lít"],
                   f"{start} − {rate}×{hours} = {left} lít."),
                  (f"Hàm số biểu diễn lượng nước còn lại trong bể của {name} sau t giờ là hàm nào?",
                   f"y = {start} − {rate}t", [f"y = {start} + {rate}t", f"y = {rate} − {start}t",
                                                f"y = {start}t − {rate}"],
                   f"Mỗi giờ giảm {rate} lít từ mức ban đầu {start} lít."),
                  (f"Sau bao lâu thì bể của {name} cạn nước (nếu vòi chảy đều {rate} lít/giờ)?",
                   f"{frac_str(Fraction(start, rate))} giờ",
                   [f"{start//rate+2} giờ", f"{frac_str(Fraction(rate, start))} giờ", f"{hours+1} giờ"],
                   f"{start} : {rate} = {frac_str(Fraction(start, rate))} giờ."),
                  (f"Hệ số góc của hàm số lượng nước còn lại trong bể của {name} cho biết điều gì?",
                   f"Mỗi giờ lượng nước giảm {rate} lít",
                   [f"Lượng nước ban đầu là {rate} lít", "Bể chứa tối đa lượng nước đó",
                    f"Sau 1 giờ bể còn {rate} lít"],
                   "Hệ số góc âm thể hiện tốc độ giảm của lượng nước theo thời gian.")]
            topic = "ham-so"
        for qtext, correct, wrong, expl in qs:
            opts, ans = mcq(correct, wrong)
            ok = add("toan", topic, "doc-hieu", qtext, opts, ans, expl,
                     passage=passage, group_id=f"TOAN-DH-{g+1:02d}")
            assert ok, qtext
            made += 1
    return made


def math_real(i, topic):
    """Bài toán thực tế nhiều bước; đáp án tính bằng chương trình."""
    k, kind = i // 8, i % 8
    name = NAMES[(i * 7) % len(NAMES)]
    if kind == 0:      # giảm giá rồi thuế/phí
        price, disc, ship = 400 + 50 * (k % 8), 10 + 5 * (k % 4), 30
        after = price * (100 - disc) // 100
        total = after + ship
        return dict(topic="xac-suat-thong-ke-toan-thuc-te",
                    question=f"{name} mua một chiếc ba lô giá niêm yết {price} nghìn đồng, được giảm {disc}% "
                             f"và phải trả thêm {ship} nghìn đồng phí giao hàng. Hỏi {name} phải trả tất cả bao nhiêu nghìn đồng?",
                    options=[], answer=f"{total}|{total} nghìn đồng|{total}000 đồng",
                    explanation=f"Bước 1: giá sau giảm = {price} × (100−{disc})/100 = {after} nghìn đồng. "
                                f"Bước 2: cộng phí giao hàng {ship} nghìn đồng. "
                                f"Bước 3: tổng phải trả = {after} + {ship} = {total} nghìn đồng.")
    if kind == 1:      # hệ phương trình mua hàng
        a, b = 2 + k % 4, 3 + (k * 2) % 5          # giá đơn vị (nghìn)
        x, y = 2 + (k + 1) % 5, 1 + k % 4          # số lượng
        s1, s2 = x + y, a * x + b * y
        return dict(topic="he-phuong-trinh",
                    question=f"{name} mua {s1} món đồ gồm bút và thước, tổng tiền {s2} nghìn đồng. "
                             f"Biết một cây bút giá {a} nghìn đồng, một cây thước giá {b} nghìn đồng. "
                             f"Hỏi {name} mua bao nhiêu cây bút?",
                    options=[], answer=f"{x}|{x} cây bút|{x} cây",
                    explanation=f"Gọi x là số bút, y là số thước. Bước 1: x + y = {s1}. "
                                f"Bước 2: {a}x + {b}y = {s2}. Bước 3: từ phương trình đầu y = {s1} − x, "
                                f"thay vào được x = {x} (y = {y}). Vậy mua {x} cây bút.")
    if kind == 2:      # chuyển động
        v1, v2, t = 40 + 5 * (k % 5), 30 + 5 * (k % 4), 2 + k % 3
        dist = (v1 + v2) * t
        return dict(topic="he-phuong-trinh",
                    question=f"Hai xe xuất phát cùng lúc từ hai địa điểm cách nhau {dist} km, đi ngược chiều nhau. "
                             f"Xe thứ nhất đi với vận tốc {v1} km/h, xe thứ hai {v2} km/h. "
                             f"Sau bao lâu hai xe gặp nhau?",
                    options=[], answer=f"{t}|{t} giờ|{t}h",
                    explanation=f"Bước 1: vận tốc tương đối = {v1} + {v2} = {v1+v2} km/h. "
                                f"Bước 2: thời gian gặp nhau = {dist} : {v1+v2} = {t} giờ.")
    if kind == 3:      # lãi suất đơn 2 năm / tăng trưởng
        capital, rate = 100 + 20 * (k % 6), 5 + (k % 4)
        after1 = Fraction(capital * (100 + rate), 100)
        after2 = after1 * Fraction(100 + rate, 100)
        ans = frac_str(after2)
        return dict(topic="xac-suat-thong-ke-toan-thuc-te",
                    question=f"{name} gửi tiết kiệm {capital} triệu đồng với lãi suất {rate}%/năm, "
                             f"lãi nhập gốc sau mỗi năm. Sau 2 năm, số tiền cả gốc lẫn lãi là bao nhiêu triệu đồng?",
                    options=[], answer=f"{ans}{dec_alt(after2)}|{ans} triệu đồng",
                    explanation=f"Bước 1: sau năm 1: {capital} × {100+rate}/100 = {frac_str(after1)} triệu đồng. "
                                f"Bước 2: sau năm 2: {frac_str(after1)} × {100+rate}/100 = {ans} triệu đồng.")
    if kind == 4:      # hình trụ thực tế: sơn / chứa nước
        r, h = 3 + k % 5, 4 + (k * 2) % 6
        vol = r * r * h
        return dict(topic="hinh-khong-gian",
                    question=f"Một thùng nước hình trụ có bán kính đáy {r} dm, chiều cao {h} dm. "
                             f"Thùng chứa đầy nước thì được bao nhiêu lít? (Lấy π ≈ 3,14; 1 dm³ = 1 lít, "
                             f"làm tròn đến hàng đơn vị.)",
                    options=[], answer=f"{round(vol*3.14)}|{round(vol*3.14)} lít|{vol}π",
                    explanation=f"Bước 1: thể tích V = πr²h = π·{r}²·{h} = {vol}π dm³. "
                                f"Bước 2: {vol} × 3,14 ≈ {round(vol*3.14)} dm³ = {round(vol*3.14)} lít.")
    if kind == 5:      # tỉ lệ / pha trộn
        a, b, total = 2 + k % 4, 3 + (k + 1) % 4, (5 + 2 * (k % 4))
        part = Fraction(total * a, a + b)
        return dict(topic="xac-suat-thong-ke-toan-thuc-te",
                    question=f"{name} pha {total} lít nước cam theo tỉ lệ nước cốt : nước lọc = {a} : {b}. "
                             f"Hỏi {name} cần bao nhiêu lít nước cốt?",
                    options=[], answer=f"{frac_str(part)}{dec_alt(part)}|{frac_str(part)} lít",
                    explanation=f"Bước 1: tổng số phần = {a} + {b} = {a+b}. "
                                f"Bước 2: mỗi phần = {total} : {a+b} = {frac_str(Fraction(total, a+b))} lít. "
                                f"Bước 3: nước cốt = {a} × {frac_str(Fraction(total, a+b))} = {frac_str(part)} lít.")
    if kind == 6:      # parabol / hàm bậc hai thực tế: diện tích lớn nhất đơn giản
        per = 20 + 4 * (k % 6)          # nửa chu vi = per/2... dùng chu vi
        half = per // 2
        side = Fraction(half, 2)
        area = side * side
        return dict(topic="bat-dang-thuc",
                    question=f"{name} dùng {per} m lưới rào một mảnh vườn hình chữ nhật (rào cả 4 phía). "
                             f"Diện tích vườn lớn nhất có thể đạt được là bao nhiêu m²?",
                    options=[], answer=f"{frac_str(area)}{dec_alt(area)}|{frac_str(area)} m²",
                    explanation=f"Bước 1: gọi chiều rộng x thì chiều dài là {half} − x. "
                                f"Bước 2: diện tích S = x({half} − x) = −(x − {frac_str(side)})² + {frac_str(area)}. "
                                f"Bước 3: S lớn nhất bằng {frac_str(area)} m² khi vườn là hình vuông cạnh {frac_str(side)} m.")
    # kind == 7: xác suất hai bước đơn giản / thống kê
    red, blue = 3 + k % 5, 4 + (k * 2) % 6
    total = red + blue
    p = Fraction(red, total)
    return dict(topic="xac-suat-thong-ke-toan-thuc-te",
                question=f"Trong túi của {name} có {red} viên kẹo dâu và {blue} viên kẹo bạc hà, các viên giống hệt nhau. "
                         f"{name} lấy ngẫu nhiên 1 viên. Xác suất lấy được kẹo dâu là bao nhiêu? "
                         f"(Viết dạng phân số tối giản.)",
                options=[], answer=f"{frac_str(p)}{dec_alt(p)}",
                explanation=f"Bước 1: tổng số kẹo = {red} + {blue} = {total}. "
                            f"Bước 2: P(kẹo dâu) = {red}/{total} = {frac_str(p)}.")


def math_order(i, topic):
    k = i // 4
    kind = i % 4
    if kind == 0:
        a, b, c = 2 + k % 5, 3 + k % 6, 1 + (k * 2) % 7
        x = Fraction(c + b, a) if False else None
        rhs = a * (2 + k % 6) - b
        sol = 2 + k % 6
        steps = [f"Viết phương trình {a}x − {b} = {rhs}",
                 f"Chuyển vế: {a}x = {rhs} + {b} = {rhs+b}",
                 f"Chia hai vế cho {a}: x = {sol}",
                 f"Thử lại: {a}·{sol} − {b} = {rhs} (đúng), kết luận nghiệm x = {sol}"]
        q = f"Sắp xếp các bước giải phương trình {a}x − {b} = {rhs} theo đúng trình tự:"
        topic = "he-phuong-trinh"
    elif kind == 1:
        x, y = 3 + k % 6, 2 + (k * 2) % 5
        steps = [f"Gọi hai số cần tìm là x và y, lập hệ x + y = {x+y}, x − y = {x-y}",
                 f"Cộng hai phương trình: 2x = {2*x}",
                 f"Suy ra x = {x}, thay vào x + y = {x+y} được y = {y}",
                 f"Kết luận hai số là {x} và {y}"]
        q = f"Sắp xếp các bước giải bài toán tìm hai số có tổng {x+y} và hiệu {x-y} theo đúng trình tự:"
        topic = "he-phuong-trinh"
    elif kind == 2:
        a, m = 2 + k % 6, [2, 3, 5][k % 3]
        steps = [f"Phân tích số dưới căn: {a*a*m} = {a*a} · {m}",
                 f"Viết √{a*a*m} = √({a*a}·{m}) = √{a*a} · √{m}",
                 f"Tính √{a*a} = {a}",
                 f"Kết luận √{a*a*m} = {a}√{m}"]
        q = f"Sắp xếp các bước rút gọn √{a*a*m} theo đúng trình tự:"
        topic = "can-thuc"
    else:
        r1, r2 = 2 + k % 5, 3 + (k * 3) % 6
        s, p = r1 + r2, r1 * r2
        steps = [f"Xét phương trình x² − {s}x + {p} = 0, tính Δ = {s}² − 4·{p} = {s*s-4*p}",
                 f"Vì Δ = {(r1-r2)**2} > 0 nên phương trình có hai nghiệm phân biệt",
                 f"Áp dụng Viète: x₁ + x₂ = {s}, x₁x₂ = {p}",
                 f"Nhẩm được hai nghiệm x₁ = {r1}, x₂ = {r2}"]
        q = f"Sắp xếp các bước giải phương trình x² − {s}x + {p} = 0 bằng Viète theo đúng trình tự:"
        topic = "phuong-trinh-bac-hai-viete"
    opts, ans = shuffled_order(steps)
    return dict(topic=topic, question=q, options=opts, answer=ans,
                explanation="Trình tự đúng: " + " → ".join(steps) + ".")


def gen_math():
    fill("toan", MATH_TOPICS, "trac-nghiem", 48, math_mcq)
    fill("toan", MATH_TOPICS, "dien-dap-an", 32, math_fill)
    fill("toan", MATH_TOPICS, "dung-sai", 48, math_true_false)
    fill("toan", MATH_TOPICS, "ghep-noi", 40, math_match)
    fill("toan", MATH_TOPICS, "dien-khuyet", 40, math_cloze)
    assert math_reading() == 24
    fill("toan", None, "thuc-te", 64, math_real)
    fill("toan", None, "sap-xep", 24, math_order)

# ================================================================== NGỮ VĂN
# Ngân hàng nội dung gốc tự biên soạn; sự kiện văn học (tác giả/tác phẩm) là
# kiến thức phổ thông, câu chữ diễn đạt do script này viết.

VAN_DEVICES = [  # (câu ví dụ gốc, biện pháp, giải thích)
    ("Con sông quê uốn mình như dải lụa xanh giữa đồng lúa.", "So sánh",
     "Đối chiếu con sông với dải lụa qua từ so sánh 'như'."),
    ("Mặt trời gác núi, bóng chiều buông xuống mái nhà.", "Nhân hóa",
     "Mặt trời 'gác núi', bóng chiều 'buông xuống' như hành động của con người."),
    ("Trang sách mở ra cả một bầu trời tri thức.", "Ẩn dụ",
     "Gọi tri thức trong sách là 'bầu trời' dựa trên nét tương đồng về sự rộng lớn."),
    ("Tiếng trống trường giục giã, giục giã bước chân học trò.", "Điệp ngữ",
     "Lặp lại 'giục giã' để nhấn mạnh nhịp thúc giục."),
    ("Cậu ấy khỏe như voi, một mình bê cả bao gạo.", "Nói quá",
     "Phóng đại sức khỏe để gây ấn tượng mạnh."),
    ("Trong vườn có cam, quýt, bưởi, xoài và mít.", "Liệt kê",
     "Kể hàng loạt sự vật cùng loại để diễn tả sự phong phú."),
    ("Hòn đá lặng im nghe sóng vỗ bờ.", "Nhân hóa",
     "Hòn đá được gán hành động 'nghe' của con người."),
    ("Giọng hát của chị trong như tiếng suối đầu nguồn.", "So sánh",
     "Đối chiếu giọng hát với tiếng suối qua từ 'như'."),
    ("Thầy cô là người lái đò đưa bao thế hệ qua sông.", "Ẩn dụ",
     "Gọi thầy cô là 'người lái đò' dựa trên nét tương đồng về sự dẫn dắt."),
    ("Mưa rơi, mưa rơi, mưa rơi trắng cả sân trường.", "Điệp ngữ",
     "Lặp 'mưa rơi' ba lần tạo nhịp và nhấn mạnh cảnh mưa."),
    ("Đói đến mức ăn hết cả nồi cơm vẫn chưa no.", "Nói quá",
     "Phóng đại cơn đói vượt mức thực tế."),
    ("Em bé có đôi mắt sáng, mái tóc mềm, nụ cười hiền.", "Liệt kê",
     "Kể liên tiếp các đặc điểm của em bé."),
    ("Lá vàng rơi như những cánh bướm cuối thu.", "So sánh",
     "Đối chiếu lá vàng rơi với cánh bướm qua từ 'như'."),
    ("Ngọn gió thì thầm kể chuyện đồng quê.", "Nhân hóa",
     "Gió được gán hành động 'thì thầm kể chuyện' của người."),
    ("Thời gian là vàng bạc, đừng để trôi qua lãng phí.", "Ẩn dụ",
     "Gọi thời gian là 'vàng bạc' vì cùng quý giá."),
    ("Bạn ấy chạy một mạch từ nhà đến trường chỉ trong chớp mắt.", "Nói quá",
     "Phóng đại tốc độ chạy vượt mức thực tế để gây ấn tượng mạnh."),
]

VAN_WORKS = [  # (tác phẩm, tác giả, ghi chú thể loại/chủ đề)
    ("Lặng lẽ Sa Pa", "Nguyễn Thành Long", "truyện ngắn về anh thanh niên làm khí tượng"),
    ("Chiếc lược ngà", "Nguyễn Quang Sáng", "truyện ngắn về tình cha con trong chiến tranh"),
    ("Làng", "Kim Lân", "truyện ngắn về ông Hai và tình yêu làng, yêu nước"),
    ("Đồng chí", "Chính Hữu", "thơ về tình đồng đội của người lính"),
    ("Bài thơ về tiểu đội xe không kính", "Phạm Tiến Duật", "thơ về người lính lái xe Trường Sơn"),
    ("Sang thu", "Hữu Thỉnh", "thơ về cảm nhận tinh tế lúc giao mùa"),
    ("Viếng lăng Bác", "Viễn Phương", "thơ thể hiện lòng thành kính với Bác Hồ"),
    ("Mùa xuân nho nhỏ", "Thanh Hải", "thơ về khát vọng cống hiến thầm lặng"),
    ("Ánh trăng", "Nguyễn Duy", "thơ nhắc nhở về nghĩa tình thủy chung với quá khứ"),
    ("Truyện Kiều", "Nguyễn Du", "truyện thơ Nôm về cuộc đời Thúy Kiều"),
    ("Chuyện người con gái Nam Xương", "Nguyễn Dữ", "truyện truyền kỳ về Vũ Nương"),
    ("Hoàng Lê nhất thống chí", "Ngô gia văn phái", "tiểu thuyết chương hồi lịch sử"),
    ("Bếp lửa", "Bằng Việt", "thơ về tình bà cháu và hình ảnh bếp lửa"),
    ("Đoàn thuyền đánh cá", "Huy Cận", "thơ về lao động đánh cá trên biển đêm"),
    ("Khúc hát ru những em bé lớn trên lưng mẹ", "Nguyễn Khoa Điềm",
     "thơ về người mẹ Tà-ôi trong kháng chiến"),
    ("Những ngôi sao xa xôi", "Lê Minh Khuê", "truyện ngắn về ba cô gái thanh niên xung phong"),
]

VAN_TERMS = [  # (thuật ngữ, định nghĩa gốc)
    ("Chủ ngữ", "thành phần câu nêu sự vật, hiện tượng được nói đến, thường trả lời câu hỏi ai/cái gì"),
    ("Vị ngữ", "thành phần câu nêu hoạt động, trạng thái, đặc điểm của chủ ngữ"),
    ("Trạng ngữ", "thành phần phụ của câu chỉ thời gian, nơi chốn, nguyên nhân, mục đích của sự việc"),
    ("Khởi ngữ", "thành phần đứng trước chủ ngữ để nêu đề tài được nói đến trong câu"),
    ("Câu đặc biệt", "câu không cấu tạo theo mô hình chủ ngữ – vị ngữ, thường dùng để gọi đáp, bộc lộ cảm xúc"),
    ("Nghĩa tường minh", "nghĩa trực tiếp được diễn đạt bằng từ ngữ trong câu"),
    ("Nghĩa hàm ẩn", "nghĩa suy ra được từ câu nói nhưng không được diễn đạt trực tiếp bằng từ ngữ"),
    ("Phép lặp", "phép liên kết dùng lại từ ngữ đã xuất hiện ở câu trước"),
    ("Phép thế", "phép liên kết dùng đại từ hoặc từ đồng nghĩa thay cho từ ngữ đã xuất hiện"),
    ("Phép nối", "phép liên kết dùng quan hệ từ để nối các câu, các đoạn"),
    ("Từ tượng hình", "từ gợi tả hình dáng, dáng vẻ của sự vật, hiện tượng"),
    ("Từ tượng thanh", "từ mô phỏng âm thanh của tự nhiên, con người"),
    ("Thành ngữ", "cụm từ cố định, nghĩa thường mang tính hình tượng, khó suy ra từ từng từ"),
    ("Tục ngữ", "câu nói ngắn gọn, ổn định, đúc kết kinh nghiệm của nhân dân"),
    ("Trường từ vựng", "tập hợp các từ có nét chung về nghĩa"),
    ("Từ đồng âm", "những từ giống nhau về âm thanh nhưng khác hẳn nhau về nghĩa"),
]

VAN_STRUCTURE_QS = [  # (câu hỏi, đáp án đúng, 3 đáp án nhiễu, giải thích)
    ("Trong bài nghị luận xã hội, phần giải thích khái niệm thường đặt ở đâu?",
     "Đầu thân bài, sau mở bài", ["Cuối kết bài", "Trước mở bài", "Không cần giải thích"],
     "Giải thích khái niệm đầu thân bài giúp người đọc hiểu đúng vấn đề trước khi phân tích."),
    ("Dẫn chứng trong bài nghị luận cần có đặc điểm nào nhất?",
     "Tiêu biểu, xác thực và gắn với luận điểm",
     ["Càng dài càng tốt", "Bịa ra cho hay", "Không liên quan luận điểm cũng được"],
     "Dẫn chứng phải thật, tiêu biểu và chứng minh cho luận điểm."),
    ("Kết bài của bài văn nghị luận không nên làm điều gì?",
     "Đưa thêm luận điểm mới chưa phân tích",
     ["Khẳng định lại vấn đề", "Nêu bài học, liên hệ bản thân", "Bày tỏ cảm nghĩ"],
     "Kết bài chỉ khẳng định và mở rộng cảm nghĩ, không thêm ý mới."),
    ("Mở bài gián tiếp khác mở bài trực tiếp ở điểm nào?",
     "Dẫn dắt từ ý liên quan rồi mới vào vấn đề",
     ["Không nêu vấn đề", "Dài hơn thân bài", "Chỉ dùng cho thơ"],
     "Mở bài gián tiếp đi từ xa đến gần, mở bài trực tiếp vào thẳng vấn đề."),
    ("Câu chủ đề của đoạn văn nghị luận có vai trò gì?",
     "Nêu ý chính mà cả đoạn triển khai",
     ["Trang trí cho đoạn văn", "Thay thế dẫn chứng", "Kết thúc bài văn"],
     "Mọi câu trong đoạn đều hướng về làm rõ câu chủ đề."),
    ("Khi phân tích nhân vật, điều nào sau đây là đúng nhất?",
     "Bám vào hành động, lời nói, tâm lí để rút ra phẩm chất",
     ["Chỉ kể lại cốt truyện", "Chỉ nhận xét ngoại hình", "Không cần dẫn chứng"],
     "Phẩm chất nhân vật được suy ra từ chi tiết cụ thể trong tác phẩm."),
    ("Phản biện trong nghị luận xã hội nhằm mục đích gì?",
     "Nhìn vấn đề từ mặt trái để bài viết toàn diện, thuyết phục hơn",
     ["Phủ định hoàn toàn vấn đề", "Kéo dài bài viết", "Thay thế phần giải thích"],
     "Phản biện giúp tránh cái nhìn một chiều."),
    ("Đoạn văn nghị luận khoảng 200 chữ thường yêu cầu điều gì về hình thức?",
     "Một đoạn văn duy nhất, có câu chủ đề và triển khai mạch lạc",
     ["Chia thành nhiều đoạn nhỏ", "Không cần câu chủ đề", "Viết như bài thơ"],
     "Yêu cầu 'một đoạn văn' nghĩa là không xuống dòng tách đoạn."),
    ("Khi trích dẫn thơ trong bài nghị luận văn học, cách làm đúng là gì?",
     "Trích ngắn, đúng nguyên văn và có nhận xét sau trích dẫn",
     ["Trích càng dài càng tốt", "Tự sửa lời thơ cho hay", "Trích mà không phân tích"],
     "Trích dẫn là dẫn chứng, phải kèm phân tích mới có giá trị."),
    ("Liên hệ bản thân ở cuối bài nghị luận xã hội nên viết thế nào?",
     "Nêu hành động, bài học cụ thể cho chính mình",
     ["Kể dài chuyện gia đình", "Lặp lại nguyên văn mở bài", "Không cần thiết"],
     "Liên hệ bản thân cần cụ thể, gắn với vấn đề đã bàn."),
]


def van_mcq(i, topic):
    kind, k = i % 4, i // 4
    if kind == 0:
        sent, device, expl = VAN_DEVICES[k % len(VAN_DEVICES)]
        others = sorted({x[1] for x in VAN_DEVICES} - {device})
        opts, ans = mcq(device, rng.sample(others, 3))
        return dict(topic="tieng-viet",
                    question=f"Câu \"{sent}\" sử dụng biện pháp tu từ nào là chính?",
                    options=opts, answer=ans, explanation=expl)
    if kind == 1:
        work, author, note = VAN_WORKS[k % len(VAN_WORKS)]
        others = [a for _, a, _ in VAN_WORKS if a != author]
        opts, ans = mcq(author, rng.sample(others, 3))
        return dict(topic="tac-pham-lop-9",
                    question=f"Tác phẩm \"{work}\" ({note}) là sáng tác của tác giả nào?",
                    options=opts, answer=ans,
                    explanation=f"\"{work}\" là tác phẩm của {author}.")
    if kind == 2:
        term, definition = VAN_TERMS[k % len(VAN_TERMS)]
        others = [t for t, _ in VAN_TERMS if t != term]
        opts, ans = mcq(term, rng.sample(others, 3))
        return dict(topic="tieng-viet",
                    question=f"Khái niệm nào được định nghĩa là: \"{definition}\"?",
                    options=opts, answer=ans,
                    explanation=f"Đó là định nghĩa của {term.lower()}.")
    q, correct, wrong, expl = VAN_STRUCTURE_QS[k % len(VAN_STRUCTURE_QS)]
    opts, ans = mcq(correct, wrong)
    return dict(topic="mo-ket-bai-tieu-chi-cham", question=q,
                options=opts, answer=ans, explanation=expl)


VAN_ESSAY_PROMPTS = [  # (đề tự luận, dàn ý đáp án)
    ("Phân tích ý nghĩa của hình ảnh bếp lửa trong đời sống tinh thần của người cháu xa quê.",
     "Dàn ý: bếp lửa gắn với bàn tay, tình yêu thương của bà; là điểm tựa kí ức khi cháu đi xa; "
     "từ bếp lửa cụ thể nâng lên thành ngọn lửa niềm tin, tình quê hương."),
    ("Nêu cảm nhận của em về vẻ đẹp của người lính trong thơ ca kháng chiến chống Mĩ.",
     "Dàn ý: vẻ đẹp giản dị, lạc quan giữa gian khổ; tình đồng đội gắn bó; lí tưởng vì Tổ quốc; "
     "dẫn chứng từ một bài thơ đã học kèm phân tích chi tiết."),
    ("Phân tích tình cha con qua một truyện ngắn đã học trong chương trình Ngữ văn 9.",
     "Dàn ý: hoàn cảnh xa cách do chiến tranh; chi tiết thể hiện tình cảm của cha và con; "
     "ý nghĩa nhân văn và tố cáo chiến tranh."),
    ("Bàn về vai trò của sách đối với học sinh trong thời đại số.",
     "Dàn ý: sách cung cấp tri thức hệ thống, rèn tư duy và ngôn ngữ; thời đại số nhiều nguồn "
     "thông tin nhanh nhưng dễ hời hợt; cần kết hợp đọc sách với khai thác công nghệ có chọn lọc."),
    ("Phân tích nghệ thuật xây dựng nhân vật anh thanh niên trong truyện ngắn về Sa Pa.",
     "Dàn ý: nhân vật hiện ra qua lời kể của người khác và hành động cụ thể; vẻ đẹp khiêm nhường, "
     "say mê công việc; ý nghĩa về lí tưởng sống của tuổi trẻ."),
    ("Nêu suy nghĩ về hiện tượng học sinh ngại phát biểu trong giờ học.",
     "Dàn ý: biểu hiện, nguyên nhân (sợ sai, thiếu tự tin, thói quen thụ động); hậu quả; "
     "giải pháp từ bản thân, thầy cô và tập thể lớp."),
    ("Phân tích cảm xúc của nhà thơ trước thời khắc giao mùa trong một bài thơ đã học.",
     "Dàn ý: cảm nhận tinh tế qua hình ảnh thiên nhiên; sự chuyển biến tâm trạng; "
     "suy ngẫm về thời gian và đời người."),
    ("Bàn về ý nghĩa của lòng biết ơn trong cuộc sống học đường.",
     "Dàn ý: biết ơn thầy cô, cha mẹ, bạn bè; biểu hiện cụ thể; phê phán thái độ vô ơn; bài học bản thân."),
    ("Phân tích vẻ đẹp của người phụ nữ trong truyện trung đại đã học.",
     "Dàn ý: phẩm chất thủy chung, giàu đức hi sinh; số phận nhiều oan khuất; "
     "tấm lòng nhân đạo của tác giả."),
    ("Nêu suy nghĩ về việc sử dụng mạng xã hội của học sinh hiện nay.",
     "Dàn ý: mặt tích cực (học tập, kết nối); mặt tiêu cực (lãng phí thời gian, tin giả, bắt nạt mạng); "
     "cách sử dụng văn minh, có kiểm soát."),
    ("Phân tích hình ảnh vầng trăng trong một bài thơ đã học và ý nghĩa biểu tượng của nó.",
     "Dàn ý: trăng gắn với kỉ niệm gian khổ; trăng thành tri kỉ, nhắc nhở nghĩa tình; "
     "bài học sống thủy chung, không quên quá khứ."),
    ("Bàn về tinh thần tự học của học sinh lớp 9 trong giai đoạn ôn thi.",
     "Dàn ý: tự học là chủ động nắm kiến thức; cách lập kế hoạch, tự kiểm tra; "
     "tránh học tủ, học vẹt; liên hệ bản thân."),
    ("Phân tích nghệ thuật miêu tả tâm lí nhân vật trong một truyện ngắn hiện đại đã học.",
     "Dàn ý: tâm lí bộc lộ qua hành động, lời nói, độc thoại; sự chuyển biến tâm trạng; "
     "hiệu quả nghệ thuật và chủ đề tác phẩm."),
    ("Nêu suy nghĩ về vai trò của gia đình đối với sự trưởng thành của mỗi người.",
     "Dàn ý: gia đình là nơi nuôi dưỡng tình cảm, nhân cách; sự quan tâm, giáo dục của cha mẹ; "
     "trách nhiệm của con cái; liên hệ bản thân."),
    ("Phân tích khát vọng cống hiến thầm lặng trong một bài thơ về mùa xuân đã học.",
     "Dàn ý: hình ảnh mùa xuân thiên nhiên và mùa xuân đất nước; ước nguyện làm 'mùa xuân nho nhỏ'; "
     "ý nghĩa về lẽ sống cống hiến."),
    ("Bàn về hiện tượng xả rác bừa bãi nơi công cộng và trách nhiệm của học sinh.",
     "Dàn ý: biểu hiện, nguyên nhân, hậu quả với môi trường và hình ảnh cộng đồng; "
     "giải pháp và hành động cụ thể của học sinh."),
    ("Phân tích tình đồng đội của người lính qua một bài thơ đã học.",
     "Dàn ý: hoàn cảnh gian khổ chung; sự chia sẻ vật chất và tinh thần; "
     "hình ảnh thơ giản dị mà xúc động."),
    ("Nêu suy nghĩ về câu nói: 'Thất bại là mẹ thành công' đối với học sinh.",
     "Dàn ý: giải thích nghĩa câu nói; thất bại cho bài học nếu biết rút kinh nghiệm; "
     "phê phán thái độ bỏ cuộc; liên hệ bản thân."),
    ("Phân tích vẻ đẹp lao động của con người qua một bài thơ về biển đã học.",
     "Dàn ý: không gian biển đêm; nhịp lao động khẩn trương, vui tươi; "
     "niềm tin vào cuộc sống và tương lai."),
    ("Bàn về văn hóa xếp hàng nơi công cộng.",
     "Dàn ý: biểu hiện văn minh, tôn trọng người khác; thực trạng chen lấn; "
     "ý nghĩa và cách rèn thói quen."),
    ("Phân tích nhân vật người mẹ trong một bài thơ về kháng chiến đã học.",
     "Dàn ý: hình ảnh mẹ địu con làm việc, tham gia kháng chiến; tình mẫu tử gắn với tình yêu nước; "
     "nghệ thuật điệp khúc ru."),
    ("Nêu suy nghĩ về việc giữ gìn tiếng Việt trong giao tiếp của giới trẻ.",
     "Dàn ý: tiếng Việt là bản sắc; hiện tượng lạm dụng tiếng nước ngoài, viết tắt tùy tiện; "
     "cách sử dụng ngôn ngữ trong sáng, phù hợp hoàn cảnh."),
    ("Phân tích ý nghĩa của chi tiết chiếc lược ngà trong truyện ngắn cùng tên.",
     "Dàn ý: chiếc lược là kỉ vật chứa tình cha; quá trình làm lược thể hiện sự tỉ mỉ, yêu thương; "
     "chi tiết gây xúc động và kết nối hai thế hệ."),
    ("Bàn về ý nghĩa của việc tham gia hoạt động tình nguyện đối với học sinh.",
     "Dàn ý: giúp đỡ cộng đồng; rèn kĩ năng, lòng nhân ái; tránh làm hình thức; liên hệ bản thân."),
]


def van_essay(i, topic):
    prompt, outline = VAN_ESSAY_PROMPTS[i % len(VAN_ESSAY_PROMPTS)]
    return dict(topic="nghi-luan-van-hoc" if i % 2 == 0 else "nghi-luan-xa-hoi",
                question=prompt + " Viết bài văn hoàn chỉnh (khoảng 400–600 chữ).",
                options=[], answer=outline,
                explanation="Chấm theo các tiêu chí: xác định đúng vấn đề, bố cục rõ, "
                            "luận điểm kèm dẫn chứng/phân tích chi tiết, diễn đạt mạch lạc.")


VAN_STATEMENTS = {  # topic -> [(nhận định, đúng?, giải thích)]
 "doc-hieu": [
    ("Ý chính của đoạn văn là điều đoạn văn hướng tới, không phải một chi tiết lẻ", True,
     "Chi tiết chỉ minh họa cho ý chính."),
    ("Trả lời câu hỏi đọc hiểu nên dựa vào cảm nhận cá nhân hơn là chi tiết trong văn bản", False,
     "Căn cứ trả lời phải nằm trong văn bản."),
    ("Nghĩa của từ trong văn bản cần hiểu theo ngữ cảnh cụ thể", True,
     "Cùng một từ có thể mang nghĩa khác nhau tùy ngữ cảnh."),
    ("Câu hỏi suy luận yêu cầu chép lại nguyên văn một câu trong đoạn", False,
     "Suy luận là rút ra điều không nói trực tiếp từ các chi tiết."),
    ("Nhan đề thường gợi ý nội dung hoặc chủ đề của văn bản", True,
     "Nhan đề là chìa khóa đầu tiên để nắm văn bản."),
    ("Mọi chi tiết trong đoạn văn đều quan trọng như nhau", False,
     "Cần phân biệt chi tiết chính và chi tiết phụ."),
    ("Biện pháp tu từ trong văn bản cần nêu kèm tác dụng của nó", True,
     "Chỉ gọi tên biện pháp là chưa đủ."),
    ("Đọc lướt nhan đề và câu đầu, câu cuối giúp nắm ý chính nhanh hơn", True,
     "Đây là kĩ năng đọc hiểu cơ bản."),
    ("Nhân vật chính luôn là người xuất hiện đầu tiên trong truyện", False,
     "Nhân vật chính là người giữ vai trò trung tâm của cốt truyện."),
    ("Quan điểm của tác giả có thể suy ra từ cách chọn chi tiết và giọng điệu", True,
     "Giọng điệu và chi tiết bộc lộ thái độ của tác giả.")],
 "tieng-viet": [
    ("So sánh thường có từ so sánh như 'như', 'là', 'tựa'", True,
     "Đó là dấu hiệu hình thức phổ biến của so sánh."),
    ("Ẩn dụ và so sánh hoàn toàn giống nhau", False,
     "Ẩn dụ gọi tên sự vật này bằng tên sự vật khác, không có từ so sánh."),
    ("Nhân hóa là gán đặc điểm, hành động của người cho vật", True,
     "Đó là định nghĩa của nhân hóa."),
    ("Điệp ngữ chỉ dùng để kéo dài câu văn", False,
     "Điệp ngữ nhằm nhấn mạnh ý và tạo nhịp điệu."),
    ("Trạng ngữ có thể đứng ở đầu, giữa hoặc cuối câu", True,
     "Vị trí trạng ngữ linh hoạt tùy ý nhấn mạnh."),
    ("Mọi câu đều phải có đủ chủ ngữ và vị ngữ", False,
     "Câu đặc biệt và câu rút gọn không đủ hai thành phần chính."),
    ("Thành ngữ và tục ngữ là một", False,
     "Thành ngữ là cụm từ, tục ngữ là câu hoàn chỉnh đúc kết kinh nghiệm."),
    ("Từ tượng thanh mô phỏng âm thanh của tự nhiên, con người", True,
     "Ví dụ: róc rách, ì ầm, ha hả."),
    ("Nghĩa hàm ẩn là nghĩa được nói trực tiếp bằng từ ngữ", False,
     "Đó là nghĩa tường minh; hàm ẩn phải suy ra."),
    ("Phép thế dùng đại từ thay cho từ ngữ đã xuất hiện", True,
     "Giúp tránh lặp và liên kết câu.")],
 "nghi-luan-xa-hoi": [
    ("Bài nghị luận xã hội cần giải thích khái niệm trước khi phân tích", True,
     "Giải thích giúp xác định đúng phạm vi bàn luận."),
    ("Dẫn chứng bịa đặt vẫn được chấp nhận nếu hay", False,
     "Dẫn chứng phải xác thực."),
    ("Phản biện giúp bài viết nhìn vấn đề toàn diện hơn", True,
     "Tránh cái nhìn một chiều."),
    ("Kết bài nên đưa thêm luận điểm mới để bài phong phú", False,
     "Kết bài không thêm ý mới chưa phân tích."),
    ("Mỗi luận điểm nên triển khai thành một đoạn văn", True,
     "Giúp bố cục rõ ràng, mạch lạc."),
    ("Liên hệ bản thân chỉ cần viết chung chung", False,
     "Cần nêu hành động, bài học cụ thể."),
    ("Nghị luận xã hội chỉ bàn về hiện tượng tiêu cực", False,
     "Còn bàn về tư tưởng, đạo lí và hiện tượng tích cực."),
    ("Câu chủ đề giúp người đọc nắm ý chính của đoạn", True,
     "Đoạn văn triển khai quanh câu chủ đề."),
    ("Chỉ nêu ý kiến mà không phân tích vẫn là bài nghị luận tốt", False,
     "Nghị luận cần lí lẽ và dẫn chứng thuyết phục."),
    ("Mở bài cần giới thiệu được vấn đề sẽ bàn luận", True,
     "Đó là nhiệm vụ chính của mở bài.")],
 "nghi-luan-van-hoc": [
    ("Phân tích tác phẩm phải bám vào chi tiết cụ thể", True,
     "Nhận xét không có chi tiết đỡ lưng sẽ chung chung."),
    ("Tóm tắt cốt truyện thay cho phân tích là cách làm đúng", False,
     "Tóm tắt chỉ là bước chuẩn bị, không phải phân tích."),
    ("Nghệ thuật và nội dung của tác phẩm gắn bó với nhau", True,
     "Hình thức nghệ thuật phục vụ biểu đạt nội dung."),
    ("Trích dẫn dài mà không nhận xét vẫn đạt điểm cao", False,
     "Trích dẫn cần kèm phân tích."),
    ("Giọng điệu là yếu tố quan trọng khi phân tích thơ", True,
     "Giọng điệu bộc lộ cảm xúc, thái độ của nhà thơ."),
    ("Nhân vật chỉ cần phân tích ngoại hình", False,
     "Cần phân tích hành động, lời nói, tâm lí, mối quan hệ."),
    ("Hoàn cảnh sáng tác giúp hiểu sâu hơn tác phẩm", True,
     "Tác phẩm gắn với thời đại ra đời."),
    ("Mọi tác phẩm đều chỉ có một cách hiểu duy nhất", False,
     "Văn học giàu tính đa nghĩa, miễn là có căn cứ."),
    ("Dàn ý trước khi viết giúp bài phân tích mạch lạc", True,
     "Tránh viết lan man, trùng lặp."),
    ("Kết bài nghị luận văn học nên khẳng định giá trị tác phẩm", True,
     "Đồng thời nêu cảm nghĩ của người viết.")],
 "tac-pham-lop-9": [
    ("'Lặng lẽ Sa Pa' là truyện ngắn của Nguyễn Thành Long", True,
     "Nhân vật trung tâm là anh thanh niên làm khí tượng."),
    ("'Truyện Kiều' viết bằng chữ Quốc ngữ", False,
     "Truyện Kiều viết bằng chữ Nôm, thể lục bát."),
    ("'Đồng chí' là bài thơ của Chính Hữu", True,
     "Viết về tình đồng đội trong kháng chiến chống Pháp."),
    ("'Chiếc lược ngà' kể về tình bạn của hai người lính", False,
     "Truyện kể về tình cha con ông Sáu và bé Thu."),
    ("'Sang thu' của Hữu Thỉnh viết về thời khắc giao mùa", True,
     "Cảm nhận tinh tế sự chuyển biến của thiên nhiên."),
    ("'Làng' của Kim Lân có nhân vật chính là ông Hai", True,
     "Ông Hai yêu làng gắn với yêu nước."),
    ("'Bài thơ về tiểu đội xe không kính' viết về người lính lái xe", True,
     "Tác giả Phạm Tiến Duật, viết về Trường Sơn."),
    ("'Chuyện người con gái Nam Xương' thuộc thể loại truyện ngắn hiện đại", False,
     "Đây là truyện truyền kỳ trung đại của Nguyễn Dữ."),
    ("'Mùa xuân nho nhỏ' thể hiện khát vọng cống hiến", True,
     "Tác giả Thanh Hải, viết không lâu trước khi qua đời."),
    ("Danh mục tác phẩm lớp 9 giống hệt nhau ở mọi bộ sách", False,
     "Các bộ sách theo chương trình mới có lựa chọn tác phẩm khác nhau.")],
 "mo-ket-bai-tieu-chi-cham": [
    ("Mở bài trực tiếp giới thiệu thẳng vấn đề cần bàn", True,
     "Không dẫn dắt vòng vo."),
    ("Mở bài gián tiếp không cần nêu vấn đề", False,
     "Dẫn dắt từ xa nhưng vẫn phải vào được vấn đề."),
    ("Kết bài không nên lặp lại nguyên văn mở bài", True,
     "Cần khẳng định lại bằng cách diễn đạt mới, thêm cảm nghĩ."),
    ("Chính tả và ngữ pháp là một tiêu chí chấm bài viết", True,
     "Diễn đạt trong sáng giúp bài đạt điểm tốt."),
    ("Bài viết càng dài càng được điểm cao", False,
     "Điểm phụ thuộc vào nội dung, bố cục, diễn đạt, không chỉ độ dài."),
    ("Xác định đúng yêu cầu đề là bước đầu tiên khi làm bài", True,
     "Lạc đề sẽ mất phần lớn điểm."),
    ("Đoạn văn 200 chữ được phép chia thành nhiều đoạn nhỏ", False,
     "Yêu cầu một đoạn văn nghĩa là không tách đoạn."),
    ("Dành vài phút cuối soát lại bài giúp tránh lỗi đáng tiếc", True,
     "Soát chính tả, dấu câu, ý còn thiếu."),
    ("Sáng tạo trong bài viết là bịa ra dẫn chứng mới", False,
     "Sáng tạo là cách nhìn, cách diễn đạt riêng trên cơ sở đúng đắn."),
    ("Bố cục ba phần là yêu cầu cơ bản của bài văn nghị luận", True,
     "Mở bài, thân bài, kết bài rõ ràng.")],
}


def van_true_false(i, topic):
    bank = VAN_STATEMENTS[topic]
    trues = [s for s in bank if s[1]]
    falses = [s for s in bank if not s[1]]
    tcombos = list(combinations(range(len(trues)), 2))
    fcombos = list(combinations(range(len(falses)), 2))
    k = i // len(VAN_TOPICS)
    picked = [trues[j] for j in tcombos[k % len(tcombos)]] + \
             [falses[j] for j in fcombos[(k * 3) % len(fcombos)]]
    items, ans, expl = true_false(picked)
    name = NAMES[i % len(NAMES)]
    return dict(question=f"Trong giờ ôn tập chuyên đề \"{TOPIC_NAME[topic]}\", nhóm của {name} "
                         f"đưa ra 4 nhận định sau. Hãy xét tính đúng (Đ) / sai (S) của từng nhận định:",
                options=[], items=items, answer=ans, explanation=expl)


def van_match(i, topic):
    kind, k = i % 4, i // 4
    if kind == 0:
        pairs = [(VAN_WORKS[(k + 4 * j) % len(VAN_WORKS)][0],
                  VAN_WORKS[(k + 4 * j) % len(VAN_WORKS)][1]) for j in range(4)]
        q = "Ghép mỗi tác phẩm ở cột trái với tác giả đúng ở cột phải:"
        topic = "tac-pham-lop-9"
    elif kind == 1:
        pairs = [(VAN_TERMS[(k + 4 * j) % len(VAN_TERMS)][0],
                  VAN_TERMS[(k + 4 * j) % len(VAN_TERMS)][1][0].upper() + VAN_TERMS[(k + 4 * j) % len(VAN_TERMS)][1][1:]) for j in range(4)]
        q = "Ghép mỗi thuật ngữ Tiếng Việt ở cột trái với định nghĩa đúng ở cột phải:"
        topic = "tieng-viet"
    elif kind == 2:
        seen, pairs = set(), []
        j = 0
        while len(pairs) < 4:
            sent, device, _ = VAN_DEVICES[(k + j) % len(VAN_DEVICES)]
            if device not in seen:
                seen.add(device)
                pairs.append((device, f"\"{sent}\""))
            j += 1
        q = "Ghép mỗi biện pháp tu từ ở cột trái với câu ví dụ đúng ở cột phải:"
        topic = "tieng-viet"
    else:
        pairs = [(VAN_WORKS[(k + 4 * j + 1) % len(VAN_WORKS)][0],
                  VAN_WORKS[(k + 4 * j + 1) % len(VAN_WORKS)][2][0].upper() + VAN_WORKS[(k + 4 * j + 1) % len(VAN_WORKS)][2][1:]) for j in range(4)]
        q = "Ghép mỗi tác phẩm ở cột trái với nội dung/thể loại đúng ở cột phải:"
        topic = "tac-pham-lop-9"
    items, opts, ans = shuffled_pairs(pairs)
    expl = "; ".join(f"{a} → {b}" for a, b in pairs) + "."
    return dict(topic=topic, question=q + f" (bộ số {i+1})", options=opts,
                items=items, answer=ans, explanation=expl)


def van_cloze(i, topic):
    kind, k = i % 3, i // 3
    if kind == 0:
        term, definition = VAN_TERMS[k % len(VAN_TERMS)]
        return dict(topic="tieng-viet",
                    question=f"Điền vào chỗ trống: ____ là {definition}. "
                             f"Khái niệm này thuộc phần kiến thức ____ của môn Ngữ văn.",
                    options=[], items=["Thuật ngữ cần điền", "Phần kiến thức: Tiếng Việt hay Văn học"],
                    answer=f"{term};;Tiếng Việt/tiếng Việt",
                    explanation=f"Đó là định nghĩa của {term.lower()}, thuộc phần Tiếng Việt.")
    if kind == 1:
        work, author, note = VAN_WORKS[k % len(VAN_WORKS)]
        return dict(topic="tac-pham-lop-9",
                    question=f"Điền vào chỗ trống: Tác phẩm ____ ({note}) là sáng tác của nhà văn/nhà thơ ____.",
                    options=[], items=["Tên tác phẩm", "Tên tác giả"],
                    answer=f"{work};;{author}",
                    explanation=f"\"{work}\" là tác phẩm của {author}.")
    sent, device, expl = VAN_DEVICES[k % len(VAN_DEVICES)]
    return dict(topic="tieng-viet",
                question=f"Điền vào chỗ trống: Câu \"{sent}\" sử dụng biện pháp tu từ ____. "
                         f"Biện pháp này thuộc nhóm kiến thức ____ của môn Ngữ văn.",
                options=[], items=["Tên biện pháp tu từ", "Phần kiến thức: Tiếng Việt hay Văn học"],
                answer=f"{device};;Tiếng Việt/tiếng Việt",
                explanation=expl)


# 16 đoạn đọc hiểu gốc, mỗi đoạn 4 câu: (đoạn văn, [(câu hỏi, đúng, [nhiễu], giải thích)])
VAN_PASSAGES = [
 ("Mỗi sáng, bà Năm đều dậy từ khi trời còn tối để nhóm bếp nấu chè đậu xanh bán ở đầu ngõ. "
  "Gánh chè của bà không lớn, nhưng ai ghé qua cũng được bà múc thêm một muỗng. Bà bảo, bán chè "
  "là để có việc làm, còn niềm vui là nhìn thấy người ta ăn ngon miệng. Nhiều học sinh đi học sớm "
  "vẫn ghé lại chào bà một tiếng trước khi vào lớp.",
  [("Chi tiết nào cho thấy bà Năm là người hào phóng?",
    "Bà múc thêm một muỗng chè cho khách", ["Bà dậy từ khi trời còn tối",
    "Bà bán chè ở đầu ngõ", "Gánh chè của bà không lớn"],
    "Múc thêm chè cho khách thể hiện sự hào phóng, rộng rãi."),
   ("Niềm vui của bà Năm khi bán chè là gì?",
    "Nhìn thấy người ta ăn ngon miệng", ["Kiếm được nhiều tiền", "Được học sinh chào hỏi",
    "Dậy sớm mỗi ngày"], "Bà tự nói niềm vui là nhìn người ta ăn ngon miệng."),
   ("Nội dung chính của đoạn văn là gì?",
    "Vẻ đẹp giản dị, nhân hậu của bà Năm bán chè",
    ["Cách nấu chè đậu xanh ngon", "Cuộc sống của học sinh đi học sớm",
     "Nghề bán hàng rong ở đầu ngõ"],
    "Đoạn văn tập trung khắc họa tính cách nhân hậu của bà Năm."),
   ("Từ 'ghé' trong đoạn văn gần nghĩa nhất với từ nào?",
    "Tạt qua, dừng lại một lúc", ["Chạy qua thật nhanh", "Ở lại lâu dài", "Tránh xa"],
    "'Ghé' chỉ việc dừng lại một thời gian ngắn.")]),
 ("Thư viện của trường nằm ở tầng hai, cạnh phòng thí nghiệm. Ngoài sách giáo khoa và sách tham khảo, "
  "thư viện còn có một góc đọc dành cho truyện tranh và tạp chí khoa học. Cô thủ thư luôn cập nhật "
  "danh mục sách mới trên bảng tin. Nhờ vậy, nhiều bạn học sinh đã hình thành thói quen mượn sách "
  "vào giờ ra chơi thay vì chỉ dùng điện thoại.",
  [("Thư viện của trường nằm ở đâu?",
    "Tầng hai, cạnh phòng thí nghiệm", ["Tầng một, cạnh căng tin", "Sau sân trường",
    "Cạnh phòng giáo viên"], "Đoạn văn nêu rõ vị trí thư viện."),
   ("Góc đọc của thư viện dành cho loại ấn phẩm nào?",
    "Truyện tranh và tạp chí khoa học", ["Sách giáo khoa", "Báo tường của lớp",
    "Từ điển ngoại ngữ"], "Đoạn văn nhắc góc đọc truyện tranh và tạp chí khoa học."),
   ("Thói quen mới của nhiều học sinh nhờ thư viện là gì?",
    "Mượn sách vào giờ ra chơi", ["Dùng điện thoại nhiều hơn", "Đọc sách trong giờ học",
    "Mua sách mới mỗi tuần"], "Các bạn mượn sách giờ ra chơi thay vì chỉ dùng điện thoại."),
   ("Mục đích chính của đoạn văn là gì?",
    "Giới thiệu thư viện và tác dụng của nó với học sinh",
    ["Hướng dẫn cách mượn sách", "Kể chuyện cô thủ thư", "Phê phán việc dùng điện thoại"],
    "Đoạn văn giới thiệu thư viện và ảnh hưởng tích cực của nó.")]),
 ("Khi cơn mưa rào ập đến, cả cánh đồng như bừng tỉnh. Những giọt mưa gõ lộp bộp trên lá sen, "
  "mặt ruộng loang loáng nước. Đàn cò trắng vội bay về tổ, tiếng ếch nhái râm ran khắp bờ mương. "
  "Sau cơn mưa, không khí trong lành, mùi đất ẩm quyện với hương lúa non khiến ai đi qua cũng "
  "muốn hít một hơi thật sâu.",
  [("Hình ảnh nào cho thấy cơn mưa đến bất ngờ, dữ dội?",
    "Mưa rào ập đến, gõ lộp bộp trên lá sen", ["Đàn cò bay về tổ", "Hương lúa non thoang thoảng",
    "Không khí trong lành sau mưa"], "'Ập đến' và tiếng mưa 'lộp bộp' gợi sự bất ngờ, mạnh."),
   ("Sau cơn mưa, khung cảnh cánh đồng có đặc điểm gì?",
    "Không khí trong lành, mùi đất ẩm quyện hương lúa non",
    ["Nắng gắt và khô hạn", "Nước ngập trắng xóa mọi nơi", "Im lặng, không một tiếng động"],
    "Đoạn văn miêu tả không khí trong lành sau mưa."),
   ("Biện pháp tu từ nào được dùng trong câu 'cả cánh đồng như bừng tỉnh'?",
    "So sánh kết hợp nhân hóa", ["Điệp ngữ", "Liệt kê", "Nói quá"],
    "Cánh đồng được so sánh như con người 'bừng tỉnh' (nhân hóa)."),
   ("Cảm xúc chủ đạo của người viết trước cảnh mưa trên đồng là gì?",
    "Yêu thích, thư thái trước thiên nhiên",
    ["Sợ hãi cơn mưa", "Buồn bã, chán nản", "Thờ ơ, không quan tâm"],
    "Chi tiết 'muốn hít một hơi thật sâu' cho thấy cảm xúc thư thái, yêu thích.")]),
 ("Đội tình nguyện của trường em gồm ba mươi thành viên. Mỗi tháng, đội tổ chức một buổi dọn vệ sinh "
  "khu phố và thăm hỏi các cụ già neo đơn. Công việc không nặng nhọc nhưng đòi hỏi sự đều đặn. "
  "Thầy phụ trách thường nhắc: làm tình nguyện không phải để chụp ảnh đăng mạng, mà để học cách "
  "sống có trách nhiệm với cộng đồng.",
  [("Đội tình nguyện của trường có bao nhiêu thành viên?",
    "Ba mươi thành viên", ["Hai mươi thành viên", "Bốn mươi thành viên", "Mười lăm thành viên"],
    "Đoạn văn nêu rõ đội gồm ba mươi thành viên."),
   ("Hoạt động hằng tháng của đội tình nguyện là gì?",
    "Dọn vệ sinh khu phố và thăm các cụ già neo đơn",
    ["Tổ chức hội chợ", "Dạy học cho trẻ em", "Trồng cây trong trường"],
    "Hai hoạt động được nêu trong đoạn văn."),
   ("Theo thầy phụ trách, mục đích đúng của tình nguyện là gì?",
    "Học cách sống có trách nhiệm với cộng đồng",
    ["Chụp ảnh đăng mạng xã hội", "Được cộng điểm thi đua", "Làm quen nhiều bạn mới"],
    "Thầy nhấn mạnh trách nhiệm với cộng đồng, không phải hình thức."),
   ("Yêu cầu quan trọng nhất của công việc tình nguyện trong đoạn văn là gì?",
    "Sự đều đặn, bền bỉ", ["Sức khỏe tốt", "Nhiều tiền quyên góp", "Kĩ năng chụp ảnh"],
    "Đoạn văn nói công việc 'đòi hỏi sự đều đặn'.")]),
 ("Chiếc xe đạp cũ của ông nội đã theo ông hơn ba mươi năm. Khung xe sơn lại nhiều lần, "
  "chuông xe kêu leng keng mỗi khi qua ổ gà. Ông bảo chiếc xe không chỉ là phương tiện, "
  "nó còn chở theo bao kỉ niệm: những buổi đưa bà đi chợ, những lần chở cháu đến trường. "
  "Dù con cháu mua xe máy mới, ông vẫn giữ chiếc xe đạp như một người bạn già.",
  [("Chiếc xe đạp đã gắn bó với ông nội bao lâu?",
    "Hơn ba mươi năm", ["Mười năm", "Hai mươi năm", "Năm năm"],
    "Đoạn văn nói xe theo ông hơn ba mươi năm."),
   ("Vì sao ông nội giữ chiếc xe đạp cũ dù đã có xe máy mới?",
    "Vì xe chở theo nhiều kỉ niệm, như một người bạn già",
    ["Vì xe đạp chạy nhanh hơn", "Vì ông không biết đi xe máy", "Vì xe đạp còn rất mới"],
    "Giá trị kỉ niệm khiến ông không nỡ bỏ xe."),
   ("Chi tiết 'chuông xe kêu leng keng' thuộc loại từ nào?",
    "Từ tượng thanh", ["Từ tượng hình", "Thành ngữ", "Từ đồng âm"],
    "'Leng keng' mô phỏng âm thanh của chuông."),
   ("Chủ đề chính của đoạn văn là gì?",
    "Sự gắn bó, trân trọng kỉ niệm của ông nội với chiếc xe đạp",
    ["Cách sửa xe đạp cũ", "Ưu điểm của xe máy mới", "Kỉ niệm đi chợ của bà"],
    "Đoạn văn xoay quanh tình cảm của ông với chiếc xe.")]),
 ("Học sinh lớp 9 thường cảm thấy áp lực khi kì thi vào lớp 10 đến gần. Áp lực một phần đến từ "
  "lượng kiến thức lớn, một phần từ kì vọng của gia đình. Tuy nhiên, nếu biết lập kế hoạch ôn tập, "
  "chia nhỏ mục tiêu theo tuần và dành thời gian nghỉ ngơi hợp lí, các em hoàn toàn có thể biến "
  "áp lực thành động lực. Điều quan trọng là không học dồn vào những ngày cuối cùng.",
  [("Nguyên nhân gây áp lực cho học sinh lớp 9 được nêu trong đoạn văn là gì?",
    "Lượng kiến thức lớn và kì vọng của gia đình",
    ["Bài tập quá ít", "Trường học quá xa", "Bạn bè cạnh tranh"],
    "Đoạn văn nêu hai nguyên nhân chính."),
   ("Cách biến áp lực thành động lực theo đoạn văn là gì?",
    "Lập kế hoạch, chia nhỏ mục tiêu, nghỉ ngơi hợp lí",
    ["Học dồn vào ngày cuối", "Bỏ qua các môn khó", "Thức khuya liên tục"],
    "Kế hoạch khoa học giúp kiểm soát áp lực."),
   ("Điều đoạn văn khuyên học sinh tránh là gì?",
    "Học dồn vào những ngày cuối cùng", ["Lập kế hoạch ôn tập", "Nghỉ ngơi hợp lí",
    "Chia nhỏ mục tiêu"], "Học dồn khiến kiến thức không vững, tăng áp lực."),
   ("Giọng điệu của đoạn văn là gì?",
    "Khuyên nhủ, động viên", ["Phê phán gay gắt", "Hài hước, châm biếm", "Lạnh lùng, xa cách"],
    "Đoạn văn đưa lời khuyên tích cực cho học sinh.")]),
 ("Con diều giấy do chính tay Minh làm bay cao nhất trong buổi chiều thả diều ở bãi đất trống. "
  "Minh đã mất cả tuần để vót nan tre, dán giấy và cân chỉnh dây lèo. Khi diều cất cánh, "
  "cậu hồi hộp nhìn theo từng nhịp chao liệng. Niềm vui của Minh không chỉ là diều bay cao, "
  "mà là cảm giác tự tay làm ra một món đồ chơi hoàn chỉnh.",
  [("Minh mất bao lâu để làm con diều?",
    "Cả một tuần", ["Một buổi chiều", "Ba ngày", "Một tháng"],
    "Đoạn văn nói Minh mất cả tuần vót nan, dán giấy, cân chỉnh."),
   ("Niềm vui lớn nhất của Minh là gì?",
    "Tự tay làm ra món đồ chơi hoàn chỉnh",
    ["Diều bay cao nhất", "Được bạn bè khen", "Thả diều ở bãi đất trống"],
    "Đoạn văn nhấn mạnh niềm vui tự làm ra sản phẩm."),
   ("Từ 'chao liệng' gợi tả điều gì?",
    "Dáng diều nghiêng qua lại trên không", ["Tiếng diều kêu", "Màu sắc của diều",
    "Độ dài của dây diều"], "'Chao liệng' là từ tượng hình tả dáng bay."),
   ("Đoạn văn ca ngợi phẩm chất nào của Minh?",
    "Kiên trì, khéo tay và biết tự lập",
    ["Nhanh nhẹn, hoạt bát", "Hào phóng, tốt bụng", "Dũng cảm, gan dạ"],
    "Việc tự làm diều trong một tuần thể hiện sự kiên trì, khéo léo.")]),
 ("Rừng ngập mặn ven biển đóng vai trò như một bức tường xanh bảo vệ đê điều trước sóng bão. "
  "Rễ cây đước, cây mắm giữ đất, giảm xói lở và là nơi sinh sống của nhiều loài thủy sản. "
  "Khi rừng bị chặt phá để nuôi trồng thủy sản ồ ạt, bờ biển mất đi lá chắn tự nhiên, "
  "thiệt hại do bão lũ tăng lên rõ rệt. Bảo vệ rừng ngập mặn chính là bảo vệ sinh kế lâu dài "
  "của người dân ven biển.",
  [("Vai trò của rừng ngập mặn được nêu đầu tiên là gì?",
    "Bảo vệ đê điều trước sóng bão", ["Cung cấp gỗ xây nhà", "Làm nơi du lịch",
    "Nuôi trồng thủy sản"], "Rừng như 'bức tường xanh' chắn sóng bão."),
   ("Hậu quả của việc chặt phá rừng ngập mặn là gì?",
    "Bờ biển mất lá chắn, thiệt hại bão lũ tăng",
    ["Thủy sản tăng nhanh", "Đất đai màu mỡ hơn", "Khí hậu mát mẻ hơn"],
    "Đoạn văn nêu rõ hậu quả khi mất rừng."),
   ("Hình ảnh 'bức tường xanh' là biện pháp tu từ nào?",
    "Ẩn dụ", ["Điệp ngữ", "Liệt kê", "Nói quá"],
    "Gọi rừng ngập mặn là 'bức tường xanh' dựa trên chức năng che chắn."),
   ("Thông điệp chính của đoạn văn là gì?",
    "Bảo vệ rừng ngập mặn là bảo vệ sinh kế lâu dài",
    ["Nên mở rộng nuôi trồng thủy sản", "Rừng ngập mặn không quan trọng",
    "Chỉ nhà nước mới bảo vệ được rừng"],
    "Câu kết đoạn văn khẳng định thông điệp này.")]),
 ("Buổi sáng ở chợ quê bắt đầu từ khi gà gáy canh tư. Người bán rau quả từ các thôn lân cận "
  "gánh hàng đến, bày biện thành từng sạp nhỏ. Tiếng mời chào, tiếng mặc cả hòa với mùi thơm "
  "của bánh nóng, cà phê vỉa hè. Chợ quê không chỉ là nơi mua bán, đó còn là nơi gặp gỡ, "
  "trao đổi tin tức của cả vùng.",
  [("Chợ quê bắt đầu họp từ lúc nào?",
    "Từ khi gà gáy canh tư", ["Khi mặt trời lên cao", "Buổi trưa", "Chiều tối"],
    "Đoạn văn mở đầu bằng mốc thời gian này."),
   ("Ngoài mua bán, chợ quê còn có vai trò gì?",
    "Nơi gặp gỡ, trao đổi tin tức của cả vùng",
    ["Nơi tổ chức lễ hội", "Nơi học tập của trẻ em", "Nơi biểu diễn văn nghệ"],
    "Câu cuối đoạn văn nêu vai trò giao lưu của chợ."),
   ("Chi tiết nào gợi không khí nhộn nhịp của chợ quê?",
    "Tiếng mời chào, mặc cả hòa với mùi bánh nóng",
    ["Gà gáy canh tư", "Sạp hàng nhỏ", "Người bán từ thôn lân cận"],
    "Âm thanh và mùi hương tạo không khí nhộn nhịp."),
   ("Đoạn văn chủ yếu sử dụng phương thức biểu đạt nào?",
    "Miêu tả", ["Nghị luận", "Thuyết minh khoa học", "Tự sự có cốt truyện"],
    "Đoạn văn vẽ lại cảnh chợ quê bằng chi tiết miêu tả.")]),
 ("Khi được hỏi về bí quyết học giỏi môn Toán, Lan chỉ cười và chỉ vào cuốn sổ tay dày cộp. "
  "Trong sổ, Lan ghi lại mọi bài toán làm sai cùng nguyên nhân sai và cách sửa. Cuối mỗi tuần, "
  "Lan làm lại các bài đó mà không nhìn lời giải. Nhờ vậy, những lỗi cũ hiếm khi lặp lại, "
  "và Lan tự tin hơn hẳn trong các bài kiểm tra.",
  [("Bí quyết học Toán của Lan nằm ở đâu?",
    "Cuốn sổ ghi lại bài làm sai và cách sửa",
    ["Học thêm nhiều lớp", "Làm bài tập thật nhanh", "Chỉ học thuộc công thức"],
    "Lan ghi lỗi sai, nguyên nhân và cách sửa vào sổ tay."),
   ("Cuối mỗi tuần, Lan làm gì với các bài toán đã sai?",
    "Làm lại mà không nhìn lời giải", ["Chép lại lời giải", "Bỏ qua, học bài mới",
    "Nhờ bạn làm hộ"], "Làm lại độc lập giúp kiểm tra mức độ hiểu bài."),
   ("Kết quả của phương pháp học của Lan là gì?",
    "Lỗi cũ hiếm khi lặp lại, tự tin hơn khi kiểm tra",
    ["Luôn đạt điểm tuyệt đối", "Không cần học bài nữa", "Làm bài nhanh nhất lớp"],
    "Đoạn văn nêu kết quả này ở câu cuối."),
   ("Bài học rút ra từ câu chuyện của Lan là gì?",
    "Biết rút kinh nghiệm từ lỗi sai giúp tiến bộ bền vững",
    ["Chỉ người thông minh mới học giỏi Toán", "Sổ tay càng dày càng tốt",
    "Không nên làm bài khó"], "Phương pháp của Lan nhấn mạnh việc học từ lỗi sai.")]),
 ("Cây bàng trước sân trường đã hơn bốn mươi tuổi. Mùa xuân, lá bàng non xanh mướt; "
  "mùa hè, tán lá xòe rộng che mát cả khoảng sân; mùa thu, lá chuyển vàng rồi đỏ rực; "
  "mùa đông, cành trơ trụi khẳng khiu. Bao thế hệ học sinh đã ngồi dưới gốc bàng đọc sách, "
  "chơi đùa và chụp ảnh kỉ niệm ngày ra trường.",
  [("Cây bàng trước sân trường bao nhiêu tuổi?",
    "Hơn bốn mươi tuổi", ["Hơn mười tuổi", "Hơn hai mươi tuổi", "Hơn một trăm tuổi"],
    "Đoạn văn nêu rõ tuổi của cây bàng."),
   ("Vào mùa hè, cây bàng có đặc điểm gì?",
    "Tán lá xòe rộng che mát khoảng sân", ["Lá vàng rồi đỏ rực", "Cành trơ trụi khẳng khiu",
    "Lá non xanh mướt"], "Mỗi mùa cây bàng có một vẻ riêng được miêu tả."),
   ("Cây bàng gắn với kỉ niệm nào của học sinh?",
    "Đọc sách, chơi đùa, chụp ảnh ngày ra trường",
    ["Học thể dục dưới gốc cây", "Trồng cây vào đầu năm", "Hái quả bàng chín"],
    "Câu cuối đoạn văn liệt kê các kỉ niệm này."),
   ("Cách miêu tả cây bàng theo bốn mùa có tác dụng gì?",
    "Cho thấy vẻ đẹp thay đổi theo thời gian và sự gắn bó lâu dài",
    ["Làm đoạn văn dài hơn", "Giới thiệu các mùa trong năm", "So sánh với cây khác"],
    "Miêu tả theo mùa làm nổi bật sức sống và kỉ niệm gắn với cây.")]),
 ("Nhiều bạn trẻ hiện nay thích xem video ngắn trên mạng xã hội. Video ngắn giúp giải trí nhanh, "
  "cập nhật xu hướng, nhưng cũng dễ khiến người xem mất tập trung và khó đọc những nội dung dài. "
  "Các nhà giáo dục khuyên học sinh nên giới hạn thời gian xem, chọn lọc nội dung và dành thời gian "
  "cho việc đọc sách, vận động ngoài trời.",
  [("Ưu điểm của video ngắn được nêu trong đoạn văn là gì?",
    "Giải trí nhanh, cập nhật xu hướng", ["Giúp đọc sách nhanh hơn", "Tăng khả năng tập trung",
    "Thay thế việc học"], "Đoạn văn ghi nhận mặt tích cực của video ngắn."),
   ("Hạn chế của việc xem video ngắn quá nhiều là gì?",
    "Mất tập trung, khó đọc nội dung dài", ["Mắt sáng hơn", "Học giỏi hơn", "Ngủ ngon hơn"],
    "Đoạn văn nêu tác hại này."),
   ("Lời khuyên của các nhà giáo dục là gì?",
    "Giới hạn thời gian xem, chọn lọc nội dung, đọc sách và vận động",
    ["Cấm tuyệt đối mạng xã hội", "Xem video cả ngày", "Chỉ xem video giải trí"],
    "Lời khuyên cân bằng, không cực đoan."),
   ("Quan điểm của người viết về video ngắn là gì?",
    "Nhìn nhận cả mặt tích cực và tiêu cực",
    ["Hoàn toàn phản đối", "Hoàn toàn ủng hộ", "Không có quan điểm"],
    "Đoạn văn trình bày hai mặt của vấn đề.")]),
 ("Người thợ rèn già trong làng vẫn giữ lò rèn bên gốc đa từ thời cha ông để lại. "
  "Tiếng búa chan chát, ánh lửa đỏ rực và mùi sắt nóng là hình ảnh quen thuộc với lũ trẻ. "
  "Ông rèn dao, cuốc, liềm cho bà con, món nào cũng sắc bén, bền chắc. Ông bảo, nghề rèn "
  "dạy con người tính kiên nhẫn: sắt phải nung đủ lửa, gõ đủ nhịp mới thành hình.",
  [("Lò rèn của người thợ già nằm ở đâu?",
    "Bên gốc đa trong làng", ["Cạnh chợ huyện", "Sau nhà văn hóa", "Bên bờ sông"],
    "Đoạn văn nêu vị trí lò rèn."),
   ("Sản phẩm của lò rèn có đặc điểm gì?",
    "Sắc bén, bền chắc", ["Đẹp nhưng dễ gãy", "Chỉ để trang trí", "Giá rất rẻ"],
    "Dao, cuốc, liềm ông rèn đều sắc bén, bền chắc."),
   ("Bài học nghề rèn dạy con người theo lời ông là gì?",
    "Tính kiên nhẫn", ["Sự nhanh nhẹn", "Tính tiết kiệm", "Sự khéo léo bẩm sinh"],
    "Sắt phải nung đủ lửa, gõ đủ nhịp mới thành hình."),
   ("Chi tiết nào gợi không khí lao động ở lò rèn?",
    "Tiếng búa chan chát, ánh lửa đỏ rực, mùi sắt nóng",
    ["Gốc đa cổ thụ", "Lũ trẻ trong làng", "Dao, cuốc, liềm"],
    "Âm thanh, ánh sáng, mùi hương tạo không khí lao động.")]),
 ("Để chuẩn bị cho hội thi văn nghệ, lớp 9A tập luyện mỗi buổi chiều sau giờ học. "
  "Bạn hát chính bị khàn giọng, cả lớp thay nhau pha nước chanh mật ong cho bạn. "
  "Bạn múa chính ngã trầy đầu gối vẫn cố tập nhẹ theo nhạc. Ngày biểu diễn, tiết mục của lớp "
  "được khán giả vỗ tay không ngớt, nhưng điều cả lớp nhớ nhất là những buổi chiều cùng nhau cố gắng.",
  [("Lớp 9A tập văn nghệ vào thời gian nào?",
    "Mỗi buổi chiều sau giờ học", ["Buổi sáng sớm", "Giờ ra chơi", "Cuối tuần"],
    "Đoạn văn nêu thời gian tập luyện."),
   ("Cả lớp chăm sóc bạn hát chính bằng cách nào?",
    "Thay nhau pha nước chanh mật ong", ["Mua thuốc đắt tiền", "Cho bạn nghỉ tập hẳn",
    "Thay bạn khác hát"], "Chi tiết thể hiện sự quan tâm của tập thể."),
   ("Điều cả lớp nhớ nhất sau hội thi là gì?",
    "Những buổi chiều cùng nhau cố gắng", ["Tiếng vỗ tay của khán giả", "Giải thưởng đạt được",
    "Trang phục biểu diễn"], "Kỉ niệm tập thể quý hơn kết quả."),
   ("Đoạn văn ca ngợi điều gì?",
    "Tinh thần đoàn kết, cố gắng của tập thể lớp",
    ["Tài năng ca hát cá nhân", "Sự nghiêm khắc của giáo viên", "Vẻ đẹp của trang phục"],
    "Các chi tiết đều hướng tới tinh thần tập thể.")]),
 ("Nước sạch là nhu cầu thiết yếu nhưng không phải nơi nào cũng dồi dào. Ở nhiều vùng khô hạn, "
  "người dân phải đi xa để lấy nước sinh hoạt. Việc tiết kiệm nước, như khóa vòi khi đánh răng, "
  "tái sử dụng nước rửa rau để tưới cây, tuy nhỏ nhưng góp phần bảo vệ nguồn nước chung. "
  "Mỗi giọt nước tiết kiệm hôm nay là nguồn sống cho ngày mai.",
  [("Ở vùng khô hạn, người dân gặp khó khăn gì về nước?",
    "Phải đi xa để lấy nước sinh hoạt", ["Nước quá nhiều gây ngập", "Không có cây cối",
    "Nước bị đóng băng"], "Đoạn văn nêu khó khăn này."),
   ("Hành động tiết kiệm nước nào được nêu trong đoạn văn?",
    "Khóa vòi khi đánh răng, tái sử dụng nước rửa rau",
    ["Tắm thật lâu", "Rửa xe mỗi ngày", "Để vòi chảy tự do"],
    "Hai ví dụ cụ thể được nêu."),
   ("Câu 'Mỗi giọt nước tiết kiệm hôm nay là nguồn sống cho ngày mai' nhấn mạnh điều gì?",
    "Ý nghĩa lâu dài của việc tiết kiệm nước",
    ["Nước ngày mai sẽ nhiều hơn", "Không cần tiết kiệm nước", "Chỉ vùng khô hạn mới cần nước"],
    "Câu kết khẳng định giá trị của tiết kiệm nước."),
   ("Mục đích chính của đoạn văn về nước sạch là gì?",
    "Kêu gọi tiết kiệm và bảo vệ nguồn nước",
    ["Giới thiệu vùng khô hạn", "Hướng dẫn trồng rau", "Kể chuyện đi lấy nước"],
    "Đoạn văn hướng tới hành động bảo vệ nước.")]),
 ("Chú mèo Mướp nhà em có bộ lông vàng sẫm với những vệt đen như khoác áo vằn. "
  "Ban ngày, Mướp nằm lim dim trên hiên nhà, thỉnh thoảng vươn vai ngáp dài. "
  "Ban đêm, đôi mắt Mướp sáng quắc, tai vểnh lên nghe ngóng tiếng chuột. "
  "Nhờ có Mướp, kho thóc của gia đình em không còn bị chuột phá như trước.",
  [("Bộ lông của mèo Mướp có đặc điểm gì?",
    "Vàng sẫm với những vệt đen như áo vằn", ["Trắng muốt", "Đen tuyền", "Xám tro"],
    "Đoạn văn miêu tả bộ lông của Mướp."),
   ("Ban đêm, Mướp có biểu hiện gì?",
    "Mắt sáng quắc, tai vểnh nghe ngóng tiếng chuột",
    ["Nằm lim dim trên hiên", "Vươn vai ngáp dài", "Ngủ say trong bếp"],
    "Ban đêm Mướp cảnh giác bắt chuột."),
   ("Lợi ích của Mướp đối với gia đình là gì?",
    "Kho thóc không còn bị chuột phá", ["Giữ nhà khỏi trộm", "Bắt cá ngoài ao",
    "Chơi đùa với trẻ em"], "Câu cuối đoạn văn nêu lợi ích này."),
   ("Từ 'lim dim' trong đoạn văn gợi tả trạng thái nào?",
    "Mắt khép hờ, buồn ngủ", ["Mắt mở to tỉnh táo", "Chạy nhảy nhanh nhẹn", "Kêu to liên tục"],
    "'Lim dim' là từ tượng hình tả mắt khép hờ.")]),
]


def van_reading():
    made = 0
    for g, (passage, qs) in enumerate(VAN_PASSAGES):
        topic = "doc-hieu" if g % 4 else "tieng-viet"
        for qtext, correct, wrong, expl in qs:
            opts, ans = mcq(correct, wrong)
            ok = add("van", topic, "doc-hieu", qtext, opts, ans, expl,
                     passage=passage, group_id=f"VAN-DH-{g+1:02d}")
            assert ok, qtext
            made += 1
    return made


VAN_WRITE_TOPICS = [  # (đề viết đoạn, ý chính cho dàn ý mẫu, topic)
    ("Viết đoạn văn (khoảng 200 chữ) trình bày suy nghĩ về ý nghĩa của tính trung thực trong học tập.",
     "trung thực giúp kiến thức thật, được thầy cô bạn bè tin tưởng; gian lận thi cử gây hại lâu dài",
     "nghi-luan-xa-hoi"),
    ("Viết đoạn văn (khoảng 200 chữ) về vai trò của việc đọc sách đối với học sinh.",
     "sách mở rộng hiểu biết, rèn ngôn ngữ và tư duy; cần chọn sách hay, đọc đều đặn",
     "nghi-luan-xa-hoi"),
    ("Viết đoạn văn (khoảng 200 chữ) nêu suy nghĩ về hiện tượng vứt rác bừa bãi ở trường học.",
     "biểu hiện, tác hại với môi trường và nếp sống; mỗi học sinh tự giác bỏ rác đúng nơi",
     "nghi-luan-xa-hoi"),
    ("Viết đoạn văn (khoảng 200 chữ) về tinh thần vượt khó trong học tập.",
     "khó khăn là thử thách; kiên trì, có phương pháp sẽ tiến bộ; dẫn chứng học sinh vượt khó",
     "nghi-luan-xa-hoi"),
    ("Viết đoạn văn (khoảng 200 chữ) trình bày suy nghĩ về lòng biết ơn thầy cô.",
     "thầy cô truyền kiến thức, dạy đạo lí; biết ơn thể hiện bằng thái độ học tập nghiêm túc",
     "nghi-luan-xa-hoi"),
    ("Viết đoạn văn (khoảng 200 chữ) về tác hại của việc nghiện trò chơi điện tử.",
     "mất thời gian, giảm tập trung, ảnh hưởng sức khỏe; cần giới hạn thời gian chơi",
     "nghi-luan-xa-hoi"),
    ("Viết đoạn văn (khoảng 200 chữ) nêu ý nghĩa của tình bạn trong lứa tuổi học trò.",
     "bạn bè chia sẻ, giúp đỡ nhau học tập; chọn bạn tốt, tránh bạn xấu",
     "nghi-luan-xa-hoi"),
    ("Viết đoạn văn (khoảng 200 chữ) về trách nhiệm của học sinh với gia đình.",
     "phụ giúp việc nhà, học tập chăm chỉ, hiếu thảo với ông bà cha mẹ",
     "nghi-luan-xa-hoi"),
    ("Viết đoạn văn (khoảng 200 chữ) trình bày suy nghĩ về văn hóa ứng xử trên mạng xã hội.",
     "tôn trọng người khác, kiểm chứng thông tin, không bắt nạt mạng",
     "nghi-luan-xa-hoi"),
    ("Viết đoạn văn (khoảng 200 chữ) về ý nghĩa của việc giữ gìn vệ sinh trường lớp.",
     "môi trường sạch đẹp giúp học tập tốt, rèn nếp sống văn minh",
     "nghi-luan-xa-hoi"),
    ("Viết đoạn văn (khoảng 200 chữ) nêu suy nghĩ về tính tự lập của học sinh lớp 9.",
     "tự lập trong học tập và sinh hoạt; chuẩn bị cho bậc học mới",
     "nghi-luan-xa-hoi"),
    ("Viết đoạn văn (khoảng 200 chữ) về vai trò của thể dục thể thao với học sinh.",
     "rèn sức khỏe, tinh thần đồng đội, giảm căng thẳng ôn thi",
     "nghi-luan-xa-hoi"),
    ("Viết đoạn văn (khoảng 200 chữ) trình bày suy nghĩ về hiện tượng học tủ, học vẹt.",
     "học tủ may rủi, không có kiến thức nền; cần học hiểu, học hệ thống",
     "nghi-luan-xa-hoi"),
    ("Viết đoạn văn (khoảng 200 chữ) về lòng nhân ái trong cuộc sống.",
     "chia sẻ, giúp đỡ người khó khăn; nhân ái làm xã hội ấm áp hơn",
     "nghi-luan-xa-hoi"),
    ("Viết đoạn văn (khoảng 200 chữ) nêu ý nghĩa của việc bảo vệ cây xanh.",
     "cây xanh lọc không khí, chống xói mòn; học sinh trồng và chăm sóc cây",
     "nghi-luan-xa-hoi"),
    ("Viết đoạn văn (khoảng 200 chữ) về thói quen đúng giờ.",
     "đúng giờ thể hiện tôn trọng người khác và kỉ luật bản thân",
     "nghi-luan-xa-hoi"),
    ("Viết đoạn văn (khoảng 200 chữ) trình bày suy nghĩ về việc sử dụng điện thoại trong lớp học.",
     "điện thoại hỗ trợ tra cứu nhưng dễ gây mất tập trung; cần quy định hợp lí",
     "nghi-luan-xa-hoi"),
    ("Viết đoạn văn (khoảng 200 chữ) về ý nghĩa của ước mơ đối với tuổi trẻ.",
     "ước mơ định hướng phấn đấu; cần hành động cụ thể để biến ước mơ thành hiện thực",
     "nghi-luan-xa-hoi"),
    ("Viết đoạn văn (khoảng 200 chữ) nêu suy nghĩ về tinh thần đoàn kết trong tập thể lớp.",
     "đoàn kết giúp lớp vững mạnh, hỗ trợ nhau trong học tập và hoạt động",
     "nghi-luan-xa-hoi"),
    ("Viết đoạn văn (khoảng 200 chữ) về việc tiết kiệm điện, nước ở trường học.",
     "tiết kiệm tài nguyên, giảm chi phí; hành động nhỏ mỗi ngày",
     "nghi-luan-xa-hoi"),
    ("Viết đoạn văn (khoảng 200 chữ) phân tích vẻ đẹp của anh thanh niên trong truyện ngắn về Sa Pa.",
     "khiêm nhường, say mê công việc, lí tưởng sống đẹp của tuổi trẻ",
     "nghi-luan-van-hoc"),
    ("Viết đoạn văn (khoảng 200 chữ) phân tích tình cha con trong truyện ngắn 'Chiếc lược ngà'.",
     "xa cách do chiến tranh, chi tiết chiếc lược chứa tình cha sâu nặng",
     "nghi-luan-van-hoc"),
    ("Viết đoạn văn (khoảng 200 chữ) nêu cảm nhận về hình ảnh bếp lửa trong thơ Bằng Việt.",
     "bếp lửa gắn với tình bà, kỉ niệm tuổi thơ và niềm tin khi đi xa",
     "nghi-luan-van-hoc"),
    ("Viết đoạn văn (khoảng 200 chữ) phân tích tình đồng đội trong bài thơ 'Đồng chí'.",
     "gian khổ chung, chia sẻ vật chất tinh thần, hình ảnh thơ giản dị",
     "nghi-luan-van-hoc"),
    ("Viết đoạn văn (khoảng 200 chữ) nêu cảm nhận về khát vọng cống hiến trong 'Mùa xuân nho nhỏ'.",
     "ước nguyện làm mùa xuân nhỏ góp vào mùa xuân lớn của đất nước",
     "nghi-luan-van-hoc"),
    ("Viết đoạn văn (khoảng 200 chữ) phân tích nhân vật ông Hai trong truyện ngắn 'Làng'.",
     "yêu làng gắn với yêu nước, tâm trạng dằn vặt khi nghe tin làng theo giặc",
     "nghi-luan-van-hoc"),
    ("Viết đoạn văn (khoảng 200 chữ) nêu cảm nhận về hình ảnh vầng trăng trong thơ Nguyễn Duy.",
     "trăng là tri kỉ, nhắc nhở sống thủy chung với quá khứ",
     "nghi-luan-van-hoc"),
    ("Viết đoạn văn (khoảng 200 chữ) phân tích vẻ đẹp người lính lái xe trong thơ Phạm Tiến Duật.",
     "ngang tàng, lạc quan, dũng cảm giữa bom đạn Trường Sơn",
     "nghi-luan-van-hoc"),
    ("Viết đoạn văn (khoảng 200 chữ) nêu cảm nhận về nhân vật Vũ Nương trong truyện truyền kỳ đã học.",
     "thủy chung, giàu đức hi sinh, số phận oan khuất; lòng nhân đạo của tác giả",
     "nghi-luan-van-hoc"),
    ("Viết đoạn văn (khoảng 200 chữ) phân tích cảm xúc giao mùa trong bài thơ 'Sang thu'.",
     "cảm nhận tinh tế thiên nhiên, suy ngẫm về thời gian và đời người",
     "nghi-luan-van-hoc"),
    ("Viết đoạn văn (khoảng 200 chữ) nêu cảm nhận về tình mẹ trong thơ kháng chiến đã học.",
     "mẹ địu con tham gia kháng chiến, tình mẫu tử gắn với tình yêu nước",
     "nghi-luan-van-hoc"),
    ("Viết đoạn văn (khoảng 200 chữ) phân tích vẻ đẹp lao động trong bài thơ về đoàn thuyền đánh cá.",
     "không gian biển đêm, nhịp lao động vui tươi, niềm tin tương lai",
     "nghi-luan-van-hoc"),
    ("Viết đoạn văn (khoảng 200 chữ) nêu suy nghĩ về lòng thành kính với Bác Hồ qua thơ Viễn Phương.",
     "cảm xúc trang nghiêm, biết ơn khi viếng lăng Bác",
     "nghi-luan-van-hoc"),
    ("Viết đoạn văn (khoảng 200 chữ) phân tích nhân vật bé Thu trong truyện ngắn 'Chiếc lược ngà'.",
     "cá tính mạnh mẽ, tình yêu cha sâu sắc khi nhận ra cha",
     "nghi-luan-van-hoc"),
    ("Viết đoạn văn (khoảng 200 chữ) nêu cảm nhận về vẻ đẹp của Thúy Kiều qua đoạn trích đã học.",
     "tài sắc vẹn toàn, số phận truân chuyên, lòng nhân đạo của Nguyễn Du",
     "nghi-luan-van-hoc"),
    ("Viết đoạn văn (khoảng 200 chữ) phân tích nghệ thuật miêu tả tâm lí nhân vật trong truyện ngắn hiện đại đã học.",
     "tâm lí bộc lộ qua hành động, lời nói; sự chuyển biến tâm trạng",
     "nghi-luan-van-hoc"),
    ("Viết đoạn văn (khoảng 200 chữ) nêu vai trò của chi tiết nghệ thuật trong truyện ngắn.",
     "chi tiết nhỏ chứa ý nghĩa lớn, khắc họa nhân vật và chủ đề",
     "nghi-luan-van-hoc"),
    ("Viết đoạn văn (khoảng 200 chữ) phân tích giọng điệu trong một bài thơ trữ tình đã học.",
     "giọng điệu bộc lộ cảm xúc, thái độ của nhà thơ trước đối tượng trữ tình",
     "nghi-luan-van-hoc"),
    ("Viết đoạn văn (khoảng 200 chữ) nêu cảm nhận về hình ảnh người bà trong thơ ca đã học.",
     "bà tảo tần, giàu tình yêu thương, điểm tựa tinh thần của cháu",
     "nghi-luan-van-hoc"),
    ("Viết đoạn văn (khoảng 200 chữ) phân tích ý nghĩa nhan đề của một tác phẩm đã học.",
     "nhan đề gợi chủ đề, hình tượng trung tâm và cảm hứng của tác phẩm",
     "nghi-luan-van-hoc"),
    ("Viết đoạn văn (khoảng 200 chữ) trình bày cách viết mở bài gián tiếp cho bài nghị luận xã hội.",
     "dẫn dắt từ hiện tượng, câu chuyện liên quan rồi vào vấn đề; tránh lan man",
     "mo-ket-bai-tieu-chi-cham"),
    ("Viết đoạn văn (khoảng 200 chữ) trình bày cách chọn dẫn chứng cho bài nghị luận xã hội.",
     "dẫn chứng thật, tiêu biểu, gắn với luận điểm; tránh bịa đặt",
     "mo-ket-bai-tieu-chi-cham"),
    ("Viết đoạn văn (khoảng 200 chữ) nêu cách viết kết bài ấn tượng cho bài văn nghị luận.",
     "khẳng định lại vấn đề, nêu bài học và liên hệ bản thân; không thêm ý mới",
     "mo-ket-bai-tieu-chi-cham"),
    ("Viết đoạn văn (khoảng 200 chữ) trình bày vai trò của câu chủ đề trong đoạn văn nghị luận.",
     "câu chủ đề nêu ý chính, định hướng triển khai cả đoạn",
     "mo-ket-bai-tieu-chi-cham"),
    ("Viết đoạn văn (khoảng 200 chữ) nêu cách lập dàn ý trước khi viết bài nghị luận văn học.",
     "xác định luận điểm, chọn chi tiết dẫn chứng, sắp xếp thứ tự hợp lí",
     "mo-ket-bai-tieu-chi-cham"),
    ("Viết đoạn văn (khoảng 200 chữ) trình bày cách phản biện trong bài nghị luận xã hội.",
     "nêu mặt trái, ý kiến trái chiều rồi khẳng định quan điểm đúng đắn",
     "mo-ket-bai-tieu-chi-cham"),
    ("Viết đoạn văn (khoảng 200 chữ) nêu lỗi thường gặp khi viết đoạn văn nghị luận và cách khắc phục.",
     "lạc đề, thiếu dẫn chứng, diễn đạt lủng củng; khắc phục bằng dàn ý và soát bài",
     "mo-ket-bai-tieu-chi-cham"),
    ("Viết đoạn văn (khoảng 200 chữ) trình bày cách liên hệ bản thân ở cuối bài nghị luận xã hội.",
     "nêu bài học và hành động cụ thể của bản thân, tránh viết chung chung",
     "mo-ket-bai-tieu-chi-cham"),
]

VAN_RUBRIC = ["Đúng vấn đề, đủ ý chính (2 điểm)",
              "Luận điểm rõ, lí lẽ và dẫn chứng thuyết phục (3 điểm)",
              "Bố cục mạch lạc, câu chủ đề rõ (2 điểm)",
              "Diễn đạt trong sáng, ít lỗi chính tả – ngữ pháp (2 điểm)",
              "Có liên hệ, cảm nghĩ riêng (1 điểm)"]


def van_write(i, topic):
    prompt, core, topic = VAN_WRITE_TOPICS[i % len(VAN_WRITE_TOPICS)]
    return dict(topic=topic, question=prompt, options=[],
                answer=(f"Dàn ý mẫu: Mở đoạn giới thiệu vấn đề. Thân đoạn triển khai: {core}; "
                        f"nêu dẫn chứng thực tế tiêu biểu; phản biện ngắn mặt trái (nếu có). "
                        f"Kết đoạn khẳng định lại vấn đề và rút bài học cho bản thân."),
                explanation="Viết đúng một đoạn văn khoảng 200 chữ, mở đầu bằng câu chủ đề, "
                            "mỗi ý kèm lí lẽ/dẫn chứng, cuối đoạn tự chấm theo rubric.",
                rubric=VAN_RUBRIC)


VAN_PARAGRAPHS = [  # 4 câu theo thứ tự đúng, đoạn văn gốc
    ["Mùa xuân đến, cây cối trong vườn bắt đầu đâm chồi nảy lộc.",
     "Những chiếc lá non xanh mướt rung rinh trong gió nhẹ.",
     "Chim chóc kéo về làm tổ, hót vang khắp khu vườn.",
     "Cả khu vườn như khoác lên mình chiếc áo mới đầy sức sống."],
    ["Để học tốt môn Văn, trước hết em cần đọc kĩ tác phẩm.",
     "Sau đó, em ghi lại những chi tiết và hình ảnh tiêu biểu.",
     "Tiếp theo, em tập phân tích ý nghĩa của các chi tiết ấy.",
     "Cuối cùng, em luyện viết thành đoạn văn hoàn chỉnh."],
    ["Buổi sáng, mặt trời nhô lên từ phía biển.",
     "Ánh nắng vàng trải dài trên mặt nước lấp lánh.",
     "Thuyền cá trở về bến sau một đêm đánh bắt.",
     "Bến cảng bắt đầu nhộn nhịp tiếng người mua bán."],
    ["Khi làm bài kiểm tra, em nên đọc kĩ đề trước tiên.",
     "Tiếp đó, em gạch chân những yêu cầu quan trọng của đề.",
     "Sau khi làm xong, em dành thời gian soát lại bài.",
     "Nhờ vậy, em tránh được nhiều lỗi đáng tiếc."],
    ["Cơn mưa rào bất chợt đổ xuống sân trường.",
     "Học sinh vội chạy vào hành lang trú mưa.",
     "Mưa tạnh, sân trường loang loáng nước.",
     "Cầu vồng hiện lên rực rỡ phía chân trời."],
    ["Ông nội em có một khu vườn nhỏ sau nhà.",
     "Trong vườn, ông trồng rau, hoa và vài cây ăn quả.",
     "Mỗi sáng, ông dậy sớm tưới cây, nhổ cỏ.",
     "Khu vườn luôn xanh tốt nhờ bàn tay chăm sóc của ông."],
    ["Muốn viết đoạn văn hay, cần xác định rõ câu chủ đề.",
     "Các câu tiếp theo phải làm rõ ý của câu chủ đề.",
     "Dẫn chứng đưa vào cần tiêu biểu và xác thực.",
     "Câu kết đoạn khẳng định lại ý chính đã nêu."],
    ["Chuyến tham quan bảo tàng để lại cho em nhiều ấn tượng.",
     "Em được xem những hiện vật quý từ thời xa xưa.",
     "Hướng dẫn viên kể nhiều câu chuyện lịch sử thú vị.",
     "Em hiểu thêm và thêm yêu lịch sử dân tộc."],
    ["Mùa thu, lá cây bắt đầu chuyển sang màu vàng.",
     "Gió heo may thổi nhẹ qua từng con phố.",
     "Hương cốm mới thoang thoảng trong không khí.",
     "Thu Hà Nội đẹp dịu dàng và sâu lắng."],
    ["Đội bóng của lớp em tập luyện rất chăm chỉ.",
     "Mỗi buổi chiều, các bạn đều ra sân tập sút bóng.",
     "Huấn luyện viên là thầy giáo thể dục tận tâm.",
     "Nhờ vậy, đội bóng giành giải nhất hội khỏe của trường."],
    ["Sách là người bạn thân thiết của học sinh.",
     "Sách cung cấp kiến thức về mọi lĩnh vực của đời sống.",
     "Đọc sách còn giúp rèn luyện ngôn ngữ và tư duy.",
     "Vì thế, mỗi học sinh nên hình thành thói quen đọc sách."],
    ["Khi gặp bài toán khó, em không nên bỏ cuộc ngay.",
     "Hãy đọc lại đề và tìm dữ kiện đã cho.",
     "Sau đó, thử áp dụng các công thức liên quan.",
     "Kiên trì suy nghĩ, em sẽ tìm ra cách giải."],
]


def van_order(i, topic):
    if i < len(VAN_PARAGRAPHS):
        parts = VAN_PARAGRAPHS[i]
        q = "Sắp xếp các câu sau thành một đoạn văn mạch lạc theo đúng thứ tự:"
        topic = "doc-hieu"
    else:
        prompt, _, _ = VAN_WRITE_TOPICS[(i - len(VAN_PARAGRAPHS)) % len(VAN_WRITE_TOPICS)]
        theme = prompt.split("về ", 1)[-1].split(" trình bày ")[-1].rstrip(".")
        parts = [f"Mở bài: giới thiệu vấn đề {theme}",
                 "Thân bài: giải thích khái niệm liên quan đến vấn đề",
                 "Thân bài: phân tích ý nghĩa, biểu hiện và dẫn chứng thực tế",
                 "Kết bài: khẳng định vấn đề, rút bài học và liên hệ bản thân"]
        q = f"Sắp xếp các phần sau của bài nghị luận về {theme} theo đúng bố cục:"
        topic = "mo-ket-bai-tieu-chi-cham"
    opts, ans = shuffled_order(parts)
    return dict(topic=topic, question=q, options=opts, answer=ans,
                explanation="Thứ tự đúng: " + " → ".join(parts))


def gen_van():
    fill("van", None, "trac-nghiem", 40, van_mcq)
    fill("van", None, "tu-luan", 24, van_essay)
    fill("van", VAN_TOPICS, "dung-sai", 40, van_true_false)
    fill("van", None, "ghep-noi", 40, van_match)
    fill("van", None, "dien-khuyet", 40, van_cloze)
    assert van_reading() == 64
    fill("van", None, "viet-doan", 48, van_write)
    fill("van", None, "sap-xep", 24, van_order)

# ================================================================== TIẾNG ANH
ANH_VERBS = [  # (nguyên thể, quá khứ, phân từ, nghĩa)
    ("go", "went", "gone", "đi"), ("teach", "taught", "taught", "dạy"),
    ("buy", "bought", "bought", "mua"), ("write", "wrote", "written", "viết"),
    ("see", "saw", "seen", "nhìn thấy"), ("take", "took", "taken", "lấy, mang"),
    ("speak", "spoke", "spoken", "nói"), ("break", "broke", "broken", "làm vỡ"),
    ("choose", "chose", "chosen", "chọn"), ("drive", "drove", "driven", "lái xe"),
    ("eat", "ate", "eaten", "ăn"), ("give", "gave", "given", "cho, tặng"),
    ("know", "knew", "known", "biết"), ("sing", "sang", "sung", "hát"),
    ("swim", "swam", "swum", "bơi"), ("begin", "began", "begun", "bắt đầu"),
]
ANH_VERB_PHRASE = {
    "go": "to school by bus", "teach": "English to younger students",
    "buy": "a new notebook", "write": "a letter to a friend",
    "see": "an old friend at the market", "take": "many photos of the lake",
    "speak": "English with some tourists", "break": "a glass by accident",
    "choose": "a red shirt", "drive": "to work early", "eat": "noodles for breakfast",
    "give": "me a small present", "know": "the answer to the question",
    "sing": "a folk song", "swim": "in the river", "begin": "the lesson early",
}
ANH_PHRASAL = [
    ("look after", "chăm sóc"), ("give up", "từ bỏ"), ("turn off", "tắt (thiết bị)"),
    ("turn on", "bật (thiết bị)"), ("take part in", "tham gia"), ("look for", "tìm kiếm"),
    ("get up", "thức dậy"), ("put on", "mặc, đội vào"), ("take off", "cởi ra; cất cánh"),
    ("look forward to", "mong chờ"), ("run out of", "hết, cạn"), ("come up with", "nghĩ ra (ý tưởng)"),
    ("put off", "trì hoãn"), ("set up", "thành lập, lắp đặt"), ("go on", "tiếp tục"),
    ("bring up", "nuôi dưỡng; đề cập"),
]
ANH_ANTONYMS = [
    ("ancient", "modern"), ("brave", "cowardly"), ("generous", "mean"),
    ("polite", "rude"), ("careful", "careless"), ("expensive", "cheap"),
    ("difficult", "easy"), ("noisy", "quiet"), ("strong", "weak"),
    ("happy", "sad"), ("early", "late"), ("safe", "dangerous"),
    ("rich", "poor"), ("full", "empty"), ("hard-working", "lazy"), ("healthy", "sick"),
]
ANH_VOCAB = [
    ("environment", "môi trường"), ("pollution", "sự ô nhiễm"), ("recycle", "tái chế"),
    ("volunteer", "tình nguyện viên"), ("experiment", "thí nghiệm"), ("scholarship", "học bổng"),
    ("electricity", "điện"), ("furniture", "đồ nội thất"), ("journey", "hành trình"),
    ("knowledge", "kiến thức"), ("neighborhood", "khu dân cư, hàng xóm"),
    ("opportunity", "cơ hội"), ("population", "dân số"), ("technology", "công nghệ"),
    ("temperature", "nhiệt độ"), ("tradition", "truyền thống"),
]
ANH_ADJS = [  # (tính từ, so sánh hơn, so sánh nhất, nghĩa)
    ("tall", "taller", "tallest", "cao"), ("big", "bigger", "biggest", "to, lớn"),
    ("happy", "happier", "happiest", "hạnh phúc"), ("easy", "easier", "easiest", "dễ"),
    ("difficult", "more difficult", "most difficult", "khó"),
    ("beautiful", "more beautiful", "most beautiful", "đẹp"),
    ("good", "better", "best", "tốt"), ("bad", "worse", "worst", "tệ"),
    ("fast", "faster", "fastest", "nhanh"), ("young", "younger", "youngest", "trẻ"),
    ("interesting", "more interesting", "most interesting", "thú vị"),
    ("careful", "more careful", "most careful", "cẩn thận"),
]
ANH_COLLOC = [  # (câu có 2 chỗ trống, đáp án 1, đáp án 2, giải thích)
    ("She is interested ____ music and very good ____ English.", "in", "at",
     "interested in; good at."),
    ("He is afraid ____ dogs but fond ____ cats.", "of", "of",
     "afraid of; fond of."),
    ("They arrived ____ the station ____ 7 o'clock.", "at", "at",
     "arrive at + địa điểm nhỏ; at + giờ."),
    ("The meeting starts ____ Monday ____ June.", "on", "in",
     "on + thứ; in + tháng."),
    ("She depends ____ her parents and dreams ____ becoming a doctor.", "on", "of",
     "depend on; dream of."),
    ("He apologized ____ being late and thanked us ____ our help.", "for", "for",
     "apologize for; thank somebody for something."),
    ("This book belongs ____ Lan, who is proud ____ it.", "to", "of",
     "belong to; proud of."),
    ("We are looking forward ____ the trip and preparing ____ it carefully.", "to", "for",
     "look forward to + V-ing/danh từ; prepare for."),
    ("He is different ____ his brother and similar ____ his father.", "from", "to",
     "different from; similar to."),
    ("She succeeded ____ passing the exam thanks ____ her hard work.", "in", "to",
     "succeed in + V-ing; thanks to."),
    ("The city is famous ____ its old streets and crowded ____ tourists in summer.", "for", "with",
     "famous for; crowded with."),
    ("He was absent ____ class yesterday because he was sick ____ a cold.", "from", "with",
     "absent from; sick with."),
    ("They congratulated her ____ winning the prize ____ the contest.", "on", "in",
     "congratulate somebody on something; prize in the contest."),
    ("She is responsible ____ the project and keen ____ new technology.", "for", "on",
     "responsible for; keen on."),
]


def anh_mcq(i, topic):
    kind, k = i % 8, i // 8
    name = NAMES[(i * 5) % len(NAMES)]
    if kind == 0:
        base, past, pp, meaning = ANH_VERBS[k % len(ANH_VERBS)]
        opts, ans = mcq(past, [base, pp if pp != past else base + "s", base + "ing"])
        return dict(topic="thi-dong-tu",
                    question=f"Yesterday, {name} ___ ({base} – {meaning}) {ANH_VERB_PHRASE[base]}. "
                             f"Choose the correct form of '{base}'.",
                    options=opts, answer=ans,
                    explanation=f"'Yesterday' → quá khứ đơn: {base} → {past}.")
    if kind == 1:
        base, past, pp, _ = ANH_VERBS[(k + 5) % len(ANH_VERBS)]
        opts, ans = mcq(f"has {pp}", [f"has {past}", f"have {pp}", f"has {base}"])
        return dict(topic="thi-dong-tu",
                    question=f"{name} ___ ({base}) this task already. Choose the correct form.",
                    options=opts, answer=ans,
                    explanation=f"'already' → hiện tại hoàn thành, chủ ngữ số ít: has + {pp}.")
    if kind == 2:
        opts, ans = mcq("was built", ["builds", "is build", "built"])
        year = 1990 + 3 * k
        return dict(topic="dieu-kien-bi-dong",
                    question=f"This school ___ in {year}. Choose the correct passive form.",
                    options=opts, answer=ans,
                    explanation=f"Bị động quá khứ đơn: was/were + V3 → was built (năm {year}).")
    if kind == 3:
        opts, ans = mcq("would travel", ["will travel", "travels", "travelled"])
        places = ["Da Lat", "Hue", "Ha Long Bay", "Phu Quoc", "Sa Pa", "Nha Trang"]
        return dict(topic="dieu-kien-bi-dong",
                    question=f"If {name} had more free time, {name} ___ to {places[k % len(places)]}. "
                             f"Choose the correct form.",
                    options=opts, answer=ans,
                    explanation="Điều kiện loại 2 (không thật ở hiện tại): would + V nguyên thể.")
    if kind == 4:
        jobs = ["doctor", "teacher", "engineer", "singer", "writer", "farmer"]
        opts, ans = mcq("who", ["which", "where", "whose"])
        return dict(topic="menh-de-quan-he",
                    question=f"The {jobs[k % len(jobs)]} ___ lives next door to {name} is very kind. "
                             f"Choose the correct relative pronoun.",
                    options=opts, answer=ans,
                    explanation="'who' thay cho người làm chủ ngữ trong mệnh đề quan hệ.")
    if kind == 5:
        adj, comp, sup, meaning = ANH_ADJS[k % len(ANH_ADJS)]
        opts, ans = mcq(comp, [adj, sup, f"more {adj}" if not comp.startswith("more") else adj + "er"])
        return dict(topic="so-sanh",
                    question=f"This exercise is ___ ({adj} – {meaning}) than the one we did yesterday. "
                             f"Choose the correct comparative form.",
                    options=opts, answer=ans,
                    explanation=f"So sánh hơn của '{adj}' là '{comp}', đi với 'than'.")
    if kind == 6:
        phrase, meaning = ANH_PHRASAL[k % len(ANH_PHRASAL)]
        others = [p for p, _ in ANH_PHRASAL if p != phrase]
        opts, ans = mcq(phrase, rng.sample(others, 3))
        return dict(topic="gioi-tu-phrasal",
                    question=f"Cụm động từ nào có nghĩa là '{meaning}'?",
                    options=opts, answer=ans,
                    explanation=f"'{phrase}' có nghĩa là '{meaning}'.")
    word, meaning = ANH_VOCAB[k % len(ANH_VOCAB)]
    others = [w for w, _ in ANH_VOCAB if w != word]
    opts, ans = mcq(word, rng.sample(others, 3))
    return dict(topic="tu-vung-phat-am",
                question=f"Từ tiếng Anh nào có nghĩa là '{meaning}'?",
                options=opts, answer=ans,
                explanation=f"'{word}' có nghĩa là '{meaning}'.")


ANH_STATEMENTS = {
 "thi-dong-tu": [
    ("'since 2020' thường đi với thì hiện tại hoàn thành", True, "since + mốc thời gian → hiện tại hoàn thành."),
    ("'yesterday' thường đi với thì hiện tại đơn", False, "yesterday → quá khứ đơn."),
    ("Hiện tại tiếp diễn có cấu trúc am/is/are + V-ing", True, "Đó là cấu trúc của thì này."),
    ("Chủ ngữ số ít ở hiện tại đơn dùng động từ nguyên thể không thêm -s/-es", False,
     "Chủ ngữ số ít (he/she/it) thêm -s/-es."),
    ("'will' dùng cho quyết định tức thời và dự đoán", True, "Đó là cách dùng chính của tương lai đơn."),
    ("'be going to' chỉ dùng cho việc đã xảy ra", False, "be going to dùng cho kế hoạch, dự định tương lai."),
    ("Quá khứ đơn của 'go' là 'went'", True, "go – went – gone."),
    ("'already' và 'just' thường xuất hiện trong hiện tại hoàn thành", True,
     "Đó là dấu hiệu nhận biết của thì này.")],
 "dieu-kien-bi-dong": [
    ("Điều kiện loại 1: If + hiện tại đơn, will + V", True, "Diễn tả việc có thể xảy ra."),
    ("Điều kiện loại 2 dùng 'will' ở mệnh đề chính", False, "Loại 2 dùng 'would + V'."),
    ("Câu bị động có cấu trúc be + V3/ed", True, "be chia theo thì của câu gốc."),
    ("'unless' có nghĩa là 'if ... not'", True, "Unless you hurry = If you don't hurry."),
    ("Trong điều kiện loại 2, 'were' dùng được cho mọi ngôi của động từ be", True,
     "If I were you... là cách dùng chuẩn."),
    ("Câu bị động luôn phải giữ 'by + tân ngữ'", False, "Chỉ giữ khi cần nhấn mạnh người thực hiện."),
    ("Điều kiện loại 3 diễn tả việc không thật ở quá khứ", True,
     "If + had V3, would have V3."),
    ("'If it will rain tomorrow, we will stay home' là câu đúng", False,
     "Không dùng will trong mệnh đề If loại 1.")],
 "menh-de-quan-he": [
    ("'who' thay cho người làm chủ ngữ", True, "The man who lives here..."),
    ("'which' dùng để thay cho người", False, "which thay cho vật."),
    ("'whose' chỉ sự sở hữu", True, "the girl whose bag is red..."),
    ("Mệnh đề quan hệ không xác định dùng được 'that'", False,
     "Sau dấu phẩy không dùng that."),
    ("'where' thay cho cụm từ chỉ nơi chốn", True, "the village where I was born..."),
    ("'whom' là dạng tân ngữ của 'who' trong văn phong trang trọng", True,
     "the man whom I met..."),
    ("Đại từ quan hệ làm tân ngữ trong mệnh đề xác định có thể lược bỏ", True,
     "the book (which) I bought..."),
    ("'why' dùng sau danh từ chỉ người", False, "why dùng sau 'the reason'.")],
 "so-sanh": [
    ("So sánh hơn của tính từ ngắn thêm -er + than", True, "taller than..."),
    ("'more better' là dạng so sánh đúng", False, "good → better, không dùng more better."),
    ("So sánh nhất thường có 'the' đứng trước", True, "the tallest, the most beautiful."),
    ("So sánh bằng có cấu trúc as + adj + as", True, "as tall as..."),
    ("So sánh hơn của 'bad' là 'badder'", False, "bad → worse → worst."),
    ("Tính từ dài dùng 'more' trong so sánh hơn", True, "more difficult than..."),
    ("'the + so sánh hơn, the + so sánh hơn' nghĩa là 'càng... càng...'", True,
     "The harder you study, the better you get."),
    ("So sánh nhất của 'good' là 'goodest'", False, "good → better → best.")],
 "gioi-tu-phrasal": [
    ("'at' dùng trước giờ giấc", True, "at 7 o'clock."),
    ("'on' dùng trước tháng và năm", False, "in + tháng/năm; on + ngày/thứ."),
    ("'interested in' là cụm cố định đúng", True, "interested in music."),
    ("'look after' có nghĩa là chăm sóc", True, "look after children."),
    ("'give up' có nghĩa là bắt đầu", False, "give up = từ bỏ."),
    ("'good at' dùng để nói giỏi về việc gì", True, "good at English."),
    ("'depend on' có nghĩa là phụ thuộc vào", True, "depend on parents."),
    ("Phrasal verb luôn giữ nguyên nghĩa của động từ gốc", False,
     "Nghĩa phrasal verb thường khác động từ gốc.")],
 "tu-vung-phat-am": [
    ("Đuôi -ed sau âm /t/ hoặc /d/ đọc là /ɪd/", True, "wanted, needed."),
    ("Đuôi -s sau âm /s/, /z/, /ʃ/, /tʃ/ đọc là /ɪz/", True, "watches, boxes, classes."),
    ("Mọi từ hai âm tiết đều nhấn âm tiết đầu tiên", False,
     "Nhiều động từ hai âm tiết nhấn âm thứ hai: decide, begin."),
    ("'decide' (quyết định) có danh từ là 'decision'", True, "Word form: decide → decision."),
    ("Đuôi -ed trong 'played' đọc là /t/", False, "played đọc là /pleɪd/, đuôi /d/."),
    ("Học từ vựng theo chủ đề giúp ghi nhớ tốt hơn học từ lẻ", True,
     "Từ liên quan nhau dễ liên tưởng, ôn tập."),
    ("'happy' có trạng từ là 'happily'", True, "happy → happily (đổi y thành i)."),
    ("Trọng âm của 'teacher' rơi vào âm tiết thứ hai", False,
     "TEAcher nhấn âm tiết đầu.")],
 "doc-hieu-viet-lai-cau": [
    ("Câu hỏi đọc hiểu thường diễn đạt lại (paraphrase) thông tin trong bài", True,
     "Ít khi chép nguyên văn câu trong đoạn."),
    ("'too + adj + to V' tương đương 'so + adj + that + can't V'", True,
     "He is too young to drive = so young that he can't drive."),
    ("'despite' đi với mệnh đề S + V", False, "despite + danh từ/V-ing."),
    ("Câu tường thuật thường lùi thì của động từ", True, "am → was, will → would..."),
    ("Ý chính của đoạn văn thường nằm ở câu chủ đề", True,
     "Câu chủ đề nêu ý bao quát của đoạn."),
    ("Viết lại câu được phép thay đổi nghĩa của câu gốc", False,
     "Viết lại phải giữ nguyên nghĩa."),
    ("'because of' đi với danh từ hoặc V-ing", True, "because of the rain / raining."),
    ("Khi đọc hiểu, nên gạch chân từ khóa trong câu hỏi trước", True,
     "Giúp định vị thông tin trong đoạn văn nhanh hơn.")],
}


def anh_true_false(i, topic):
    bank = ANH_STATEMENTS[topic]
    trues = [s for s in bank if s[1]]
    falses = [s for s in bank if not s[1]]
    tcombos = list(combinations(range(len(trues)), 2))
    fcombos = list(combinations(range(len(falses)), 2))
    k = i // len(ANH_TOPICS)
    picked = [trues[j] for j in tcombos[k % len(tcombos)]] + \
             [falses[j] for j in fcombos[(k * 2) % len(fcombos)]]
    items, ans, expl = true_false(picked)
    name = NAMES[(i * 3) % len(NAMES)]
    return dict(question=f"Trong giờ ôn tập chuyên đề \"{TOPIC_NAME[topic]}\", nhóm của {name} "
                         f"đưa ra 4 nhận định sau. Hãy xét tính đúng (Đ) / sai (S) của từng nhận định:",
                options=[], items=items, answer=ans, explanation=expl)


def anh_match(i, topic):
    kind, k = i % 4, i // 4
    if kind == 0:
        pairs = [(ANH_VERBS[(k + 4 * j) % len(ANH_VERBS)][0],
                  ANH_VERBS[(k + 4 * j) % len(ANH_VERBS)][1]) for j in range(4)]
        q, topic = "Ghép mỗi động từ nguyên thể ở cột trái với dạng quá khứ đúng ở cột phải:", "thi-dong-tu"
    elif kind == 1:
        pairs = [(ANH_PHRASAL[(k + 4 * j) % len(ANH_PHRASAL)][0],
                  ANH_PHRASAL[(k + 4 * j) % len(ANH_PHRASAL)][1]) for j in range(4)]
        q, topic = "Ghép mỗi cụm động từ (phrasal verb) ở cột trái với nghĩa đúng ở cột phải:", "gioi-tu-phrasal"
    elif kind == 2:
        pairs = [(ANH_ANTONYMS[(k + 4 * j) % len(ANH_ANTONYMS)][0],
                  ANH_ANTONYMS[(k + 4 * j) % len(ANH_ANTONYMS)][1]) for j in range(4)]
        q, topic = "Ghép mỗi tính từ ở cột trái với từ trái nghĩa đúng ở cột phải:", "tu-vung-phat-am"
    else:
        pairs = [(ANH_VOCAB[(k + 4 * j) % len(ANH_VOCAB)][0],
                  ANH_VOCAB[(k + 4 * j) % len(ANH_VOCAB)][1]) for j in range(4)]
        q, topic = "Ghép mỗi từ tiếng Anh ở cột trái với nghĩa tiếng Việt đúng ở cột phải:", "tu-vung-phat-am"
    items, opts, ans = shuffled_pairs(pairs)
    expl = "; ".join(f"{a} → {b}" for a, b in pairs) + "."
    return dict(topic=topic, question=q + f" (bộ số {i+1})", options=opts,
                items=items, answer=ans, explanation=expl)


def anh_cloze(i, topic):
    kind, k = i % 4, i // 4
    name = NAMES[(i * 7) % len(NAMES)]
    if kind == 0:
        sent, a1, a2, expl = ANH_COLLOC[k % len(ANH_COLLOC)]
        return dict(topic="gioi-tu-phrasal",
                    question=f"Điền giới từ thích hợp vào chỗ trống: {sent}",
                    options=[], items=["Giới từ thứ nhất (cụm cố định)", "Giới từ thứ hai (cụm cố định)"],
                    answer=f"{a1};;{a2}", explanation=expl)
    if kind == 1:
        adj, comp, sup, meaning = ANH_ADJS[k % len(ANH_ADJS)]
        return dict(topic="so-sanh",
                    question=f"Điền dạng đúng của tính từ '{adj}' ({meaning}) vào chỗ trống: "
                             f"{name} is ____ than me, but her brother is the ____ in the family.",
                    options=[], items=["So sánh hơn (đi với than)", "So sánh nhất (đi với the)"],
                    answer=f"{comp};;{sup}",
                    explanation=f"{adj} → so sánh hơn '{comp}', so sánh nhất '{sup}'.")
    if kind == 2:
        base, past, pp, meaning = ANH_VERBS[k % len(ANH_VERBS)]
        base2, past2, pp2, meaning2 = ANH_VERBS[(k + 8) % len(ANH_VERBS)]
        return dict(topic="thi-dong-tu",
                    question=f"Điền dạng đúng của động từ vào chỗ trống: Yesterday {name} ____ ({base} – {meaning}) "
                             f"{ANH_VERB_PHRASE[base]}. {name} has just ____ ({base2} – {meaning2}) "
                             f"{ANH_VERB_PHRASE[base2]}.",
                    options=[], items=["Quá khứ đơn (yesterday)", "Phân từ sau has just"],
                    answer=f"{past};;{pp2}",
                    explanation=f"Yesterday → {past}; has just + phân từ → {pp2}.")
    jobs = [("doctor", "who"), ("book", "which"), ("village", "where"), ("girl", "whose"),
            ("teacher", "who"), ("house", "which"), ("city", "where"), ("boy", "whose"),
            ("singer", "who"), ("film", "which")]
    noun, pron = jobs[k % len(jobs)]
    tails = {"who": "lives near my school is very friendly",
             "which": "I bought yesterday is very interesting",
             "where": "I was born is small and peaceful",
             "whose": "bag is on the table is my classmate"}
    return dict(topic="menh-de-quan-he",
                question=f"Điền vào chỗ trống: The {noun} ____ {tails[pron]}. "
                         f"This {noun} is very ____ (nổi tiếng) in our town, {name} said.",
                options=[], items=["Đại từ/trạng từ quan hệ", "Tính từ nghĩa là 'nổi tiếng'"],
                answer=f"{pron};;well-known/well known/famous",
                explanation=f"'{noun}' cần dùng '{pron}' trong mệnh đề quan hệ; 'nổi tiếng' là well-known/famous.")


ANH_PASSAGES = [
 ("Our school library opens at seven in the morning and closes at five in the afternoon. "
  "Students can borrow up to three books at a time for two weeks. There is also a quiet reading "
  "corner with English story books. Many students come here during break time to read and do homework.",
  [("What time does the school library open?", "At seven in the morning",
    ["At five in the afternoon", "At nine in the morning", "At twelve at noon"],
    "The passage says the library opens at seven in the morning."),
   ("How many books can a student borrow at a time?", "Three books",
    ["Two books", "Five books", "One book"], "Students can borrow up to three books."),
   ("How long can students keep the borrowed books?", "For two weeks",
    ["For one week", "For a month", "For three days"], "The borrowing time is two weeks."),
   ("Why do many students come to the library during break time?",
    "To read and do homework", ["To play games", "To buy books", "To watch films"],
    "They come to read and do homework.")]),
 ("Recycling helps protect the environment. When we recycle paper, we save trees and water. "
  "Glass bottles can be washed and used again many times. At our school, students put paper, "
  "plastic and cans into different bins. Small actions every day can make a big difference.",
  [("What do we save when we recycle paper?", "Trees and water",
    ["Money and time", "Glass and plastic", "Electricity and gas"],
    "Recycling paper saves trees and water."),
   ("How are students at the school recycling?",
    "They put paper, plastic and cans into different bins",
    ["They burn all the rubbish", "They throw everything into one bin",
     "They sell old books"], "Students sort rubbish into different bins."),
   ("What is the main idea of the passage?",
    "Recycling protects the environment and everyone can help",
    ["Glass bottles are expensive", "Schools should buy more bins",
     "Paper is made from trees"], "The passage encourages recycling."),
   ("The word 'difference' in the last sentence is closest in meaning to ___?",
    "change", ["problem", "noise", "price"], "'Make a big difference' means make a big change.")]),
 ("Last Saturday, our school held a sports day. Students took part in running, jumping and "
  "football matches. Class 9A won the football match, but everyone cheered for all the teams. "
  "The head teacher said that taking part and trying our best were more important than winning.",
  [("When was the sports day held?", "Last Saturday", ["Last Sunday", "Last Friday", "Yesterday"],
    "The passage begins with 'Last Saturday'."),
   ("Which class won the football match?", "Class 9A", ["Class 9B", "Class 8A", "Class 10A"],
    "Class 9A won the football match."),
   ("According to the head teacher, what is more important than winning?",
    "Taking part and trying our best", ["Getting a prize", "Beating other classes",
     "Playing football well"], "Participation and effort matter most."),
   ("What is the passage mainly about?", "A school sports day",
    ["A football lesson", "A famous athlete", "A school trip"],
    "The passage describes the school sports day.")]),
 ("Online learning has become popular in recent years. Students can watch lessons again "
  "whenever they want and learn at their own speed. However, they may feel lonely without "
  "classmates, and too much screen time can hurt their eyes. A good balance between online "
  "and classroom learning is important.",
  [("What is one advantage of online learning?",
    "Students can watch lessons again and learn at their own speed",
    ["Students never feel lonely", "It is good for the eyes", "It needs no computer"],
    "Online lessons can be replayed at any speed."),
   ("What is a disadvantage of online learning mentioned in the passage?",
    "Too much screen time can hurt students' eyes",
    ["Lessons are too short", "Teachers are always late", "Books are expensive"],
    "Screen time may hurt the eyes."),
   ("What does the writer suggest at the end?",
    "Balancing online and classroom learning",
    ["Stopping online learning completely", "Learning only online",
     "Watching lessons all day"], "A balance is important."),
   ("The word 'balance' is closest in meaning to ___?",
    "a good mixture", ["a heavy weight", "a difficult problem", "a quick decision"],
    "'Balance' here means a good mixture of two things.")]),
 ("The village market opens early every morning. Farmers bring fresh vegetables, eggs and "
  "flowers from their gardens. Prices are usually lower than in the supermarket, and the food "
  "is fresher. People also come to the market to meet friends and hear the latest news.",
  [("When does the village market open?", "Early every morning",
    ["At noon", "In the evening", "Once a week"], "It opens early every morning."),
   ("What do farmers bring to the market?", "Vegetables, eggs and flowers",
    ["Clothes and shoes", "Books and pens", "Phones and computers"],
    "Farmers bring fresh farm products."),
   ("Why do people like the village market?",
    "Prices are lower and food is fresher",
    ["It is bigger than the supermarket", "It opens all night", "It sells foreign food"],
    "Lower prices and fresher food attract people."),
   ("Besides shopping, why do people come to the market?",
    "To meet friends and hear news", ["To study English", "To play sports",
     "To watch movies"], "The market is also a social place.")]),
 ("In Viet Nam, summer is hot and rainy, while winter in the north is cold and dry. "
  "Farmers plan their work according to the weather. Students often enjoy summer holidays "
  "with their families. In recent years, extreme weather such as storms and floods has "
  "become more common, so protecting the environment is more important than ever.",
  [("What is summer like in Viet Nam?", "Hot and rainy", ["Cold and dry", "Warm and snowy",
    "Cool and windy"], "Summer is hot and rainy."),
   ("Who plans their work according to the weather?", "Farmers",
    ["Students", "Teachers", "Doctors"], "Farmers depend on the weather."),
   ("What extreme weather is mentioned in the passage?", "Storms and floods",
    ["Snow and ice", "Earthquakes", "Volcanoes"], "Storms and floods are mentioned."),
   ("What is the writer's message at the end?",
    "Protecting the environment is very important",
    ["Summer holidays are too short", "Winter is the best season",
     "Farmers should change jobs"], "Environmental protection is the message.")]),
 ("Eating healthily does not mean giving up all your favourite food. A balanced diet includes "
  "vegetables, fruit, rice, meat and milk. Drinking enough water is also important. "
  "Doctors advise teenagers to limit fast food and sweet drinks because they contain too much "
  "fat and sugar.",
  [("What does a balanced diet include?",
    "Vegetables, fruit, rice, meat and milk", ["Only vegetables", "Only fast food",
     "Only sweet drinks"], "A balanced diet has many food groups."),
   ("Why should teenagers limit fast food and sweet drinks?",
    "They contain too much fat and sugar", ["They are too cheap", "They taste bad",
     "They are hard to cook"], "Too much fat and sugar is unhealthy."),
   ("What else is important besides food?", "Drinking enough water",
    ["Sleeping all day", "Watching TV", "Playing games"], "Water is important for health."),
   ("The main idea of the passage is ___?",
    "how to eat healthily", ["how to cook fast food", "why teenagers like sugar",
     "where to buy vegetables"], "The passage gives advice on healthy eating.")]),
 ("Last month, our class went on a trip to a craft village by bus. We watched artisans "
  "making pottery and tried shaping clay ourselves. Although our pots were not perfect, "
  "we were proud of them. The trip taught us to respect traditional crafts and the people "
  "who keep them alive.",
  [("How did the class travel to the craft village?", "By bus",
    ["By train", "By bike", "On foot"], "They went by bus."),
   ("What did the students try doing?", "Shaping clay to make pottery",
    ["Painting pictures", "Weaving cloth", "Cooking food"],
    "Students tried shaping clay themselves."),
   ("How did the students feel about their pots?",
    "Proud, although the pots were not perfect",
    ["Ashamed of them", "Angry with the artisans", "Bored with the trip"],
    "They were proud of their work."),
   ("What lesson did the trip teach the students?",
    "To respect traditional crafts and artisans",
    ["To travel by bus more often", "To buy expensive pottery",
     "To avoid craft villages"], "The trip taught respect for traditional crafts.")]),
 ("The music club at our school meets every Friday afternoon. Members learn to play the "
  "guitar and sing English songs. At the end of each term, the club performs for the whole "
  "school. Joining the club helps students relax after lessons and make new friends.",
  [("When does the music club meet?", "Every Friday afternoon",
    ["Every Monday morning", "Every Sunday", "Every Wednesday evening"],
    "The club meets on Friday afternoon."),
   ("What do members learn in the club?",
    "To play the guitar and sing English songs",
    ["To dance and draw", "To play football", "To cook and bake"],
    "Members learn guitar and English songs."),
   ("When does the club perform for the school?",
    "At the end of each term", ["Every week", "At the start of the year",
     "During summer holidays"], "Performances are at the end of each term."),
   ("What are the benefits of joining the club?",
    "Relaxing and making new friends", ["Getting high marks", "Saving money",
     "Avoiding homework"], "The club helps students relax and make friends.")]),
 ("Planting trees is a simple way to protect our planet. Trees give us oxygen, shade and "
  "homes for birds. Last spring, students in our school planted fifty young trees around "
  "the school yard. We take turns watering them every week. In a few years, the yard will "
  "be much greener and cooler.",
  [("What do trees give us?", "Oxygen, shade and homes for birds",
    ["Rain and storms", "Books and paper only", "Food and clothes only"],
    "Trees provide oxygen, shade and habitats."),
   ("How many trees did the students plant?", "Fifty", ["Fifteen", "Five", "Five hundred"],
    "They planted fifty young trees."),
   ("How do students take care of the trees?",
    "They take turns watering them every week",
    ["They cut them every month", "They never water them",
     "They move them indoors"], "Students water the trees in turns."),
   ("What will the school yard be like in a few years?",
    "Greener and cooler", ["Hotter and drier", "Smaller and noisier",
     "Empty and quiet"], "The yard will be greener and cooler.")]),
 ("The internet is useful for studying, but students must stay safe online. Never share "
  "your password or home address with strangers. If someone sends you a strange message, "
  "tell your parents or teachers. Thinking carefully before clicking on a link can protect "
  "you from many dangers.",
  [("What should students never share with strangers online?",
    "Their password or home address", ["Their favourite songs", "Their school subjects",
     "Their hobbies"], "Passwords and addresses must stay private."),
   ("What should you do if a stranger sends you a strange message?",
    "Tell your parents or teachers", ["Reply immediately", "Send your photo",
     "Keep it secret"], "Adults should be informed."),
   ("How can students protect themselves from online dangers?",
    "Think carefully before clicking on links",
    ["Click every link quickly", "Share passwords with friends",
     "Chat with strangers"], "Careful clicking prevents dangers."),
   ("The passage is mainly about ___?",
    "staying safe online", ["how to make a website", "online games",
     "buying things online"], "The passage gives online safety advice.")]),
 ("Many teenagers today want a part-time job to earn some money. Working in a café or "
  "a bookshop can teach them responsibility and communication skills. However, students "
  "must not let work affect their studies. Schoolwork should always come first.",
  [("Why do many teenagers want a part-time job?",
    "To earn some money", ["To avoid school", "To travel abroad", "To become famous"],
    "They want to earn money."),
   ("What can a part-time job teach teenagers?",
    "Responsibility and communication skills",
    ["How to play games", "How to drive a car", "How to cook well"],
    "Jobs teach responsibility and communication."),
   ("What warning does the passage give?",
    "Work must not affect studies", ["Cafés are dangerous", "Bookshops pay little",
     "Teenagers should not work at all"], "Studies must come first."),
   ("According to the passage, what should come first for students?",
    "Schoolwork", ["Earning money", "Making friends", "Playing sports"],
    "Schoolwork should always come first.")]),
]


def anh_reading():
    made = 0
    for g, (passage, qs) in enumerate(ANH_PASSAGES):
        for qtext, correct, wrong, expl in qs:
            opts, ans = mcq(correct, wrong)
            ok = add("anh", "doc-hieu-viet-lai-cau", "doc-hieu", qtext, opts, ans, expl,
                     passage=passage, group_id=f"ANH-DH-{g+1:02d}")
            assert ok, qtext
            made += 1
    return made


def anh_rewrite(i, topic):
    kind, k = i % 8, i // 8
    name = NAMES[(i * 3) % len(NAMES)]
    if kind == 0:
        obj, pp, year = [("this bridge", "built", 2001), ("this school", "opened", 1998),
                         ("this house", "painted", 2015), ("this road", "repaired", 2020),
                         ("this library", "built", 2005), ("this museum", "opened", 2010)][k % 6]
        cap = obj.capitalize()
        return dict(topic="dieu-kien-bi-dong",
                    question=f"Rewrite the sentence in the passive voice: People {pp} {obj} in {year}.",
                    options=[], answer=f"{cap} was {pp} in {year}.|{cap} was {pp} in {year} by people.",
                    explanation=f"Bị động quá khứ đơn: {cap} was {pp} in {year}.")
    if kind == 1:
        adj = ["busy", "tired", "happy", "ready", "hungry", "free"][k % 6]
        return dict(topic="doc-hieu-viet-lai-cau",
                    question=f"Rewrite in reported speech: {name} said, \"I am {adj} today.\"",
                    options=[],
                    answer=f"{name} said that he was {adj} that day.|{name} said he was {adj} that day.|"
                           f"{name} said that she was {adj} that day.|{name} said she was {adj} that day.",
                    explanation=f"Tường thuật: am → was, today → that day; thêm 'that' hoặc bỏ đều được.")
    if kind == 2:
        adj, verb = [("young", "drive a car"), ("short", "reach the shelf"),
                     ("tired", "finish the work"), ("weak", "lift the box"),
                     ("busy", "help you now"), ("old", "run fast")][k % 6]
        return dict(topic="doc-hieu-viet-lai-cau",
                    question=f"Rewrite using 'so ... that': {name} is too {adj} to {verb}.",
                    options=[],
                    answer=f"{name} is so {adj} that he cannot {verb}.|{name} is so {adj} that he can't {verb}.|"
                           f"{name} is so {adj} that she cannot {verb}.|{name} is so {adj} that she can't {verb}.",
                    explanation=f"too + adj + to V = so + adj + that + S + can't/cannot + V.")
    if kind == 3:
        clause, noun_phrase, main = [
            ("it rained heavily", "the heavy rain", "we went to school on time"),
            ("he was ill", "his illness", "he went to work"),
            ("the traffic was bad", "the bad traffic", "we arrived on time"),
            ("she was tired", "her tiredness", "she finished the homework"),
            ("it was very cold", "the cold weather", "they played football outside"),
            ("he had little money", "having little money", "he helped the poor boy")][k % 6]
        cap_main = main[0].upper() + main[1:]
        return dict(topic="doc-hieu-viet-lai-cau",
                    question=f"Rewrite using 'despite': Although {clause}, {main}.",
                    options=[],
                    answer=f"Despite {noun_phrase}, {main}.|In spite of {noun_phrase}, {main}.",
                    explanation="although + S + V = despite/in spite of + danh từ/V-ing.")
    if kind == 4:
        clause, noun_phrase, main = [
            ("he was ill", "his illness", "he stayed at home"),
            ("it rained heavily", "the heavy rain", "the match was cancelled"),
            ("she studied hard", "her hard work", "she passed the exam"),
            ("the road was flooded", "the flooded road", "we took another way"),
            ("he drove carelessly", "his careless driving", "he had an accident"),
            ("she was late", "her lateness", "she missed the bus")][k % 6]
        cap_main = main[0].upper() + main[1:]
        return dict(topic="doc-hieu-viet-lai-cau",
                    question=f"Rewrite using 'because of': Because {clause}, {main}.",
                    options=[], answer=f"Because of {noun_phrase}, {main}.|{cap_main} because of {noun_phrase}.",
                    explanation="because + S + V = because of + danh từ/V-ing.")
    if kind == 5:
        adj, comp, name2 = [("tall", "taller", "Mai"), ("fast", "faster", "Nam"),
                            ("young", "younger", "Linh"), ("strong", "stronger", "Hung"),
                            ("careful", "more careful", "Trang"), ("happy", "happier", "Vy")][k % 6]
        if name == name2:
            name = "An" if name2 != "An" else "Bình"
        return dict(topic="so-sanh",
                    question=f"Rewrite using 'not as ... as': {name} is {comp} than {name2}.",
                    options=[], answer=f"{name2} is not as {adj} as {name}.|{name2} isn't as {adj} as {name}.",
                    explanation=f"{name} {comp} hơn {name2} ⇔ {name2} không {adj} bằng {name}: not as {adj} as.")
    if kind == 6:
        verb_phrase, result = [("study hard", "you will fail the exam"),
                               ("hurry", "you will be late"),
                               ("save money", "you cannot buy the bike"),
                               ("practise every day", "you will not improve your English"),
                               ("water the trees", "they will die"),
                               ("wear a helmet", "you may get hurt")][k % 6]
        return dict(topic="dieu-kien-bi-dong",
                    question=f"Rewrite using 'unless': If you don't {verb_phrase}, {result}.",
                    options=[], answer=f"Unless you {verb_phrase}, {result}.",
                    explanation="unless = if ... not; bỏ phủ định ở mệnh đề điều kiện.")
    verb, pp, year = [("saw", "seen", 2020), ("visited", "visited", 2019),
                      ("met", "met", 2021), ("called", "called", 2022),
                      ("wrote to", "written to", 2018), ("played football with", "played football with", 2023)][k % 6]
    return dict(topic="thi-dong-tu",
                question=f"Rewrite using the present perfect: {name} last {verb} his friend in {year}.",
                options=[],
                answer=f"{name} hasn't {pp} his friend since {year}.|{name} has not {pp} his friend since {year}.|"
                       f"{name} hasn't {pp} her friend since {year}.|{name} has not {pp} her friend since {year}.",
                explanation=f"last + quá khứ đơn + in {year} = hasn't/has not + V3 + since {year}.")


ED_GROUPS = {"/t/": ["watched", "washed", "stopped", "looked", "helped", "finished", "worked", "asked"],
             "/d/": ["played", "cleaned", "opened", "called", "lived", "studied", "rained", "smiled"],
             "/ɪd/": ["wanted", "needed", "visited", "decided", "invited", "waited", "started", "ended"]}
S_GROUPS = {"/s/": ["books", "cats", "maps", "students", "months", "hats", "cups", "weeks"],
            "/z/": ["dogs", "pens", "chairs", "plays", "days", "rooms", "girls", "bags"],
            "/ɪz/": ["watches", "boxes", "classes", "buses", "bridges", "dishes", "oranges", "houses"]}
VOWEL_GROUPS = [  # (3 từ cùng âm, 1 từ khác âm, giải thích)
    (["cat", "bag", "map"], "cake", "cat/bag/map chứa âm /æ/, cake chứa âm /eɪ/."),
    (["book", "look", "cook"], "food", "book/look/cook chứa âm /ʊ/, food chứa âm /uː/."),
    (["ship", "fish", "sit"], "bike", "ship/fish/sit chứa âm /ɪ/, bike chứa âm /aɪ/."),
    (["hot", "box", "dog"], "home", "hot/box/dog chứa âm /ɒ/, home chứa âm /əʊ/."),
    (["cup", "bus", "sun"], "music", "cup/bus/sun chứa âm /ʌ/, music bắt đầu bằng âm /juː/."),
    (["head", "bread", "ready"], "meat", "head/bread/ready chứa âm /e/, meat chứa âm /iː/."),
    (["chair", "hair", "fair"], "ear", "chair/hair/fair chứa âm /eə/, ear chứa âm /ɪə/."),
    (["chair", "chicken", "cheese"], "school", "ch trong chair/chicken/cheese đọc /tʃ/, trong school đọc /k/."),
    (["phone", "photo", "graph"], "paper", "ph trong phone/photo/graph đọc /f/, p trong paper đọc /p/."),
    (["get", "give", "garden"], "giraffe", "g trong get/give/garden đọc /ɡ/, trong giraffe đọc /dʒ/."),
    (["cat", "cup", "cake"], "city", "c trong cat/cup/cake đọc /k/, trong city đọc /s/."),
    (["see", "sea", "seat"], "sugar", "s trong see/sea/seat đọc /s/, trong sugar đọc /ʃ/."),
    (["pen", "ten", "bed"], "she", "pen/ten/bed chứa âm /e/, she chứa âm /iː/."),
    (["go", "no", "home"], "hot", "go/no/home chứa âm /əʊ/, hot chứa âm /ɒ/."),
    (["day", "play", "say"], "says", "day/play/say chứa âm /eɪ/, says đọc là /sez/."),
    (["town", "down", "brown"], "snow", "town/down/brown chứa âm /aʊ/, snow chứa âm /əʊ/."),
]


def anh_pronunciation(i, topic):
    kind, k = i % 3, i // 3
    if kind == 2:
        same, odd, expl = VOWEL_GROUPS[k % len(VOWEL_GROUPS)]
        words = same + [odd]
        opts, ans = mcq(odd, same)
        return dict(topic="tu-vung-phat-am",
                    question=f"Trong các từ {', '.join(words)}, từ nào có âm chính "
                             f"phát âm khác các từ còn lại?",
                    options=opts, answer=ans, explanation=expl)
    groups = ED_GROUPS if kind == 0 else S_GROUPS
    sounds = list(groups)
    main_sound = sounds[k % 3]
    odd_sound = sounds[(k + 1) % 3]
    pool = groups[main_sound]
    same = [pool[(k + j) % len(pool)] for j in range(3)]
    odd = groups[odd_sound][(k * 3) % len(groups[odd_sound])]
    ending = "-ed" if kind == 0 else "-s/-es"
    opts, ans = mcq(odd, same)
    return dict(topic="tu-vung-phat-am",
                question=f"Trong các từ {', '.join(same + [odd])}, từ nào có đuôi {ending} "
                         f"phát âm khác các từ còn lại?",
                options=opts, answer=ans,
                explanation=f"Đuôi {ending} trong {', '.join(same)} đọc là {main_sound}, "
                            f"trong '{odd}' đọc là {odd_sound}.")


STRESS_GROUPS = {  # (số âm tiết, vị trí trọng âm) -> danh sách từ
    (2, 1): ["teacher", "student", "happy", "table", "window", "picture", "money",
             "morning", "village", "market", "garden", "problem", "country", "language"],
    (2, 2): ["decide", "begin", "hotel", "police", "machine", "guitar", "arrive",
             "prefer", "forget", "believe", "invite", "repeat", "mistake", "complete"],
    (3, 1): ["family", "holiday", "animal", "hospital", "library", "different",
             "popular", "capital", "national", "several"],
    (3, 2): ["computer", "important", "tomorrow", "develop", "another", "remember",
             "together", "banana", "potato", "tomato"],
    (3, 3): ["engineer", "volunteer", "Japanese", "understand", "introduce",
             "magazine", "lemonade", "afternoon"],
}


def anh_stress(i, topic):
    combos = [((2, 1), (2, 2)), ((2, 2), (2, 1)), ((3, 1), (3, 2)),
               ((3, 2), (3, 1)), ((3, 1), (3, 3)), ((3, 2), (3, 3))]
    main_key, odd_key = combos[i % len(combos)]
    k = i // len(combos)
    pool = STRESS_GROUPS[main_key]
    same = [pool[(k + j) % len(pool)] for j in range(3)]
    odd = STRESS_GROUPS[odd_key][(k * 3 + 1) % len(STRESS_GROUPS[odd_key])]
    opts, ans = mcq(odd, same)
    return dict(topic="tu-vung-phat-am",
                question=f"Trong các từ {', '.join(same + [odd])}, từ nào có trọng âm chính "
                         f"rơi vào vị trí khác các từ còn lại?",
                options=opts, answer=ans,
                explanation=f"{', '.join(same)} nhấn âm tiết thứ {main_key[1]}, "
                            f"còn '{odd}' nhấn âm tiết thứ {odd_key[1]}.")


ANH_SENTENCE_PARTS = [
    (["My sister", "reads English books", "in the library", "every afternoon"]),
    (["The students", "are planting trees", "in the school yard", "this morning"]),
    (["Our teacher", "gave us a lot of homework", "yesterday", "before the holiday"]),
    (["Lan", "has lived in this village", "since she was born", "with her grandparents"]),
    (["The children", "played football", "in the park", "last Sunday"]),
    (["He", "is going to visit his uncle", "in Hue", "next week"]),
    (["We", "should protect the environment", "by planting more trees", "every year"]),
    (["My father", "works in a hospital", "near our house", "from Monday to Friday"]),
    (["The tourists", "took many photos", "of the old bridge", "during the trip"]),
    (["She", "speaks English very well", "because she practises", "every day"]),
    (["They", "built a new bridge", "over the river", "two years ago"]),
    (["I", "will call you", "as soon as I arrive", "at the station"]),
    (["The library", "opens at seven", "every morning", "except Sunday"]),
    (["Nam", "was doing his homework", "when his friend came", "last night"]),
    (["Our class", "won the first prize", "in the singing contest", "last month"]),
    (["You", "must wear a helmet", "when you ride a motorbike", "for your safety"]),
    (["The farmers", "are harvesting rice", "in the fields", "this week"]),
    (["Mai", "has just finished reading", "an interesting story", "about animals"]),
    (["We", "learned a lot of new words", "in the English lesson", "this morning"]),
    (["The bus", "stops in front of the school", "every fifteen minutes", "on weekdays"]),
    (["He", "gave up smoking", "two years ago", "for his health"]),
    (["The students", "are preparing for the exam", "by revising grammar", "every evening"]),
    (["My grandmother", "tells us folk tales", "before bedtime", "every night"]),
    (["They", "have collected old clothes", "for poor children", "since last month"]),
]


def anh_order(i, topic):
    parts = ANH_SENTENCE_PARTS[i % len(ANH_SENTENCE_PARTS)]
    opts, ans = shuffled_order(parts)
    return dict(topic="doc-hieu-viet-lai-cau",
                question="Sắp xếp các cụm từ sau thành một câu tiếng Anh hoàn chỉnh, đúng ngữ pháp "
                         f"(câu số {i+1}):",
                options=opts, answer=ans,
                explanation="Câu hoàn chỉnh: " + " ".join(parts) + ".")


def gen_anh():
    fill("anh", None, "trac-nghiem", 16, anh_mcq)
    fill("anh", ANH_TOPICS, "dung-sai", 32, anh_true_false)
    fill("anh", None, "ghep-noi", 32, anh_match)
    fill("anh", None, "dien-khuyet", 40, anh_cloze)
    assert anh_reading() == 48
    fill("anh", None, "viet-lai-cau", 48, anh_rewrite)
    fill("anh", None, "phat-am", 40, anh_pronunciation)
    fill("anh", None, "trong-am", 40, anh_stress)
    fill("anh", None, "sap-xep", 24, anh_order)

# ================================================================== KIỂM CHỨNG
NEW_TYPES = ["dung-sai", "ghep-noi", "dien-khuyet", "doc-hieu", "thuc-te",
             "viet-doan", "viet-lai-cau", "phat-am", "trong-am", "sap-xep"]
MCQ_TYPES = {"trac-nghiem", "doc-hieu", "phat-am", "trong-am"}


def validate(questions):
    ids = [q["id"] for q in questions]
    assert len(ids) == len(set(ids)), "Trùng id"
    texts = [q["question"] for q in questions]
    assert len(texts) == len(set(texts)), "Trùng nguyên văn câu hỏi"
    # 970 câu gốc giữ nguyên từng trường
    assert questions[:970] == BASE, "Phần gốc 970 câu đã bị thay đổi"
    for q in questions:
        assert q["subject"] in BASE_MAX and q["level"] in LEVELS, q["id"]
        assert TOPIC_SUBJECT[q["topic"]] == q["subject"], f"Topic sai môn: {q['id']}"
        assert q["question"].strip() and q["explanation"].strip(), q["id"]
        assert isinstance(q["options"], list) and isinstance(q["answer"], str) and q["answer"], q["id"]
        t = q["type"]
        if t in MCQ_TYPES:
            assert len(q["options"]) == 4 and len(set(q["options"])) == 4, q["id"]
            assert q["answer"] in "ABCD" and len(q["answer"]) == 1, q["id"]
        elif t == "dung-sai":
            assert len(q["items"]) == 4, q["id"]
            assert len(q["answer"]) == len(q["items"]), q["id"]
            assert set(q["answer"]) <= {"D", "S"}, q["id"]
        elif t == "ghep-noi":
            assert len(q["items"]) == 4 and len(q["options"]) == 4, q["id"]
            idx = [int(x) for x in q["answer"].split(",")]
            assert sorted(idx) == [0, 1, 2, 3], f"ghep-noi không phải hoán vị: {q['id']}"
        elif t == "sap-xep":
            assert len(q["options"]) >= 3, q["id"]
            idx = [int(x) for x in q["answer"].split(",")]
            assert sorted(idx) == list(range(len(q["options"]))), \
                f"sap-xep không phải hoán vị: {q['id']}"
        elif t == "dien-khuyet":
            blanks = q["question"].count("____")
            parts = q["answer"].split(";;")
            assert blanks == len(parts) >= 1, f"dien-khuyet lệch số chỗ trống: {q['id']}"
            assert all(p.strip() for p in parts), q["id"]
            assert "items" in q, q["id"]
        elif t == "doc-hieu":
            assert q.get("passage") and q.get("group_id"), q["id"]
        elif t == "viet-doan":
            assert q.get("rubric") and len(q["rubric"]) >= 3, q["id"]
        elif t in ("thuc-te", "viet-lai-cau"):
            assert all(a.strip() for a in q["answer"].split("|")), q["id"]
    # doc-hieu: mỗi group_id chung một passage, ít nhất 2 câu
    groups = defaultdict(list)
    for q in questions:
        if q["type"] == "doc-hieu":
            groups[q["group_id"]].append(q)
    for gid, qs in groups.items():
        assert len(qs) >= 2, gid
        assert len({q["passage"] for q in qs}) == 1, gid
    # thống kê bắt buộc
    by_subject = Counter(q["subject"] for q in questions)
    by_type = Counter(q["type"] for q in questions)
    assert len(questions) >= 1800, len(questions)
    assert all(by_subject[s] >= 600 for s in BASE_MAX), by_subject
    for t in NEW_TYPES:
        assert by_type[t] >= 40, f"Dạng {t} chỉ có {by_type[t]} câu (< 40)"
    topics_covered = {q["topic"] for q in questions}
    assert topics_covered == set(TOPIC_SUBJECT), "Chưa phủ hết topic"
    return by_subject, by_type


def stats_lines(questions):
    lines = []
    total = len(questions)
    lines.append(f"Tổng số câu hỏi: **{total}** (gốc v0.1: 970 câu giữ nguyên ID; "
                 f"mới thêm {total - 970} câu); tổng số chuyên đề: **{len(TOPICS)}**.")
    names = {"toan": "Toán", "van": "Ngữ văn", "anh": "Tiếng Anh"}
    for subject in ("toan", "van", "anh"):
        qs = [q for q in questions if q["subject"] == subject]
        lines += ["", f"## {names[subject]} — {len(qs)} câu", "",
                  "| Chuyên đề | Số câu |", "|---|---:|"]
        for t in TOPICS:
            if t["subject"] == subject:
                n = sum(1 for q in qs if q["topic"] == t["id"])
                lines.append(f"| {t['name']} (`{t['id']}`) | {n} |")
        lines.append("")
        lines.append("Theo mức độ: " + ", ".join(
            f"{lv} = {sum(1 for q in qs if q['level'] == lv)}" for lv in LEVELS) + ".")
        type_counter = Counter(q["type"] for q in qs)
        lines.append("Theo dạng câu: " + ", ".join(
            f"{t} = {type_counter[t]}" for t in sorted(type_counter)) + ".")
    lines += ["", "## Tổng hợp toàn ngân hàng", "",
              "Theo mức độ: " + ", ".join(
                  f"{lv} = {sum(1 for q in questions if q['level'] == lv)}"
                  for lv in LEVELS) + ".",
              "Theo dạng câu: " + ", ".join(
                  f"{t} = {n}" for t, n in sorted(Counter(
                      q["type"] for q in questions).items())) + "."]
    return lines


def write_readme(questions):
    head = [
        "# Ngân hàng câu hỏi + kiến thức — QuangDev Ôn Thi 10 v0.2",
        "",
        "Dữ liệu gốc, tự biên soạn bằng script tham số hoá (`generate_questions.py` cho "
        "970 câu v0.1 và `generate_questions_v2.py` cho phần mở rộng v0.2, seed cố định); "
        "không sao chép nguyên văn đề thi/tài liệu có bản quyền. Chạy "
        "`python3 generate_questions_v2.py` để tái tạo `questions.json`, file README này "
        "và đồng bộ bản sao sang `android-app/app/src/main/assets/questions.json`. "
        "970 câu cũ và ID cũ được giữ nguyên; ID mới tiếp nối số theo từng môn.",
        "",
    ]
    schema = [
        "",
        "## Schema và quy ước đáp án",
        "",
        "Trường bắt buộc: `id, subject, topic, level, type, question, options, answer, "
        "explanation`. Trường tuỳ chọn: `passage` (đoạn văn đọc hiểu), `group_id` "
        "(các câu chung một đoạn văn), `items[]` (ý nhận định/vế trái/gợi ý), "
        "`rubric[]` (tiêu chí tự chấm bài viết).",
        "",
        "| Dạng (`type`) | Quy ước `answer` |",
        "|---|---|",
        "| `trac-nghiem`, `doc-hieu`, `phat-am`, `trong-am` | Chữ cái A–D, `options` đủ 4 lựa chọn |",
        "| `dien-dap-an` | Đáp án text; các cách viết chấp nhận ngăn bằng `|` |",
        "| `tu-luan` | Dàn ý/đáp án mẫu |",
        "| `dung-sai` | Chuỗi D/S theo thứ tự `items` (vd `DSDS`); `explanation` giải từng ý |",
        "| `ghep-noi` | Chỉ số 0-based của `options` đúng cho từng `items`, ngăn bằng dấu phẩy (hoán vị) |",
        "| `dien-khuyet` | Đáp án từng chỗ trống `____` ngăn bằng `;;`; trong mỗi đáp án, cách viết chấp nhận ngăn bằng `/` |",
        "| `thuc-te` | Đáp án cuối; cách viết chấp nhận ngăn bằng `|`; `explanation` trình bày từng bước |",
        "| `viet-doan` | Dàn ý/đáp án mẫu ngắn; `rubric[]` là tiêu chí tự chấm |",
        "| `viet-lai-cau` | Các đáp án chấp nhận ngăn bằng `|` |",
        "| `sap-xep` | Thứ tự đúng dạng chỉ số 0-based của `options`, ngăn bằng dấu phẩy (hoán vị) |",
        "",
        "## Ghi chú",
        "",
        "- Ngữ văn: danh mục tác phẩm lớp 9 theo chương trình mới có thể khác nhau giữa các "
        "bộ sách; cần đối chiếu bộ sách trường đang học (đã ghi trong chuyên đề `tac-pham-lop-9`).",
        "- Toán: đáp án được script tính từ tham số (không gõ tay kết quả); script tự kiểm chứng "
        "không trùng id/câu hỏi, đáp án hợp lệ theo từng dạng, `ghep-noi`/`sap-xep` là hoán vị, "
        "`dung-sai` đúng độ dài `items`, mỗi dạng mới ≥ 40 câu, mỗi môn ≥ 600 câu, tổng ≥ 1.800 câu.",
        "- Câu tự luận/viết đoạn có đáp án mẫu dạng dàn ý trong trường `answer`.",
        "",
    ]
    text = "\n".join(head + stats_lines(questions) + schema)
    (HERE / "README.md").write_text(text, encoding="utf-8")


def main():
    gen_math()
    gen_van()
    gen_anh()
    for subject in BASE_MAX:
        added = sum(1 for q in NEW if q["subject"] == subject)
        assert added == ADD_PER_SUBJECT, f"{subject}: thêm {added} câu, cần {ADD_PER_SUBJECT}"
    questions = BASE + NEW
    by_subject, by_type = validate(questions)
    out = HERE / "questions.json"
    out.write_text(json.dumps(questions, ensure_ascii=False, indent=1), encoding="utf-8")
    if ANDROID_ASSETS.is_dir():
        shutil.copyfile(out, ANDROID_ASSETS / "questions.json")
    write_readme(questions)
    print(f"Tổng: {len(questions)} câu (gốc 970 + mới {len(NEW)})")
    print("Theo môn:", dict(by_subject))
    print("Theo dạng:", dict(sorted(by_type.items())))
    print("Theo mức độ:", dict(Counter(q["level"] for q in questions)))
    print("Theo topic:")
    for t in TOPICS:
        print(f"  {t['subject']}/{t['id']}: "
              f"{sum(1 for q in questions if q['topic'] == t['id'])}")
    print("Đã ghi questions.json, README.md và đồng bộ android assets.")


if __name__ == "__main__":
    main()

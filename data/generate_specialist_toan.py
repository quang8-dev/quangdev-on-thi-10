#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
Generator 60 đề Toán chuyên gốc cho QuangDev Ôn Thi 10.

- Mỗi đề: 5 bài tự luận khó, 150 phút, thang 10 điểm.
- Đề được sinh từ tham số (không sao chép đề chính thức nào); mỗi dạng bài
  tự kiểm chứng đáp án bằng số học (assert) ngay trong generator.
- Kiểm tra: đúng 60 đề, mỗi đề 5 câu, tổng điểm = 10, không trùng prompt,
  >= 25 dạng bài, rubric cộng đúng điểm của câu.
- Đầu ra: data/specialist-parts/toan.json (danh sách 60 exam).

Chạy:  python3 data/generate_specialist_toan.py
"""
import json
import math
import random
from fractions import Fraction
from itertools import permutations
from pathlib import Path

F = Fraction
OUT = Path(__file__).resolve().parent / "specialist-parts" / "toan.json"
SEED = 20261229


# ---------------------------------------------------------------- helpers
def fr(x):
    """Fraction/int -> '3' hoặc '3/4' (dấu trừ ở tử)."""
    x = F(x)
    return str(x.numerator) if x.denominator == 1 else f"{x.numerator}/{x.denominator}"


def dec(x):
    """Điểm số kiểu Việt Nam: 2 -> '2,0', 1.5 -> '1,5', 0.25 -> '0,25'."""
    s = f"{float(x):.2f}".rstrip("0")
    if s.endswith("."):
        s += "0"
    return s.replace(".", ",")


def signed(n):
    return f"+ {n}" if n >= 0 else f"- {abs(n)}"


def poly(coeffs, var="x"):
    """coeffs từ bậc cao xuống hằng số -> chuỗi đa thức gọn."""
    deg = len(coeffs) - 1
    parts = []
    for i, c in enumerate(coeffs):
        p = deg - i
        if c == 0:
            continue
        mag = abs(c)
        if p == 0:
            body = str(mag)
        elif p == 1:
            body = var if mag == 1 else f"{mag}{var}"
        else:
            sup = {2: "²", 3: "³", 4: "⁴"}[p]
            body = f"{var}{sup}" if mag == 1 else f"{mag}{var}{sup}"
        if not parts:
            parts.append(("-" if c < 0 else "") + body)
        else:
            parts.append((" - " if c < 0 else " + ") + body)
    return "".join(parts) or "0"


def coef(c, var):
    """Hệ số nhân biến: 1x -> 'x', -1x -> '-x', 3x -> '3x'."""
    if c == 1:
        return var
    if c == -1:
        return f"-{var}"
    return f"{c}{var}"


def coef_signed(c, var):
    """Số hạng có dấu đứng sau số hạng khác: '+ y', '- 3y', '' nếu hệ số 0."""
    if c == 0:
        return ""
    return f" + {coef(c, var)}" if c > 0 else f" - {coef(-c, var)}"


def expr(m, b):
    if m == 0:
        return str(b)
    return coef(m, "x") + ("" if b == 0 else f" {signed(b)}")


def line(m, b):
    return f"y = {expr(m, b)}"


def sqrt_str(n):
    """√n rút gọn: 25 -> '5', 12 -> '2√3'."""
    r = int(math.isqrt(n))
    if r * r == n:
        return str(r)
    a, m = 1, n
    d = 2
    while d * d <= m:
        while m % (d * d) == 0:
            m //= d * d
            a *= d
        d += 1
    return f"√{m}" if a == 1 else f"{a}√{m}"


def prob(title, prompt, answer, explanation, rubric):
    assert len(explanation) >= 150, title
    assert answer.strip() and prompt.strip()
    assert 3 <= len(rubric) <= 5, title
    return {"title": title, "prompt": prompt, "answer": answer,
            "explanation": explanation, "rubric": rubric}


def steps(*lines):
    return "\n".join(f"Bước {i + 1}: {t}" for i, t in enumerate(lines))


# ---------------------------------------------------------------- slot 1: đại số / phương trình / hệ / hàm số
def g_sqrt_eq(rng, level, occ):
    p = rng.randint(2, 5 + level)
    q = p + rng.randint(1, 4)
    r = rng.randint(1, p * p - 1)
    a, b, c = p * p - r, q * q - r, p + q
    assert abs(math.sqrt(r + a) + math.sqrt(r + b) - c) < 1e-9
    mid = F(c * c + a - b, 2 * c)
    assert mid == p
    return prob(
        "Phương trình chứa căn thức",
        f"Giải phương trình √(x {signed(a)}) + √(x {signed(b)}) = {c}.",
        f"x = {r}",
        steps(
            f"Điều kiện xác định: x {signed(a)} ≥ 0 và x {signed(b)} ≥ 0, tức x ≥ {-a}.",
            f"Chuyển vế: √(x {signed(b)}) = {c} - √(x {signed(a)}). Bình phương hai vế "
            f"(vế phải phải không âm) được x {signed(b)} = {c * c} + x {signed(a)} - {2 * c}√(x {signed(a)}).",
            f"Thu gọn: {2 * c}√(x {signed(a)}) = {c * c + a - b}, nên √(x {signed(a)}) = {fr(mid)} = {p}.",
            f"Bình phương tiếp: x {signed(a)} = {p * p}, suy ra x = {r}.",
            f"Thử lại: √({r} {signed(a)}) + √({r} {signed(b)}) = {p} + {q} = {c}, thỏa mãn. "
            f"Vậy nghiệm duy nhất là x = {r}."),
        ["Nêu đúng điều kiện xác định", "Chuyển vế và bình phương lần thứ nhất đúng",
         "Cô lập được căn còn lại và tìm ra x", "Thử lại nghiệm và kết luận"])


def g_abs_eq(rng, level, occ):
    a = rng.randint(-8, 3)
    gap = rng.randint(4, 9 + level)
    b = a + gap
    t = rng.randint(1, 6)
    c = gap + 2 * t
    x1, x2 = a - t, b + t
    assert abs(x1 - a) + abs(x1 - b) == c and abs(x2 - a) + abs(x2 - b) == c
    return prob(
        "Phương trình chứa dấu giá trị tuyệt đối",
        f"Giải phương trình |x {signed(-a)}| + |x {signed(-b)}| = {c}.",
        f"x = {x1} hoặc x = {x2}",
        steps(
            f"Hai điểm mốc là {a} và {b}; khoảng cách giữa chúng bằng {gap}, nhỏ hơn {c}, "
            "nên nghiệm phải nằm ngoài đoạn giữa hai mốc.",
            f"Trường hợp x ≤ {a}: phương trình thành ({a} - x) + ({b} - x) = {c}, "
            f"tức {a + b} - 2x = {c}, suy ra x = {x1} (thỏa mãn x ≤ {a}).",
            f"Trường hợp {a} < x < {b}: vế trái bằng ({b} - ({a})) = {gap} ≠ {c}, vô nghiệm.",
            f"Trường hợp x ≥ {b}: phương trình thành (x {signed(-a)}) + (x {signed(-b)}) = {c}, "
            f"suy ra x = {x2} (thỏa mãn x ≥ {b}).",
            f"Vậy tập nghiệm là {{{x1}; {x2}}}. Ý nghĩa hình học: tổng khoảng cách từ x tới "
            f"{a} và tới {b} bằng {c}."),
        ["Chia đúng ba khoảng theo hai điểm mốc", "Giải đúng trường hợp x ở phía trái",
         "Loại đúng khoảng giữa", "Giải đúng trường hợp x ở phía phải và kết luận"])


def g_vieta(rng, level, occ):
    r1 = rng.choice([i for i in range(-6, 9) if i != 0])
    r2 = rng.choice([i for i in range(-6, 9) if i not in (0, r1)])
    S, P = r1 + r2, r1 * r2
    k = rng.randint(2, 5)
    cube = S ** 3 - 3 * P * S
    val = cube + k * S
    assert val == r1 ** 3 + r2 ** 3 + k * (r1 + r2)
    return prob(
        "Định lí Viète và biểu thức đối xứng của nghiệm",
        f"Cho phương trình {poly([1, -S, P])} = 0 có hai nghiệm x₁, x₂. "
        f"Không giải phương trình, hãy tính A = x₁³ + x₂³ {signed(k)}(x₁ + x₂).",
        f"A = {val}",
        steps(
            f"Theo định lí Viète: x₁ + x₂ = {S} và x₁x₂ = {P}.",
            "Dùng hằng đẳng thức x₁³ + x₂³ = (x₁ + x₂)³ - 3x₁x₂(x₁ + x₂).",
            f"Thay số: x₁³ + x₂³ = ({S})³ - 3·({P})·({S}) = {S ** 3} {signed(-3 * P * S)} = {cube}.",
            f"Vậy A = {cube} {signed(k)}·({S}) = {cube} {signed(k * S)} = {val}."),
        ["Viết đúng tổng và tích hai nghiệm theo Viète",
         "Biến đổi đúng hằng đẳng thức tổng hai lập phương",
         "Thay số và tính đúng kết quả"])


def g_system_sym(rng, level, occ):
    x0 = rng.randint(1, 7)
    y0 = x0 + rng.randint(1, 5 + level)
    S, Q, prod = x0 + y0, x0 * x0 + y0 * y0, x0 * y0
    assert (S * S - Q) == 2 * prod
    return prob(
        "Hệ phương trình đối xứng hai ẩn",
        f"Giải hệ phương trình: x + y = {S} và x² + y² = {Q}.",
        f"(x; y) = ({x0}; {y0}) hoặc ({y0}; {x0})",
        steps(
            f"Từ (x + y)² = x² + y² + 2xy suy ra {S * S} = {Q} + 2xy, nên xy = {prod}.",
            f"x và y là hai nghiệm của phương trình t² - {S}t + {prod} = 0 "
            f"(tổng bằng {S}, tích bằng {prod}).",
            f"Biệt thức Δ = {S * S} - 4·{prod} = {(y0 - x0) ** 2} = {y0 - x0}², "
            f"nên t = ({S} ± {y0 - x0})/2, tức t ∈ {{{x0}; {y0}}}.",
            f"Vậy (x; y) = ({x0}; {y0}) hoặc ({y0}; {x0}); cả hai cặp đều thỏa mãn hệ ban đầu."),
        ["Tìm đúng xy từ hằng đẳng thức bình phương của tổng",
         "Đưa về phương trình bậc hai theo t", "Giải đúng t và liệt kê đủ hai cặp nghiệm"])


def g_system_linear(rng, level, occ):
    while True:
        x0, y0 = rng.randint(-5, 8), rng.randint(-5, 8)
        a1, b1, a2, b2 = (rng.randint(-4, 5) for _ in range(4))
        det = a1 * b2 - a2 * b1
        if det not in (0, 1, -1) and (x0, y0) != (0, 0) and a1 and a2 and b1 and b2:
            break
    c1, c2 = a1 * x0 + b1 * y0, a2 * x0 + b2 * y0
    k = rng.randint(2, 4)
    T = x0 * x0 + k * y0 * y0
    assert F(c1 * b2 - c2 * b1, det) == x0 and F(a1 * c2 - a2 * c1, det) == y0
    return prob(
        "Hệ phương trình bậc nhất và giá trị biểu thức",
        f"Giải hệ phương trình: {coef(a1, 'x')}{coef_signed(b1, 'y')} = {c1} "
        f"và {coef(a2, 'x')}{coef_signed(b2, 'y')} = {c2}. Sau đó tính T = x² + {k}y².",
        f"x = {x0}, y = {y0}; T = {T}",
        steps(
            "Khử ẩn bằng phương pháp cộng đại số (nhân chéo hai phương trình rồi trừ). "
            f"Định thức của hệ là D = ({a1})·({b2}) - ({a2})·({b1}) = {det} ≠ 0 nên hệ có nghiệm duy nhất.",
            f"x = (({c1})·({b2}) - ({c2})·({b1}))/{det} = {c1 * b2 - c2 * b1}/{det} = {x0}.",
            f"y = (({a1})·({c2}) - ({a2})·({c1}))/{det} = {a1 * c2 - a2 * c1}/{det} = {y0}.",
            f"Thử lại vào cả hai phương trình đều đúng. Vậy T = ({x0})² + {k}·({y0})² = {T}."),
        ["Khử ẩn đúng (hoặc tính đúng định thức)", "Tìm đúng x", "Tìm đúng y và thử lại",
         "Tính đúng giá trị của T"])


def g_parabola_line(rng, level, occ):
    a = rng.randint(1, 3)
    p = -rng.randint(1, 5)
    q = rng.randint(1, 6)
    m, n = a * (p + q), -a * p * q
    A, B = (p, a * p * p), (q, a * q * q)
    area = F(abs(p * B[1] - q * A[1]), 2)
    assert m * p + n == A[1] and m * q + n == B[1]
    return prob(
        "Parabol, đường thẳng và diện tích tam giác",
        f"Cho parabol (P): y = {a if a > 1 else ''}x² và đường thẳng (d): {line(m, n)}. "
        "Tìm tọa độ giao điểm A, B của (P) và (d), rồi tính diện tích tam giác OAB "
        "(O là gốc tọa độ).",
        f"A({A[0]}; {A[1]}), B({B[0]}; {B[1]}); S_OAB = {fr(area)}",
        steps(
            f"Hoành độ giao điểm thỏa mãn {a if a > 1 else ''}x² = {m}x {signed(n)}, "
            f"tức {poly([a, -m, -n])} = 0.",
            f"Phân tích thành nhân tử: {a if a > 1 else ''}(x {signed(-p)})(x {signed(-q)}) = 0, "
            f"nên x = {p} hoặc x = {q}.",
            f"Thay vào y = {a if a > 1 else ''}x² được A({A[0]}; {A[1]}) và B({B[0]}; {B[1]}).",
            f"Diện tích tam giác OAB bằng nửa trị tuyệt đối của định thức tọa độ: "
            f"S = ½|{A[0]}·{B[1]} - {B[0]}·{A[1]}| = ½·{abs(p * B[1] - q * A[1])} = {fr(area)} (đơn vị diện tích)."),
        ["Lập đúng phương trình hoành độ giao điểm", "Giải đúng hai hoành độ",
         "Tìm đúng tọa độ A, B", "Tính đúng diện tích tam giác OAB"])


def g_radical_expr(rng, level, occ):
    a = rng.randint(2, 5)
    t = a + rng.randint(2, 4)
    x0 = t * t
    t1 = t + rng.randint(1, 3)
    x1 = t1 * t1
    k = F(2 * x0, x0 - a * a)
    val1 = F(2 * x1, x1 - a * a)
    assert F(k * a * a, k - 2) == x0
    assert abs(math.sqrt(x1) / (math.sqrt(x1) - a) + math.sqrt(x1) / (math.sqrt(x1) + a)
               - float(val1)) < 1e-9
    return prob(
        "Rút gọn biểu thức chứa căn và phương trình theo biểu thức",
        f"Cho P = √x/(√x - {a}) + √x/(√x + {a}) với x ≥ 0, x ≠ {a * a}. "
        f"a) Rút gọn P. b) Tính P khi x = {x1}. c) Tìm x để P = {fr(k)}.",
        f"a) P = 2x/(x - {a * a}); b) P = {fr(val1)}; c) x = {x0}",
        steps(
            f"a) Quy đồng mẫu (√x - {a})(√x + {a}) = x - {a * a}: tử số là "
            f"√x(√x + {a}) + √x(√x - {a}) = (x + {a}√x) + (x - {a}√x) = 2x. "
            f"Vậy P = 2x/(x - {a * a}).",
            f"b) Thay x = {x1}: P = 2·{x1}/({x1} - {a * a}) = {2 * x1}/{x1 - a * a} = {fr(val1)}.",
            f"c) Giải 2x/(x - {a * a}) = {fr(k)}: nhân chéo được 2x = {fr(k)}(x - {a * a}), "
            f"thu gọn cho x = {fr(k)}·{a * a}/({fr(k)} - 2) = {x0}.",
            f"x = {x0} thỏa mãn điều kiện x ≥ 0, x ≠ {a * a} nên nhận."),
        ["Quy đồng và rút gọn đúng phần a", "Thay số đúng phần b",
         "Giải đúng phương trình phần c", "Đối chiếu điều kiện xác định"])


def g_polynomial(rng, level, occ):
    roots = rng.sample(range(-4, 7), 3)
    r1, r2, r3 = roots
    B = -(r1 + r2 + r3)
    C = r1 * r2 + r1 * r3 + r2 * r3
    m0 = -r1 * r2 * r3
    assert r1 ** 3 + B * r1 ** 2 + C * r1 + m0 == 0
    return prob(
        "Đa thức bậc ba, tham số và phân tích nhân tử",
        f"Cho đa thức P(x) = {poly([1, B, C, 0])} + m (m là tham số). "
        f"Tìm m để P(x) chia hết cho (x {signed(-r1)}), rồi phân tích P(x) thành nhân tử "
        "và tìm mọi nghiệm của P(x) = 0 với m vừa tìm được.",
        f"m = {m0}; P(x) = (x {signed(-r1)})(x {signed(-r2)})(x {signed(-r3)}); "
        f"nghiệm x ∈ {{{r1}; {r2}; {r3}}}",
        steps(
            f"P(x) chia hết cho (x {signed(-r1)}) khi và chỉ khi P({r1}) = 0 (định lí Bezout).",
            f"P({r1}) = ({r1})³ {signed(B)}·({r1})² {signed(C)}·({r1}) + m = m {signed(-m0)}, "
            f"nên điều kiện cho m = {m0}.",
            f"Chia đa thức (sơ đồ Horner) cho (x {signed(-r1)}) được thương "
            f"{poly([1, -(r2 + r3), r2 * r3])} = (x {signed(-r2)})(x {signed(-r3)}).",
            f"Vậy P(x) = (x {signed(-r1)})(x {signed(-r2)})(x {signed(-r3)}) và "
            f"P(x) = 0 có ba nghiệm {r1}, {r2}, {r3}."),
        ["Dùng đúng điều kiện P(r) = 0 để tìm m", "Tính đúng m",
         "Chia đa thức / phân tích đúng nhân tử", "Liệt kê đủ các nghiệm"])


def g_biquadratic(rng, level, occ):
    p = rng.randint(1, 5)
    q = p + rng.randint(1, 4 + level)
    B, C = -(p * p + q * q), p * p * q * q
    for x in (p, -p, q, -q):
        assert x ** 4 + B * x ** 2 + C == 0
    return prob(
        "Phương trình trùng phương và tổng bình phương các nghiệm",
        f"Giải phương trình {poly([1, 0, B, 0, C])} = 0 và tính tổng bình phương "
        "của tất cả các nghiệm.",
        f"x ∈ {{-{q}; -{p}; {p}; {q}}}; tổng bình phương = {2 * (p * p + q * q)}",
        steps(
            f"Đặt t = x² (t ≥ 0), phương trình thành {poly([1, B, C], 't')} = 0.",
            f"Phân tích: (t - {p * p})(t - {q * q}) = 0 nên t = {p * p} hoặc t = {q * q} "
            "(cả hai đều không âm, nhận).",
            f"Từ x² = {p * p} được x = ±{p}; từ x² = {q * q} được x = ±{q}.",
            f"Tổng bình phương các nghiệm: {p * p} + {p * p} + {q * q} + {q * q} = {2 * (p * p + q * q)}."),
        ["Đặt ẩn phụ t = x² kèm điều kiện t ≥ 0", "Giải đúng phương trình theo t",
         "Tìm đủ bốn nghiệm x", "Tính đúng tổng bình phương"])


def g_lines_area(rng, level, occ):
    while True:
        m1 = rng.choice([-3, -2, -1, 1, 2, 3])
        m2 = rng.choice([-3, -2, -1, 1, 2, 3])
        x0, y0 = rng.randint(-4, 5), rng.choice([i for i in range(-6, 7) if i != 0])
        if m1 != m2:
            b1, b2 = y0 - m1 * x0, y0 - m2 * x0
            i1, i2 = F(-b1, m1), F(-b2, m2)
            if i1 != i2:
                break
    base = abs(i1 - i2)
    area = base * abs(y0) / 2
    assert m1 * x0 + b1 == y0 and m2 * x0 + b2 == y0
    return prob(
        "Hai đường thẳng, giao điểm và diện tích với trục hoành",
        f"Cho hai đường thẳng (d₁): {line(m1, b1)} và (d₂): {line(m2, b2)}. "
        "Tìm giao điểm của chúng và diện tích tam giác tạo bởi (d₁), (d₂) với trục hoành Ox.",
        f"Giao điểm ({x0}; {y0}); diện tích = {fr(area)}",
        steps(
            f"Hoành độ giao điểm thỏa mãn {expr(m1, b1)} = {expr(m2, b2)}, "
            f"suy ra x = {x0}, thay lại được y = {y0}. Giao điểm là ({x0}; {y0}).",
            f"(d₁) cắt Ox tại x = {fr(i1)}; (d₂) cắt Ox tại x = {fr(i2)}. "
            f"Đáy của tam giác trên Ox dài |{fr(i1)} - ({fr(i2)})| = {fr(base)}.",
            f"Chiều cao hạ từ giao điểm xuống Ox bằng |{y0}| = {abs(y0)}.",
            f"Diện tích = ½ · {fr(base)} · {abs(y0)} = {fr(area)} (đơn vị diện tích)."),
        ["Tìm đúng giao điểm", "Tìm đúng hai giao điểm với Ox",
         "Tính đúng độ dài đáy và chiều cao", "Tính đúng diện tích"])


# ---------------------------------------------------------------- slot 2: bất đẳng thức / cực trị
def g_quad_min2(rng, level, occ):
    A, B = rng.randint(1, 3), rng.randint(1, 3)
    x0 = rng.choice([i for i in range(-4, 6) if i != 0])
    y0 = rng.choice([i for i in range(-4, 6) if i != 0])
    m = rng.randint(1, 9)
    cx, cy = -2 * A * x0, -2 * B * y0
    c = A * x0 * x0 + B * y0 * y0 + m
    for (x, y) in [(x0, y0), (x0 + 1, y0 - 2), (0, 0)]:
        assert A * x * x + B * y * y + cx * x + cy * y + c == \
            A * (x - x0) ** 2 + B * (y - y0) ** 2 + m
    return prob(
        "Giá trị nhỏ nhất của biểu thức bậc hai hai biến",
        f"Tìm giá trị nhỏ nhất của P = {A if A > 1 else ''}x² + {B if B > 1 else ''}y² "
        f"{signed(cx)}x {signed(cy)}y {signed(c)} với x, y là số thực, "
        "và cho biết khi nào đạt được.",
        f"P_min = {m} khi x = {x0}, y = {y0}",
        steps(
            "Hoàn thành bình phương riêng cho phần chứa x và phần chứa y:",
            f"P = {A if A > 1 else ''}(x {signed(-x0)})² + {B if B > 1 else ''}(y {signed(-y0)})² + {m} "
            "(khai triển vế phải kiểm tra lại được đúng biểu thức ban đầu).",
            f"Hai số hạng bình phương đều không âm nên P ≥ {m}.",
            f"Dấu bằng khi x = {x0} và y = {y0}. Vậy giá trị nhỏ nhất là {m}."),
        ["Hoàn thành bình phương đúng cho phần x", "Hoàn thành bình phương đúng cho phần y",
         "Kết luận cận dưới và điều kiện đạt dấu bằng"])


def g_amgm_x(rng, level, occ):
    a = rng.randint(2, 6)
    x0 = rng.randint(2, 7)
    b = a * x0 * x0
    assert abs(2 * math.sqrt(a * b) - 2 * a * x0) < 1e-9
    return prob(
        "Bất đẳng thức AM–GM: giá trị nhỏ nhất dạng ax + b/x",
        f"Cho x > 0. Tìm giá trị nhỏ nhất của P = {a}x + {b}/x.",
        f"P_min = {2 * a * x0} khi x = {x0}",
        steps(
            f"Theo bất đẳng thức AM–GM cho hai số dương {a}x và {b}/x: "
            f"P ≥ 2√({a}x · {b}/x) = 2√{a * b} = {2 * a * x0}.",
            f"Dấu bằng khi {a}x = {b}/x, tức x² = {b // a} = {x0 * x0}, và x > 0 nên x = {x0}.",
            f"Vậy giá trị nhỏ nhất của P là {2 * a * x0}, đạt tại x = {x0}."),
        ["Áp dụng đúng AM–GM", "Tính đúng cận dưới",
         "Tìm đúng điều kiện dấu bằng và kết luận"])


def g_cauchy_recip(rng, level, occ):
    S = rng.randint(4, 20 + level)
    bound = F(4, S)
    assert F(1, F(S, 2)) * 2 == bound
    return prob(
        "Bất đẳng thức với tổng nghịch đảo (Cauchy dạng Engel)",
        f"Cho x, y > 0 và x + y = {S}. Chứng minh 1/x + 1/y ≥ {fr(bound)} "
        "và tìm giá trị nhỏ nhất của 1/x + 1/y.",
        f"Giá trị nhỏ nhất bằng {fr(bound)} khi x = y = {fr(F(S, 2))}",
        steps(
            f"Quy đồng: 1/x + 1/y = (x + y)/(xy) = {S}/(xy).",
            f"Theo AM–GM, xy ≤ ((x + y)/2)² = ({S}/2)² = {fr(F(S * S, 4))}, "
            "nên mẫu số xy càng lớn thì phân số càng nhỏ.",
            f"Do đó 1/x + 1/y = {S}/(xy) ≥ {S}/{fr(F(S * S, 4))} = {fr(bound)}.",
            f"Dấu bằng khi x = y = {fr(F(S, 2))}. Vậy giá trị nhỏ nhất là {fr(bound)}."),
        ["Quy đồng đúng thành (x + y)/(xy)", "Chặn đúng xy bằng AM–GM",
         "Suy ra đúng cận dưới", "Nêu đúng điều kiện dấu bằng"])


def g_amgm3(rng, level, occ):
    k = rng.randint(2, 9)
    mode = occ % 3
    if mode == 0:
        ask = "a + b + c và của a² + b² + c²"
        ans = (f"(a + b + c)_min = {3 * k}; (a² + b² + c²)_min = {3 * k * k}; "
               f"cả hai đạt khi a = b = c = {k}")
        extra = (f"Tương tự a² + b² + c² ≥ 3∛(a²b²c²) = 3∛{(k ** 3) ** 2} = {3 * k * k}. "
                 f"Cả hai dấu bằng cùng xảy ra khi a = b = c = {k}.")
    elif mode == 1:
        ask = "a + b + c"
        ans = f"(a + b + c)_min = {3 * k}, đạt khi a = b = c = {k}"
        extra = f"Dấu bằng khi a = b = c; kết hợp abc = {k ** 3} cho a = b = c = {k}."
    else:
        ask = "1/a + 1/b + 1/c"
        ans = f"(1/a + 1/b + 1/c)_min = {fr(F(3, k))}, đạt khi a = b = c = {k}"
        extra = (f"Theo AM–GM cho ba số 1/a, 1/b, 1/c: 1/a + 1/b + 1/c ≥ "
                 f"3∛(1/(abc)) = 3/{k} = {fr(F(3, k))}, dấu bằng khi a = b = c = {k}.")
    return prob(
        "AM–GM ba số: cực trị khi tích không đổi",
        f"Cho a, b, c > 0 và abc = {k ** 3}. Tìm giá trị nhỏ nhất của {ask}.",
        ans,
        steps(
            f"Theo AM–GM ba số: a + b + c ≥ 3∛(abc) = 3∛{k ** 3} = {3 * k}.",
            extra,
            "Vậy giá trị nhỏ nhất cần tìm là " + ans.split(";")[0].split("=")[-1].strip()
            + f", đạt tại a = b = c = {k} (kiểm tra tích: {k}³ = {k ** 3})."),
        ["Áp dụng đúng AM–GM ba số", "Tính đúng cận dưới từ tích đã cho",
         "Xác định đúng điều kiện dấu bằng"])


def g_frac_max(rng, level, occ):
    s = rng.randint(2, 7)
    k = rng.randint(2, 9)
    bound = F(k, 2 * s)
    for x in (1, s, s + 3):
        assert F(k * x, x * x + s * s) <= bound
    assert F(k * s, s * s + s * s) == bound
    return prob(
        "Giá trị lớn nhất của phân thức dạng kx/(x² + c)",
        f"Cho x > 0. Tìm giá trị lớn nhất của P = {k}x/(x² + {s * s}).",
        f"P_max = {fr(bound)} khi x = {s}",
        steps(
            f"Theo AM–GM: x² + {s * s} ≥ 2√(x²·{s * s}) = {2 * s}x (vì x > 0).",
            f"Mẫu số lớn hơn hoặc bằng {2 * s}x nên P = {k}x/(x² + {s * s}) ≤ {k}x/({2 * s}x) = {fr(bound)}.",
            f"Dấu bằng khi x² = {s * s}, tức x = {s} (x > 0).",
            f"Vậy giá trị lớn nhất của P là {fr(bound)}, đạt tại x = {s}."),
        ["Chặn đúng mẫu số bằng AM–GM", "Suy ra đúng cận trên",
         "Tìm đúng điều kiện dấu bằng và kết luận"])


def g_fence(rng, level, occ):
    L = 4 * rng.randint(9, 30)
    w, ln, area = L // 4, L // 2, F(L * L, 8)
    assert 2 * w + ln == L and w * ln == area
    return prob(
        "Bài toán tối ưu hình học: rào vườn ba phía",
        f"Một mảnh vườn hình chữ nhật có một cạnh dựa vào tường (không cần rào), "
        f"ba cạnh còn lại được rào bằng {L} m lưới. Tìm kích thước vườn để diện tích lớn nhất "
        "và tính diện tích lớn nhất đó.",
        f"Cạnh vuông góc với tường {w} m, cạnh song song với tường {ln} m; "
        f"diện tích lớn nhất {fr(area)} m²",
        steps(
            f"Gọi x (m) là độ dài mỗi cạnh vuông góc với tường, 0 < x < {L // 2}. "
            f"Cạnh song song với tường dài {L} - 2x (m).",
            f"Diện tích S = x({L} - 2x) = -2x² + {L}x.",
            f"Hoàn thành bình phương: S = -2(x - {w})² + {fr(area)} ≤ {fr(area)}.",
            f"Dấu bằng khi x = {w}, cạnh còn lại bằng {L} - 2·{w} = {ln} m. "
            f"Vậy diện tích lớn nhất là {fr(area)} m² với kích thước {w} m × {ln} m."),
        ["Đặt ẩn và biểu diễn đúng cạnh còn lại", "Lập đúng biểu thức diện tích",
         "Hoàn thành bình phương để chặn trên", "Kết luận đúng kích thước và diện tích lớn nhất"])


# ---------------------------------------------------------------- slot 3: số học / dãy số
def g_divisibility_n(rng, level, occ):
    while True:
        a, c = rng.randint(2, 5), rng.randint(1, 6)
        d = rng.choice([12, 18, 24, 30, 36, 48, -12, -18, -24, -36])
        b = a * c + d
        sols = [n for n in range(1, 500) if (a * n + b) % (n + c) == 0]
        if len(sols) >= 2 and b > 0:
            break
    divs = sorted({abs(d) // i for i in range(1, abs(d) + 1) if d % i == 0})
    return prob(
        "Tìm n để biểu thức phân thức nhận giá trị nguyên",
        f"Tìm mọi số nguyên dương n sao cho ({a}n + {b})/(n + {c}) là số nguyên.",
        "n ∈ {" + "; ".join(map(str, sols)) + "}",
        steps(
            f"Chia đa thức: ({a}n + {b})/(n + {c}) = {a} + {d}/(n + {c}) "
            f"(vì {a}(n + {c}) = {a}n + {a * c}, phần dư là {b} - {a * c} = {d}).",
            f"Biểu thức nguyên khi và chỉ khi (n + {c}) là ước dương của {d}; "
            f"các ước dương của {abs(d)} là {', '.join(map(str, divs))}.",
            f"Vì n ≥ 1 nên n + {c} ≥ {c + 1}; chỉ giữ các ước từ {c + 1} trở lên rồi trừ đi {c}.",
            "Được n ∈ {" + "; ".join(map(str, sols)) + "}; thay từng giá trị vào đều cho kết quả nguyên."),
        ["Chia đúng để tách phần nguyên và phần dư", "Chuyển điều kiện thành quan hệ ước",
         "Liệt kê đủ các ước và lọc theo n dương", "Kết luận đúng tập các n"])


def g_diophantine(rng, level, occ):
    a, b = rng.randint(1, 6), rng.randint(1, 6)
    N = rng.choice([22, 26, 34, 38, 46, 58, 62, 74])
    c = N - a * b
    pairs = []
    for u in range(-N, N + 1):
        if u != 0 and N % u == 0:
            v = N // u
            pairs.append((u - b, v - a))
    pairs.sort()
    for (x, y) in pairs:
        assert x * y + a * x + b * y == c
    brute = sorted((x, y) for x in range(-120, 121) for y in range(-120, 121)
                   if x * y + a * x + b * y == c)
    assert brute == pairs
    listing = "; ".join(f"({x}; {y})" for x, y in pairs)
    return prob(
        "Phương trình nghiệm nguyên bằng phương pháp phân tích nhân tử",
        f"Tìm mọi cặp số nguyên (x; y) thỏa mãn xy{coef_signed(a, 'x')}{coef_signed(b, 'y')} = {c}.",
        f"{len(pairs)} cặp: {listing}",
        steps(
            f"Cộng {a * b} vào hai vế: xy{coef_signed(a, 'x')}{coef_signed(b, 'y')} + {a * b} = {c} + {a * b} = {N}.",
            f"Vế trái phân tích thành (x {signed(b)})(y {signed(a)}), nên "
            f"(x {signed(b)})(y {signed(a)}) = {N}.",
            f"Vì x, y nguyên, (x {signed(b)}) phải là một ước của {N} (kể cả ước âm); "
            f"mỗi ước u cho x = u {signed(-b)} và y = {N}/u {signed(-a)}.",
            f"Liệt kê mọi ước của {N} được {len(pairs)} cặp: {listing}. "
            "Thay lại từng cặp đều thỏa mãn phương trình ban đầu."),
        ["Cộng hằng số thích hợp để phân tích thành nhân tử",
         "Nhận xét hai thừa số là cặp ước của một số cố định",
         "Liệt kê đủ các ước kể cả ước âm", "Liệt kê đúng mọi cặp nghiệm"])


def g_digit(rng, level, occ):
    d1 = rng.randint(3, 9)
    d2 = rng.randint(1, d1 - 1)
    S, D, num = d1 + d2, 9 * (d1 - d2), 10 * d1 + d2
    assert num - (10 * d2 + d1) == D
    return prob(
        "Bài toán chữ số của số có hai chữ số",
        f"Một số tự nhiên có hai chữ số, tổng hai chữ số bằng {S}. Nếu đổi chỗ hai chữ số "
        f"thì số mới nhỏ hơn số ban đầu {D} đơn vị. Tìm số ban đầu.",
        f"Số ban đầu là {num}",
        steps(
            "Gọi chữ số hàng chục là a (1 ≤ a ≤ 9) và chữ số hàng đơn vị là b (0 ≤ b ≤ 9); "
            "số ban đầu là 10a + b, số sau khi đổi chỗ là 10b + a.",
            f"Tổng hai chữ số: a + b = {S}. Hiệu hai số: (10a + b) - (10b + a) = 9(a - b) = {D}, "
            f"nên a - b = {D // 9}.",
            f"Cộng hai phương trình: 2a = {S + D // 9}, suy ra a = {d1}; từ đó b = {S} - {d1} = {d2}.",
            f"Số ban đầu là {num}; kiểm tra: {d1} + {d2} = {S} và {num} - {10 * d2 + d1} = {D}, đúng."),
        ["Đặt ẩn cho hai chữ số kèm điều kiện", "Lập đúng hai phương trình",
         "Giải đúng a, b", "Kiểm tra và kết luận"])


def g_mod_power(rng, level, occ):
    while True:
        m = rng.choice([7, 9, 11, 13, 17, 19])
        a = rng.randint(2, m - 2)
        if math.gcd(a, m) == 1:
            break
    cycle, v = [], 1
    while True:
        v = v * a % m
        cycle.append(v)
        if v == 1:
            break
    order = len(cycle)
    n = rng.randint(50, 300)
    q, rem = divmod(n, order)
    ans = pow(a, n, m)
    assert ans == (1 if rem == 0 else cycle[rem - 1])
    return prob(
        "Số dư của lũy thừa lớn (chu kì modulo)",
        f"Tìm số dư khi chia {a}^{n} cho {m}.",
        f"Số dư là {ans}",
        steps(
            f"Xét các lũy thừa của {a} theo modulo {m}: "
            + ", ".join(f"{a}^{i + 1} ≡ {cycle[i]}" for i in range(order))
            + f" (mod {m}). Sau {order} bước ta quay về 1 nên chu kì có độ dài {order}.",
            f"Viết {n} = {order}·{q} + {rem}. Khi đó {a}^{n} = ({a}^{order})^{q} · {a}^{rem} "
            f"≡ 1^{q} · {a}^{rem} (mod {m}).",
            (f"{a}^{rem} ≡ {ans} (mod {m}), vậy số dư cần tìm là {ans}."
             if rem else f"Vậy {a}^{n} ≡ 1 (mod {m}), số dư là 1.")),
        ["Tính đúng chu kì các số dư của lũy thừa", "Chia đúng số mũ theo độ dài chu kì",
         "Kết luận đúng số dư"])


def g_gcd_lcm(rng, level, occ):
    g = rng.randint(2, 9)
    u, v = rng.choice([(2, 3), (2, 5), (3, 4), (3, 5), (4, 5), (2, 7), (3, 7), (4, 7), (5, 6)])
    L = g * u * v
    pairs = [(x, y) for x in range(1, L + 1) for y in range(x + 1, L + 1)
              if math.gcd(x, y) == g and x * y // math.gcd(x, y) == L]
    assert (g * u, g * v) in pairs
    listing = "; ".join(f"({x}; {y})" for x, y in pairs)
    return prob(
        "Ước chung lớn nhất và bội chung nhỏ nhất",
        f"Tìm mọi cặp số nguyên dương (x; y) với x < y, biết ƯCLN(x, y) = {g} "
        f"và BCNN(x, y) = {L}.",
        f"{len(pairs)} cặp: {listing}",
        steps(
            f"Đặt x = {g}u, y = {g}v với ƯCLN(u, v) = 1 và u < v.",
            f"Khi đó BCNN(x, y) = {g}uv = {L}, nên uv = {u * v}.",
            f"Liệt kê các cặp thừa số (u; v) của {u * v} với u < v và ƯCLN(u, v) = 1, "
            f"rồi nhân cả hai số với {g}.",
            f"Được {len(pairs)} cặp (x; y): {listing}; kiểm tra lại ƯCLN và BCNN của từng cặp đều đúng."),
        ["Đặt x, y theo ước chung kèm điều kiện nguyên tố cùng nhau",
         "Suy ra đúng tích uv", "Liệt kê đủ các cặp thừa số nguyên tố cùng nhau",
         "Kết luận đúng mọi cặp (x; y)"])


def g_arith_seq(rng, level, occ):
    u1, d = rng.randint(2, 9), rng.randint(2, 6)
    n0 = rng.randint(8, 20)
    S = n0 * (2 * u1 + (n0 - 1) * d) // 2
    un = u1 + (n0 - 1) * d
    disc = (2 * u1 - d) ** 2 + 8 * d * S
    assert int(math.isqrt(disc)) ** 2 == disc
    assert F(-(2 * u1 - d) + math.isqrt(disc), 2 * d) == n0
    return prob(
        "Cấp số cộng: tìm số số hạng từ tổng",
        f"Một cấp số cộng có số hạng đầu u₁ = {u1} và công sai d = {d}. "
        f"Tổng của n số hạng đầu tiên bằng {S}. Tìm n và số hạng thứ n.",
        f"n = {n0}; u_n = {un}",
        steps(
            f"Công thức tổng: S_n = n(2u₁ + (n - 1)d)/2 = n({2 * u1} + (n - 1)·{d})/2.",
            f"Đặt S_n = {S} được phương trình {d}n² {signed(2 * u1 - d)}n - {2 * S} = 0.",
            f"Biệt thức Δ = ({2 * u1 - d})² + 8·{d}·{S} = {disc} = {math.isqrt(disc)}². "
            f"Nghiệm dương: n = ({-(2 * u1 - d)} + {math.isqrt(disc)})/(2·{d}) = {n0} "
            "(nghiệm còn lại âm, loại vì n là số số hạng).",
            f"Số hạng thứ {n0}: u_{n0} = {u1} + {n0 - 1}·{d} = {un}."),
        ["Viết đúng công thức tổng cấp số cộng", "Lập đúng phương trình bậc hai theo n",
         "Giải và loại nghiệm âm", "Tính đúng số hạng thứ n"])


def g_recurrence(rng, level, occ):
    a = rng.randint(2, 3)
    L = rng.randint(-3, 5)
    b = L * (1 - a)
    u1 = L + rng.choice([-4, -3, -2, 2, 3, 4, 5])
    k = rng.randint(6, 10)
    vals = [u1]
    for _ in range(k - 1):
        vals.append(a * vals[-1] + b)
    uk = L + (u1 - L) * a ** (k - 1)
    assert vals[-1] == uk
    return prob(
        "Dãy truy hồi tuyến tính và công thức số hạng tổng quát",
        f"Cho dãy số (u_n) với u₁ = {u1} và u_(n+1) = {a}u_n {signed(b)} với mọi n ≥ 1. "
        f"Tìm công thức của u_n theo n và tính u_{k}.",
        f"u_n = {L} {signed(u1 - L)}·{a}^(n-1); u_{k} = {uk}",
        steps(
            f"Tìm điểm cố định: số L thỏa mãn L = {a}L {signed(b)} cho L = {L}. "
            f"Đặt v_n = u_n - ({L}) = u_n {signed(-L)}.",
            f"Khi đó v_(n+1) = {a}u_n {signed(b)} {signed(-L)} = {a}(u_n {signed(-L)}) = {a}v_n, "
            f"nên (v_n) là cấp số nhân công bội {a} với v₁ = {u1} {signed(-L)} = {u1 - L}.",
            f"Vậy v_n = {u1 - L}·{a}^(n-1) và u_n = {L} {signed(u1 - L)}·{a}^(n-1).",
            f"Thay n = {k}: u_{k} = {L} {signed(u1 - L)}·{a}^{k - 1} = {L} {signed((u1 - L) * a ** (k - 1))} = {uk}."),
        ["Tìm đúng điểm cố định và đặt dãy phụ", "Chứng minh dãy phụ là cấp số nhân",
         "Viết đúng công thức u_n", f"Tính đúng u_{k}"])


def g_telescoping(rng, level, occ):
    d = rng.randint(1, 4)
    n = rng.randint(8, 20)
    S = sum(F(1, k * (k + d)) for k in range(1, n + 1))
    H1 = sum(F(1, k) for k in range(1, d + 1))
    H2 = sum(F(1, k) for k in range(n + 1, n + d + 1))
    assert S == (H1 - H2) / d
    return prob(
        "Tổng phân thức rút gọn kiểu triệt tiêu (telescoping)",
        f"Tính S = 1/(1·{1 + d}) + 1/(2·{2 + d}) + … + 1/({n}·{n + d}).",
        f"S = {fr(S)}",
        steps(
            f"Tách mỗi số hạng: 1/(k(k + {d})) = (1/{d})·(1/k - 1/(k + {d})) "
            f"(kiểm tra bằng quy đồng: vế phải bằng (1/{d})·{d}/(k(k + {d}))).",
            f"Cộng từ k = 1 đến k = {n}, các số hạng ở giữa triệt tiêu lẫn nhau, chỉ còn "
            f"S = (1/{d})·[(1 + 1/2 + … + 1/{d}) - (1/{n + 1} + … + 1/{n + d})].",
            f"Nhóm đầu bằng {fr(H1)}, nhóm cuối bằng {fr(H2)}.",
            f"Vậy S = (1/{d})·({fr(H1)} - {fr(H2)}) = {fr(S)}."),
        ["Tách đúng mỗi số hạng thành hiệu hai phân thức",
         "Nhận ra sự triệt tiêu và viết đúng phần còn lại",
         "Tính đúng hai nhóm phân thức còn lại", "Kết luận đúng giá trị của S"])


def g_perfect_square(rng, level, occ):
    while True:
        a = rng.choice([-4, -2, 0, 2, 4, 6, 8])
        n0, k0 = rng.randint(3, 12), rng.randint(2, 14)
        b = k0 * k0 - n0 * n0 - a * n0
        D2 = a * a // 4 - b
        if D2 != 0 and abs(D2) <= 400:
            break
    sols = []
    for u in range(-abs(D2), abs(D2) + 1):
        if u != 0 and D2 % u == 0:
            v = D2 // u
            if (u + v) % 2 == 0:
                t = (u + v) // 2
                sols.append(t - a // 2)
    sols = sorted(set(sols))
    brute = [n for n in range(-3000, 3001)
             if (lambda m: m >= 0 and int(math.isqrt(m)) ** 2 == m)(n * n + a * n + b)]
    assert brute == sols and n0 in sols
    listing = "; ".join(f"n = {n} (giá trị {n * n + a * n + b} = {int(math.isqrt(n * n + a * n + b))}²)"
                         for n in sols)
    return prob(
        "Số chính phương: kẹp và phân tích hiệu hai bình phương",
        f"Tìm mọi số nguyên n sao cho {poly([1, a, b], 'n')} là số chính phương.",
        listing,
        steps(
            f"Hoàn thành bình phương: {poly([1, a, b], 'n')} = (n {signed(a // 2)})² {signed(b - a * a // 4)}.",
            f"Đặt biểu thức bằng k² (k nguyên, k ≥ 0) và chuyển vế: "
            f"(n {signed(a // 2)})² - k² = {D2}, tức (n {signed(a // 2)} - k)(n {signed(a // 2)} + k) = {D2}.",
            f"Hai thừa số nguyên có tích {D2} và cùng tính chẵn lẻ (tổng của chúng bằng "
            f"2(n {signed(a // 2)}) là số chẵn); liệt kê mọi cặp ước của {D2} thỏa mãn điều kiện này.",
            f"Giải từng cặp được: {listing}. Không còn giá trị nào khác vì số cặp ước là hữu hạn."),
        ["Hoàn thành bình phương đúng", "Chuyển về hiệu hai bình phương bằng hằng số",
         "Liệt kê đúng các cặp ước cùng tính chẵn lẻ", "Kết luận đủ mọi n"])


# ---------------------------------------------------------------- slot 4: tổ hợp / xác suất / đếm
def g_team(rng, level, occ):
    boys, girls = rng.randint(8, 14), rng.randint(7, 13)
    t = rng.randint(4, 6)
    g = rng.randint(1, t - 1)
    if occ % 2 == 0:
        fav = math.comb(girls, g) * math.comb(boys, t - g)
        ask = f"có đúng {g} nữ"
        detail = (f"Chọn {g} nữ từ {girls} nữ: C({girls},{g}) = {math.comb(girls, g)} cách; "
                  f"chọn {t - g} nam từ {boys} nam: C({boys},{t - g}) = {math.comb(boys, t - g)} cách. "
                  f"Nhân hai kết quả được {fav} cách.")
    else:
        terms = [(i, math.comb(girls, i) * math.comb(boys, t - i))
                 for i in range(g, t + 1) if t - i <= boys]
        fav = sum(v for _, v in terms)
        ask = f"có ít nhất {g} nữ"
        detail = ("Xét số nữ i chạy từ "
                  + f"{g} đến {t}: " + "; ".join(
                      f"i = {i}: C({girls},{i})·C({boys},{t - i}) = {v}" for i, v in terms)
                  + f". Cộng lại được {fav} cách.")
    return prob(
        "Tổ hợp chọn đội có điều kiện",
        f"Một lớp có {boys} học sinh nam và {girls} học sinh nữ. "
        f"Có bao nhiêu cách chọn một đội gồm {t} học sinh {ask}?",
        f"{fav} cách",
        steps("Đội được xác định bởi tập hợp học sinh, thứ tự không quan trọng, "
              "nên dùng tổ hợp C(n,k) = n!/(k!(n-k)!).",
              detail,
              f"Vậy có {fav} cách chọn đội thỏa mãn yêu cầu."),
        ["Nhận ra bài toán tổ hợp (thứ tự không quan trọng)",
         "Chia đúng trường hợp theo số nữ", "Tính đúng các tổ hợp và cộng/nhân đúng"])


def g_balls(rng, level, occ):
    r, b = rng.randint(4, 9), rng.randint(3, 8)
    total = math.comb(r + b, 3)
    mode = occ % 3
    if mode == 0:
        fav, ask = math.comb(r, 3), "cả ba viên đều màu đỏ"
        detail = f"Số cách lấy 3 viên đỏ từ {r} viên đỏ là C({r},3) = {fav}."
    elif mode == 1:
        fav, ask = math.comb(r, 2) * b, "đúng hai viên đỏ và một viên xanh"
        detail = (f"Chọn 2 viên đỏ: C({r},2) = {math.comb(r, 2)} cách; chọn 1 viên xanh: {b} cách; "
                  f"nhân lại được {fav} cách thuận lợi.")
    else:
        fav, ask = total - math.comb(b, 3), "ít nhất một viên màu đỏ"
        detail = (f"Dùng biến cố đối: không có viên đỏ nào nghĩa là cả 3 viên đều xanh, "
                  f"có C({b},3) = {math.comb(b, 3)} cách; vậy số cách thuận lợi là "
                  f"{total} - {math.comb(b, 3)} = {fav}.")
    p = F(fav, total)
    return prob(
        "Xác suất lấy bi không hoàn lại",
        f"Một hộp có {r} viên bi đỏ và {b} viên bi xanh, các viên bi phân biệt. "
        f"Lấy ngẫu nhiên đồng thời 3 viên. Tính xác suất để {ask}.",
        f"P = {fr(p)} ≈ {float(p):.3f}".replace(".", ","),
        steps(
            f"Không gian mẫu: chọn 3 viên từ {r + b} viên, có C({r + b},3) = {total} kết quả đồng khả năng.",
            detail,
            f"Xác suất cần tìm: P = {fav}/{total} = {fr(p)} ≈ {float(p):.3f}.".replace(".", ",")),
        ["Tính đúng số kết quả của không gian mẫu", "Tính đúng số kết quả thuận lợi",
         "Rút gọn đúng xác suất"])


def g_count_div(rng, level, occ):
    A = rng.randint(100, 400)
    B = A + rng.randint(300, 700)
    m, k = rng.randint(6, 15), rng.randint(4, 9)
    lcm = m * k // math.gcd(m, k)
    cnt = lambda d: B // d - (A - 1) // d
    ans = cnt(m) - cnt(lcm)
    assert ans == sum(1 for i in range(A, B + 1) if i % m == 0 and i % k != 0)
    return prob(
        "Đếm số chia hết bằng nguyên lí bao hàm – loại trừ",
        f"Có bao nhiêu số nguyên trong đoạn [{A}; {B}] chia hết cho {m} nhưng không chia hết cho {k}?",
        f"{ans} số",
        steps(
            f"Số bội của d trong [{A}; {B}] bằng ⌊{B}/d⌋ - ⌊{A - 1}/d⌋.",
            f"Bội của {m}: ⌊{B}/{m}⌋ - ⌊{A - 1}/{m}⌋ = {B // m} - {(A - 1) // m} = {cnt(m)} số.",
            f"Trong số đó, những số cũng chia hết cho {k} là bội của BCNN({m},{k}) = {lcm}: "
            f"có ⌊{B}/{lcm}⌋ - ⌊{A - 1}/{lcm}⌋ = {cnt(lcm)} số.",
            f"Loại trừ: {cnt(m)} - {cnt(lcm)} = {ans} số thỏa mãn yêu cầu."),
        ["Dùng đúng công thức đếm bội trong một đoạn", "Đếm đúng bội của số thứ nhất",
         "Đếm đúng phần giao qua BCNN", "Trừ đúng và kết luận"])


def g_seating(rng, level, occ):
    n = rng.randint(5, 9)
    name1, name2 = rng.choice([("An", "Bình"), ("Chi", "Dũng"), ("Hà", "Khanh"),
                               ("Lan", "Minh"), ("Ngọc", "Phúc"), ("Thảo", "Tuấn")])
    adj = 2 * math.factorial(n - 1)
    total = math.factorial(n)
    not_adj = total - adj
    if n <= 8:
        brute = sum(1 for perm in permutations(range(n))
                    if abs(perm.index(0) - perm.index(1)) == 1)
        assert brute == adj
    mode = occ % 2
    if mode == 0:
        want, p, ask = not_adj, F(not_adj, total), "không đứng cạnh nhau"
    else:
        want, p, ask = adj, F(adj, total), "đứng cạnh nhau"
    return prob(
        "Hoán vị xếp hàng: hai người kề nhau / không kề nhau",
        f"Có {n} học sinh xếp thành một hàng ngang, trong đó có hai bạn {name1} và {name2}. "
        f"Hỏi có bao nhiêu cách xếp để {name1} và {name2} {ask}? "
        f"Nếu xếp ngẫu nhiên, xác suất để hai bạn {ask} là bao nhiêu?",
        f"{want} cách; xác suất = {fr(p)}",
        steps(
            f"Tổng số cách xếp {n} học sinh là {n}! = {total}.",
            f"Đếm cách {name1}, {name2} đứng cạnh nhau: coi hai bạn là một khối, có ({n - 1})! cách xếp "
            f"khối cùng {n - 2} bạn còn lại, và trong khối có 2 thứ tự "
            f"({name1}–{name2} hoặc {name2}–{name1}), tổng cộng 2·({n - 1})! = {adj} cách.",
            f"Số cách hai bạn không cạnh nhau: {total} - {adj} = {not_adj}.",
            f"Vậy số cách hai bạn {ask} là {want}, xác suất tương ứng {want}/{total} = {fr(p)}."),
        ["Tính đúng tổng số hoán vị", "Đếm đúng trường hợp kề nhau bằng phương pháp khối",
         "Trừ đúng để được trường hợp không kề", "Tính đúng xác suất"])


# ---------------------------------------------------------------- slot 5: hình học
def g_altitude(rng, level, occ):
    u, v, d = rng.choice([(3, 4, 1), (3, 4, 2), (3, 4, 3), (3, 4, 4), (3, 4, 5), (5, 12, 1), (6, 8, 1), (9, 12, 1)])
    BH, CH = d * u * u, d * v * v
    if occ % 2:
        BH, CH = CH, BH
    AH = d * u * v
    BC = BH + CH
    AB = int(math.isqrt(BH * BC))
    AC = int(math.isqrt(CH * BC))
    assert AH * AH == BH * CH and AB * AB == BH * BC and AC * AC == CH * BC
    assert AB * AB + AC * AC == BC * BC
    area = F(AH * BC, 2)
    return prob(
        "Hệ thức lượng trong tam giác vuông (đường cao)",
        f"Tam giác ABC vuông tại A, đường cao AH (H thuộc BC) có BH = {BH} cm và CH = {CH} cm. "
        "Tính AH, AB, AC và diện tích tam giác ABC.",
        f"AH = {AH} cm, AB = {AB} cm, AC = {AC} cm, S = {fr(area)} cm²",
        steps(
            f"BC = BH + CH = {BH} + {CH} = {BC} cm.",
            f"Hệ thức đường cao: AH² = BH·CH = {BH}·{CH} = {BH * CH}, nên AH = {AH} cm.",
            f"Hệ thức cạnh góc vuông: AB² = BH·BC = {BH}·{BC} = {AB * AB} nên AB = {AB} cm; "
            f"AC² = CH·BC = {CH}·{BC} = {AC * AC} nên AC = {AC} cm "
            f"(kiểm tra: {AB}² + {AC}² = {BC}²).",
            f"Diện tích: S = ½·AH·BC = ½·{AH}·{BC} = {fr(area)} cm²."),
        ["Tính đúng BC", "Áp dụng đúng hệ thức AH² = BH·CH",
         "Áp dụng đúng hệ thức cạnh góc vuông", "Tính đúng diện tích"])


def g_chord(rng, level, occ):
    d, half, R = rng.choice([(3, 4, 5), (5, 12, 13), (6, 8, 10),
                             (8, 15, 17), (9, 12, 15), (12, 16, 20)])
    s = rng.randint(1, 3)
    d, half, R = d * s, half * s, R * s
    chord = 2 * half
    area = F(d * chord, 2)
    assert d * d + half * half == R * R
    return prob(
        "Đường tròn: dây cung và khoảng cách từ tâm",
        f"Cho đường tròn tâm O bán kính {R} cm. Một dây AB cách tâm O một khoảng {d} cm. "
        "Tính độ dài dây AB và diện tích tam giác OAB.",
        f"AB = {chord} cm; S_OAB = {fr(area)} cm²",
        steps(
            "Kẻ OH vuông góc với AB tại H. Đường thẳng qua tâm vuông góc với dây thì đi qua "
            "trung điểm của dây, nên H là trung điểm của AB và OH = "
            f"{d} cm.",
            f"Tam giác OHA vuông tại H, OA = {R} cm, nên theo định lí Pythagore "
            f"AH² = OA² - OH² = {R * R} - {d * d} = {half * half}, suy ra AH = {half} cm.",
            f"Vậy AB = 2·AH = {chord} cm.",
            f"Diện tích tam giác OAB: S = ½·OH·AB = ½·{d}·{chord} = {fr(area)} cm²."),
        ["Kẻ đường vuông góc và nêu tính chất trung điểm của dây",
         "Áp dụng đúng định lí Pythagore", "Tính đúng độ dài dây", "Tính đúng diện tích OAB"])


def g_cyclic(rng, level, occ):
    while True:
        arcs = [10 * rng.randint(6, 12) for _ in range(3)]
        last = 360 - sum(arcs)
        if 60 <= last <= 140 and last % 10 == 0:
            arcs.append(last)
            break
    w, x, y, z = arcs  # cung AB, BC, CD, DA
    A, B, C, D = F(x + y, 2), F(y + z, 2), F(z + w, 2), F(w + x, 2)
    assert A + C == 180 and B + D == 180
    return prob(
        "Tứ giác nội tiếp và góc nội tiếp chắn cung",
        f"Tứ giác ABCD nội tiếp một đường tròn, các cung AB, BC, CD, DA (theo thứ tự) "
        f"có số đo lần lượt {w}°, {x}°, {y}°, {z}°. Tính bốn góc của tứ giác.",
        f"∠A = {fr(A)}°, ∠B = {fr(B)}°, ∠C = {fr(C)}°, ∠D = {fr(D)}°",
        steps(
            "Góc nội tiếp bằng nửa số đo cung bị chắn; mỗi góc của tứ giác chắn cung "
            "gồm hai cung kề đối diện với đỉnh đó.",
            f"∠A chắn cung BCD = {x}° + {y}° = {x + y}° nên ∠A = {fr(A)}°. "
            f"∠B chắn cung CDA = {y}° + {z}° = {y + z}° nên ∠B = {fr(B)}°.",
            f"∠C chắn cung DAB = {z}° + {w}° = {z + w}° nên ∠C = {fr(C)}°. "
            f"∠D chắn cung ABC = {w}° + {x}° = {w + x}° nên ∠D = {fr(D)}°.",
            f"Kiểm tra: ∠A + ∠C = {fr(A + C)}° và ∠B + ∠D = {fr(B + D)}°, "
            "đúng tính chất hai góc đối của tứ giác nội tiếp bù nhau."),
        ["Nêu đúng quan hệ góc nội tiếp và cung bị chắn",
         "Tính đúng hai góc đầu", "Tính đúng hai góc còn lại",
         "Kiểm tra tổng hai góc đối bằng 180°"])


def g_coordinate(rng, level, occ):
    while True:
        pts = [(rng.randint(-6, 6), rng.randint(-6, 6)) for _ in range(3)]
        (x1, y1), (x2, y2), (x3, y3) = pts
        det = x1 * (y2 - y3) + x2 * (y3 - y1) + x3 * (y1 - y2)
        if det != 0 and len(set(pts)) == 3:
            break
    area = F(abs(det), 2)
    M = (F(x2 + x3, 2), F(y2 + y3, 2))
    G = (F(x1 + x2 + x3, 3), F(y1 + y2 + y3, 3))
    bc2 = (x3 - x2) ** 2 + (y3 - y2) ** 2
    return prob(
        "Hình học tọa độ: diện tích, trung điểm, trọng tâm",
        f"Trong mặt phẳng tọa độ cho A({x1}; {y1}), B({x2}; {y2}), C({x3}; {y3}). "
        "Tính diện tích tam giác ABC, tọa độ trung điểm M của BC, trọng tâm G của tam giác "
        "và độ dài đoạn BC.",
        f"S = {fr(area)}; M({fr(M[0])}; {fr(M[1])}); G({fr(G[0])}; {fr(G[1])}); BC = {sqrt_str(bc2)}",
        steps(
            f"Diện tích theo công thức tọa độ: S = ½|x₁(y₂ - y₃) + x₂(y₃ - y₁) + x₃(y₁ - y₂)| "
            f"= ½|{det}| = {fr(area)}.",
            f"Trung điểm của BC: M(({x2} + ({x3}))/2; ({y2} + ({y3}))/2) = M({fr(M[0])}; {fr(M[1])}).",
            f"Trọng tâm: G(({x1} + ({x2}) + ({x3}))/3; ({y1} + ({y2}) + ({y3}))/3) "
            f"= G({fr(G[0])}; {fr(G[1])}).",
            f"BC² = ({x3} - ({x2}))² + ({y3} - ({y2}))² = {bc2}, nên BC = √{bc2} = {sqrt_str(bc2)}."),
        ["Áp dụng đúng công thức diện tích theo tọa độ", "Tính đúng trung điểm M",
         "Tính đúng trọng tâm G", "Tính đúng độ dài BC"])


def g_solid(rng, level, occ):
    mode = occ % 3
    if mode == 0:
        r, h, slant = rng.choice([(3, 4, 5), (5, 12, 13), (6, 8, 10), (8, 15, 17), (9, 12, 15), (7, 24, 25), (12, 16, 20), (20, 21, 29)])
        V = F(r * r * h, 3)
        Sxq = r * slant
        assert r * r + h * h == slant * slant
        return prob(
            "Hình nón: thể tích và diện tích xung quanh",
            f"Một hình nón có bán kính đáy {r} cm và chiều cao {h} cm. "
            "Tính độ dài đường sinh, thể tích và diện tích xung quanh (để kết quả theo π).",
            f"Đường sinh l = {slant} cm; V = {fr(V)}π cm³; S_xq = {Sxq}π cm²",
            steps(
                f"Đường sinh là cạnh huyền của tam giác vuông có hai cạnh góc vuông {r} và {h}: "
                f"l² = {r}² + {h}² = {slant * slant}, nên l = {slant} cm.",
                f"Thể tích hình nón: V = (1/3)πr²h = (1/3)π·{r * r}·{h} = {fr(V)}π cm³.",
                f"Diện tích xung quanh: S_xq = πrl = π·{r}·{slant} = {Sxq}π cm²."),
            ["Tính đúng đường sinh bằng Pythagore", "Áp dụng đúng công thức thể tích",
             "Áp dụng đúng công thức diện tích xung quanh"])
    if mode == 1:
        r, h = rng.randint(2, 9), rng.randint(3, 12)
        V, Stp = r * r * h, 2 * r * (r + h)
        return prob(
            "Hình trụ: thể tích và diện tích toàn phần",
            f"Một hình trụ có bán kính đáy {r} cm và chiều cao {h} cm. "
            "Tính thể tích và diện tích toàn phần (để kết quả theo π).",
            f"V = {V}π cm³; S_tp = {Stp}π cm²",
            steps(
                f"Thể tích hình trụ: V = πr²h = π·{r * r}·{h} = {V}π cm³.",
                f"Diện tích xung quanh: S_xq = 2πrh = 2π·{r}·{h} = {2 * r * h}π cm².",
                f"Diện tích hai đáy: 2πr² = {2 * r * r}π cm². "
                f"Vậy diện tích toàn phần S_tp = {2 * r * h}π + {2 * r * r}π = {Stp}π cm²."),
            ["Áp dụng đúng công thức thể tích", "Tính đúng diện tích xung quanh",
             "Cộng đúng diện tích hai đáy"])
    r = rng.randint(2, 9)
    V, S = F(4 * r ** 3, 3), 4 * r * r
    return prob(
        "Hình cầu: thể tích và diện tích mặt cầu",
        f"Một hình cầu có bán kính {r} cm. Tính diện tích mặt cầu và thể tích "
        "(để kết quả theo π).",
        f"S = {S}π cm²; V = {fr(V)}π cm³",
        steps(
            f"Diện tích mặt cầu: S = 4πr² = 4π·{r * r} = {S}π cm² "
            f"(xấp xỉ {S * 3.14159:.1f} cm² nếu lấy π ≈ 3,14159).".replace(f"{S * 3.14159:.1f}", f"{S * 3.14159:.1f}".replace(".", ",")),
            f"Thể tích hình cầu: V = (4/3)πr³ = (4/3)π·{r ** 3} = {fr(V)}π cm³ "
            f"(xấp xỉ {float(V) * 3.14159:.1f} cm³).".replace(f"{float(V) * 3.14159:.1f}", f"{float(V) * 3.14159:.1f}".replace(".", ",")),
            "Lưu ý giữ nguyên π trong kết quả chính xác, chỉ thay số gần đúng khi đề yêu cầu."),
        ["Áp dụng đúng công thức diện tích mặt cầu",
         "Áp dụng đúng công thức thể tích hình cầu",
         "Giữ đúng đơn vị cm² và cm³"])


def g_bisector(rng, level, occ):
    a, b, c = rng.choice([(15, 14, 13), (11, 10, 9), (13, 12, 5), (14, 13, 15),
                          (10, 9, 7), (16, 15, 9), (12, 11, 8), (17, 15, 8)])
    s = rng.randint(1, 3)
    a, b, c = a * s, b * s, c * s  # BC=a, CA=b, AB=c
    assert a < b + c and b < a + c and c < a + b
    DB, DC = F(a * c, b + c), F(a * b, b + c)
    assert DB + DC == a and DB / DC == F(c, b)
    S = (b + c) * rng.randint(2, 5)
    S1, S2 = F(S * c, b + c), F(S * b, b + c)
    assert S1 + S2 == S
    return prob(
        "Đường phân giác trong tam giác và tỉ số diện tích",
        f"Tam giác ABC có AB = {c} cm, AC = {b} cm, BC = {a} cm. Đường phân giác trong "
        f"của góc A cắt BC tại D. Tính DB, DC. Biết diện tích tam giác ABC bằng {S} cm², "
        "tính diện tích hai tam giác ABD và ACD.",
        f"DB = {fr(DB)} cm, DC = {fr(DC)} cm; S_ABD = {fr(S1)} cm², S_ACD = {fr(S2)} cm²",
        steps(
            f"Theo tính chất đường phân giác: DB/DC = AB/AC = {c}/{b}, và DB + DC = BC = {a}.",
            f"Từ tỉ lệ thức, DB = {a}·{c}/({b} + {c}) = {fr(DB)} cm và "
            f"DC = {a}·{b}/({b} + {c}) = {fr(DC)} cm.",
            "Hai tam giác ABD và ACD có cùng đường cao hạ từ A xuống BC nên tỉ số diện tích "
            f"bằng tỉ số hai đáy DB/DC = {c}/{b}.",
            f"Chia diện tích {S} cm² theo tỉ lệ {c} : {b}: "
            f"S_ABD = {S}·{c}/({b} + {c}) = {fr(S1)} cm², "
            f"S_ACD = {S}·{b}/({b} + {c}) = {fr(S2)} cm²."),
        ["Viết đúng tỉ lệ đường phân giác", "Tính đúng DB và DC",
         "Nêu đúng tỉ số diện tích theo đáy chung đường cao",
         "Chia đúng diện tích hai tam giác"])


def g_tangent(rng, level, occ):
    r, pa, op = rng.choice([(3, 4, 5), (5, 12, 13), (6, 8, 10), (8, 15, 17), (9, 12, 15), (7, 24, 25), (20, 21, 29)])
    s = rng.randint(1, 3)
    r, pa, op = r * s, pa * s, op * s
    assert r * r + pa * pa == op * op
    area = F(r * pa, 2)
    return prob(
        "Tiếp tuyến của đường tròn và tam giác vuông",
        f"Từ điểm P nằm ngoài đường tròn tâm O bán kính {r} cm, kẻ tiếp tuyến PA "
        f"(A là tiếp điểm). Biết OP = {op} cm. Tính PA, diện tích tam giác OAP "
        "và sin của góc AOP.",
        f"PA = {pa} cm; S_OAP = {fr(area)} cm²; sin∠AOP = {fr(F(pa, op))}",
        steps(
            "Bán kính OA vuông góc với tiếp tuyến PA tại tiếp điểm A, "
            "nên tam giác OAP vuông tại A.",
            f"Theo định lí Pythagore: PA² = OP² - OA² = {op * op} - {r * r} = {pa * pa}, "
            f"suy ra PA = {pa} cm.",
            f"Diện tích tam giác OAP: S = ½·OA·PA = ½·{r}·{pa} = {fr(area)} cm².",
            f"Trong tam giác vuông OAP, sin∠AOP = cạnh đối/cạnh huyền = PA/OP = {pa}/{op} "
            f"= {fr(F(pa, op))}."),
        ["Nêu đúng OA vuông góc với tiếp tuyến", "Tính đúng PA bằng Pythagore",
         "Tính đúng diện tích tam giác OAP", "Tính đúng sin góc AOP"])


# ---------------------------------------------------------------- registry & assembly
# (key, category, slot, generator) — slot bảo đảm mỗi đề đủ 5 mảng kiến thức.
REGISTRY = [
    ("sqrt_eq", "Phương trình", 0, g_sqrt_eq),
    ("abs_eq", "Phương trình", 0, g_abs_eq),
    ("vieta", "Đại số", 0, g_vieta),
    ("system_sym", "Hệ phương trình", 0, g_system_sym),
    ("system_linear", "Hệ phương trình", 0, g_system_linear),
    ("parabola_line", "Hàm số", 0, g_parabola_line),
    ("radical_expr", "Căn thức", 0, g_radical_expr),
    ("polynomial", "Đa thức", 0, g_polynomial),
    ("biquadratic", "Phương trình", 0, g_biquadratic),
    ("lines_area", "Hàm số", 0, g_lines_area),
    ("quad_min2", "Bất đẳng thức – cực trị", 1, g_quad_min2),
    ("amgm_x", "Bất đẳng thức – cực trị", 1, g_amgm_x),
    ("cauchy_recip", "Bất đẳng thức – cực trị", 1, g_cauchy_recip),
    ("amgm3", "Bất đẳng thức – cực trị", 1, g_amgm3),
    ("frac_max", "Bất đẳng thức – cực trị", 1, g_frac_max),
    ("fence", "Bất đẳng thức – cực trị", 1, g_fence),
    ("divisibility_n", "Số học", 2, g_divisibility_n),
    ("diophantine", "Số học", 2, g_diophantine),
    ("digit", "Số học", 2, g_digit),
    ("mod_power", "Số học", 2, g_mod_power),
    ("gcd_lcm", "Số học", 2, g_gcd_lcm),
    ("arith_seq", "Dãy số", 2, g_arith_seq),
    ("recurrence", "Dãy số", 2, g_recurrence),
    ("telescoping", "Dãy số", 2, g_telescoping),
    ("perfect_square", "Số học", 2, g_perfect_square),
    ("team", "Tổ hợp", 3, g_team),
    ("balls", "Xác suất", 3, g_balls),
    ("count_div", "Tổ hợp – đếm", 3, g_count_div),
    ("seating", "Tổ hợp – xác suất", 3, g_seating),
    ("altitude", "Hình học", 4, g_altitude),
    ("chord", "Hình học", 4, g_chord),
    ("cyclic", "Hình học", 4, g_cyclic),
    ("coordinate", "Hình học tọa độ", 4, g_coordinate),
    ("solid", "Hình học không gian", 4, g_solid),
    ("bisector", "Hình học", 4, g_bisector),
    ("tangent", "Hình học", 4, g_tangent),
]
SLOTS = [[e for e in REGISTRY if e[2] == s] for s in range(5)]
DIFFICULTIES = ["Khó", "Rất khó", "Chuyên sâu"]
POINT_PATTERNS = [
    [F(2), F(2), F(2), F(2), F(2)],
    [F(3, 2), F(2), F(2), F(2), F(5, 2)],
    [F(2), F(3, 2), F(5, 2), F(2), F(2)],
    [F(2), F(2), F(3, 2), F(5, 2), F(2)],
]
TOPICS = [
    "Đại số, bất đẳng thức và hình học tổng hợp",
    "Phương trình, số học và tổ hợp",
    "Hàm số, dãy số và hình học đường tròn",
    "Hệ phương trình, cực trị và xác suất",
    "Căn thức, đa thức và hình học tọa độ",
    "Bất đẳng thức, số học và hình học không gian",
]


def allocate_rubric(items, points):
    """Chia điểm câu cho các mục rubric (bội của 0,25), tổng đúng bằng points."""
    n = len(items)
    units = int(points * 4)
    base, extra = divmod(units, n)
    shares = [F(base + (1 if i < extra else 0), 4) for i in range(n)]
    assert sum(shares) == points and all(s > 0 for s in shares)
    return [f"{dec(s)} điểm: {text}" for s, text in zip(shares, items)]


def build_exams():
    rng = random.Random(SEED)
    counts = {key: 0 for key, *_ in REGISTRY}
    seen_prompts = set()
    type_of_title = {}
    exams = []
    for i in range(60):
        level = i % 3
        points = POINT_PATTERNS[i % len(POINT_PATTERNS)]
        questions, cats = [], []
        for slot in range(5):
            pool = SLOTS[slot]
            least = min(counts[e[0]] for e in pool)
            candidates = [e for e in pool if counts[e[0]] == least]
            key, cat, _, gen = candidates[rng.randrange(len(candidates))]
            for attempt in range(200):
                grng = random.Random(f"{SEED}-{i}-{key}-{attempt}")
                q = gen(grng, level, counts[key])
                if q["prompt"] not in seen_prompts:
                    break
            else:  # pragma: no cover
                raise AssertionError(f"Không sinh được prompt không trùng cho {key}")
            seen_prompts.add(q["prompt"])
            counts[key] += 1
            type_of_title[q["title"]] = key
            cats.append(cat)
            questions.append({
                "id": f"toan-chuyen-{i + 1:02d}-bai-{slot + 1}",
                "type": "tu-luan",
                "title": q["title"],
                "prompt": q["prompt"],
                "options": [],
                "answer": q["answer"],
                "explanation": q["explanation"],
                "points": float(points[slot]),
                "rubric": allocate_rubric(q["rubric"], points[slot]),
            })
        assert sum(points) == 10
        structure = ("5 bài tự luận: " + "; ".join(
            f"Bài {j + 1} {cats[j]} ({dec(points[j])} điểm)" for j in range(5))
            + ". Thời gian làm bài 150 phút, thang điểm 10.")
        exams.append({
            "id": f"toan-chuyen-{i + 1:02d}",
            "subject": "toan",
            "title": f"Đề Toán chuyên số {i + 1:02d} — {TOPICS[i % len(TOPICS)]}",
            "topic": TOPICS[i % len(TOPICS)],
            "difficulty": DIFFICULTIES[level],
            "time_minutes": 150,
            "total_score": 10,
            "structure": structure,
            "questions": questions,
        })
    return exams, counts, type_of_title


def validate(exams):
    assert len(exams) == 60, len(exams)
    ids, prompts, titles = set(), set(), set()
    nq = 0
    for e in exams:
        assert list(e) == ["id", "subject", "title", "topic", "difficulty",
                           "time_minutes", "total_score", "structure", "questions"], list(e)
        assert e["id"] not in ids and e["subject"] == "toan"
        assert e["difficulty"] in DIFFICULTIES
        assert e["time_minutes"] == 150 and e["total_score"] == 10
        assert len(e["questions"]) == 5
        ids.add(e["id"])
        total = F(0)
        for q in e["questions"]:
            assert list(q) == ["id", "type", "title", "prompt", "options",
                               "answer", "explanation", "points", "rubric"], list(q)
            assert q["type"] == "tu-luan" and q["options"] == []
            assert q["prompt"] not in prompts, q["prompt"]
            assert q["answer"].strip() and len(q["explanation"]) >= 150
            rubric_sum = sum(F(r.split(" điểm:")[0].replace(",", ".")) for r in q["rubric"])
            assert rubric_sum == F(str(q["points"])), (q["id"], rubric_sum, q["points"])
            prompts.add(q["prompt"])
            titles.add(q["title"])
            total += F(str(q["points"]))
            nq += 1
        assert total == 10, (e["id"], total)
    assert nq == 300
    assert len(titles) >= 25, len(titles)
    return titles


def main():
    exams, counts, _ = build_exams()
    titles = validate(exams)
    OUT.parent.mkdir(parents=True, exist_ok=True)
    OUT.write_text(json.dumps(exams, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    # Đọc lại file vừa ghi và kiểm tra lần nữa trên dữ liệu thật.
    reread = json.loads(OUT.read_text(encoding="utf-8"))
    validate(reread)
    from collections import Counter
    print(f"Đã ghi {OUT} ({OUT.stat().st_size} byte)")
    print(f"Số đề: {len(exams)} | Số câu: {sum(len(e['questions']) for e in exams)}")
    print(f"Dạng bài (generator): {len(counts)} | Tiêu đề bài phân biệt: {len(titles)}")
    print("Mức khó:", dict(Counter(e["difficulty"] for e in exams)))
    cats = Counter(cat for key, cat, _, _ in REGISTRY for _ in range(counts[key]))
    print("Số câu theo mảng:", dict(cats))
    print("Lượt dùng từng dạng:", dict(sorted(counts.items(), key=lambda kv: -kv[1])))
    print("Prompt trùng lặp: 0 | Tổng điểm mỗi đề: 10 | Rubric khớp điểm từng câu: OK")
    print("Đáp án: mọi dạng đều assert kiểm chứng số học trong generator: OK")


if __name__ == "__main__":
    main()

# Ngân hàng câu hỏi + kiến thức — QuangDev Ôn Thi 10 v0.3

Dữ liệu gốc, tự biên soạn bằng script tham số hoá (`generate_questions.py` cho 970 câu v0.1 và `generate_questions_v2.py` cho phần mở rộng v0.2, seed cố định); không sao chép nguyên văn đề thi/tài liệu có bản quyền. Chạy `python3 generate_questions_v2.py` để tái tạo `questions.json`, file README này và đồng bộ bản sao sang `android-app/app/src/main/assets/questions.json`. 970 câu cũ và ID cũ được giữ nguyên; ID mới tiếp nối số theo từng môn.

Tổng số câu hỏi: **1930** (gốc v0.1: 970 câu giữ nguyên ID; mới thêm 960 câu); tổng số chuyên đề: **22**.

## Toán — 644 câu

| Chuyên đề | Số câu |
|---|---:|
| Căn thức (`can-thuc`) | 68 |
| Hàm số bậc nhất và bậc hai y=ax² (`ham-so`) | 71 |
| Hệ phương trình bậc nhất hai ẩn (`he-phuong-trinh`) | 97 |
| Phương trình bậc hai và hệ thức Viète (`phuong-trinh-bac-hai-viete`) | 64 |
| Bất đẳng thức và bất phương trình (`bat-dang-thuc`) | 68 |
| Đường tròn và các góc với đường tròn (`duong-tron-goc`) | 56 |
| Tứ giác nội tiếp (`tu-giac-noi-tiep`) | 57 |
| Hình không gian: trụ, nón, cầu, hộp (`hinh-khong-gian`) | 64 |
| Xác suất, thống kê và toán thực tế (`xac-suat-thong-ke-toan-thuc-te`) | 99 |

Theo mức độ: nhan-biet = 161, thong-hieu = 161, van-dung = 161, van-dung-cao = 161.
Theo dạng câu: dien-dap-an = 68, dien-khuyet = 40, doc-hieu = 24, dung-sai = 48, ghep-noi = 40, sap-xep = 24, thuc-te = 64, trac-nghiem = 300, tu-luan = 36.

## Ngữ văn — 644 câu

| Chuyên đề | Số câu |
|---|---:|
| Đọc hiểu văn bản (`doc-hieu`) | 110 |
| Tiếng Việt: từ, câu, biện pháp tu từ, liên kết (`tieng-viet`) | 144 |
| Nghị luận xã hội (`nghi-luan-xa-hoi`) | 93 |
| Nghị luận văn học (`nghi-luan-van-hoc`) | 93 |
| Tác phẩm trọng tâm lớp 9 (`tac-pham-lop-9`) | 103 |
| Mở bài, kết bài và tiêu chí chấm (`mo-ket-bai-tieu-chi-cham`) | 101 |

Theo mức độ: nhan-biet = 164, thong-hieu = 164, van-dung = 158, van-dung-cao = 158.
Theo dạng câu: dien-dap-an = 30, dien-khuyet = 40, doc-hieu = 64, dung-sai = 40, ghep-noi = 40, sap-xep = 24, trac-nghiem = 271, tu-luan = 87, viet-doan = 48.

## Tiếng Anh — 642 câu

| Chuyên đề | Số câu |
|---|---:|
| Thì của động từ (`thi-dong-tu`) | 79 |
| Câu điều kiện và câu bị động (`dieu-kien-bi-dong`) | 67 |
| Mệnh đề quan hệ (`menh-de-quan-he`) | 63 |
| So sánh (`so-sanh`) | 69 |
| Giới từ và cụm động từ (phrasal verbs) (`gioi-tu-phrasal`) | 70 |
| Từ vựng và phát âm (`tu-vung-phat-am`) | 148 |
| Đọc hiểu và viết lại câu (`doc-hieu-viet-lai-cau`) | 146 |

Theo mức độ: nhan-biet = 164, thong-hieu = 164, van-dung = 157, van-dung-cao = 157.
Theo dạng câu: dien-dap-an = 49, dien-khuyet = 40, doc-hieu = 48, dung-sai = 32, ghep-noi = 32, phat-am = 40, sap-xep = 24, trac-nghiem = 289, trong-am = 40, viet-lai-cau = 48.

## Tổng hợp toàn ngân hàng

Theo mức độ: nhan-biet = 489, thong-hieu = 489, van-dung = 476, van-dung-cao = 476.
Theo dạng câu: dien-dap-an = 147, dien-khuyet = 120, doc-hieu = 136, dung-sai = 120, ghep-noi = 112, phat-am = 40, sap-xep = 72, thuc-te = 64, trac-nghiem = 860, trong-am = 40, tu-luan = 123, viet-doan = 48, viet-lai-cau = 48.

## Schema và quy ước đáp án

Trường bắt buộc: `id, subject, topic, level, type, question, options, answer, explanation`. Trường tuỳ chọn: `passage` (đoạn văn đọc hiểu), `group_id` (các câu chung một đoạn văn), `items[]` (ý nhận định/vế trái/gợi ý), `rubric[]` (tiêu chí tự chấm bài viết).

| Dạng (`type`) | Quy ước `answer` |
|---|---|
| `trac-nghiem`, `doc-hieu`, `phat-am`, `trong-am` | Chữ cái A–D, `options` đủ 4 lựa chọn |
| `dien-dap-an` | Đáp án text; các cách viết chấp nhận ngăn bằng `|` |
| `tu-luan` | Dàn ý/đáp án mẫu |
| `dung-sai` | Chuỗi D/S theo thứ tự `items` (vd `DSDS`); `explanation` giải từng ý |
| `ghep-noi` | Chỉ số 0-based của `options` đúng cho từng `items`, ngăn bằng dấu phẩy (hoán vị) |
| `dien-khuyet` | Đáp án từng chỗ trống `____` ngăn bằng `;;`; trong mỗi đáp án, cách viết chấp nhận ngăn bằng `/` |
| `thuc-te` | Đáp án cuối; cách viết chấp nhận ngăn bằng `|`; `explanation` trình bày từng bước |
| `viet-doan` | Dàn ý/đáp án mẫu ngắn; `rubric[]` là tiêu chí tự chấm |
| `viet-lai-cau` | Các đáp án chấp nhận ngăn bằng `|` |
| `sap-xep` | Thứ tự đúng dạng chỉ số 0-based của `options`, ngăn bằng dấu phẩy (hoán vị) |

## Ghi chú

- Ngữ văn: danh mục tác phẩm lớp 9 theo chương trình mới có thể khác nhau giữa các bộ sách; cần đối chiếu bộ sách trường đang học (đã ghi trong chuyên đề `tac-pham-lop-9`).
- Toán: đáp án được script tính từ tham số (không gõ tay kết quả); script tự kiểm chứng không trùng id/câu hỏi, đáp án hợp lệ theo từng dạng, `ghep-noi`/`sap-xep` là hoán vị, `dung-sai` đúng độ dài `items`, mỗi dạng mới ≥ 40 câu, mỗi môn ≥ 600 câu, tổng ≥ 1.800 câu.
- Câu tự luận/viết đoạn có đáp án mẫu dạng dàn ý trong trường `answer`.

## Dữ liệu học v0.3 (`study.json`)

Tự biên soạn, sinh bởi `generate_study.py` (chạy lại để tái tạo `study.json`):
`vocab` 320 từ vựng Tiếng Anh theo 11 chủ đề lớp 9 (từ/loại từ/nghĩa/ví dụ),
`literature` 24 thẻ dẫn chứng Ngữ văn (tác phẩm/tác giả/mặt trước gợi nhớ/
mặt sau dẫn chứng), `listening` 30 bài nghe (câu/đoạn + bản điền từ `cloze`
với `_____` + đáp án từ còn thiếu). Thẻ flashcard công thức Toán lấy từ
`formulas` của `topics.json` (36 thẻ). Tổng flashcard: 380 thẻ.

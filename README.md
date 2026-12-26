# QuangDev Ôn Thi 10

Phần mềm ôn thi vào lớp 10 (Toán / Ngữ văn / Tiếng Anh) của QuangDev:
một file `.exe` Windows chạy offline, giao diện web tiếng Việt responsive
máy tính + điện thoại, tông xanh navy, logo Thơm AI. Go thuần thư viện
chuẩn, không phụ thuộc ngoài (thư viện QR nội bộ trong `internal/qrcode`).

## Tính năng v0.5 (giai đoạn 3 lộ trình "làm hết")

- **Phòng thi trực tuyến cùng mạng** (tab Phòng thi & Thi đấu, Windows
  là máy chủ): giáo viên/chủ phòng (đăng nhập quản trị) tạo phòng **mã
  6 ký tự**, chọn môn/chuyên đề/số câu/thời gian hoặc cấu trúc đề tham
  khảo Chung/Hà Nội/TP.HCM/Đà Nẵng, giới hạn số em (tối đa 60); học
  sinh vào bằng mã + tên từ trình duyệt điện thoại/máy tính **cùng
  Wi-Fi** qua trang nhẹ `/phong` (quét QR chiếu trên màn hình chủ
  phòng), chủ phòng bấm **Bắt đầu đồng loạt**, đồng hồ đếm ngược **theo
  máy chủ** (polling 2 giây), nộp bài **một lần**, bảng xếp hạng trực
  tiếp, kết quả từng em + đáp án/lời giải chỉ hiện sau khi phòng kết
  thúc, hết giờ phòng **tự đóng** (ân hạn nộp 15 giây), cả phòng nộp
  xong đóng luôn. Top 1/2/3 nhận 30/20/10 điểm thưởng, em đã nộp còn
  lại 5. Trùng tên hồ sơ sẵn có thì bài ghi vào tiến độ + sổ câu sai.
- **Thi đấu 1-1 theo chuyên đề**: tạo trận **mã thách đấu 6 ký tự**,
  hai người cùng bộ câu ngắn chấm tự động, từng câu bấm giờ đồng bộ máy
  chủ, điểm = đúng 100 + thưởng tốc độ tối đa 100 (đúng một phần theo
  tỉ lệ); hoặc **chơi cùng máy hai lượt luân phiên** (hot-seat, không
  cần mạng — thời gian từng câu do trình duyệt đo). Thắng +50 điểm
  thưởng, hòa +25, thua +10; **huy hiệu** theo trận thắng/điểm tích
  lũy; **bảng xếp hạng lớp/local** theo điểm thưởng (lọc theo lớp).
- **An toàn**: mã phòng chờ hết hạn 2 giờ (kết quả giữ 2 giờ), mã thách
  đấu chờ 30 phút; token riêng từng người + token chủ phòng; không gửi
  đáp án trước khi phòng kết thúc/câu đấu kết thúc; giới hạn số
  người/phòng và số phòng/trận đồng thời; **nhật ký phòng/trận** lưu
  bền (tab Phòng thi & Thi đấu, cần quản trị). Phòng/trận đang chạy chỉ
  ở bộ nhớ máy chủ — tắt app là đóng; điểm thưởng lưu bền + kèm sao lưu.
- **Android v0.5**: màn Phòng thi & thi đấu nhập **địa chỉ máy chủ
  (IP:cổng) + mã** mở trang `/phong` ngay trong app (WebView) hoặc
  trình duyệt ngoài; quét QR của giáo viên bằng camera cũng vào thẳng.
  Giới hạn: phải cùng Wi-Fi với máy chủ Windows đang chạy, điểm
  thưởng/xếp hạng lưu trên máy chủ.
- Tiến độ cũ giữ nguyên; sao lưu JSON kèm điểm thưởng.

## Tính năng v0.4 (giai đoạn 2 lộ trình "làm hết")

- **Lộ trình cá nhân hoá** (tab Lộ trình, Windows + Android): phân tích
  điểm yếu theo môn/chuyên đề/mức độ từ lịch sử, mục tiêu điểm **từng
  môn**, đếm ngược ngày thi + giai đoạn ôn (xây nền/tăng tốc/nước
  rút/tuần cuối), kế hoạch 7 ngày **tự điều chỉnh** mỗi lần mở (ưu tiên
  chuyên đề yếu + câu sai ngắt quãng đến hạn + flashcard chưa thuộc +
  thi thử cuối tuần/nước rút), nhắc học trong app; Android thêm thông
  báo nhắc học hằng ngày (AlarmManager, cần quyền thông báo).
- **Báo cáo phụ huynh Telegram/email** (tab Phụ huynh, cần quản trị):
  phụ huynh tự nhập bot token/chat id + SMTP (host/cổng/bảo mật
  STARTTLS/TLS/tài khoản/mật khẩu ứng dụng/from/to), bí mật lưu **mã
  hoá AES-GCM local**, không hiện lại, không nằm trong sao lưu; gửi thử,
  gửi ngay, **báo cáo tuần tự động** theo lịch chọn (khi app đang chạy,
  gửi bù trong 72 giờ nếu máy tắt lúc đến giờ), nhật ký gửi + lỗi hiện
  rõ. Chỉ gửi tới kênh phụ huynh tự cấu hình. Android: chia sẻ báo cáo
  tuần qua intent (Zalo/email/Telegram…).
- **Quản lý lớp học giáo viên** (tab Lớp học, Windows là chính): tạo lớp
  + mã lớp `LOP-XXXXXX`, danh sách học sinh nhập tay/CSV (phẩy hoặc chấm
  phẩy, có/không tiêu đề), giao bài theo môn/chuyên đề/mức độ/số
  câu/thời gian/hạn nộp + mã bài `BAI-XXXXXX`, học sinh làm bằng hồ sơ +
  mã lớp trên máy/LAN; giáo viên xem tiến độ/điểm từng em (đã nộp/chưa
  nộp/nộp muộn/điểm cao nhất), xuất điểm **CSV** (UTF-8 BOM mở Excel) và
  **Excel .xlsx thật** (OOXML tự tạo). Android: dán **mã bài điện thoại
  `QDOT1.…`** (chứa đúng danh sách câu) làm offline, chia sẻ kết quả cho
  giáo viên.
- Tiến độ cũ giữ nguyên; sao lưu JSON kèm lớp/bài giao nhưng **không**
  chứa bot token/mật khẩu SMTP.

## Tính năng v0.3 (giai đoạn 1 lộ trình "làm hết")

- **Flashcard 380 thẻ**: 36 thẻ công thức Toán (từ `topics.formulas`),
  320 từ vựng Tiếng Anh theo 11 chủ đề lớp 9 (nghĩa + ví dụ), 24 thẻ dẫn
  chứng Ngữ văn (tác giả/tác phẩm/nhân vật/chi tiết). Lật thẻ, đánh dấu
  thuộc/chưa thuộc, ôn ngắt quãng 1/3/7 ngày, xáo trộn, lọc theo chuyên
  đề/chủ đề và thẻ đến hạn hôm nay. Cả Windows + Android, tiến độ theo
  học sinh (Android lưu trên máy).
- **Nghe tiếng Anh**: 30 câu/đoạn tự biên soạn đọc bằng giọng đọc (TTS)
  của máy — Web Speech API trên trình duyệt Windows, TextToSpeech trên
  Android (**cần giọng tiếng Anh trên máy**). Chép chính tả + điền từ còn
  thiếu, chấm ngay (chép chính tả chấm theo tỉ lệ từ đúng), chỉnh tốc độ đọc.
- **Sổ tay công thức + phiếu bài tập in/PDF**: trang in công thức theo
  chuyên đề; tạo phiếu bài tập chọn môn/chuyên đề/số câu/mức độ, in hoặc
  lưu PDF qua print của trình duyệt, đáp án + lời giải riêng trang cuối,
  mã seed để in lại đúng phiếu cũ. Android in qua Android Print hoặc chia
  sẻ text/HTML.
- **Kho đề mẫu tỉnh/năm**: 27 bộ đề (cấu trúc tham khảo Hà Nội/TP.HCM/
  Đà Nẵng × năm học 2024-2025/2025-2026/2026-2027 × Toán/Văn/Anh) sinh từ
  ngân hàng theo ma trận chuyên đề/mức độ cố định từng bộ, seed lưu sẵn
  nên đề ổn định, làm bấm giờ hoặc in đề. **Đề mẫu tự biên soạn theo cấu
  trúc tham khảo, không phải đề chính thức của Sở GD&ĐT.**
- Tiến độ cũ (hồ sơ, bài làm, sổ câu sai, câu khó) giữ nguyên khi nâng cấp;
  sao lưu JSON kèm tiến độ flashcard + lịch sử nghe.

## Tính năng v0.2

- Ngân hàng 1.930 câu gốc (Toán 644, Ngữ văn 644, Tiếng Anh 642), 13 dạng bài: trắc nghiệm, đúng/sai nhiều ý, ghép nối, điền khuyết, đọc hiểu theo chùm, bài toán thực tế nhiều bước, viết đoạn có rubric, viết lại câu, phát âm/trọng âm, sắp xếp câu, điền đáp án, tự luận.
- Luyện tăng dần độ khó, thi thử cấu trúc tham khảo Chung/Hà Nội/TP.HCM/Đà Nẵng, đề hỗn hợp liên chuyên đề, ôn câu sai ngắt quãng 1/3/7 ngày. Bản Android cùng dữ liệu/tính năng.

- Kiến thức theo chuyên đề: lý thuyết, công thức, ví dụ, lỗi hay mắc, mẹo; tìm kiếm.
- Luyện theo chuyên đề + mức độ (nhận biết → vận dụng cao), chấm ngay + giải thích.
- Test nhanh 15 phút; thi thử bấm giờ Toán 40 câu/120 phút, Anh 50 câu/60 phút,
  Văn đọc hiểu + tiếng Việt + nghị luận tự luận/120 phút; chấm thang 10,
  xem lại đáp án/lời giải, làm lại câu sai, sổ tay câu sai, đánh dấu câu khó.
- Hồ sơ học sinh (không cần mật khẩu), tiến độ theo môn/chuyên đề/mức độ,
  biểu đồ mạnh/yếu, lịch sử bài, kế hoạch ôn theo ngày đến ngày thi, nhắc
  học trong app, huy hiệu.
- Trợ lý Thơm AI: giải thích offline; Gemini tuỳ chọn (tự nhập API key, lưu
  mã hoá AES-GCM local, không hiện lại) sinh câu hỏi xem trước rồi mới lưu
  ngân hàng cá nhân.
- Bản quyền: dùng thử 30 ngày + ân hạn 5, key Ed25519 gắn một máy
  (chuỗi/file/QR), gói 3/6/12 tháng/vĩnh viễn (giá gợi ý chờ chốt), tạo key
  bằng mật khẩu quản trị, quản lý khách/doanh thu; hết hạn khóa quản lý,
  vẫn học cơ bản. Sao lưu/khôi phục tiến độ JSON.
- Server cổng 8796 (fallback +10), tự mở trình duyệt, nút Thoát hẳn,
  `/api/health`, dữ liệu JSON trong `data` cạnh exe (fallback AppData).

## Dữ liệu

Ngân hàng nhúng bằng `go:embed`:

- `data/topics.json` — `{id, subject: toan|van|anh, name, theory, formulas[],
  example{q,a}, errors[], tips[]}`
- `data/study.json` — v0.3 tự biên soạn (sinh bởi `data/generate_study.py`):
  `vocab[]` 320 từ vựng Anh theo chủ đề, `literature[]` 24 thẻ dẫn chứng
  Văn, `listening[]` 30 bài nghe chép chính tả/điền từ.
- `data/questions.json` — `{id, subject, topic, level, type, question,
  options[], answer, explanation}` với `level` ∈ nhận biết/thông hiểu/vận
  dụng/vận dụng cao, `type` ∈ trac-nghiem/tu-luan/dien-dap-an/dung-sai/ghep-noi/dien-khuyet/doc-hieu/thuc-te/viet-doan/viet-lai-cau/phat-am/trong-am/sap-xep; fields tùy chọn passage/group_id/items[]/rubric[]. Đáp án trắc
  nghiệm là chữ cái A–D hoặc nội dung lựa chọn; điền đáp án nhận nhiều đáp
  án cách nhau bằng `|` (chấm bỏ dấu tiếng Việt).

## Build

Cần Go (máy này: `~/workspace/tools/go/bin`).

```bash
export PATH="$HOME/workspace/tools/go/bin:$PATH"
go vet ./... && go test ./...
GOOS=windows GOARCH=amd64 go vet ./...
VERSION=0.5 bash scripts/build-setup.sh   # ra dist/QuangDevOnThi10-Setup-v0.5.exe
```

Chạy thử trên Linux: `QUANGDEV_ON_THI_10_NO_BROWSER=1 go run .`
(cổng đổi bằng `QUANGDEV_ON_THI_10_PORT`, thư mục dữ liệu bằng
`QUANGDEV_ON_THI_10_DATA`).

Setup một file (`cmd/setup`) nhúng exe + hướng dẫn + icon, cài không cần
admin vào `%LOCALAPPDATA%\QuangDevOnThi10`, tạo shortcut Desktop/Start
Menu, gỡ giữ dữ liệu.

## Bảo mật / bản quyền — đọc trước khi bán

- Khóa ký hiện tại là **khóa DEV** (`assets/admin_key.enc.json` +
  `assets/public_key.txt`), mật khẩu quản trị mặc định theo quy ước năm
  viết phần mềm (dạng `***-*-20**` trong tài liệu). **Trước khi bán phải**
  chạy `go run ./cmd/keysetup -password '<mật khẩu thật>' -label PRODUCTION`
  rồi build lại; key DEV sẽ hết hiệu lực. Xem `RELEASE.md`.
- API key Gemini mã hoá bằng khóa suy ra từ mã máy: chép dữ liệu sang máy
  khác sẽ không giải mã được, phải nhập lại key. Bot token Telegram/mật
  khẩu SMTP cũng vậy (mã hoá AES-GCM, nhập lại khi đổi máy); app chỉ gửi
  báo cáo tới kênh phụ huynh tự cấu hình, không gửi dữ liệu nơi khác.

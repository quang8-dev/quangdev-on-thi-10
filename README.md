# QuangDev Ôn Thi 10

Phần mềm ôn thi vào lớp 10 (Toán / Ngữ văn / Tiếng Anh) của QuangDev:
một file `.exe` Windows chạy offline, giao diện web tiếng Việt responsive
máy tính + điện thoại, tông xanh navy, logo Thơm AI. Go thuần thư viện
chuẩn, không phụ thuộc ngoài (thư viện QR nội bộ trong `internal/qrcode`).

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
bash scripts/build-setup.sh   # ra dist/QuangDevOnThi10-Setup-v0.2.exe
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
  khác sẽ không giải mã được, phải nhập lại key.

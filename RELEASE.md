# Checklist phát hành QuangDev Ôn Thi 10

## Bắt buộc trước khi bán

- [ ] Tạo khóa ký **PRODUCTION** bằng mật khẩu thật của Phùng:
      `go run ./cmd/keysetup -password '<mật khẩu thật>' -label PRODUCTION`
      rồi build lại Setup. Key/gói ký bằng khóa DEV hết hiệu lực — đổi
      khóa **trước** lần bán đầu tiên, không đổi sau khi đã có khách.
- [ ] Chốt **giá bán chính thức** 3/6/12 tháng/vĩnh viễn (giá trong app là
      giá gợi ý) và thông tin liên hệ/thanh toán trong mục Quản trị.
- [ ] Kiểm tra mật khẩu quản trị thật **không xuất hiện** trong
      `docs/`, `README.md`, `RELEASE.md` (chỉ dạng `***-*-20**`):
      `grep -r '<mật khẩu thật>' docs README.md RELEASE.md` phải ra 0 dòng.
- [ ] Rà soát ngân hàng câu hỏi: đủ chuyên đề 3 môn, đáp án/lời giải đúng,
      tỉ lệ mức độ hợp lý; thi thử Toán đủ 40 câu, Anh đủ 50 câu, Văn có
      câu tự luận nghị luận.
- [ ] Chạy thử trên Windows thật: cài Setup, shortcut Desktop/Start Menu,
      mở trình duyệt, điện thoại cùng Wi-Fi vào được, Thoát hẳn, gỡ cài
      đặt giữ dữ liệu, cài lại còn tiến độ.
- [ ] Ký số file exe/Setup (chứng thư code signing) để giảm cảnh báo
      SmartScreen; icon exe hiện dựa vào shortcut (chưa nhúng resource icon).
- [ ] Kiểm chứng Gemini bằng API key thật (sinh câu, lưu ngân hàng cá
      nhân, chấm bài văn v0.6 trên Windows + Android).
- [ ] Kiểm chứng luyện nói v0.6 trên máy thật: Chrome/Edge tại
      127.0.0.1 (quyền micro, nhận dạng cần mạng), Android
      SpeechRecognizer + quyền RECORD_AUDIO, TTS giọng tiếng Anh.

## Kiểm thử mỗi bản

- [ ] `go vet ./...` và `GOOS=windows GOARCH=amd64 go vet ./...`
- [ ] `go test ./...` (trộn đề, chấm điểm, tiến độ, bản quyền, sao lưu)
- [ ] Chạy Linux thật: `/api/health`, luyện, thi thử, nộp bài.
- [ ] `bash scripts/build-setup.sh` ra `dist/QuangDevOnThi10-Setup-v<version>.exe`;
      cập nhật version trong `model.go`, `cmd/setup/main.go` (DisplayVersion)
      và script build khi tăng phiên bản.

## Ghi chú

- Dùng thử 30 ngày + ân hạn 5; hết hạn khóa quản lý, vẫn học cơ bản.
- Key gắn một máy (mã máy `QDOT-…`); chuyển máy cấp key mới, thu hồi key
  cũ bằng danh sách thu hồi ký số (`/api/license/revoke`).
- Sao lưu tiến độ JSON không chứa mật khẩu/API key/bản quyền, cũng không
  chứa bot token Telegram/mật khẩu SMTP báo cáo phụ huynh (mã hoá AES-GCM
  local, đổi máy phải nhập lại). Trước khi bán kiểm chứng gửi Telegram/
  email thật bằng bot/SMTP của phụ huynh mẫu và xuất điểm mở bằng Excel
  thật.

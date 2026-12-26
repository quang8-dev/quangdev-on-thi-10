# QuangDev Ôn Thi 10 — Android v0.7

v0.6.1: model Gemini mặc định **gemini-3.8-flash** (chọn model khác trong màn hình chấm văn), app không nhúng sẵn API key — tự nhập key trong app, lưu mã hoá trên máy.

App học sinh độc lập, offline: kiến thức/công thức theo chuyên đề (Toán/Văn/Anh),
luyện theo chuyên đề chấm ngay + giải thích, test nhanh 15 phút, thi thử bấm giờ
chấm thang 10, sổ câu sai, câu đánh dấu, biểu đồ mạnh/yếu, tiến độ lưu trên điện
thoại (SharedPreferences). Tự luận hiện đáp án mẫu để tự chấm (đạt 1 / một phần
0,5 / chưa đạt 0).

## Tính năng v0.6 (giai đoạn cuối lộ trình "làm hết")

- **Chấm bài văn theo tiêu chí**: 10 đề mẫu (nghị luận xã hội/văn học,
  đoạn văn ~200 chữ) + đề tự nhập; chấm thang 10 theo 5 tiêu chí
  (nội dung 3/cấu trúc 2/dẫn chứng 2/diễn đạt 2/chính tả 1). Gemini:
  API key tự nhập trong app, lưu mã hoá AES-GCM bằng AndroidKeyStore
  (không hiện lại, không nằm trong xuất tiến độ), cần mạng, gọi thẳng
  `generativelanguage.googleapis.com`; lỗi key/mạng/hạn mức báo rõ.
  Offline: rubric tự chấm 15 mục (trộn 40%) + kiểm tra độ dài/cấu
  trúc/từ nối/dẫn chứng/lỗi cơ bản. Lịch sử bài văn lưu tiến độ, chia
  sẻ bài + kết quả qua intent.
- **Luyện nói tiếng Anh**: 24 câu mẫu theo chủ đề + nghĩa tiếng Việt,
  TTS chậm/thường, ghi âm bằng SpeechRecognizer (`RecognizerIntent`,
  en-US; quyền RECORD_AUDIO chỉ xin khi bấm ghi, app không lưu bản ghi,
  dịch vụ nhận dạng của máy thường cần mạng), so khớp LCS từng từ
  (don't = do not), chấm %, từ đúng/sai, từ cần luyện lại bấm nghe TTS,
  từ thừa; không có dịch vụ nhận dạng thì hướng dẫn + tự gõ câu đã đọc
  để chấm. Lịch sử luyện nói lưu tiến độ.
- Xuất/nhập JSON kèm `essay_log`/`speaking_log` (map theo học sinh như
  Windows khi xuất; nhập chấp nhận cả map lẫn mảng), tiến độ cũ giữ
  nguyên. versionName 0.7, versionCode 8.

## Tính năng v0.5

- **Phòng thi & thi đấu 1-1**: nhập địa chỉ máy chủ (IP:cổng) + mã 6 ký
  tự, mở trang `/phong` trong WebView hoặc trình duyệt ngoài; cần cùng
  Wi-Fi với máy Windows chủ phòng, điểm thưởng lưu trên máy chủ.

## Tính năng v0.4

- **Lộ trình cá nhân hoá** tính từ tiến độ local: điểm yếu
  môn/chuyên đề/mức độ, mục tiêu điểm từng môn + ngày thi + phút/ngày +
  giờ nhắc (màn Hồ sơ & mục tiêu, lưu cùng SharedPreferences, tiến độ cũ
  giữ nguyên), đếm ngược + giai đoạn ôn, kế hoạch 7 ngày ưu tiên chuyên
  đề yếu/câu sai đến hạn/flashcard, **thông báo nhắc học** hằng ngày
  (AlarmManager inexact + `ReminderReceiver`, quyền POST_NOTIFICATIONS,
  lên lịch lại sau khởi động máy; máy tiết kiệm pin có thể báo chậm).
- **Bài giáo viên giao**: dán mã bài điện thoại `QDOT1.…` (base64url JSON
  chứa question_ids, cùng định dạng bản Windows sinh), làm offline chấm
  thang 10, chia sẻ kết quả (text) cho giáo viên; lượt bài lưu
  `kind=giao-bai` + mã bài/tên lớp, đồng bộ JSON kèm theo.
- **Báo cáo phụ huynh**: tạo báo cáo tuần từ tiến độ local và chia sẻ qua
  intent (không tự gửi Telegram/SMTP từ điện thoại — kênh tự động nằm ở
  bản Windows).

## Tính năng v0.3

- **Flashcard 380 thẻ** (36 công thức Toán từ topics, 320 từ vựng Anh theo
  11 chủ đề lớp 9 kèm nghĩa/ví dụ, 24 dẫn chứng Văn): lật thẻ, thuộc/chưa
  thuộc, ôn ngắt quãng 1/3/7 ngày, xáo trộn, theo chuyên đề/chủ đề, thẻ
  đến hạn hôm nay; nút đọc từ tiếng Anh bằng TTS. Tiến độ lưu cùng
  SharedPreferences (`flash`), tiến độ cũ giữ nguyên.
- **Nghe tiếng Anh**: 30 câu/đoạn tự biên soạn, Android TextToSpeech
  (**cần giọng tiếng Anh trên máy**), chép chính tả (chấm tỉ lệ từ đúng
  theo LCS) + điền từ còn thiếu, chấm ngay, tốc độ đọc 0.6×–1.2×.
- **Sổ tay công thức + phiếu bài tập**: in/lưu PDF qua Android Print
  (WebView `createPrintDocumentAdapter`) hoặc chia sẻ text/HTML; đáp án
  riêng trang cuối (`page-break-before`).
- **Kho đề mẫu tỉnh/năm**: 27 bộ (Hà Nội/TP.HCM/Đà Nẵng × 2024-2025/
  2025-2026/2026-2027 × 3 môn), ma trận chuyên đề (chia đều + xoay theo
  seed) / mức độ, seed cố định từ mã bộ đề nên đề ổn định; làm bấm giờ
  hoặc in đề. Đề mẫu tự biên soạn theo cấu trúc tham khảo, không phải đề
  chính thức.
- Dữ liệu mới `assets/study.json` đồng bộ từ `../data/study.json` lúc build
  (sinh bởi `data/generate_study.py`).

## Tính năng v0.2

- **Dạng câu hỏi mới** (schema mở rộng thêm `passage`, `group_id`, `items[]`,
  `rubric[]` — đều tùy chọn, câu cũ không có vẫn chạy):
  - `dung-sai`: chọn Đúng/Sai từng ý, điểm tỉ lệ theo số ý đúng (`answer` dạng `DSDS`).
  - `ghep-noi`: chọn vế phải cho từng vế trái, điểm tỉ lệ (`answer` dạng `2,0,3,1`).
  - `dien-khuyet`: nhiều ô điền, điểm tỉ lệ từng ô (`answer` ngăn `;;`, đáp án
    thay thế trong một ô ngăn `/`).
  - `doc-hieu`: hiện đoạn văn `passage` kèm trắc nghiệm 4 lựa chọn; câu cùng
    `group_id` được xếp liền nhau khi bốc đề.
  - `thuc-te`, `viet-lai-cau`: nhập đáp án, chấp nhận nhiều đáp án thay thế ngăn `|`.
  - `viet-doan`: tự chấm theo từng tiêu chí `rubric[]` (Đạt 1 / Một phần 0,5 /
    Chưa 0), điểm là trung bình các tiêu chí; không có rubric thì tự chấm 1/0,5/0.
  - `phat-am`, `trong-am`: trắc nghiệm 4 lựa chọn như thường.
  - `sap-xep`: bấm các mảnh theo thứ tự, điểm tỉ lệ theo vị trí đúng
    (`answer` dạng `2,0,1,3`), có nút xóa thứ tự chọn lại.
  - Mọi dạng dùng chung trong luyện (chấm ngay), test nhanh và thi thử (chấm khi
    nộp); bài làm được ghi ngay khi chọn/gõ nên nộp bài không mất phần chưa bấm Lưu.
- **Luyện tăng dần độ khó**: màn chọn cách luyện theo chuyên đề gồm tăng dần
  Nhận biết → Thông hiểu → Vận dụng → Vận dụng cao (10 câu), trộn ngẫu nhiên,
  hoặc luyện riêng một mức độ.
- **Thi thử theo cấu trúc tham khảo** Chung / Hà Nội / TP.HCM / Đà Nẵng với số
  câu/thời gian khác nhau theo môn (vd TP.HCM Anh 40 câu/90′, Đà Nẵng Anh
  35 câu/60′). Đây là cấu trúc **mô phỏng để luyện tập, không phải cấu trúc
  chính thức** của Sở GD&ĐT — app ghi rõ điều này ở màn chọn cấu trúc.
- **Ôn câu sai ngắt quãng 1/3/7 ngày**: câu làm sai (kể cả đúng một phần) vào
  lịch ôn sau 1 ngày (`stage 0`); làm đúng tăng stage, hẹn sau 3 ngày rồi 7 ngày,
  đúng tiếp thì rời lịch; làm sai reset về 1 ngày. Trang chính có mục
  “🔁 Ôn câu đến hạn hôm nay”, sổ câu sai hiện ngày hẹn ôn. Lịch lưu cùng tiến
  độ hiện có (`review: {questionId: {nextReview: epochDay, stage}}`), tiến độ
  v0.1 cũ đọc bình thường (chưa có `review` thì mặc định trống).
- Đồng bộ JSON xuất/nhập kèm lịch ôn (`review` + `next_review`/`review_stage`
  trong `wrong_book`); nhập gộp giữ lịch đến hạn sớm hơn.

- Package: `com.quangdev.onthi10`, versionName 0.7, versionCode 8, minSdk 26, targetSdk 34.
- Kotlin thuần, không AndroidX/thư viện ngoài; dữ liệu nhúng từ `../data/topics.json`
  + `../data/questions.json` (cùng schema bản Windows) vào assets lúc build.
- Đồng bộ Windows: xuất/nhập JSON (sao chép, chia sẻ, lưu/chọn file) dùng đúng
  schema Store của bản Windows (`students/attempts/wrong_book/marked`), gộp theo
  mã lượt bài nên nhập lại không nhân đôi. Chưa đồng bộ tự động qua mạng.
- Icon: `assets/icon.png` của bản Windows (Thơm AI).

## Build

```bash
bash build-manual.sh   # aapt2 + kotlinc + d8 + apksigner, ký debug
# -> ~/workspace/your_files/QuangDevOnThi10-v0.7.apk
```

Dùng toolchain tại `~/workspace/quangdev-kids-apk-build/toolchain/` (JDK 17, SDK 34),
ghi đè bằng biến môi trường `TOOLCHAIN` nếu cần. Ký debug: cài trực tiếp được,
trước khi bán/phát hành chính thức cần keystore riêng của QuangDev.

Kiểm chứng: APK build thật bằng `build-manual.sh` (aapt2 + kotlinc +
d8 + apksigner), ký debug, `aapt dump badging` xác nhận versionCode 6/
versionName 0.6 và quyền RECORD_AUDIO. Chưa chạy trên thiết bị Android
thật (TTS tiếng Anh, SpeechRecognizer/micro, Gemini bằng key thật, in
ấn, thông báo nhắc học cần kiểm chứng trên máy thật).

v0.7: chấm bài văn AI chọn được chế độ **🏫 Máy chủ QuangDev** (nhập địa chỉ máy chủ + mã lớp ở màn hình Chấm bài văn, mã lớp lưu mã hoá AndroidKeyStore) hoặc **🔑 Key riêng** như trước. Chưa có máy chủ thật thì dùng key riêng/offline.

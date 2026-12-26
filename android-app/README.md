# QuangDev Ôn Thi 10 — Android v0.1

App học sinh độc lập, offline: kiến thức/công thức theo chuyên đề (Toán/Văn/Anh),
luyện theo chuyên đề chấm ngay + giải thích, test nhanh 15 phút, thi thử bấm giờ
(Toán 120′/Văn 120′/Anh 60′) chấm thang 10, sổ câu sai, câu đánh dấu, biểu đồ
mạnh/yếu, tiến độ lưu trên điện thoại (SharedPreferences). Tự luận hiện đáp án
mẫu để tự chấm (đạt 1 / một phần 0,5 / chưa đạt 0).

- Package: `com.quangdev.onthi10`, versionName 0.1, versionCode 1, minSdk 26, targetSdk 34.
- Kotlin thuần, không AndroidX/thư viện ngoài; dữ liệu nhúng từ `../data/topics.json`
  + `../data/questions.json` (cùng schema bản Windows) vào assets lúc build.
- Đồng bộ Windows: xuất/nhập JSON (sao chép, chia sẻ, lưu/chọn file) dùng đúng
  schema Store của bản Windows (`students/attempts/wrong_book/marked`), gộp theo
  mã lượt bài nên nhập lại không nhân đôi. Chưa đồng bộ tự động qua mạng.
- Icon: `assets/icon.png` của bản Windows (Thơm AI).

## Build

```bash
bash build-manual.sh   # aapt2 + kotlinc + d8 + apksigner, ký debug
# -> ~/workspace/your_files/QuangDevOnThi10-v0.1.apk
```

Dùng toolchain tại `~/workspace/quangdev-kids-apk-build/toolchain/` (JDK 17, SDK 34),
ghi đè bằng biến môi trường `TOOLCHAIN` nếu cần. Ký debug: cài trực tiếp được,
trước khi bán/phát hành chính thức cần keystore riêng của QuangDev.

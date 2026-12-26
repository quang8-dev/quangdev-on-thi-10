# QuangDev AI Proxy — máy chủ AI trung gian (v0.7)

Máy chủ trung gian để học sinh dùng Gemini AI (chấm bài văn, sinh câu
hỏi, giải thích) qua **mã lớp** mà không cần biết API key. Chủ máy chủ
(Phùng/giáo viên) tự nhập Gemini API key **trên trang quản trị của máy
chủ này**; key lưu mã hoá AES-256-GCM bằng khóa suy ra từ mật khẩu
quản trị, không hiện lại, **không nằm trong mã nguồn/gói phát hành**.
Tuyệt đối không gửi API key qua chat/tin nhắn — chỉ nhập trực tiếp
trong trang quản trị máy chủ.

Model mặc định: **gemini-3.8-flash** (đổi được trong trang quản trị,
có danh sách gợi ý).

> Chưa có máy chủ thật thì tính năng này ở trạng thái chờ triển khai:
> app vẫn dùng được chế độ key riêng hoặc chấm offline như trước.

## Chạy trên laptop ở nhà (mạng nội bộ / Tailscale)

1. Chạy `QuangDevAIProxy.exe` (Windows) — mặc định chỉ nghe
   `127.0.0.1:8899` (chỉ máy này). Mở trình duyệt vào
   `http://127.0.0.1:8899/`, đăng nhập mật khẩu quản trị mặc định theo
   quy ước QuangDev dạng `***-*-20**` rồi **đổi mật khẩu ngay**.
2. Nhập Gemini API key của bạn, kiểm tra model, lưu.
3. Tạo mã truy cập cho từng lớp/khách hàng (giới hạn lượt/ngày,
   token/ngày, số thiết bị, ngày hết hạn). Mã hiện **một lần** — chép
   cấp cho lớp; máy chủ chỉ lưu hash, thu hồi/mở lại/xoá được.
4. Học sinh cùng Wi-Fi: chạy lại với `-addr 0.0.0.0:8899`, trong app
   Ôn Thi 10 chọn chế độ **Máy chủ QuangDev**, nhập địa chỉ
   `http://<IP-laptop>:8899` + mã lớp. Ngoài nhà: cài Tailscale trên
   laptop + điện thoại học sinh, dùng IP Tailscale của laptop (không
   mở cổng ra Internet).
5. Mỗi lần khởi động lại máy chủ, đăng nhập trang quản trị **một lần**
   để mở khoá API key trong bộ nhớ (key không lưu dạng rõ trên đĩa).

## Chạy trên VPS + tên miền HTTPS (khi Phùng có máy chủ)

1. Chép file `QuangDevAIProxy-linux-amd64` lên VPS, chạy nền bằng
   systemd hoặc `nohup ./QuangDevAIProxy-linux-amd64 -addr 127.0.0.1:8899 &`.
2. Đặt reverse proxy HTTPS (Caddy/Nginx) cho tên miền của bạn trỏ về
   `127.0.0.1:8899`, ví dụ Caddy: `ai.ten-mien-cua-ban.vn { reverse_proxy 127.0.0.1:8899 }`.
3. Học sinh nhập địa chỉ `https://ai.ten-mien-cua-ban.vn` + mã lớp.
   Không mở trực tiếp cổng 8899 ra Internet khi chưa có HTTPS.
4. Đổi mật khẩu quản trị mặc định ngay; sao lưu cấu hình mã hoá định kỳ
   (trang quản trị → Sao lưu), giữ file sao lưu + mật khẩu cẩn thận.

## Giới hạn & nhật ký

- Mỗi mã lớp: giới hạn lượt/ngày, token ước tính/ngày, số thiết bị,
  ngày hết hạn, thu hồi tức thì; chống lạm dụng 20 lượt/phút/mã và
  giới hạn gọi Gemini đồng thời.
- Nhật ký chỉ ghi giờ/lớp/loại/token/kết quả — **không lưu nội dung
  bài làm**. Trang quản trị xem lượt dùng hôm nay/tổng và chi phí ước
  tính theo giá/1M token bạn tự đặt.
- Dữ liệu ở thư mục `ai-proxy-data/config.json` cạnh chương trình
  (API key + mã lớp đều không lưu dạng rõ).

## Build từ mã nguồn

```bash
bash build.sh   # ra dist/QuangDevAIProxy.exe + dist/QuangDevAIProxy-linux-amd64
```

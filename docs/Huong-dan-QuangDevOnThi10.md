# Hướng dẫn cài đặt và sử dụng QuangDev Ôn Thi 10

QuangDev Ôn Thi 10 giúp học sinh lớp 9 ôn thi vào lớp 10 ba môn **Toán,
Ngữ văn, Tiếng Anh**: học kiến thức theo chuyên đề, luyện theo mức độ,
test nhanh 15 phút, thi thử bấm giờ như thật, sổ tay câu sai, kế hoạch
ôn theo ngày và trợ lý Thơm AI giải thích. Phần mềm chạy **offline** trên
máy tính Windows, mở bằng trình duyệt; điện thoại cùng Wi-Fi cũng mở được.

## 1. Cài đặt

1. Chạy file `QuangDevOnThi10-Setup-v0.7.exe`.
2. Chọn **1. Cài đặt / nâng cấp** (không cần quyền admin).
3. Cài xong, bấm shortcut **QuangDev Ôn Thi 10** trên Desktop hoặc Start Menu.
4. Trình duyệt tự mở trang của phần mềm (địa chỉ `http://127.0.0.1:8796/`).
   Nếu cổng bận, phần mềm tự chuyển cổng kế tiếp.
5. Điện thoại cùng Wi-Fi: mở trình duyệt, gõ `http://<IP-máy-tính>:8796/`
   (IP máy tính xem trong cửa sổ phần mềm hoặc cài đặt mạng).

Gỡ cài đặt: chạy lại file Setup chọn **2**, hoặc gỡ trong Windows
Settings → Apps. **Dữ liệu học sinh được giữ lại** khi gỡ/cài lại.
Chọn **3** trong Setup để tạo lại shortcut nếu bị mất.

## 2. Bắt đầu học (học sinh, không cần mật khẩu)

1. Ở Trang chủ, tạo **hồ sơ học sinh**: tên, ngày thi, mục tiêu điểm.
2. Nhiều em dùng chung máy: mỗi em một hồ sơ, chọn tên ở góc trên.
3. **Kiến thức**: đọc lý thuyết, công thức, ví dụ, lỗi hay mắc, mẹo theo
   từng chuyên đề; có ô tìm kiếm.
4. **Luyện tập**: chọn môn/chuyên đề/mức độ (nhận biết → vận dụng cao),
   chấm ngay từng câu kèm giải thích.
5. **Test nhanh 15 phút** và **Thi thử** bấm giờ như thật:
   Toán 40 câu/120 phút, Tiếng Anh 50 câu/60 phút, Ngữ văn đọc hiểu +
   tiếng Việt + nghị luận/120 phút (tự luận tự chấm theo đáp án mẫu bằng
   thanh trượt %). Hết giờ app tự nộp. Nộp xong chấm thang 10, xem lại
   từng câu, đáp án và lời giải.
6. Câu làm sai tự vào **Sổ tay câu sai**; làm lại đúng sẽ tự ra khỏi sổ.
   Bấm **Đánh dấu khó** để luyện riêng các câu khó.
7. **Tiến độ**: điểm mạnh/yếu theo môn, chuyên đề, mức độ; lịch sử bài;
   huy hiệu; **kế hoạch ôn theo ngày** đến ngày thi (đặt ngày thi và giờ
   nhắc học trong hồ sơ — đến giờ mà chưa học, app nhắc ngay trong trang).

## 3. Trợ lý Thơm AI

- **Offline**: bấm "Thơm AI giải thích" ở bất kỳ câu nào để xem lời giải,
  lý thuyết và mẹo của chuyên đề, không cần mạng.
- **Gemini (tuỳ chọn)**: quản trị viên nhập API key Gemini của mình trong
Model Gemini mặc định từ v0.6.1: **gemini-3.8-flash** (chọn model khác trong danh sách gợi ý hoặc gõ tay ở mục Trợ lý AI / màn hình chấm văn). App không nhúng sẵn API key — mỗi người tự nhập key của mình trong app, lưu mã hoá trên máy.
  mục Trợ lý AI để sinh câu hỏi mới theo chuyên đề. Key lưu **mã hoá
  AES-GCM trên máy này**, không hiện lại. Câu sinh ra hiện để xem trước,
  tick chọn rồi mới lưu vào ngân hàng cá nhân. Cần mạng khi sinh câu;
  lỗi key/hết hạn mức sẽ được báo rõ.

## 4. Bản quyền

- Dùng thử **30 ngày** đầy đủ tính năng + **5 ngày ân hạn**.
- Hết hạn: khóa tính năng quản lý (khách hàng/doanh thu, sinh câu AI, sửa
  gói giá) nhưng **vẫn xem kiến thức và làm bài cơ bản** bình thường.
- Mua key: mở mục **Bản quyền**, gửi **mã máy** cho người bán. Key gắn
  **một máy**, nhận dạng chuỗi, file `.json` hoặc ảnh QR. Dán chuỗi/file
  vào ô kích hoạt (quét QR bằng điện thoại rồi dán kết quả cũng được).
- Gói gợi ý: 3 tháng / 6 tháng / 12 tháng / vĩnh viễn — giá xem trong mục
  Bản quyền (giá chính thức do người bán chốt).

## 5. Quản trị (phụ huynh / giáo viên / người bán)

Bấm **Quản trị**, đăng nhập bằng mật khẩu quản trị mặc định của bản thử
dạng `***-*-20**` (người bán cung cấp; hãy **đổi mật khẩu ngay** trong mục
Quản trị). Quản trị dùng để:

- Đổi mật khẩu quản trị; xoá hồ sơ học sinh.
- **Tạo key bản quyền** cho khách (nhập tên khách, mã máy của khách, gói,
  mật khẩu quản trị) — nhận chuỗi key + file + ảnh QR để gửi khách.
- Xem **khách hàng và doanh thu** theo tháng; sửa gói giá và thông tin
  liên hệ mua hàng.
- Nhập API key Gemini; nhập file sao lưu tiến độ.
- Bấm **Thoát hẳn** để tắt phần mềm hoàn toàn (đóng tab trình duyệt chưa
  tắt phần mềm).

## 6. Sao lưu tiến độ

Mục Tiến độ → **Xuất file sao lưu JSON** (hồ sơ, bài làm, sổ tay, câu khó,
ngân hàng cá nhân; không chứa mật khẩu/API key). Khôi phục bằng **Nhập
file sao lưu** (cần đăng nhập quản trị), chọn gộp hoặc thay thế.

## 7. Dữ liệu lưu ở đâu?

Trong thư mục `data` cạnh file chương trình (thường là
`%LOCALAPPDATA%\QuangDevOnThi10\data`). Nếu không ghi được cạnh chương
trình, app tự chuyển sang thư mục AppData của người dùng. Sao chép thư mục
`data` là sao lưu toàn bộ.

## 8. Câu hỏi thường gặp

- **Trình duyệt không tự mở?** Mở tay địa chỉ in trong cửa sổ phần mềm.
- **Điện thoại không vào được?** Kiểm tra cùng Wi-Fi, gõ đúng IP máy tính
  và cổng; cho phép phần mềm qua Windows Firewall nếu được hỏi.
- **Quên mật khẩu quản trị?** Liên hệ người bán để được hỗ trợ đặt lại.
- **Key báo gắn máy khác?** Key gắn một máy; đổi máy cần liên hệ người bán
  cấp key chuyển máy.


## 7. Điểm mới v0.2

- Ngân hàng **1.930 câu** (Toán 644, Ngữ văn 644, Tiếng Anh 642) với 13 dạng bài:
  trắc nghiệm, đúng/sai nhiều ý, ghép nối, điền khuyết, đọc hiểu theo chùm,
  bài toán thực tế nhiều bước, viết đoạn văn có tiêu chí tự chấm, viết lại
  câu, phát âm/trọng âm, sắp xếp câu, điền đáp án, tự luận.
- **Luyện tăng dần độ khó**: nhận biết → thông hiểu → vận dụng → vận dụng cao.
- **Thi thử cấu trúc tham khảo** Chung / Hà Nội / TP.HCM / Đà Nẵng (số câu và
  thời gian mô phỏng để luyện tập, đối chiếu thông báo của Sở GD&ĐT) và đề
  hỗn hợp liên chuyên đề.
- **Ôn câu sai ngắt quãng 1/3/7 ngày**: câu sai tự hẹn ngày ôn lại, đúng thì
  giãn mốc, sai thì quay về mốc 1 ngày. Mục "Ôn câu đến hạn hôm nay" trên
  trang chính.
- Tiến độ cũ giữ nguyên khi nâng cấp.

## 8. Điểm mới v0.3

- **Flashcard** (tab Flashcard): 380 thẻ — công thức Toán, 320 từ vựng
  Tiếng Anh theo chủ đề lớp 9, dẫn chứng Ngữ văn. Bấm vào thẻ để lật,
  đánh dấu **Thuộc** (giãn mốc ôn 1 → 3 → 7 ngày) hoặc **Chưa thuộc**
  (ôn lại ngày mai); lọc theo chuyên đề/chủ đề, xáo trộn, hoặc chỉ ôn thẻ
  đến hạn hôm nay. Thẻ từ vựng có nút đọc phát âm.
- **Nghe tiếng Anh** (tab Nghe Anh): 30 câu/đoạn nghe chép chính tả và
  điền từ còn thiếu, chấm ngay, chỉnh được tốc độ đọc. Bài nghe dùng
  **giọng đọc (TTS) của máy/trình duyệt — cần có giọng tiếng Anh trên
  máy** (Windows: Settings → Time & language → Speech; Chrome/Edge thường
  có sẵn). Không cần mạng.
- **In ấn** (tab In ấn): in/lưu PDF **sổ tay công thức** theo chuyên đề và
  **phiếu bài tập** chọn môn/chuyên đề/số câu/mức độ. Trang in mở ở tab
  mới, bấm **In / Lưu PDF** rồi chọn máy in hoặc "Save as PDF". Đáp án +
  lời giải nằm riêng ở **trang cuối** — chỉ in phần đề cho học sinh.
  Phiếu có mã seed: nhập lại seed để in đúng phiếu cũ.
- **Kho đề** (tab Kho đề): 27 bộ đề mẫu theo cấu trúc tham khảo Hà Nội /
  TP.HCM / Đà Nẵng và năm học 2024-2025 đến 2026-2027 cho cả 3 môn, sinh
  theo ma trận chuyên đề/mức độ cố định (seed lưu sẵn nên đề ổn định).
  **Đây là đề mẫu tự biên soạn theo cấu trúc tham khảo, không phải đề
  chính thức của Sở GD&ĐT.** Bấm **Làm đề** để thi bấm giờ hoặc **In đề**
  để in/lưu PDF kèm đáp án trang cuối.
- Tiến độ cũ giữ nguyên khi nâng cấp từ v0.2; file sao lưu JSON kèm thêm
  tiến độ flashcard và lịch sử nghe.

## 9. Điểm mới v0.4

- **Lộ trình** (tab Lộ trình): đặt ngày thi + mục tiêu điểm từng môn +
  phút học/ngày + giờ nhắc; app phân tích điểm yếu theo môn/chuyên
  đề/mức độ, đếm ngược ngày thi và xếp **kế hoạch 7 ngày tự điều
  chỉnh** (chuyên đề yếu trước, câu sai đến hạn, flashcard chưa thuộc,
  thi thử cuối tuần). Bấm nút cạnh từng việc để học ngay.
- **Phụ huynh** (tab Phụ huynh, đăng nhập quản trị bằng mật khẩu dạng
  `***-*-20**` rồi đổi ngay): tự nhập Telegram (bot token + chat id)
  và/hoặc email SMTP của phụ huynh; bí mật lưu mã hoá trên máy, không
  hiện lại. Bấm **Gửi thử** để kiểm tra, **Gửi báo cáo ngay**, hoặc bật
  lịch gửi tự động hằng tuần (app cần đang chạy; máy tắt lúc đến giờ sẽ
  gửi bù khi mở lại trong 72 giờ). Nhật ký gửi hiện rõ lỗi nếu sai
  token/chat id/SMTP.
- **Lớp học** (tab Lớp học): giáo viên (đăng nhập quản trị) tạo lớp,
  thêm học sinh bằng tay hoặc dán/nhập CSV, giao bài theo chuyên đề/số
  câu/hạn nộp. Học sinh nhập **mã lớp** + tên để vào lớp, hoặc nhập
  **mã bài** để làm; nộp xong giáo viên thấy điểm từng em, xuất **CSV**
  hoặc **Excel .xlsx**. Học sinh dùng điện thoại: giáo viên gửi **mã
  bài điện thoại `QDOT1.…`** (trong danh sách bài đã giao), em dán vào
  app Android, làm xong chia sẻ kết quả lại cho giáo viên.
- Tiến độ cũ giữ nguyên khi nâng cấp từ v0.3.

## 10. Điểm mới v0.5 — Phòng thi trực tuyến & thi đấu 1-1

- **Phòng thi cùng mạng** (tab **Phòng thi & Thi đấu**): giáo viên đăng
  nhập quản trị (mật khẩu mặc định dạng `***-*-20**`, đổi ngay), chọn
  môn/chuyên đề/số câu/thời gian hoặc cấu trúc đề tham khảo rồi bấm
  **Tạo phòng thi**. Màn hình hiện **mã phòng 6 ký tự + QR**: học sinh
  cùng Wi-Fi quét QR bằng camera điện thoại (hoặc mở
  `http://<IP-máy-tính>:8796/phong` nhập mã + tên), chờ giáo viên bấm
  **Bắt đầu đồng loạt**. Đồng hồ chạy theo máy chủ, nộp bài một lần,
  bảng xếp hạng cập nhật trực tiếp, hết giờ phòng tự đóng; đáp án +
  lời giải chỉ hiện sau khi phòng kết thúc. Mã phòng chờ hết hạn sau
  2 giờ; tối đa 60 em/phòng.
- **Thi đấu 1-1**: nhập tên/môn/chuyên đề/số câu/giây mỗi câu, bấm
  **Tạo mã thách đấu**, đưa mã cho bạn cùng Wi-Fi (bạn mở trang
  `/phong` chọn nhận thách đấu, hoặc nhập mã ở mục vào phòng). Hai
  người cùng bộ câu, từng câu bấm giờ: đúng 100 điểm + thưởng tốc độ
  tối đa 100. Không có mạng thì chơi **cùng máy hai lượt luân phiên**
  ngay trong tab này. Thắng/hòa/thua nhận 50/25/10 điểm thưởng, có huy
  hiệu và bảng xếp hạng theo lớp.
- **Điện thoại Android**: mở app → **Phòng thi trực tuyến & thi đấu
  1-1**, nhập địa chỉ máy chủ giáo viên đưa (ví dụ `192.168.1.10:8796`)
  + mã 6 ký tự. Điện thoại phải cùng Wi-Fi với máy tính chủ phòng.
- Tiến độ cũ giữ nguyên khi nâng cấp từ v0.4.

## 11. Điểm mới v0.6 — Chấm bài văn AI & luyện nói tiếng Anh (giai đoạn cuối lộ trình "làm hết")

- **Chấm văn AI** (tab **Chấm văn AI**): chọn đề mẫu (nghị luận xã hội,
  nghị luận văn học, đoạn văn khoảng 200 chữ) hoặc tự nhập đề, dán/viết
  bài làm, tick rubric tự chấm thật trung thực rồi chọn cách chấm:
  - **Chấm bằng Gemini AI**: cần quản trị viên đã nhập API key Gemini ở
    mục **Trợ lý AI** (key lưu mã hoá trên máy, mật khẩu quản trị mặc
    định dạng `***-*-20**` — đổi ngay) và có **mạng**. Gemini chấm
    thang 10 theo 5 tiêu chí (nội dung 3, cấu trúc 2, dẫn chứng 2, diễn
    đạt 2, chính tả 1), nhận xét từng tiêu chí, điểm mạnh/cần sửa, gợi
    ý sửa từng đoạn và bài mẫu cải thiện. Bài làm được gửi tới Google
    Gemini để chấm. Lỗi key/mạng/hết hạn mức sẽ báo rõ.
  - **Chấm offline theo rubric**: không cần key/mạng. App kiểm tra độ
    dài, số đoạn/câu, từ nối, dấu hiệu dẫn chứng/phân tích và lỗi trình
    bày cơ bản, trộn với rubric em tự tick. Điểm là tham khảo để tự sửa
    bài, không thay điểm của giáo viên.
  - Bài + điểm tự lưu vào **lịch sử bài văn** của học sinh đang chọn;
    xem lại hoặc xoá bất cứ lúc nào. Sao lưu JSON kèm lịch sử bài văn
    (không kèm API key).
- **Luyện nói Anh** (tab **Luyện nói Anh**): chọn chủ đề/câu mẫu, bấm
  **Nghe chậm/Nghe tốc độ thường** (giọng đọc TTS của máy, cần giọng
  tiếng Anh), rồi bấm **Ghi âm & đọc theo**. Trình duyệt sẽ xin quyền
  **micro chỉ khi bấm ghi**. App **không lưu bản ghi**; giọng nói chỉ
  đi tới dịch vụ nhận dạng của trình duyệt (Chrome/Edge, thường cần
  mạng). Kết quả chấm % từng từ: từ xanh là đúng, từ đỏ là cần luyện
  lại (bấm vào từ để nghe đọc mẫu). Nếu trình duyệt không hỗ trợ nhận
  dạng hoặc mở qua địa chỉ IP mạng nội bộ bị chặn micro, hãy mở app
  trên máy tính tại `http://127.0.0.1:8796` bằng Chrome/Edge; hoặc nghe
  TTS đọc theo rồi tự gõ câu đã đọc vào ô để chấm.
- **Điện thoại Android v0.6**: trang chính có **Chấm bài văn theo tiêu
  chí** (nhập API key Gemini ngay trong app — lưu mã hoá trên điện
  thoại, cần mạng khi chấm AI; hoặc chấm offline; chia sẻ bài + kết quả
  qua Zalo/email) và **Luyện nói tiếng Anh** (ghi âm bằng nhận dạng
  giọng nói của điện thoại, quyền micro chỉ xin khi bấm ghi, thường cần
  mạng; máy chưa có dịch vụ giọng nói thì luyện đọc theo TTS + tự gõ để
  chấm).
- Tiến độ cũ giữ nguyên khi nâng cấp từ v0.5. Lộ trình "làm hết"
  v0.2–v0.6 đã hoàn thành: ngân hàng câu hỏi đa dạng (v0.2), flashcard/
  nghe/in ấn/kho đề (v0.3), lộ trình/báo cáo phụ huynh/lớp học (v0.4),
  phòng thi/thi đấu (v0.5), chấm văn AI/luyện nói (v0.6).

## Điểm mới v0.7 — Máy chủ AI trung gian QuangDev

- Hai chế độ AI: **🏫 Máy chủ QuangDev** (nhập địa chỉ máy chủ + mã truy cập lớp giáo viên cấp, học sinh không cần API key) hoặc **🔑 Key riêng** như trước. Chấm bài văn, sinh câu hỏi, giải thích AI đi qua máy chủ khi chọn chế độ máy chủ; mã lớp lưu mã hoá trên máy, lỗi kết nối/mã sai/hết lượt báo rõ.
- Máy chủ riêng ở thư mục `ai-proxy/` (gói `QuangDevAIProxy-v0.7.zip`): chủ máy chủ tự nhập Gemini API key trên trang quản trị máy chủ (lưu mã hoá, không hiện lại), model mặc định gemini-3.8-flash, tạo/thu hồi mã lớp, giới hạn lượt/token/thiết bị theo ngày, nhật ký không lưu nội dung bài làm, sao lưu cấu hình mã hoá. Chạy laptop ở nhà (mạng nội bộ/Tailscale) hoặc VPS + tên miền HTTPS — xem `ai-proxy/README.md`. Chưa có máy chủ thật thì tính năng chờ triển khai, app vẫn dùng key riêng/offline.

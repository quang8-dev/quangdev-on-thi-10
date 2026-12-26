#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
Sinh ngân hàng câu hỏi + kiến thức cho QuangDev Ôn Thi 10 v0.1.
- Câu hỏi GỐC, tự biên soạn bằng mẫu tham số hoá (seed cố định), không sao chép đề thi/tài liệu.
- Toán: đáp án được tính bằng chương trình; đáp án nhiễu sinh từ các lỗi thường gặp.
- Chạy: python3 generate_questions.py  -> tạo topics.json, questions.json, README.md cùng thư mục.
"""
import json, random, math
from fractions import Fraction
from collections import Counter
from pathlib import Path

SEED = 20261227
rng = random.Random(SEED)
OUT = Path(__file__).resolve().parent
LEVELS = ["nhan-biet", "thong-hieu", "van-dung", "van-dung-cao"]

# ---------------------------------------------------------------- topics
def T(id, subject, name, level_hint, theory, formulas, eq, ea, errors, tips):
    return {"id": id, "subject": subject, "name": name, "level_hint": level_hint,
            "theory": theory, "formulas": formulas, "example": {"q": eq, "a": ea},
            "errors": errors, "tips": tips}

TOPICS = [
 # ---------------- TOÁN (9) ----------------
 T("can-thuc","toan","Căn thức","Nhận biết – Vận dụng",
   "Căn bậc hai số học của a≥0 là số không âm mà bình phương bằng a. Biểu thức dưới dấu căn phải không âm. Rút gọn căn bằng cách đưa thừa số là số chính phương ra ngoài dấu căn; trục căn ở mẫu bằng cách nhân tử và mẫu với biểu thức liên hợp. Với biểu thức chứa căn ở mẫu hoặc biến ở mẫu phải đặt điều kiện xác định trước khi biến đổi.",
   ["√(a²)=|a|","√(ab)=√a·√b (a,b≥0)","√(a/b)=√a/√b (a≥0,b>0)","1/√a=√a/a (a>0)","(√a−√b)(√a+√b)=a−b"],
   "Rút gọn √(50).","√50=√(25·2)=5√2.",
   ["Quên giá trị tuyệt đối: √(a²)=a cả khi a âm","Không đặt điều kiện xác định","Cộng căn như cộng số: √a+√b=√(a+b) (sai)"],
   ["Tách số dưới căn thành tích có thừa số chính phương","Luôn ghi điều kiện trước khi rút gọn biểu thức chứa biến"]),
 T("ham-so","toan","Hàm số bậc nhất và bậc hai y=ax²","Nhận biết – Vận dụng",
   "Hàm số bậc nhất y=ax+b (a≠0) có đồ thị là đường thẳng, a là hệ số góc, b là tung độ gốc. Hai đường thẳng song song khi hệ số góc bằng nhau và tung độ gốc khác nhau; cắt nhau khi hệ số góc khác nhau. Hàm số y=ax² (a≠0) có đồ thị parabol đỉnh O, đối xứng qua trục Oy; a>0 bề lõm hướng lên, a<0 hướng xuống. Điểm thuộc đồ thị khi tọa độ thỏa mãn công thức hàm số.",
   ["y=ax+b: hệ số góc a, cắt Oy tại (0;b)","Song song: a=a', b≠b'","y=ax²: đỉnh (0;0), trục đối xứng Oy","Điểm M(x₀;y₀) thuộc đồ thị ⇔ y₀=f(x₀)"],
   "Cho y=2x−3. Tính f(4).","f(4)=2·4−3=5.",
   ["Nhầm hệ số góc với tung độ gốc","Thay x, y ngược nhau khi kiểm tra điểm thuộc đồ thị"],
   ["Muốn tìm giao điểm hai đồ thị: cho hai biểu thức bằng nhau","Vẽ phác đồ thị để kiểm tra dấu của a"]),
 T("he-phuong-trinh","toan","Hệ phương trình bậc nhất hai ẩn","Thông hiểu – Vận dụng",
   "Hệ hai phương trình bậc nhất hai ẩn giải bằng phương pháp thế hoặc cộng đại số. Bài toán thực tế: chọn ẩn kèm điều kiện, biểu diễn các đại lượng, lập hệ từ hai mối quan hệ độc lập, giải và đối chiếu điều kiện rồi kết luận. Hệ có nghiệm duy nhất khi hai đường thẳng cắt nhau.",
   ["Thế: rút một ẩn từ một phương trình rồi thay vào phương trình còn lại","Cộng đại số: nhân để hệ số một ẩn đối nhau rồi cộng","a/a'≠b/b' ⇒ hệ có nghiệm duy nhất"],
   "Giải hệ x+y=7, x−y=1.","Cộng hai phương trình: 2x=8 ⇒ x=4, y=3.",
   ["Quên điều kiện của ẩn trong bài toán thực tế","Nhân một vế của phương trình mà quên vế còn lại"],
   ["Ưu tiên cộng đại số khi hệ số đã đối nhau hoặc bằng nhau","Thử lại nghiệm vào cả hai phương trình gốc"]),
 T("phuong-trinh-bac-hai-viete","toan","Phương trình bậc hai và hệ thức Viète","Thông hiểu – Vận dụng cao",
   "Phương trình ax²+bx+c=0 (a≠0) có biệt thức Δ=b²−4ac: Δ>0 hai nghiệm phân biệt, Δ=0 nghiệm kép, Δ<0 vô nghiệm. Khi có hai nghiệm x₁,x₂ thì x₁+x₂=−b/a và x₁x₂=c/a (Viète). Viète giúp tính biểu thức đối xứng của nghiệm, tìm hai số biết tổng–tích, xét dấu nghiệm và tìm tham số mà không cần giải trực tiếp.",
   ["Δ=b²−4ac","x₁+x₂=−b/a","x₁x₂=c/a","x₁²+x₂²=(x₁+x₂)²−2x₁x₂","(x₁−x₂)²=(x₁+x₂)²−4x₁x₂"],
   "x²−5x+6=0 có hai nghiệm, tính tổng và tích.","Tổng =5, tích =6 (nghiệm 2 và 3).",
   ["Sai dấu tổng nghiệm: viết b/a thay vì −b/a","Dùng Viète khi chưa kiểm tra Δ≥0 với bài toán tham số"],
   ["Nhẩm nghiệm bằng tổng–tích khi hệ số nguyên nhỏ","Biểu thức đối xứng luôn đưa về tổng S và tích P"]),
 T("bat-dang-thuc","toan","Bất đẳng thức và bất phương trình","Thông hiểu – Vận dụng cao",
   "Khi nhân/chia hai vế bất đẳng thức với số âm phải đổi chiều. Bình phương một biểu thức luôn không âm nên (x−a)²+k≥k, dấu bằng tại x=a. Với hai số dương, trung bình cộng không nhỏ hơn trung bình nhân (AM–GM): x+y≥2√(xy). Giải bất phương trình bậc nhất đưa về dạng ax>b rồi chia, chú ý đổi chiều khi a âm.",
   ["a>b, c<0 ⇒ ac<bc","(x−a)²+k≥k","x+y≥2√(xy) (x,y≥0)","|x|<a ⇔ −a<x<a (a>0)"],
   "Tìm giá trị nhỏ nhất của x²−6x+10.","x²−6x+10=(x−3)²+1≥1, nhỏ nhất bằng 1 tại x=3.",
   ["Quên đổi chiều khi chia cho số âm","Kết luận cực trị mà không nêu điểm đạt dấu bằng"],
   ["Hoàn thành bình phương để tìm cực trị của tam thức","Kiểm tra điều kiện dấu bằng có thỏa mãn miền xác định không"]),
 T("duong-tron-goc","toan","Đường tròn và các góc với đường tròn","Nhận biết – Vận dụng",
   "Góc ở tâm bằng số đo cung bị chắn; góc nội tiếp bằng nửa số đo cung bị chắn, nên góc nội tiếp bằng nửa góc ở tâm cùng chắn một cung. Góc nội tiếp chắn nửa đường tròn là góc vuông. Tiếp tuyến vuông góc với bán kính tại tiếp điểm. Đường thẳng qua tâm vuông góc với dây cung thì đi qua trung điểm của dây; khoảng cách từ tâm đến dây, nửa dây và bán kính tạo thành tam giác vuông.",
   ["Góc nội tiếp = ½ số đo cung bị chắn","Góc chắn nửa đường tròn = 90°","Tiếp tuyến ⊥ bán kính tại tiếp điểm","R²=d²+(dây/2)²","Chu vi 2πR, diện tích πR²"],
   "Góc ở tâm chắn cung AB bằng 80°. Góc nội tiếp cùng chắn cung AB bằng bao nhiêu?","40° (bằng nửa góc ở tâm).",
   ["Nhầm góc nội tiếp bằng góc ở tâm","Quên nhân đôi nửa dây khi tính độ dài dây"],
   ["Vẽ hình, đánh dấu cung bị chắn trước khi tính góc","Gặp dây cung: kẻ bán kính và đường vuông góc để tạo tam giác vuông"]),
 T("tu-giac-noi-tiep","toan","Tứ giác nội tiếp","Thông hiểu – Vận dụng cao",
   "Tứ giác nội tiếp là tứ giác có bốn đỉnh nằm trên một đường tròn. Tổng hai góc đối bằng 180°; góc ngoài tại một đỉnh bằng góc trong đối diện. Dấu hiệu nhận biết: tổng hai góc đối bằng 180°, hoặc hai đỉnh kề cùng nhìn một cạnh dưới hai góc bằng nhau. Hình chữ nhật, hình vuông, hình thang cân đều nội tiếp được.",
   ["Â+Ĉ=180°, B̂+D̂=180°","Góc ngoài = góc trong đối diện","Hai đỉnh kề cùng nhìn một đoạn dưới góc bằng nhau ⇒ nội tiếp"],
   "Tứ giác ABCD nội tiếp, Â=75°. Tính Ĉ.","Ĉ=180°−75°=105°.",
   ["Cộng hai góc kề thay vì hai góc đối","Chứng minh nội tiếp chỉ bằng một cặp góc bằng nhau không cùng nhìn một cạnh"],
   ["Muốn chứng minh nội tiếp, tìm cặp góc đối bù nhau hoặc hai góc cùng chắn một cung","Khai thác góc ngoài bằng góc đối để chuyển góc trong hình"]),
 T("hinh-khong-gian","toan","Hình không gian: trụ, nón, cầu, hộp","Nhận biết – Vận dụng",
   "Hình trụ: diện tích xung quanh 2πrh, thể tích πr²h. Hình nón: diện tích xung quanh πrl (l là đường sinh), thể tích ⅓πr²h, với l²=r²+h². Hình cầu bán kính R: diện tích 4πR², thể tích 4⁄3πR³. Hình hộp chữ nhật thể tích bằng tích ba kích thước; hình lập phương cạnh a có thể tích a³, diện tích toàn phần 6a². Chú ý đổi đơn vị và phân biệt bán kính với đường kính.",
   ["Trụ: V=πr²h, Sxq=2πrh","Nón: V=⅓πr²h, Sxq=πrl, l²=r²+h²","Cầu: S=4πR², V=4⁄3πR³","Hộp: V=abc; lập phương: V=a³, Stp=6a²"],
   "Hình trụ r=3, h=5. Tính thể tích.","V=π·3²·5=45π (đơn vị thể tích).",
   ["Dùng đường kính thay cho bán kính","Quên hệ số ⅓ ở thể tích hình nón"],
   ["Ghi rõ r, h, l trước khi thay số","Kết quả chứa π thường để nguyên dạng kπ"]),
 T("xac-suat-thong-ke-toan-thuc-te","toan","Xác suất, thống kê và toán thực tế","Nhận biết – Vận dụng",
   "Xác suất của biến cố bằng số kết quả thuận lợi chia cho tổng số kết quả đồng khả năng. Số trung bình bằng tổng giá trị chia cho số giá trị; trung vị là giá trị ở giữa sau khi sắp xếp. Bài toán phần trăm: tăng p% nhân với (1+p/100), giảm p% nhân với (1−p/100); tăng rồi giảm cùng phần trăm không trở về giá ban đầu. Đọc kĩ đề để xác định đại lượng gốc khi tính phần trăm.",
   ["P(A)=n(A)/n(Ω)","Trung bình = tổng/số lượng","Tăng p%: ×(1+p/100); giảm p%: ×(1−p/100)"],
   "Tung một con xúc xắc, xác suất ra mặt chẵn?","3/6=1/2.",
   ["Không rút gọn phân số xác suất","Tính phần trăm trên sai đại lượng gốc","Quên sắp xếp khi tìm trung vị"],
   ["Liệt kê không gian mẫu khi số kết quả ít","Viết phép nhân hệ số cho bài toán tăng/giảm liên tiếp"]),
 # ---------------- NGỮ VĂN (6) ----------------
 T("doc-hieu","van","Đọc hiểu văn bản","Nhận biết – Vận dụng",
   "Đọc hiểu gồm nhận biết thông tin trực tiếp, hiểu nghĩa từ/câu trong ngữ cảnh, suy luận nội dung hàm ẩn và đánh giá quan điểm, nghệ thuật của văn bản. Cần bám vào chi tiết trong văn bản làm căn cứ, phân biệt ý chính với chi tiết minh họa, nhận ra biện pháp tu từ và tác dụng của nó trong đúng ngữ cảnh. Trả lời ngắn gọn, đủ ý, tránh chép lại cả đoạn.",
   ["Ý chính = điều văn bản hướng tới, không phải một chi tiết lẻ","Căn cứ trả lời phải nằm trong văn bản","Tác dụng tu từ: gợi hình/gợi cảm + nhấn mạnh nội dung"],
   "Câu hỏi 'chi tiết nào cho thấy nhân vật chăm chỉ?' cần trả lời thế nào?","Nêu đúng chi tiết trong văn bản (hành động, lời nói) kèm một câu giải thích ngắn.",
   ["Trả lời theo cảm nhận chung, không bám văn bản","Nhầm ý chính với một chi tiết minh họa"],
   ["Gạch chân từ khóa trong câu hỏi rồi đối chiếu đoạn văn","Trả lời theo mẫu: ý + dẫn chứng ngắn"]),
 T("tieng-viet","van","Tiếng Việt: từ, câu, biện pháp tu từ, liên kết","Nhận biết – Thông hiểu",
   "Ôn các đơn vị: từ loại (danh, động, tính từ...), thành phần câu (chủ ngữ, vị ngữ, trạng ngữ), các biện pháp tu từ (so sánh, ẩn dụ, nhân hóa, điệp, nói quá, liệt kê...), phép liên kết (lặp, thế, nối, liên tưởng), nghĩa tường minh và hàm ẩn, khởi ngữ, câu đặc biệt. Nhận diện phải kèm tác dụng trong ngữ cảnh cụ thể.",
   ["So sánh: đối chiếu hai sự vật có nét tương đồng (thường có từ như/là)","Ẩn dụ: gọi tên sự vật này bằng tên sự vật khác có nét tương đồng","Nhân hóa: gán đặc điểm, hành động của người cho vật","Điệp: lặp từ/cấu trúc để nhấn mạnh"],
   "'Mặt trời xuống biển như hòn lửa' dùng biện pháp gì?","So sánh (mặt trời – hòn lửa, từ so sánh 'như').",
   ["Nhầm ẩn dụ với so sánh khi không có từ so sánh","Nêu tên biện pháp mà không nêu tác dụng"],
   ["Tìm dấu hiệu hình thức trước: từ 'như', sự lặp lại, vật mang hành động người","Tác dụng luôn gắn với nội dung câu/đoạn cụ thể"]),
 T("nghi-luan-xa-hoi","van","Nghị luận xã hội","Thông hiểu – Vận dụng cao",
   "Bài nghị luận xã hội bàn về một tư tưởng, đạo lí hoặc hiện tượng đời sống. Cấu trúc: mở bài giới thiệu vấn đề; thân bài giải thích khái niệm, phân tích biểu hiện/ý nghĩa (hoặc nguyên nhân–hậu quả), dẫn chứng thực tế, phản biện mặt trái; kết bài khẳng định và rút bài học, liên hệ bản thân. Luận điểm rõ, dẫn chứng tiêu biểu và xác thực, tránh kể lể lan man.",
   ["Giải thích → Phân tích → Dẫn chứng → Phản biện → Bài học","Đoạn văn nghị luận: câu chủ đề + lí lẽ + dẫn chứng"],
   "Vấn đề 'tính tự lập' cần giải thích thế nào ở đầu thân bài?","Tự lập là tự chủ trong suy nghĩ, hành động, không ỷ lại vào người khác; tự chịu trách nhiệm với lựa chọn của mình.",
   ["Dẫn chứng bịa hoặc quá chung chung","Chỉ nêu ý kiến, thiếu phân tích và phản biện"],
   ["Chuẩn bị sẵn dẫn chứng thật theo nhóm chủ đề: học tập, môi trường, công nghệ, lòng nhân ái","Mỗi luận điểm một đoạn, mở đoạn bằng câu chủ đề"]),
 T("nghi-luan-van-hoc","van","Nghị luận văn học","Thông hiểu – Vận dụng cao",
   "Nghị luận văn học phân tích một tác phẩm/đoạn trích/nhân vật/hình ảnh thơ. Cần nắm hoàn cảnh, nội dung chính, nghệ thuật đặc sắc (hình ảnh, ngôn ngữ, giọng điệu, kết cấu, điểm nhìn) và ý nghĩa tư tưởng. Khi phân tích phải bám chi tiết, trích dẫn ngắn làm dẫn chứng, tránh tóm tắt thay phân tích và tránh nhận xét chung chung không căn cứ.",
   ["Phân tích = chi tiết + nhận xét về nghệ thuật + ý nghĩa","Nhân vật: ngoại hình/hành động/lời nói/tâm lí → phẩm chất","Thơ: hình ảnh + nhịp điệu + giọng điệu → cảm xúc, tư tưởng"],
   "Phân tích một hình ảnh thơ cần những bước nào?","Chỉ ra hình ảnh, nêu biện pháp nghệ thuật, giải thích ý nghĩa và cảm xúc/tư tưởng gửi gắm.",
   ["Kể lại cốt truyện thay cho phân tích","Trích dẫn dài mà không nhận xét"],
   ["Lập dàn ý theo luận điểm trước khi viết","Mỗi nhận xét phải có một chi tiết/trích dẫn đỡ lưng"]),
 T("tac-pham-lop-9","van","Tác phẩm trọng tâm lớp 9","Nhận biết – Vận dụng",
   "Theo chương trình giáo dục phổ thông mới, danh mục tác phẩm cụ thể có thể khác nhau giữa các bộ sách (Kết nối tri thức với cuộc sống, Cánh Diều, Chân trời sáng tạo) và địa phương; học sinh cần đối chiếu sách đang học. Ngân hàng này ôn các tác phẩm kinh điển thường gặp ở lớp 9 (thơ, truyện hiện đại, truyện trung đại, Truyện Kiều) về tác giả, thể loại, nhân vật, chủ đề và nghệ thuật tiêu biểu.",
   ["Mỗi tác phẩm nắm: tác giả – thể loại – hoàn cảnh – nội dung – nghệ thuật","Đối chiếu danh mục với bộ sách của trường mình"],
   "'Lặng lẽ Sa Pa' của ai, nhân vật trung tâm là ai?","Nguyễn Thành Long; anh thanh niên làm công tác khí tượng trên đỉnh Yên Sơn.",
   ["Nhầm tác giả giữa các tác phẩm cùng thời kì","Học thuộc tóm tắt mà không nhớ chi tiết tiêu biểu"],
   ["Lập bảng tác phẩm: tác giả/thể loại/nhân vật/chủ đề để ôn nhanh","Gắn mỗi tác phẩm với 2–3 chi tiết không thể nhầm"]),
 T("mo-ket-bai-tieu-chi-cham","van","Mở bài, kết bài và tiêu chí chấm","Nhận biết – Vận dụng",
   "Mở bài trực tiếp giới thiệu thẳng vấn đề; mở bài gián tiếp dẫn dắt từ ý liên quan rồi vào vấn đề. Kết bài khẳng định lại vấn đề, nêu cảm nghĩ/bài học, tránh đưa ý mới. Bài thi thường chấm theo các tiêu chí: xác định đúng vấn đề, bố cục rõ, luận điểm và dẫn chứng thuyết phục, diễn đạt mạch lạc, chính tả–ngữ pháp, sáng tạo. Đọc kĩ đề để xác định yêu cầu về nội dung và hình thức (đoạn văn hay bài văn, dung lượng).",
   ["Mở bài: giới thiệu vấn đề + định hướng triển khai","Kết bài: khẳng định + cảm nghĩ/bài học, không thêm ý mới","Chấm: đúng vấn đề – bố cục – lí lẽ/dẫn chứng – diễn đạt"],
   "Kết bài có nên đưa thêm một luận điểm mới không?","Không; kết bài chỉ khẳng định lại và mở rộng cảm nghĩ/bài học.",
   ["Mở bài lan man, không nêu vấn đề","Kết bài lặp nguyên văn mở bài hoặc thêm ý mới"],
   ["Viết mở/kết bài sau khi đã có dàn ý thân bài","Dành 3–5 phút cuối soát chính tả và dấu câu"]),
 # ---------------- TIẾNG ANH (7) ----------------
 T("thi-dong-tu","anh","Thì của động từ","Nhận biết – Vận dụng",
   "Hiện tại đơn diễn tả thói quen/sự thật (always, every day); hiện tại tiếp diễn việc đang xảy ra (now, at the moment); hiện tại hoàn thành việc bắt đầu trong quá khứ còn liên quan hiện tại (since, for, already, just); quá khứ đơn việc đã kết thúc (yesterday, ago); tương lai đơn quyết định/dự đoán (will); be going to kế hoạch đã định. Chú ý chia động từ theo chủ ngữ và dạng bất quy tắc.",
   ["S+Vs/es (hiện tại đơn)","S+am/is/are+V-ing","S+have/has+V3/ed","S+V2/ed (quá khứ đơn)","S+will+V"],
   "She ___ (live) here since 2020.","has lived (since + mốc thời gian → hiện tại hoàn thành).",
   ["Dùng quá khứ đơn với since/for","Quên thêm -s/-es với chủ ngữ số ít"],
   ["Tìm trạng từ chỉ thời gian trước khi chọn thì","Học bảng động từ bất quy tắc theo nhóm"]),
 T("dieu-kien-bi-dong","anh","Câu điều kiện và câu bị động","Thông hiểu – Vận dụng",
   "Điều kiện loại 1 (có thể xảy ra): If+S+V(hiện tại), S+will+V. Loại 2 (không thật ở hiện tại): If+S+V2/ed (were cho mọi ngôi), S+would+V. Loại 3 (không thật ở quá khứ): If+S+had+V3, S+would have+V3. Câu bị động: be (chia theo thì) + V3/ed, tân ngữ của câu chủ động làm chủ ngữ; by+O chỉ giữ khi cần thiết.",
   ["Loại 1: If+HTĐ, will+V","Loại 2: If+QKĐ (were), would+V","Loại 3: If+had+V3, would have+V3","Bị động: S+be+V3/ed+(by O)"],
   "Chuyển sang bị động: They built this bridge in 2010.","This bridge was built in 2010.",
   ["Nhầm thì của be trong câu bị động","Dùng will trong mệnh đề If loại 1"],
   ["Xác định thì của câu gốc trước khi chuyển bị động","Nhớ unless = if...not"]),
 T("menh-de-quan-he","anh","Mệnh đề quan hệ","Thông hiểu – Vận dụng",
   "Who thay cho người làm chủ ngữ/tân ngữ, whom cho người làm tân ngữ (trang trọng), which cho vật, whose chỉ sở hữu, where chỉ nơi chốn, when chỉ thời gian, why chỉ lí do. That dùng được cho cả người và vật trong mệnh đề xác định. Mệnh đề không xác định (có dấu phẩy, bổ sung thông tin) không dùng that và không lược bỏ đại từ quan hệ.",
   ["who: người (chủ ngữ)","which: vật","whose+N: sở hữu","where/when: nơi chốn/thời gian","Không dùng that sau dấu phẩy"],
   "The man ___ lives next door is a doctor.","who (thay cho người, làm chủ ngữ).",
   ["Dùng which cho người","Dùng that trong mệnh đề không xác định"],
   ["Xác định danh từ được bổ nghĩa là người hay vật, vai trò trong mệnh đề","Thấy dấu phẩy → loại that ngay"]),
 T("so-sanh","anh","So sánh","Nhận biết – Vận dụng",
   "So sánh hơn: tính từ ngắn thêm -er+than, tính từ dài dùng more+adj+than. So sánh nhất: the+adj-est / the most+adj. So sánh bằng: as+adj+as; không bằng: not as/so+adj+as. Một số dạng bất quy tắc: good–better–best, bad–worse–worst, far–farther/further. Cấu trúc the+so sánh hơn, the+so sánh hơn diễn tả 'càng... càng...'.",
   ["adj-er/more adj + than","the adj-est/the most adj","as adj as","good→better→best; bad→worse→worst"],
   "This exercise is ___ (difficult) than that one.","more difficult.",
   ["Dùng kép: more better","Quên the trước so sánh nhất"],
   ["Đếm âm tiết để chọn -er hay more","Nhớ nhóm bất quy tắc good/bad/far/many"]),
 T("gioi-tu-phrasal","anh","Giới từ và cụm động từ (phrasal verbs)","Nhận biết – Thông hiểu",
   "Giới từ thời gian: at+ giờ, on+ ngày/thứ, in+ tháng/năm/buổi. Giới từ nơi chốn: at điểm, on bề mặt, in không gian kín. Nhiều động từ/tính từ đi cố định với giới từ: interested in, good at, depend on, look forward to+V-ing. Phrasal verb gồm động từ + tiểu từ, nghĩa thường khác động từ gốc: look after (chăm sóc), give up (từ bỏ), turn off (tắt), take part in (tham gia).",
   ["at+time, on+day/date, in+month/year","interested in, good at, proud of","look after, give up, turn on/off, take off"],
   "She is interested ___ music.","in.",
   ["Dịch từng chữ phrasal verb theo nghĩa gốc","Nhầm in/on/at với thời gian"],
   ["Học cụm cố định theo câu ví dụ, không học từ lẻ","Gom phrasal verb theo động từ gốc: look, take, get, turn"]),
 T("tu-vung-phat-am","anh","Từ vựng và phát âm","Nhận biết – Thông hiểu",
   "Từ vựng ôn theo chủ đề (trường học, môi trường, công nghệ, sức khỏe, nghề nghiệp) gồm nghĩa, từ loại, từ đồng nghĩa/trái nghĩa và dạng từ (word form). Phát âm chú ý đuôi -ed (/t/,/d/,/ɪd/), đuôi -s/-es (/s/,/z/,/ɪz/) và trọng âm: thường nhấn âm tiết đầu với danh từ/tính từ hai âm tiết, âm tiết thứ hai với động từ hai âm tiết (có ngoại lệ).",
   ["-ed: /t/ sau âm vô thanh, /d/ sau âm hữu thanh, /ɪd/ sau t/d","-s: /s/, /z/, /ɪz/ sau s,x,z,ch,sh","Word form: decide→decision, happy→happiness"],
   "Đuôi -ed trong 'wanted' đọc là gì?","/ɪd/ vì động từ kết thúc bằng âm /t/.",
   ["Đọc mọi đuôi -ed thành /ɪd/","Nhầm từ loại khi làm bài word form"],
   ["Xác định từ loại cần điền theo vị trí trong câu trước","Đọc to từ mới kèm trọng âm"]),
 T("doc-hieu-viet-lai-cau","anh","Đọc hiểu và viết lại câu","Thông hiểu – Vận dụng cao",
   "Đọc hiểu: tìm ý chính, chi tiết, suy luận và nghĩa từ trong ngữ cảnh; câu hỏi thường paraphrase thay vì chép nguyên văn. Viết lại câu giữ nguyên nghĩa với cấu trúc cho sẵn: too...to ↔ so...that, because ↔ because of, although ↔ despite/in spite of, reported speech (lùi thì), unless ↔ if...not, so sánh ↔ phủ định so sánh bằng. Kiểm tra thì, chủ ngữ và giới từ sau khi viết lại.",
   ["too+adj+to V = so+adj+that+S+can't V","although+S+V = despite+N/V-ing","unless = if...not","Tường thuật: lùi thì, đổi đại từ/trạng từ"],
   "Viết lại: He is too young to drive. → He is so young that...","He is so young that he cannot drive.",
   ["Quên lùi thì trong câu tường thuật","Dùng despite+S+V (sai: despite+N/V-ing)"],
   ["Gạch chân từ khóa trong câu hỏi đọc hiểu rồi dò đoạn văn","Viết lại xong đọc lại so nghĩa với câu gốc"]),
]

# ---------------------------------------------------------------- helpers
QUESTIONS = []
_counter = Counter()

def fmt(x):
    if isinstance(x, Fraction):
        return str(x.numerator) if x.denominator == 1 else f"{x.numerator}/{x.denominator}"
    if isinstance(x, float):
        return str(int(x)) if x == int(x) else str(round(x, 2)).rstrip("0").rstrip(".")
    return str(x)

def add(subject, topic, level, qtype, question, correct, distractors, explanation):
    _counter[subject] += 1
    prefix = {"toan": "TOAN", "van": "VAN", "anh": "ANH"}[subject]
    item = {"id": f"{prefix}-{_counter[subject]:03d}", "subject": subject, "topic": topic,
            "level": level, "type": qtype, "question": question, "options": [],
            "answer": "", "explanation": explanation}
    if qtype == "trac-nghiem":
        opts, seen = [str(correct)], {str(correct)}
        for d in distractors:
            d = str(d)
            if d not in seen:
                opts.append(d); seen.add(d)
            if len(opts) == 4:
                break
        if len(opts) < 4:  # bổ sung nhiễu số học khi các nhiễu mẫu trùng nhau
            import re as _re
            m = _re.match(r"^(-?\d+(?:/\d+)?)(π|√\d+)?$", str(correct))
            if m:
                base_val, suffix = Fraction(m.group(1)), m.group(2) or ""
                for d in (3, -3, 4, -4, 5, 6, 7, 8):
                    cand = fmt(base_val + d) + suffix
                    if cand not in seen and base_val + d > 0:
                        opts.append(cand); seen.add(cand)
                    if len(opts) == 4:
                        break
        assert len(opts) == 4, f"Thiếu đáp án nhiễu: {question} -> {opts}"
        rng.shuffle(opts)
        item["options"] = opts
        item["answer"] = "ABCD"[opts.index(str(correct))]
    elif qtype == "dien-dap-an":
        item["answer"] = str(correct)
    else:  # tu-luan: correct chứa đáp án mẫu
        item["answer"] = str(correct)
    QUESTIONS.append(item)

def num_distractors(correct, deltas=(1, -1, 2, -2, 10)):
    out = []
    for d in deltas:
        v = correct + d
        if v != correct and fmt(v) not in out:
            out.append(fmt(v))
    return out

# ---------------------------------------------------------------- TOÁN
def gen_math_topic(topic, i):
    """Trả về (question, correct_str, [distractors], explanation). i: 0..35"""
    p, q = i % 9 + 2, i // 9 + 2          # cặp (p,q) duy nhất trong 36 câu
    v = i % 6
    if topic == "can-thuc":
        if v == 0:
            a = p + 10 * (q - 1)
            return (f"Giá trị của √({a}²) bằng bao nhiêu?", fmt(a),
                    [fmt(-a), fmt(a * a), fmt(2 * a)], f"√({a}²)=|{a}|={a} vì {a}>0.")
        if v == 1:
            m = [2, 3, 5, 6, 7, 10][(i // 6) % 6]
            return (f"Rút gọn biểu thức √({p*p*m}).", f"{p}√{m}",
                    [f"{p*p}√{m}", f"√{p*m}", f"{m}√{p}"],
                    f"√({p*p*m})=√({p*p}·{m})={p}√{m}.")
        if v == 2:
            a = p * q
            return (f"Biểu thức √(x−{a}) xác định khi nào?", f"x ≥ {a}",
                    [f"x > {a}", f"x ≤ {a}", f"x ≠ {a}"],
                    f"Cần x−{a} ≥ 0, tức x ≥ {a}.")
        if v == 3:
            a, b = p, 10 + q
            return (f"Tính giá trị của (√{a})² + √({b*b}).", fmt(a + b),
                    num_distractors(a + b), f"(√{a})²={a} và √({b*b})={b}, tổng bằng {a+b}.")
        if v == 4:
            a = [2, 3, 5, 7, 11, 13][(i // 6) % 6] + (p if i // 6 == 0 else 0)
            a = a if int(math.isqrt(a)) ** 2 != a else a + 1
            return (f"Trục căn ở mẫu của biểu thức 1/√{a} được kết quả nào?", f"√{a}/{a}",
                    [f"1/{a}", f"√{a}", f"{a}/√{a}"],
                    f"1/√{a}=(√{a})/(√{a}·√{a})=√{a}/{a}.")
        m = [2, 3, 5, 6, 7, 10][(i // 6) % 6]
        return (f"Rút gọn biểu thức √({p*p*m}) − √{m}.", f"{p-1}√{m}",
                [f"{p}√{m}", f"{p+1}√{m}", f"√{m}"],
                f"√({p*p*m})={p}√{m} nên hiệu bằng {p}√{m}−√{m}={p-1}√{m}.")
    if topic == "ham-so":
        if v == 0:
            a, b, x = p, q - 3, q + 1
            return (f"Cho hàm số y = {a}x {'+' if b>=0 else '−'} {abs(b)}. Giá trị của hàm số tại x = {x} bằng bao nhiêu?",
                    fmt(a * x + b), num_distractors(a * x + b),
                    f"Thay x={x}: y={a}·{x}{'+' if b>=0 else '−'}{abs(b)}={a*x+b}.")
        if v == 1:
            a, b = p - q, p + q
            return (f"Đường thẳng y = {a}x + {b} có hệ số góc bằng bao nhiêu?", fmt(a),
                    [fmt(b), fmt(-a), fmt(a + b)], f"Hệ số góc là hệ số của x, bằng {a}.")
        if v == 2:
            a, b = q, -(p + q)
            return (f"Đồ thị hàm số y = {a}x − {p+q} cắt trục tung tại điểm nào?", f"(0; {b})",
                    [f"({b}; 0)", f"(0; {p+q})", f"({a}; {b})"],
                    f"Cho x=0 được y={b}, điểm cắt trục tung là (0; {b}).")
        if v == 3:
            x0, a, c = q, p, p + 2
            b, d = p + q, p + q - 2 * x0
            y0 = a * x0 + b
            return (f"Hoành độ giao điểm của hai đường thẳng y = {a}x + {b} và y = {c}x + {d} bằng bao nhiêu?",
                    fmt(x0), num_distractors(x0),
                    f"Cho {a}x+{b}={c}x+{d} được x={x0} (tung độ giao điểm là {y0}).")
        if v == 4:
            a, x = q - 1, p
            return (f"Điểm có hoành độ {x} thuộc đồ thị hàm số y = {a}x² có tung độ bằng bao nhiêu? Điểm đó là:", f"({x}; {a*x*x})",
                    [f"({x}; {a*x})", f"({x}; {x*x})", f"({a}; {a*x*x})"],
                    f"Với x={x}: y={a}·{x}²={a*x*x} nên điểm ({x}; {a*x*x}) thuộc đồ thị.")
        a, b = p, q
        return (f"Đường thẳng nào sau đây song song với đường thẳng y = {a}x + {b}?",
                f"y = {a}x − {b+3}", [f"y = {a+1}x + {b}", f"y = {a}x + {b}", f"y = −{a}x − {b+3}"],
                f"Song song khi hệ số góc bằng {a} và tung độ gốc khác {b}.")
    if topic == "he-phuong-trinh":
        x0, y0 = p, q + 2
        if v == 0:
            return (f"Nghiệm của hệ phương trình x + y = {x0+y0}, x − y = {x0-y0} là cặp số nào?",
                    f"({x0}; {y0})", [f"({y0}; {x0})", f"({x0+1}; {y0})", f"({x0}; {y0+1})", f"({x0-1}; {y0-1})"],
                    f"Cộng hai phương trình được 2x={2*x0} nên x={x0}, thay lại được y={y0}.")
        if v == 1:
            return (f"Nghiệm của hệ phương trình 2x + y = {2*x0+y0}, x − y = {x0-y0} là cặp số nào?",
                    f"({x0}; {y0})", [f"({y0}; {x0})", f"({x0-1}; {y0+2})", f"({x0+1}; {y0-1})", f"({x0+2}; {y0+2})"],
                    f"Cộng hai phương trình: 3x={3*x0} nên x={x0}, y={y0}.")
        if v == 2:
            return (f"Hệ phương trình x + 2y = {x0+2*y0}, 3x − y = {3*x0-y0} có nghiệm x bằng bao nhiêu?",
                    fmt(x0), num_distractors(x0),
                    f"Nhân phương trình thứ hai với 2 rồi cộng với phương trình đầu: 7x={7*x0}, x={x0} (y={y0}).")
        if v == 3:
            s, d = x0 + y0, abs(x0 - y0)
            big, small = max(x0, y0), min(x0, y0)
            return (f"Hai số có tổng bằng {s} và hiệu (số lớn trừ số nhỏ) bằng {d}. Số lớn bằng bao nhiêu?",
                    fmt(big), [fmt(small), fmt(big + 1), fmt(s)],
                    f"Số lớn = (tổng + hiệu)/2 = ({s}+{d})/2 = {big}.")
        if v == 4:
            a, b = p + q, q
            return (f"Một hình chữ nhật có chu vi {2*(a+b)} cm, chiều dài hơn chiều rộng {a-b} cm. Chiều dài bằng bao nhiêu cm?",
                    fmt(a), [fmt(b), fmt(a + b), fmt(a - b)],
                    f"Nửa chu vi là {a+b} cm; chiều dài = ({a+b}+{a-b})/2 = {a} cm.")
        return (f"Hệ phương trình {p}x + {q}y = {p*x0+q*y0}, x − y = {x0-y0} có nghiệm y bằng bao nhiêu?",
                fmt(y0), num_distractors(y0),
                f"Từ phương trình thứ hai x=y+{x0-y0}, thế vào phương trình đầu giải được y={y0} (x={x0}).")
    if topic == "phuong-trinh-bac-hai-viete":
        r1, r2 = p, q + 1
        if v == 0:
            s, pr = r1 + r2, r1 * r2
            return (f"Phương trình x² − {s}x + {pr} = 0 có hai nghiệm. Tổng hai nghiệm bằng bao nhiêu?",
                    fmt(s), [fmt(-s), fmt(pr), fmt(s + 1)],
                    f"Theo Viète, tổng hai nghiệm bằng {s} (hai nghiệm là {r1} và {r2}).")
        if v == 1:
            s, pr = r1 - r2, -r1 * r2
            return (f"Tích hai nghiệm của phương trình x² {'−' if s>=0 else '+'} {abs(s)}x − {r1*r2} = 0 bằng bao nhiêu?",
                    fmt(pr), [fmt(-pr), fmt(s), fmt(r1 + r2)],
                    f"Theo Viète, tích hai nghiệm bằng c/a = {pr}.")
        if v == 2:
            b, c = p + q, q
            delta = b * b - 4 * c
            return (f"Biệt thức Δ của phương trình x² − {b}x + {c} = 0 bằng bao nhiêu?",
                    fmt(delta), num_distractors(delta, (4, -4, 2 * b)),
                    f"Δ = {b}² − 4·{c} = {delta}.")
        if v == 3:
            s, pr = r1 + r2, r1 * r2
            return (f"Nghiệm lớn của phương trình x² − {s}x + {pr} = 0 bằng bao nhiêu?",
                    fmt(max(r1, r2)), [fmt(min(r1, r2)), fmt(s), fmt(pr)],
                    f"x²−{s}x+{pr}=(x−{r1})(x−{r2}) nên hai nghiệm là {r1} và {r2}.")
        if v == 4:
            s, pr = r1 + r2, r1 * r2
            val = r1 * r1 + r2 * r2
            return (f"Phương trình x² − {s}x + {pr} = 0 có hai nghiệm x₁, x₂. Giá trị của x₁² + x₂² bằng bao nhiêu?",
                    fmt(val), [fmt(s * s), fmt(s * s + 2 * pr), fmt(val + 2)],
                    f"x₁²+x₂²=(x₁+x₂)²−2x₁x₂={s}²−2·{pr}={val}.")
        m = p * q
        return (f"Phương trình x² − {p+q}x + m = 0 có một nghiệm x = {p}. Giá trị của m bằng bao nhiêu?",
                fmt(m), [fmt(p + q), fmt(m + p), fmt(q)],
                f"Thay x={p}: {p*p}−{p+q}·{p}+m=0 nên m={m} (nghiệm còn lại là {q}).")
    if topic == "bat-dang-thuc":
        if v == 0:
            a, b, x0 = p, q, q + 1
            c = a * x0 + b
            return (f"Nghiệm của bất phương trình {a}x + {b} > {c} là:", f"x > {x0}",
                    [f"x < {x0}", f"x ≥ {x0}", f"x > {x0+1}"],
                    f"{a}x > {c-b} nên x > {x0}.")
        if v == 1:
            a, x0 = p, q
            return (f"Nghiệm của bất phương trình −{a}x ≥ {a*x0} là:", f"x ≤ −{x0}",
                    [f"x ≥ −{x0}", f"x ≤ {x0}", f"x < −{x0}"],
                    f"Chia hai vế cho −{a} phải đổi chiều: x ≤ −{x0}.")
        if v == 2:
            k = p + q
            return (f"Giá trị nhỏ nhất của biểu thức x² − {2*p}x + {p*p+k} bằng bao nhiêu?",
                    fmt(k), [fmt(p), fmt(k + p), fmt(0)],
                    f"x²−{2*p}x+{p*p+k}=(x−{p})²+{k} ≥ {k}, dấu bằng khi x={p}.")
        if v == 3:
            return (f"Tập nghiệm của bất phương trình |x − {p}| < {q} là:", f"{p-q} < x < {p+q}",
                    [f"x < {p+q}", f"{p-q} ≤ x ≤ {p+q}", f"x > {p-q}"],
                    f"|x−{p}|<{q} ⇔ −{q}<x−{p}<{q} ⇔ {p-q}<x<{p+q}.")
        if v == 4:
            return (f"Với x ≥ {q}, giá trị nhỏ nhất của biểu thức x + {p*p}/x bằng bao nhiêu?",
                    fmt(2 * p), [fmt(p), fmt(p * p), fmt(2 * p + 1)],
                    f"Theo AM–GM: x+{p*p}/x ≥ 2√{p*p}={2*p}, dấu bằng khi x={p} (thỏa mãn x ≥ {q}).")
        a = p * p + q
        return (f"So sánh √{a} và {p}, kết luận đúng là:", f"√{a} > {p}",
                [f"√{a} < {p}", f"√{a} = {p}", "Không so sánh được"],
                f"Vì {a} > {p*p} nên √{a} > √{p*p} = {p}.")
    if topic == "duong-tron-goc":
        if v == 0:
            ang = 10 * p + 5 * q
            return (f"Góc ở tâm chắn cung AB của một đường tròn bằng {2*ang}°. Góc nội tiếp cùng chắn cung AB bằng bao nhiêu độ?",
                    fmt(ang), [fmt(2 * ang), fmt(180 - ang), fmt(ang + 10)],
                    f"Góc nội tiếp bằng nửa góc ở tâm cùng chắn một cung: {2*ang}°/2={ang}°.")
        if v == 1:
            return (f"Tam giác ABC nội tiếp đường tròn đường kính BC = {2*p+q} cm, AB = {p} cm, điểm A nằm trên đường tròn. Số đo góc BAC bằng bao nhiêu độ?",
                    "90", ["60", "45", "30"],
                    "Góc nội tiếp chắn nửa đường tròn (đường kính BC) là góc vuông, bằng 90°.")
        if v == 2:
            return (f"Từ điểm M nằm ngoài đường tròn (O; {p} cm) kẻ tiếp tuyến MA (A là tiếp điểm), OM = {p+q} cm. Góc OAM bằng bao nhiêu độ?",
                    "90", ["45", fmt(90 - q), fmt(45 + q)],
                    "Tiếp tuyến vuông góc với bán kính tại tiếp điểm nên góc OAM = 90°.")
        if v == 3:
            R, d, half = [(5,3,4),(13,5,12),(25,7,24),(17,8,15),(10,6,8),(26,10,24)][i // 6]
            return (f"Đường tròn bán kính {R} cm có một dây cung cách tâm {d} cm. Độ dài dây cung bằng bao nhiêu cm?",
                    fmt(2 * half), [fmt(half), fmt(R + d), fmt(2 * R)],
                    f"Nửa dây = √({R}²−{d}²)={half} cm nên dây dài {2*half} cm.")
        if v == 4:
            r = [3,5,7,9,11,13][i // 6]
            return (f"Chu vi đường tròn bán kính {r} cm bằng bao nhiêu cm?", f"{2*r}π",
                    [f"{r}π", f"{r*r}π", f"{4*r}π"], f"C=2πr=2π·{r}={2*r}π cm.")
        r, ang = p, 30 * q
        length = Fraction(ang * r, 180)
        return (f"Cung tròn bán kính {r} cm có số đo {ang}°. Độ dài cung bằng bao nhiêu cm?",
                f"{fmt(length)}π", [f"{fmt(length*2)}π", f"{r}π", f"{fmt(length+1)}π", f"{fmt(length+2)}π", f"{fmt(length+3)}π"],
                f"l = πr·{ang}/180 = {fmt(length)}π cm.")
    if topic == "tu-giac-noi-tiep":
        if v == 0:
            a = 40 + 5 * p + q
            return (f"Tứ giác ABCD nội tiếp đường tròn, góc A bằng {a}°. Góc C bằng bao nhiêu độ?",
                    fmt(180 - a), [fmt(a), fmt(90 - a // 2), fmt(180 - a + 10)],
                    f"Hai góc đối của tứ giác nội tiếp bù nhau: góc C = 180°−{a}°={180-a}°.")
        if v == 1:
            b = 50 + 5 * q + p
            return (f"Tứ giác MNPQ nội tiếp, góc ngoài tại đỉnh M bằng {b}°. Góc P (góc trong đối diện đỉnh M) bằng bao nhiêu độ?",
                    fmt(b), [fmt(180 - b), fmt(90 - b // 2), fmt(b + 10)],
                    "Góc ngoài tại một đỉnh của tứ giác nội tiếp bằng góc trong đối diện.")
        if v == 2:
            a = 30 + 5 * p + q
            return (f"Hình thang cân ABCD (AB // CD) nội tiếp đường tròn, góc A bằng {a}°. Góc B bằng bao nhiêu độ?",
                    fmt(a), [fmt(180 - a), fmt(90), fmt(a + 20)],
                    "Trong hình thang cân, hai góc kề một đáy bằng nhau nên góc B = góc A.")
        if v == 3:
            d = 2 * p + q
            return (f"Hình chữ nhật có đường chéo {d} cm nội tiếp một đường tròn. Bán kính đường tròn đó bằng bao nhiêu cm?",
                    fmt(Fraction(d, 2)), [fmt(d), fmt(2 * d), fmt(Fraction(d, 4))],
                    f"Tâm đường tròn ngoại tiếp hình chữ nhật là trung điểm đường chéo, bán kính = {d}/2 cm.")
        if v == 4:
            a, b = 60 + 5 * p, 40 + 5 * q
            return (f"Tứ giác ABCD nội tiếp có góc A = {a}°, góc B = {b}°. Tổng số đo góc C và góc D bằng bao nhiêu độ?",
                    fmt(360 - a - b), [fmt(180 - a), fmt(180 - b), fmt(a + b)],
                    f"Tổng bốn góc trong tứ giác bằng 360° nên góc C + góc D = 360°−{a}°−{b}°={360-a-b}°.")
        ang = 15 * p + 5 * q
        return (f"Hai điểm C, D nằm cùng phía đối với đường thẳng AB và góc ACB = góc ADB = {ang}°. Kết luận đúng là:",
                "Bốn điểm A, B, C, D cùng thuộc một đường tròn",
                ["AB là đường kính của đường tròn ngoại tiếp tam giác ACD",
                 "CD song song với AB", "Tam giác ABC cân tại C"],
                "Hai đỉnh kề C, D cùng nhìn đoạn AB dưới hai góc bằng nhau nên tứ giác ACBD nội tiếp.")
    if topic == "hinh-khong-gian":
        if v == 0:
            a = [2,3,4,5,6,7][i // 6]
            return (f"Hình lập phương cạnh {a} cm có thể tích bằng bao nhiêu cm³?", fmt(a ** 3),
                    [fmt(6 * a * a), fmt(a * a), fmt(12 * a)], f"V=a³={a}³={a**3} cm³.")
        if v == 1:
            a, b, c = p, q, q + 1
            return (f"Hình hộp chữ nhật có ba kích thước {a} cm, {b} cm, {c} cm. Thể tích của hình hộp bằng bao nhiêu cm³?",
                    fmt(a * b * c), [fmt(2 * (a * b + b * c + c * a)), fmt(a + b + c), fmt(a * b * c + a)],
                    f"V={a}·{b}·{c}={a*b*c} cm³.")
        if v == 2:
            r, h = q, p
            return (f"Hình trụ có bán kính đáy {r} cm, chiều cao {h} cm. Thể tích hình trụ bằng bao nhiêu cm³?",
                    f"{r*r*h}π", [f"{2*r*h}π", f"{r*h}π", f"{r*r}π"],
                    f"V=πr²h=π·{r}²·{h}={r*r*h}π cm³.")
        if v == 3:
            r, h = q, 3 * p
            return (f"Hình nón có bán kính đáy {r} cm, chiều cao {h} cm. Thể tích hình nón bằng bao nhiêu cm³?",
                    f"{r*r*h//3}π", [f"{r*r*h}π", f"{r*h}π", f"{r*r*h//3}"],
                    f"V=⅓πr²h=⅓π·{r}²·{h}={r*r*h//3}π cm³.")
        if v == 4:
            r = [2,3,5,6,7,8][i // 6]
            return (f"Hình cầu bán kính {r} cm có diện tích mặt cầu bằng bao nhiêu cm²?",
                    f"{4*r*r}π", [f"{r*r}π", f"{2*r*r}π", f"{4*r}π"],
                    f"S=4πR²=4π·{r}²={4*r*r}π cm².")
        r, l = q, p + q
        return (f"Hình nón có bán kính đáy {r} cm, đường sinh {l} cm. Diện tích xung quanh của hình nón bằng bao nhiêu cm²?",
                f"{r*l}π", [f"{2*r*l}π", f"{r*r}π", f"{r*l}"],
                f"Sxq=πrl=π·{r}·{l}={r*l}π cm².")
    # xac-suat-thong-ke-toan-thuc-te
    if v == 0:
        desc, fav = [("lớn hơn 1",5),("lớn hơn 2",4),("lớn hơn 3",3),
                     ("lớn hơn 4",2),("lớn hơn 5",1),("là số chẵn",3)][i // 6]
        return (f"Tung một con xúc xắc cân đối một lần. Xác suất để mặt xuất hiện có số chấm {desc} bằng bao nhiêu?",
                fmt(Fraction(fav, 6)),
                [fmt(Fraction(6-fav, 6)), "1/2", "1/3", "2/3", "5/6"],
                f"Có {fav} mặt thỏa mãn trong 6 mặt nên xác suất bằng {fav}/6={fmt(Fraction(fav,6))}.")
    if v == 1:
        red, blue = p, q
        return (f"Một hộp có {red} viên bi đỏ và {blue} viên bi xanh, các viên bi giống hệt nhau ngoài màu sắc. Lấy ngẫu nhiên một viên, xác suất lấy được bi đỏ bằng bao nhiêu?",
                fmt(Fraction(red, red + blue)),
                [fmt(Fraction(blue, red + blue)), fmt(Fraction(red, blue)), fmt(Fraction(1, red + blue))],
                f"Xác suất = {red}/({red}+{blue}) = {fmt(Fraction(red, red+blue))}.")
    if v == 2:
        start = [3,4,5,6,7,8][i // 6]
        nums = [start, start + 2, start + 4, start + 6, start + 8]
        mean = sum(nums) // 5
        return (f"Điểm kiểm tra của một học sinh trong 5 lần là {', '.join(map(str, nums))}. Điểm trung bình của học sinh đó bằng bao nhiêu?",
                fmt(mean), num_distractors(mean),
                f"Trung bình = ({'+'.join(map(str, nums))})/5 = {mean}.")
    if v == 3:
        nums = sorted([p + 10, q + 3, p + q, 2 * p, 3 * q])
        med = nums[2]
        return (f"Trung vị của dãy số liệu {', '.join(map(str, nums))} bằng bao nhiêu?",
                fmt(med), [fmt(nums[1]), fmt(nums[3]), fmt(sum(nums) // 5)],
                f"Dãy đã sắp xếp tăng dần, giá trị ở giữa (thứ ba) là {med}.")
    if v == 4:
        price = p * 100
        pct = 10 * q
        sale = price * (100 - pct) // 100
        return (f"Một món hàng giá {price} nghìn đồng được giảm giá {pct}%. Giá sau khi giảm bằng bao nhiêu nghìn đồng?",
                fmt(sale), [fmt(price - pct), fmt(price * pct // 100), fmt(sale + 10)],
                f"Giá sau giảm = {price}·(1−{pct}/100) = {sale} nghìn đồng.")
    start = p * 100
    pct = 10 * q
    end = start * (100 + pct) // 100
    return (f"Một lượng hàng ban đầu {start} kg, sau một tháng tăng {pct}%. Lượng hàng sau một tháng bằng bao nhiêu kg?",
            fmt(end), [fmt(start + pct), fmt(start * pct // 100), fmt(end - 10)],
            f"Lượng hàng mới = {start}·(1+{pct}/100) = {end} kg.")

MATH_TOPICS = ["can-thuc","ham-so","he-phuong-trinh","phuong-trinh-bac-hai-viete","bat-dang-thuc",
               "duong-tron-goc","tu-giac-noi-tiep","hinh-khong-gian","xac-suat-thong-ke-toan-thuc-te"]

def gen_math():
    for topic in MATH_TOPICS:
        for i in range(36):
            q, correct, distractors, expl = gen_math_topic(topic, i)
            level = LEVELS[i % 4]
            if i % 9 == 8:
                add("toan", topic, level, "tu-luan",
                    q + " Trình bày lời giải đầy đủ.",
                    f"Đáp án: {correct}. {expl}", [], expl)
            elif i % 9 == 4:
                add("toan", topic, level, "dien-dap-an",
                    q + " Điền đáp án vào chỗ trống: ______", correct, [], expl)
            else:
                add("toan", topic, level, "trac-nghiem", q, correct, distractors, expl)

# ---------------------------------------------------------------- TIẾNG ANH
NAMES = ["Lan","Minh","Hoa","Nam","Linh","Tuan","Mai","Khoa","Trang","Duc","Thao","Huy"]
PLACES = ["the library","the school garden","the community centre","the market","the sports hall",
          "the museum","the river bank","the bookshop","the playground","the village hall"]

VERBS = [  # base, past, past participle, -ing, he/she form, object phrase
 ("visit","visited","visited","visiting","visits","her grandparents"),
 ("play","played","played","playing","plays","badminton"),
 ("study","studied","studied","studying","studies","English"),
 ("watch","watched","watched","watching","watches","a science programme"),
 ("read","read","read","reading","reads","a short story"),
 ("write","wrote","written","writing","writes","an email"),
 ("buy","bought","bought","buying","buys","a notebook"),
 ("teach","taught","taught","teaching","teaches","younger students"),
 ("build","built","built","building","builds","a model bridge"),
 ("sing","sang","sung","singing","sings","a folk song"),
 ("draw","drew","drawn","drawing","draws","a picture of the river"),
 ("help","helped","helped","helping","helps","her classmates"),
 ("clean","cleaned","cleaned","cleaning","cleans","the classroom"),
 ("plant","planted","planted","planting","plants","young trees"),
 ("cook","cooked","cooked","cooking","cooks","dinner for the family"),
 ("collect","collected","collected","collecting","collects","old stamps"),
 ("finish","finished","finished","finishing","finishes","the homework"),
 ("meet","met","met","meeting","meets","old friends"),
 ("see","saw","seen","seeing","sees","a famous painting"),
 ("make","made","made","making","makes","a paper lantern"),
]
ADJS = [("tall","taller","tallest"),("short","shorter","shortest"),("fast","faster","fastest"),
        ("slow","slower","slowest"),("happy","happier","happiest"),("easy","easier","easiest"),
        ("big","bigger","biggest"),("hot","hotter","hottest"),("young","younger","youngest"),
        ("old","older","oldest"),("strong","stronger","strongest"),("kind","kinder","kindest"),
        ("busy","busier","busiest"),("early","earlier","earliest"),("long","longer","longest"),
        ("small","smaller","smallest"),("rich","richer","richest"),("clean","cleaner","cleanest"),
        ("bright","brighter","brightest"),("quiet","quieter","quietest")]
LONG_ADJS = [("difficult","more difficult","most difficult"),("interesting","more interesting","most interesting"),
             ("beautiful","more beautiful","most beautiful"),("careful","more careful","most careful"),
             ("popular","more popular","most popular"),("expensive","more expensive","most expensive"),
             ("comfortable","more comfortable","most comfortable"),("important","more important","most important")]
PHRASAL = [("look after","chăm sóc"),("give up","từ bỏ"),("turn off","tắt (thiết bị)"),
           ("turn on","bật (thiết bị)"),("take part in","tham gia"),("look for","tìm kiếm"),
           ("get up","thức dậy"),("put on","mặc/đội vào"),("take off","cởi ra / cất cánh"),
           ("come back","trở về"),("go on","tiếp tục"),("find out","tìm hiểu, phát hiện"),
           ("set up","thành lập, dựng lên"),("bring up","nuôi nấng, đề cập"),
           ("run out of","hết, cạn"),("look forward to","mong chờ"),
           ("take care of","chăm sóc, trông nom"),("keep up with","theo kịp"),
           ("break down","hỏng (máy móc)"),("carry out","thực hiện")]
VOCAB = [("rapid","fast","slow"),("ancient","very old","modern"),("brave","courageous","cowardly"),
         ("polite","courteous","rude"),("wealthy","rich","poor"),("silent","quiet","noisy"),
         ("difficult","hard","easy"),("begin","start","finish"),("purchase","buy","sell"),
         ("reply","answer","ask"),("permit","allow","forbid"),("gather","collect","scatter"),
         ("famous","well-known","unknown"),("generous","kind-hearted","selfish"),
         ("careful","cautious","careless"),("bright","shining","dim"),
         ("enormous","huge","tiny"),("assist","help","hinder"),("create","make","destroy"),
         ("protect","defend","attack"),("improve","make better","worsen"),
         ("discover","find out","hide"),("require","need","refuse"),("arrive","reach","leave")]

def gen_english_topic(topic, i):
    name = NAMES[i % len(NAMES)]
    place = PLACES[(i // 3) % len(PLACES)]
    v = i % 6
    if topic == "thi-dong-tu":
        base, past, pp, ing, sform, obj = VERBS[(i * 7) % len(VERBS)]
        year = 2015 + (i % 10)
        if v == 0:
            return (f"{name} ___ {obj} every weekend. (Choose the correct form of '{base}')",
                    sform, [base, past, ing, f"is {ing}"], f"'every weekend' chỉ thói quen → hiện tại đơn, chủ ngữ số ít nên dùng '{sform}'.")
        if v == 1:
            return (f"Yesterday, {name} ___ {obj} at {place}. (Choose the correct form of '{base}')",
                    past, [base, sform, ing, f"will {base}"], f"'Yesterday' → quá khứ đơn: '{past}'.")
        if v == 2:
            return (f"Look! {name} ___ {obj} now. (Choose the correct form of '{base}')",
                    f"is {ing}", [f"are {ing}", sform, past], f"'Look!' và 'now' → hiện tại tiếp diễn: 'is {ing}'.")
        if v == 3:
            return (f"{name} has ___ {obj} since {year}. (Choose the correct form of '{base}')",
                    pp, [past if past != pp else base, base, ing, sform],
                    f"'since {year}' → hiện tại hoàn thành, cần quá khứ phân từ '{pp}'.")
        if v == 4:
            return (f"Tomorrow, {name} ___ {obj} at {place}. (Choose the correct form of '{base}')",
                    f"will {base}", [f"will {sform}", past, f"is {ing}"],
                    f"'Tomorrow' → tương lai đơn: 'will {base}'.")
        return (f"While {name} was walking to {place}, it suddenly started to rain heavily. The verb 'was walking' is in the ___ tense.",
                "past continuous", ["present continuous", "past simple", "present perfect"],
                "'was walking' là quá khứ tiếp diễn, diễn tả hành động đang diễn ra thì hành động khác xen vào.")
    if topic == "dieu-kien-bi-dong":
        base, past, pp, ing, sform, obj = VERBS[(i * 5 + 2) % len(VERBS)]
        year = 1980 + i
        if v == 0:
            return (f"If it rains tomorrow, {name} ___ at home instead of going to {place}. (Choose the correct form)",
                    "will stay", ["would stay", "stays yesterday", "stayed"],
                    "Điều kiện loại 1: If + hiện tại đơn, mệnh đề chính dùng will + V.")
        if v == 1:
            return (f"If {name} were taller, {name} ___ the top shelf at {place} easily.",
                    "could reach", ["can reaches", "will reached", "reaches yesterday"],
                    "Điều kiện loại 2 (không thật ở hiện tại): If + were, mệnh đề chính dùng would/could + V.")
        if v == 2:
            return (f"If {name} had left earlier, {name} ___ the bus to {place} that morning.",
                    "would not have missed", ["will not miss", "does not miss", "would not miss yesterday"],
                    "Điều kiện loại 3: If + had + V3, mệnh đề chính dùng would have + V3.")
        if v == 3:
            return (f"Choose the correct passive form: 'People built this hall in {year}.'",
                    f"This hall was built in {year}.",
                    [f"This hall is build in {year}.", f"This hall built in {year} by people yesterday ago.",
                     f"This hall was building in {year}."],
                    "Câu gốc quá khứ đơn → bị động: was/were + V3 (built).")
        if v == 4:
            return (f"Choose the correct passive form: '{name} cleans {place} every Friday.'",
                    f"{place.capitalize()} is cleaned by {name} every Friday.",
                    [f"{place.capitalize()} cleans by {name} every Friday.",
                     f"{place.capitalize()} was clean by {name} every Friday.",
                     f"{place.capitalize()} is cleaning by {name} every Friday."],
                    "Hiện tại đơn bị động: is/are + V3 (cleaned).")
        return (f"Unless {name} studies harder, {name} ___ the entrance exam for the school near {place}. (Choose the correct form)",
                "will not pass", ["would passed", "passes yesterday", "not pass will"],
                "Unless = if...not; điều kiện loại 1 dùng will + V ở mệnh đề chính.")
    if topic == "menh-de-quan-he":
        jobs = ["a doctor","a teacher","an engineer","a farmer","a librarian","a musician",
                "a nurse","a painter","a driver","a scientist","a cook","a photographer"]
        things = ["a bicycle","a dictionary","a wooden chair","a smartphone","a storybook",
                  "a school bag","a camera","a map","a guitar","a notebook","a helmet","a clock"]
        job, thing = jobs[i % 12], things[(i * 5) % 12]
        if v == 0:
            return (f"The woman ___ works at {place} is {job}.", "who", ["which", "whose", "where"],
                    "'who' thay cho người và làm chủ ngữ trong mệnh đề quan hệ.")
        if v == 1:
            return (f"{name} bought {thing} at {place} ___ was made by local students.", "which", ["who", "whom", "whose"],
                    "'which' thay cho vật.")
        if v == 2:
            return (f"The student ___ notebook was left at {place} is {name}.", "whose", ["who", "which", "where"],
                    "'whose + danh từ' chỉ sở hữu.")
        if v == 3:
            return (f"This is the village near {place} ___ {name} grew up.", "where", ["which", "who", "whose"],
                    "'where' thay cho nơi chốn (in which).")
        if v == 4:
            return (f"{name}, ___ father is {job}, studies very hard and often helps at {place}.", "whose", ["that", "which", "where"],
                    "Mệnh đề không xác định chỉ sở hữu dùng 'whose'; không dùng 'that' sau dấu phẩy.")
        return (f"Do you remember the day ___ we first visited {place} with {name}?", "when", ["where", "who", "whose"],
                "'when' thay cho thời gian (on which).")
    if topic == "so-sanh":
        a, comp, sup = ADJS[(i * 7) % len(ADJS)]
        la, lcomp, lsup = LONG_ADJS[i % len(LONG_ADJS)]
        other = NAMES[(i + 5) % len(NAMES)]
        if v == 0:
            return (f"{name} is ___ than {other}. (Use the comparative of '{a}')",
                    comp, [a, f"more {a}", sup], f"So sánh hơn của '{a}' là '{comp}' + than.")
        if v == 1:
            return (f"Of the three students in the group of {name}, {other} is the ___. (Use the superlative of '{a}')",
                    sup, [comp, a, f"most {a}"], f"So sánh nhất của '{a}': the {sup}.")
        if v == 2:
            return (f"This lesson at {place} is ___ than the previous one for {name}. (Use the comparative of '{la}')",
                    lcomp, [f"{la}er", la, lsup], f"Tính từ dài '{la}' dùng 'more {la}' trong so sánh hơn.")
        if v == 3:
            return (f"{name} runs as ___ as {other} in the school race at {place}. (Use '{ 'fast' if i % 2 == 0 else 'quickly'}')",
                    "fast" if i % 2 == 0 else "quickly",
                    ["faster", "fastest", "more fast"] if i % 2 == 0 else ["more quickly", "quickliest", "quicklier"],
                    "So sánh bằng: as + tính từ/trạng từ nguyên thể + as.")
        if v == 4:
            pair = [("good","better","best"),("bad","worse","worst"),("far","farther","farthest"),
                    ("many","more","most"),("little","less","least"),("well","better","best")][(i // 6) % 6]
            subj = ["mathematics","English","history","geography","biology","chemistry","physics","literature"][i // 6]
            return (f"The comparative form of '{pair[0]}' (as in: {name}'s {subj} result is ___ than last term's) is:",
                    pair[1], [pair[0], pair[2], f"more {pair[0]}"],
                    f"'{pair[0]}' có dạng so sánh bất quy tắc: {pair[0]} – {pair[1]} – {pair[2]}.")
        return (f"The ___ {name} practises speaking at {place}, the more confident {name} becomes.",
                "more", ["most", "mucher", "many"], "Cấu trúc 'the + so sánh hơn, the + so sánh hơn': càng luyện tập càng tự tin.")
    if topic == "gioi-tu-phrasal":
        phr, meaning = PHRASAL[(i * 7) % len(PHRASAL)]
        others = [PHRASAL[(i * 7 + k) % len(PHRASAL)][0] for k in (3, 7, 11)]
        if v == 0:
            return (f"The phrasal verb '{phr}' means:", meaning,
                    [PHRASAL[(i * 7 + k) % len(PHRASAL)][1] for k in (3, 7, 11)],
                    f"'{phr}' có nghĩa là '{meaning}'.")
        if v == 1:
            return (f"{name} is interested ___ science and often reads books at {place}.",
                    "in", ["on", "at", "with"], "Cụm cố định: be interested in + N/V-ing.")
        if v == 2:
            day = ["Monday","Tuesday","Wednesday","Thursday","Friday","Saturday"][(i // 6) % 6]
            return (f"The school club that {name} joined meets at {place} ___ {day} afternoon.",
                    "on", ["in", "at", "by"], "Giới từ 'on' dùng trước thứ/ngày cụ thể.")
        if v == 3:
            hour = 6 + i // 6
            return (f"{name} usually gets up ___ {hour} o'clock to review lessons.",
                    "at", ["on", "in", "for"], "Giới từ 'at' dùng trước giờ cụ thể.")
        if v == 4:
            subj = ["mathematics","English","history","geography","biology","chemistry","physics","literature"][i // 6]
            return (f"{name} is good ___ {subj} and helps friends with difficult exercises.",
                    "at", ["in", "on", "for"], "Cụm cố định: be good at + N/V-ing.")
        return (f"Choose the phrasal verb that means '{meaning}':",
                phr, others, f"'{phr}' có nghĩa là '{meaning}'.")
    if topic == "tu-vung-phat-am":
        word, syn, ant = VOCAB[(i * 5) % len(VOCAB)]
        others = [VOCAB[(i * 5 + k) % len(VOCAB)][1] for k in (4, 9, 14)]
        if v == 0:
            return (f"Choose the word closest in meaning to '{word}' (as used in a passage about {place}):",
                    syn, others, f"'{word}' gần nghĩa với '{syn}'.")
        if v == 1:
            return (f"Choose the word opposite in meaning to '{word}' (as used in a passage about {place}):",
                    ant, [syn] + others[:2], f"'{word}' trái nghĩa với '{ant}'.")
        if v == 2:
            ed_words = [("wanted","/ɪd/"),("played","/d/"),("watched","/t/"),
                        ("needed","/ɪd/"),("cleaned","/d/"),("helped","/t/")]
            w, sound = ed_words[(i // 6) % 6]
            return (f"The ending '-ed' in the word '{w}' (in a sentence about {place}) is pronounced:",
                    sound, [s for s in ("/t/", "/d/", "/ɪd/", "/s/") if s != sound],
                    f"Đuôi -ed của '{w}' đọc là {sound} theo âm cuối của động từ gốc.")
        if v == 3:
            s_words = [("books","/s/"),("pens","/z/"),("watches","/ɪz/"),
                       ("cats","/s/"),("dogs","/z/"),("classes","/ɪz/")]
            w, sound = s_words[(i // 6) % 6]
            return (f"The ending '-s/-es' in the word '{w}' (in a sentence about {place}) is pronounced:",
                    sound, [s for s in ("/s/", "/z/", "/ɪz/", "/t/") if s != sound],
                    f"Đuôi -s/-es của '{w}' đọc là {sound}.")
        if v == 4:
            forms = [("decide","decision","The ___ to build a new library was made last year."),
                     ("happy","happiness","Money cannot buy true ___."),
                     ("care","careful","Be ___ when you cross the street."),
                     ("beauty","beautiful","The garden looks ___ in spring."),
                     ("teach","teacher","Our English ___ is very patient."),
                     ("act","action","We must take ___ to protect the environment.")]
            base_w, form, sent = forms[(i // 6) % 6]
            return (f"Complete the sentence with the correct form of '{base_w}' (context: {place}): \"{sent}\"",
                    form, [base_w, base_w + "ly", base_w + "ness" if not form.endswith("ness") else base_w + "ful"],
                    f"Dạng từ đúng trong câu là '{form}'.")
        stress = [("teacher","TEACH-er (âm tiết thứ nhất)"),("begin","be-GIN (âm tiết thứ hai)"),
                  ("happy","HAP-py (âm tiết thứ nhất)"),("decide","de-CIDE (âm tiết thứ hai)"),
                  ("garden","GAR-den (âm tiết thứ nhất)"),("arrive","ar-RIVE (âm tiết thứ hai)")]
        w, ans = stress[(i // 6) % 6]
        return (f"Which syllable is stressed in the word '{w}' (in a passage about {place})?",
                ans, [s[1] for s in stress if s[1] != ans][:3],
                f"Trọng âm của '{w}' là {ans}.")
    # doc-hieu-viet-lai-cau
    act = ["planted trees along the river","collected used books for younger students",
           "cleaned the school yard","taught elderly people to use smartphones",
           "made posters about saving water","visited children in a local hospital"][i % 6]
    num = 10 + (i * 3) % 40
    if v == 0:
        return (f"Read the passage and answer: \"Last Sunday, {name} and {num} classmates {act}. They started early in the morning and finished before noon. {name} said the work was tiring but meaningful.\" "
                f"How many classmates joined {name}?", str(num),
                [str(num + 5), str(num - 3), str(num * 2)],
                f"Đoạn văn nêu rõ: {name} và {num} bạn cùng lớp.")
    if v == 1:
        return (f"Read the passage and answer: \"{name} loves reading at {place}. Every week, {name} borrows two books and writes short notes about them. Reading helps {name} learn new words and relax after school.\" "
                f"What is the main idea of the passage?",
                f"Reading is a useful and relaxing habit for {name}.",
                [f"{name} wants to become a librarian.", f"{place.capitalize()} is the biggest place in town.",
                 f"{name} dislikes studying at school."],
                "Ý chính bao quát cả đoạn: đọc sách giúp học từ mới và thư giãn.")
    if v == 2:
        age = 8 + i % 6
        return (f"Rewrite the sentence: \"{name} is too young to join the club at {place} for students aged {age + 6} and above.\" "
                f"→ \"{name} is so young that ___\"",
                f"{name} cannot join the club",
                [f"{name} can join the club", f"{name} joins the club easily", f"{name} joined the club yesterday"],
                "too...to = so...that + phủ định: quá trẻ nên không thể tham gia.")
    if v == 3:
        return (f"Choose the sentence with the same meaning: \"Although it rained heavily, {name} went to {place} on time.\"",
                f"Despite the heavy rain, {name} went to {place} on time.",
                [f"Because of the heavy rain, {name} stayed at home.",
                 f"Despite it rained heavily, {name} went to {place} on time.",
                 f"{name} went to {place} because it rained heavily."],
                "Although + S + V = Despite + N/V-ing.")
    if v == 4:
        return (f"Choose the correct reported speech: {name} said, \"I will visit {place} tomorrow.\"",
                f"{name} said that {name} would visit {place} the next day.",
                [f"{name} said that {name} will visit {place} tomorrow.",
                 f"{name} said that {name} would visits {place} yesterday.",
                 f"{name} said to visit {place} tomorrow will."],
                "Tường thuật: will → would, tomorrow → the next day.")
    return (f"Choose the sentence with the same meaning: \"{name} started learning English {2 + i % 5} years ago.\"",
            f"{name} has learned English for {2 + i % 5} years.",
            [f"{name} learns English since {2 + i % 5} years.",
             f"{name} has learned English since {2 + i % 5} years ago yesterday.",
             f"{name} stopped learning English {2 + i % 5} years ago."],
            "started...ago = have/has + V3 + for + khoảng thời gian.")

ENGLISH_TOPICS = ["thi-dong-tu","dieu-kien-bi-dong","menh-de-quan-he","so-sanh",
                  "gioi-tu-phrasal","tu-vung-phat-am","doc-hieu-viet-lai-cau"]

def gen_english():
    for topic in ENGLISH_TOPICS:
        for i in range(46):
            q, correct, distractors, expl = gen_english_topic(topic, i)
            level = LEVELS[i % 4]
            if i % 7 == 3:  # điền đáp án: chỉ khi đáp án ngắn
                add("anh", topic, level, "dien-dap-an",
                    q + " Write your answer in the blank: ______", correct, [], expl)
            else:
                add("anh", topic, level, "trac-nghiem", q, correct, distractors, expl)

# ---------------------------------------------------------------- NGỮ VĂN
VN_NAMES = ["An","Bình","Chi","Dũng","Hà","Khánh","Lan Anh","Minh Quân","Ngọc","Phúc","Quỳnh","Sơn"]
VN_PLACES = ["bến sông quê","thư viện trường","khu vườn sau nhà","con đường làng","sân trường",
             "bờ biển lúc sớm","khu chợ nhỏ","đồi chè xanh","phố cổ","cánh đồng lúa"]
VN_THEMES = ["lòng biết ơn","tính tự lập","sự kiên trì","lòng nhân ái","ý thức bảo vệ môi trường",
             "tình bạn chân thành","thói quen đọc sách","sự trung thực","tinh thần trách nhiệm",
             "lòng yêu quê hương","sự sáng tạo","kĩ năng quản lí thời gian","tôn trọng sự khác biệt",
             "ý chí vượt khó","văn hóa ứng xử trên mạng xã hội","tình cảm gia đình",
             "sự tự tin","thói quen rèn luyện thể thao","lòng dũng cảm","sự tiết kiệm",
             "tinh thần học hỏi suốt đời","ý thức giữ gìn tiếng Việt","sự sẻ chia",
             "thái độ với thất bại","lòng khoan dung","sự chăm chỉ","tư duy phản biện",
             "tình yêu thiên nhiên","sự kỷ luật","khát vọng cống hiến",
             "sự khiêm tốn","tinh thần đoàn kết","ý thức an toàn giao thông","lòng hiếu thảo",
             "sự sáng suốt khi dùng trí tuệ nhân tạo","thói quen tiết kiệm điện nước",
             "tình thầy trò","sự tôn trọng luật pháp","khả năng lắng nghe","lòng tự trọng",
             "tinh thần khởi nghiệp của giới trẻ","ý thức phòng chống bạo lực học đường",
             "sự cân bằng giữa học và chơi","tình yêu sách giấy trong thời đại số",
             "lòng biết ơn thầy cô","sự dũng cảm nhận lỗi","thái độ với người yếu thế",
             "ý thức giữ gìn di sản văn hóa","sự chăm sóc sức khỏe tinh thần",
             "tinh thần thể thao fair-play","lòng yêu lao động","sự tò mò khoa học",
             "ý thức bảo vệ dữ liệu cá nhân","sự nhường nhịn trong gia đình"]
WORKS = [  # tác phẩm, tác giả, thể loại/nhóm, chủ đề/nhân vật tiêu biểu
 ("Lặng lẽ Sa Pa","Nguyễn Thành Long","truyện ngắn","anh thanh niên làm khí tượng, vẻ đẹp của lao động thầm lặng"),
 ("Chiếc lược ngà","Nguyễn Quang Sáng","truyện ngắn","tình cha con của ông Sáu và bé Thu trong chiến tranh"),
 ("Đồng chí","Chính Hữu","thơ","tình đồng chí của người lính trong kháng chiến chống Pháp"),
 ("Bài thơ về tiểu đội xe không kính","Phạm Tiến Duật","thơ","hình ảnh người lính lái xe trên tuyến đường Trường Sơn"),
 ("Sang thu","Hữu Thỉnh","thơ","cảm nhận tinh tế về khoảnh khắc giao mùa cuối hạ đầu thu"),
 ("Viếng lăng Bác","Viễn Phương","thơ","niềm xúc động, thành kính khi vào lăng viếng Bác Hồ"),
 ("Mùa xuân nho nhỏ","Thanh Hải","thơ","khát vọng dâng hiến mùa xuân của đời mình cho đất nước"),
 ("Nói với con","Y Phương","thơ","lời cha dặn con về cội nguồn và bản lĩnh sống"),
 ("Bếp lửa","Bằng Việt","thơ","hình ảnh người bà và bếp lửa gắn với kỉ niệm tuổi thơ"),
 ("Ánh trăng","Nguyễn Duy","thơ","bài học về sự thủy chung, không quên quá khứ gian lao"),
 ("Những ngôi sao xa xôi","Lê Minh Khuê","truyện ngắn","ba nữ thanh niên xung phong trên tuyến đường Trường Sơn"),
 ("Chuyện người con gái Nam Xương","Nguyễn Dữ","truyện truyền kì","số phận oan khuất của Vũ Nương"),
 ("Hoàng Lê nhất thống chí (hồi thứ mười bốn)","Ngô gia văn phái","tiểu thuyết chương hồi","hình ảnh vua Quang Trung đại phá quân Thanh"),
 ("Truyện Kiều","Nguyễn Du","truyện thơ Nôm","cuộc đời lưu lạc mười lăm năm của Thúy Kiều"),
 ("Lục Vân Tiên","Nguyễn Đình Chiểu","truyện thơ Nôm","hình tượng người anh hùng hành hiệp, trọng nghĩa"),
 ("Cố hương","Lỗ Tấn","truyện ngắn","nỗi buồn trước sự đổi thay của quê hương và con người"),
 ("Chiếc lá cuối cùng","O. Henry","truyện ngắn","tình người và sức mạnh của nghệ thuật qua cụ Bơ-men"),
 ("Bố của Xi-mông","Guy de Maupassant","truyện ngắn","nỗi đau của cậu bé không cha và lòng nhân hậu của Phi-líp"),
]

def gen_van_topic(topic, i):
    """Trả về (question, correct, distractors, explanation, force_essay_sample_or_None)"""
    name = VN_NAMES[i % 12]
    place = VN_PLACES[(i // 2) % 10]
    theme = VN_THEMES[i % len(VN_THEMES)]  # mỗi i một chủ đề riêng trong 54 câu
    v = i % 6
    if topic == "doc-hieu":
        act = ["dậy sớm tưới những luống rau sau nhà","đọc sách cho em nhỏ nghe mỗi tối",
               "nhặt rác dọc bờ sông cùng bạn bè","luyện viết chữ đẹp sau giờ học",
               "phụ mẹ dọn hàng ở chợ vào cuối tuần","chăm sóc cây bàng trước sân trường"][i % 6]
        lesson = ["sự chăm chỉ bắt đầu từ việc nhỏ","yêu thương được thể hiện bằng hành động",
                  "bảo vệ môi trường là trách nhiệm của mỗi người","kiên trì giúp con người tiến bộ",
                  "lao động làm nên giá trị của con người","gắn bó với thiên nhiên nuôi dưỡng tâm hồn"][i % 6]
        passage = (f"Đọc đoạn văn sau: \"Ở {place}, mỗi ngày {name} đều {act}. Việc ấy tuy nhỏ nhưng {name} chưa bao giờ bỏ dở, "
                   f"dù trời mưa hay nắng. Nhìn {name}, nhiều bạn trong lớp cũng bắt đầu làm theo.\" ")
        if v == 0:
            return (passage + f"Chi tiết nào cho thấy {name} là người kiên trì?",
                    f"{name} chưa bao giờ bỏ dở việc dù trời mưa hay nắng",
                    [f"{name} làm việc cùng nhiều bạn", f"{name} sống gần {place}", f"{name} được thầy cô khen"],
                    "Chi tiết 'chưa bao giờ bỏ dở, dù trời mưa hay nắng' trực tiếp thể hiện sự kiên trì.", None)
        if v == 1:
            return (passage + "Nội dung chính của đoạn văn là gì?",
                    f"Ca ngợi thói quen tốt và sức lan tỏa của việc làm nhỏ mà bền bỉ",
                    ["Kể lại một chuyến đi xa của nhân vật", "Miêu tả cảnh đẹp của quê hương",
                     "Giới thiệu một trò chơi dân gian"],
                    "Đoạn văn tập trung vào việc làm bền bỉ của nhân vật và ảnh hưởng tới bạn bè.", None)
        if v == 2:
            return (passage + f"Từ 'bỏ dở' trong đoạn văn gần nghĩa nhất với từ nào?",
                    "bỏ ngang, không làm tiếp", ["hoàn thành", "bắt đầu lại", "làm nhanh hơn"],
                    "'Bỏ dở' nghĩa là bỏ ngang khi việc chưa xong.", None)
        if v == 3:
            return (passage + "Câu văn nào trong đoạn thể hiện sức lan tỏa của việc làm tốt?",
                    "Nhiều bạn trong lớp cũng bắt đầu làm theo",
                    [f"Mỗi ngày, {name} đều làm việc ấy", "Trời mưa hay nắng", "Việc ấy tuy nhỏ"],
                    "Việc bạn bè làm theo cho thấy hành động tốt có sức lan tỏa.", None)
        if v == 4:
            return (passage + f"Bài học phù hợp nhất rút ra từ đoạn văn về chủ đề '{theme}' là gì?",
                    f"Cần rèn luyện {theme} từ những hành động nhỏ, bền bỉ mỗi ngày",
                    ["Chỉ việc lớn mới có ý nghĩa", "Nên chờ người khác làm trước rồi mới làm theo",
                     "Việc nhỏ không đáng để quan tâm"],
                    "Đoạn văn nhấn mạnh giá trị của việc nhỏ làm bền bỉ.", None)
        return (f"Viết đoạn văn (khoảng 8–10 câu) trình bày suy nghĩ của em về bài học: \"{lesson}\", "
                f"có liên hệ với hành động của nhân vật {name} ở {place}.",
                f"Đáp án mẫu (dàn ý): Mở đoạn nêu bài học '{lesson}'. Thân đoạn: giải thích ngắn gọn, "
                f"phân tích hành động bền bỉ của {name} như một minh chứng, nêu ý nghĩa với bản thân và cộng đồng, "
                "phản biện thái độ bỏ cuộc. Kết đoạn khẳng định và nêu việc làm cụ thể của bản thân.",
                [], "Đoạn văn cần câu chủ đề rõ, lí lẽ gắn với nhân vật và liên hệ bản thân.", "essay")
    if topic == "tieng-viet":
        if v == 0:
            sent, device, why = [
                (f"Trăng như chiếc thuyền vàng trôi trên {place}.","so sánh","có từ so sánh 'như', đối chiếu trăng với thuyền vàng"),
                (f"Thời gian là dòng sông không bao giờ chảy ngược qua {place}.","ẩn dụ","gọi thời gian bằng hình ảnh dòng sông có nét tương đồng"),
                (f"Gió thì thầm kể chuyện với hàng cây ở {place}.","nhân hóa","gán hành động 'thì thầm kể chuyện' của người cho gió"),
                (f"{name} học, học nữa, học mãi để không phụ lòng cha mẹ.","điệp ngữ","lặp từ 'học' để nhấn mạnh ý chí học tập"),
                (f"Tiếng cười của {name} vang khắp {place}, làm ai cũng vui lây.","nói quá","phóng đại mức độ để gây ấn tượng, biểu cảm"),
                (f"Sách là người bạn lặng lẽ mà trung thành của {name}.","ẩn dụ","gọi sách bằng hình ảnh người bạn có nét tương đồng"),
            ][i // 6 % 6]
            others = [d for d in ["so sánh","ẩn dụ","nhân hóa","điệp ngữ","nói quá","liệt kê"] if d != device][:3]
            return (f"Câu văn sau sử dụng biện pháp tu từ nào? \"{sent}\"", device, others,
                    f"Đây là biện pháp {device} vì {why}.", None)
        if v == 1:
            return (f"Trong câu \"Sáng nay, {name} đến {place} từ rất sớm\", bộ phận 'Sáng nay' là thành phần gì của câu?",
                    "trạng ngữ chỉ thời gian", ["chủ ngữ", "vị ngữ", "bổ ngữ"],
                    "'Sáng nay' bổ sung ý nghĩa thời gian cho câu nên là trạng ngữ.", None)
        if v == 2:
            word, kind = [("bàn ghế","danh từ"),("chạy nhảy","động từ"),("xanh biếc","tính từ"),
                          ("học sinh","danh từ"),("chăm chỉ","tính từ"),("đọc sách","động từ")][i // 6 % 6]
            return (f"Từ/cụm từ '{word}' (trong câu nói về {name} ở {place}) thuộc từ loại nào?",
                    kind, [k for k in ["danh từ","động từ","tính từ","số từ"] if k != kind],
                    f"'{word}' là {kind}.", None)
        if v == 3:
            return (f"Cặp câu sau liên kết với nhau bằng phép liên kết nào? \"{name} rất yêu {place}. Nơi ấy gắn với tuổi thơ của {name}.\"",
                    "phép thế (nơi ấy thay cho địa điểm đã nêu)",
                    ["phép nối bằng quan hệ từ", "phép lặp nguyên văn cả câu", "không có liên kết"],
                    "'Nơi ấy' thay thế cho địa điểm ở câu trước: phép thế.", None)
        if v == 4:
            return (f"Câu nào sau đây là câu đặc biệt? (Ngữ cảnh: {name} trở về {place} sau nhiều năm)",
                    f"{place.capitalize()}! Bao năm rồi mới trở lại.",
                    [f"{name} trở về quê sau nhiều năm.", f"{name} đứng lặng nhìn cảnh vật.",
                     f"Mọi người chào đón {name} nồng nhiệt."],
                    "Câu đặc biệt không cấu tạo theo mô hình chủ ngữ – vị ngữ, thường dùng để bộc lộ cảm xúc, gọi tên sự vật.", None)
        return (f"Trong câu \"{name} không chỉ học giỏi mà còn rất khiêm tốn khi sinh hoạt ở {place}\", cặp quan hệ từ 'không chỉ... mà còn' biểu thị quan hệ gì?",
                "quan hệ tăng tiến", ["quan hệ nguyên nhân – kết quả", "quan hệ điều kiện – kết quả",
                                        "quan hệ tương phản"],
                "'Không chỉ... mà còn' nhấn mạnh ý sau cao hơn ý trước: quan hệ tăng tiến.", None)
    if topic == "nghi-luan-xa-hoi":
        if v in (0, 1):
            return (f"Viết đoạn văn nghị luận (khoảng 200 chữ) trình bày suy nghĩ của em về vấn đề: {theme} trong đời sống của học sinh hiện nay.",
                    f"Đáp án mẫu (dàn ý): Mở đoạn giới thiệu vấn đề {theme}. Thân đoạn: giải thích khái niệm; "
                    "phân tích biểu hiện và ý nghĩa (hoặc nguyên nhân – hậu quả); dẫn chứng thực tế tiêu biểu; "
                    "phản biện biểu hiện trái ngược. Kết đoạn khẳng định nhận thức và nêu hành động của bản thân.",
                    [], "Đoạn văn cần đủ giải thích – phân tích – dẫn chứng – bài học, dung lượng khoảng 200 chữ.", "essay")
        if v == 2:
            return (f"Khi viết bài nghị luận xã hội về '{theme}', phần nào nên đặt ngay sau mở bài?",
                    "Giải thích khái niệm/vấn đề cần bàn luận",
                    ["Kể một câu chuyện dài không liên quan", "Kết luận và lời chào người đọc",
                     "Liệt kê mọi dẫn chứng có thể nghĩ ra"],
                    "Sau mở bài cần giải thích để xác định rõ vấn đề trước khi phân tích.", None)
        if v == 3:
            return (f"Dẫn chứng nào phù hợp nhất cho bài nghị luận về '{theme}'?",
                    "Một tấm gương/người việc thật, tiêu biểu, được nêu ngắn gọn kèm nhận xét",
                    ["Một nhân vật hư cấu không rõ nguồn", "Số liệu bịa cho ấn tượng",
                     "Câu chuyện dài chiếm nửa bài viết"],
                    "Dẫn chứng nghị luận xã hội phải xác thực, tiêu biểu và có phân tích đi kèm.", None)
        if v == 4:
            return (f"Luận điểm nào sau đây phù hợp để phản biện trong bài viết về '{theme}'?",
                    "Chỉ ra biểu hiện trái ngược và hậu quả của nó để khẳng định mặt đúng",
                    ["Phủ định hoàn toàn vấn đề đã nêu ở mở bài", "Chuyển sang bàn một vấn đề khác",
                     "Lặp lại nguyên văn mở bài"],
                    "Phản biện giúp bài viết toàn diện: nêu mặt trái để làm rõ mặt đúng.", None)
        return (f"Câu chủ đề nào mở đoạn tốt nhất cho đoạn văn bàn về ý nghĩa của '{theme}'?",
                f"{theme.capitalize()} có ý nghĩa quan trọng đối với mỗi học sinh.",
                [f"Hôm qua em đi qua {place}.", "Có rất nhiều điều để nói trong cuộc sống.",
                 f"{name} là bạn cùng lớp của em."],
                "Câu chủ đề phải nêu trực tiếp ý chính của đoạn.", None)
    if topic == "nghi-luan-van-hoc":
        title, author, genre, content = WORKS[(i * 5) % len(WORKS)]
        if v in (0, 1):
            aspect = ["nhân vật hoặc hình ảnh trung tâm","chủ đề tư tưởng","nghệ thuật ngôn ngữ",
                      "giọng điệu và cảm xúc","kết cấu và điểm nhìn trần thuật","ý nghĩa nhân văn"][(i // 6) % 6]
            form = ["đoạn văn khoảng 200 chữ","bài văn ngắn","đoạn văn 10–12 câu"][i // 18]
            return (f"Viết {form} phân tích khía cạnh {aspect} trong tác phẩm \"{title}\" của {author}, làm rõ giá trị nội dung và nghệ thuật.",
                    f"Đáp án mẫu (dàn ý): Mở bài giới thiệu tác phẩm \"{title}\" ({author}, {genre}) và khía cạnh phân tích. "
                    f"Thân bài: nêu hoàn cảnh/nội dung liên quan ({content}); phân tích chi tiết tiêu biểu kèm trích dẫn ngắn; "
                    "nhận xét nghệ thuật (hình ảnh, ngôn ngữ, giọng điệu, kết cấu) và ý nghĩa tư tưởng. "
                    "Kết bài khẳng định giá trị tác phẩm và cảm nhận của bản thân. Lưu ý đối chiếu tác phẩm với bộ sách đang học.",
                    [], "Phân tích phải bám chi tiết/trích dẫn, tránh tóm tắt thay phân tích.", "essay")
        if v == 2:
            return (f"Khi phân tích nhân vật trong một truyện ngắn (ví dụ nhân vật gắn với chủ đề {theme}), yếu tố nào cần làm rõ nhất?",
                    "Hành động, lời nói, tâm lí của nhân vật và ý nghĩa của hình tượng",
                    ["Tiểu sử đầy đủ của tác giả", "Số trang của tác phẩm", "Tên nhà xuất bản"],
                    "Phân tích nhân vật dựa trên hành động, lời nói, tâm lí để rút ra phẩm chất và ý nghĩa.", None)
        if v == 3:
            return (f"Nhận xét nào sau đây là nhận xét có căn cứ khi phân tích một bài thơ về {theme}?",
                    "Nhận xét gắn với hình ảnh, từ ngữ cụ thể được trích dẫn từ bài thơ",
                    ["Bài thơ rất hay vì ai cũng khen hay", "Tác giả chắc chắn viết bài thơ trong một đêm",
                     "Bài thơ dài nên chắc chắn sâu sắc"],
                    "Nhận xét văn học cần căn cứ là chi tiết, hình ảnh trong tác phẩm.", None)
        if v == 4:
            return (f"Trong bài nghị luận văn học về \"{title}\" (liên hệ ý nghĩa với vấn đề {theme}), trích dẫn nên được sử dụng thế nào?",
                    "Trích ngắn gọn chi tiết tiêu biểu và phân tích ngay sau trích dẫn",
                    ["Chép lại toàn bộ tác phẩm", "Trích dẫn mà không cần nhận xét",
                     "Không bao giờ được trích dẫn"],
                    "Trích dẫn là dẫn chứng; giá trị nằm ở phần phân tích đi kèm.", None)
        return (f"Dàn ý nào hợp lí nhất cho bài phân tích một hình ảnh thơ tiêu biểu (chủ đề {theme})?",
                "Giới thiệu bài thơ/hình ảnh → phân tích nghệ thuật và ý nghĩa → đánh giá, cảm nhận",
                ["Kể lại toàn bộ đời tác giả → kết luận", "Chỉ nêu cảm xúc cá nhân từ đầu đến cuối",
                 "Tóm tắt mọi bài thơ cùng tác giả"],
                "Dàn ý nghị luận văn học đi từ giới thiệu đến phân tích rồi đánh giá.", None)
    if topic == "tac-pham-lop-9":
        wi = (i // 3) % len(WORKS)
        title, author, genre, content = WORKS[wi]
        others = [WORKS[(wi + k) % len(WORKS)] for k in (3, 6, 11)]
        if v == 0:
            return (f"Tác phẩm \"{title}\" là sáng tác của tác giả nào? (Đối chiếu với bộ sách em đang học)",
                    author, [o[1] for o in others], f"\"{title}\" là tác phẩm của {author}.", None)
        if v == 1:
            return (f"Tác phẩm \"{title}\" của {author} thuộc thể loại/nhóm nào?",
                    genre, [o[2] for o in others if o[2] != genre] +
                           [g for g in ["thơ","truyện ngắn","truyện thơ Nôm","kịch nói hiện đại","tùy bút"] if g != genre],
                    f"\"{title}\" thuộc thể loại {genre}.", None)
        if v == 2:
            return (f"Nội dung/chủ đề tiêu biểu của tác phẩm \"{title}\" ({author}) là:",
                    content, [o[3] for o in others],
                    f"\"{title}\" nổi bật với {content}.", None)
        if v == 3:
            return (f"Tác giả {author} gắn liền với tác phẩm nào sau đây?",
                    title, [o[0] for o in others], f"{author} là tác giả của \"{title}\".", None)
        if v == 4:
            return (f"Khi ôn tác phẩm \"{title}\" cho kì thi vào lớp 10, cách học hiệu quả nhất là:",
                    "Nắm tác giả, thể loại, nội dung, nhân vật/hình ảnh tiêu biểu và nghệ thuật, đối chiếu bộ sách đang học",
                    ["Chỉ học thuộc lòng một bài văn mẫu", "Chỉ nhớ tên tác phẩm",
                     "Bỏ qua vì mọi bộ sách đều giống nhau"],
                    "Chương trình mới có thể khác nhau giữa các bộ sách nên cần đối chiếu sách của trường.", None)
        return (f"Viết đoạn văn (8–10 câu) nêu cảm nhận của em về tác phẩm \"{title}\" của {author}, có nhắc tới một chi tiết/hình ảnh tiêu biểu.",
                f"Đáp án mẫu (dàn ý): Giới thiệu tác phẩm \"{title}\" ({author}, {genre}); nêu ấn tượng chung; "
                f"phân tích một chi tiết/hình ảnh tiêu biểu liên quan tới {content}; "
                "nêu ý nghĩa, bài học và cảm xúc của bản thân. Đối chiếu nội dung với bộ sách đang học.",
                [], "Đoạn cảm nhận cần chi tiết cụ thể làm căn cứ, tránh nhận xét chung chung.", "essay")
    # mo-ket-bai-tieu-chi-cham
    if v == 0:
        return (f"Mở bài nào sau đây là mở bài trực tiếp cho đề nghị luận về '{theme}'?",
                f"{theme.capitalize()} là một phẩm chất cần thiết đối với học sinh trong xã hội hiện nay.",
                [f"Hôm qua, em cùng {name} đi qua {place} và nhớ lại nhiều chuyện cũ.",
                 "Trong cuộc sống có muôn vàn điều đáng suy ngẫm.",
                 "Từ xưa đến nay, con người luôn đặt ra nhiều câu hỏi."],
                "Mở bài trực tiếp giới thiệu thẳng vấn đề cần bàn luận.", None)
    if v == 1:
        return (f"Kết bài của bài nghị luận về '{theme}' không nên làm điều gì?",
                "Đưa thêm một luận điểm hoàn toàn mới chưa được phân tích",
                ["Khẳng định lại vấn đề đã bàn", "Nêu bài học và hướng hành động của bản thân",
                 "Bày tỏ cảm nghĩ chân thành"],
                "Kết bài chỉ khẳng định và mở rộng cảm nghĩ, không thêm ý mới.", None)
    if v == 2:
        return (f"Tiêu chí nào thường được dùng khi chấm bài văn nghị luận về '{theme}'?",
                "Đúng vấn đề, bố cục rõ, lí lẽ và dẫn chứng thuyết phục, diễn đạt mạch lạc",
                ["Bài viết càng dài càng điểm cao bất kể nội dung", "Chỉ cần chữ đẹp",
                 "Chỉ cần nhiều dẫn chứng, không cần luận điểm"],
                "Chấm bài văn dựa trên nội dung, bố cục, lập luận và diễn đạt.", None)
    if v == 3:
        return (f"Trước khi viết bài về '{theme}', việc đầu tiên học sinh nên làm là:",
                "Đọc kĩ đề, xác định vấn đề, yêu cầu hình thức và lập dàn ý",
                ["Viết ngay mở bài thật dài", "Chép lại một bài văn mẫu đã thuộc",
                 "Đếm số dòng cần viết rồi viết cho đủ"],
                "Xác định đúng yêu cầu đề và lập dàn ý giúp bài viết không lạc đề.", None)
    if v == 4:
        return (f"Đoạn văn nghị luận về '{theme}' được coi là mạch lạc khi:",
                "Các câu cùng hướng về câu chủ đề, liên kết chặt chẽ, không lan man",
                ["Mỗi câu nói về một vấn đề khác nhau", "Câu càng dài càng tốt",
                 "Không cần câu chủ đề"],
                "Đoạn văn cần tính thống nhất quanh câu chủ đề và liên kết giữa các câu.", None)
    return (f"Viết mở bài và kết bài cho đề văn nghị luận xã hội về vấn đề: {theme}.",
            f"Đáp án mẫu: Mở bài trực tiếp: \"{theme.capitalize()} là vấn đề gần gũi và có ý nghĩa thiết thực "
            "đối với học sinh hôm nay.\" (có thể mở gián tiếp bằng một hiện tượng đời sống rồi dẫn vào vấn đề). "
            "Kết bài: khẳng định lại tầm quan trọng của vấn đề, nêu nhận thức và hành động cụ thể của bản thân, "
            "không đưa thêm luận điểm mới.",
            [], "Mở bài giới thiệu đúng vấn đề; kết bài khẳng định và rút bài học.", "essay")

VAN_TOPICS = ["doc-hieu","tieng-viet","nghi-luan-xa-hoi","nghi-luan-van-hoc",
              "tac-pham-lop-9","mo-ket-bai-tieu-chi-cham"]

def gen_van():
    for topic in VAN_TOPICS:
        for i in range(54):
            q, correct, distractors, expl, essay = gen_van_topic(topic, i)
            level = LEVELS[i % 4]
            if essay:
                add("van", topic, level, "tu-luan", q, correct, [], expl)
            elif i % 9 == 4:
                add("van", topic, level, "dien-dap-an",
                    q + " Điền đáp án ngắn gọn vào chỗ trống: ______", correct, [], expl)
            else:
                add("van", topic, level, "trac-nghiem", q, correct, distractors, expl)

# ---------------------------------------------------------------- main
def validate(topics, questions):
    topic_ids = {t["id"] for t in topics}
    assert len(topic_ids) == len(topics), "Trùng id chuyên đề"
    seen_q, seen_id = set(), set()
    for item in questions:
        for field in ("id","subject","topic","level","type","question","options","answer","explanation"):
            assert field in item and item[field] not in ("", None), f"Thiếu trường {field}: {item.get('id')}"
        assert item["id"] not in seen_id; seen_id.add(item["id"])
        assert item["topic"] in topic_ids, item
        assert item["level"] in LEVELS, item
        assert item["question"] not in seen_q, f"Trùng câu hỏi: {item['question']}"
        seen_q.add(item["question"])
        if item["type"] == "trac-nghiem":
            assert len(item["options"]) == 4 and len(set(item["options"])) == 4, item
            assert item["answer"] in "ABCD", item
        else:
            assert item["options"] == [] and item["answer"], item
    return True

def main():
    gen_math(); gen_van(); gen_english()
    validate(TOPICS, QUESTIONS)
    (OUT / "topics.json").write_text(json.dumps(TOPICS, ensure_ascii=False, indent=2), encoding="utf-8")
    (OUT / "questions.json").write_text(json.dumps(QUESTIONS, ensure_ascii=False, indent=2), encoding="utf-8")
    by_subject = Counter(q["subject"] for q in QUESTIONS)
    by_topic = Counter((q["subject"], q["topic"]) for q in QUESTIONS)
    by_level = Counter((q["subject"], q["level"]) for q in QUESTIONS)
    by_type = Counter((q["subject"], q["type"]) for q in QUESTIONS)
    names = {"toan": "Toán", "van": "Ngữ văn", "anh": "Tiếng Anh"}
    topic_name = {t["id"]: t["name"] for t in TOPICS}
    lines = ["# Ngân hàng câu hỏi + kiến thức — QuangDev Ôn Thi 10 v0.1", "",
             "Dữ liệu gốc, tự biên soạn bằng script tham số hoá (`generate_questions.py`, seed cố định "
             f"{SEED}); không sao chép nguyên văn đề thi/tài liệu có bản quyền. Chạy lại script để tái tạo "
             "`topics.json`, `questions.json` và file README này.", "",
             f"Tổng số câu hỏi: **{len(QUESTIONS)}**; tổng số chuyên đề: **{len(TOPICS)}**.", ""]
    for subj in ("toan", "van", "anh"):
        lines += [f"## {names[subj]} — {by_subject[subj]} câu", "",
                  "| Chuyên đề | Số câu |", "|---|---:|"]
        for t in TOPICS:
            if t["subject"] == subj:
                lines.append(f"| {t['name']} (`{t['id']}`) | {by_topic[(subj, t['id'])]} |")
        lines += ["", "Theo mức độ: " + ", ".join(f"{lv} = {by_level[(subj, lv)]}" for lv in LEVELS) + ".",
                  "Theo dạng câu: " + ", ".join(f"{tp} = {by_type[(subj, tp)]}"
                  for tp in ("trac-nghiem", "tu-luan", "dien-dap-an")) + ".", ""]
    lines += ["## Ghi chú", "",
              "- Ngữ văn: danh mục tác phẩm lớp 9 theo chương trình mới có thể khác nhau giữa các bộ sách; "
              "cần đối chiếu bộ sách trường đang học (đã ghi trong chuyên đề `tac-pham-lop-9`).",
              "- Câu tự luận có đáp án mẫu dạng dàn ý/đáp án kèm lời giải trong trường `answer`.",
              "- Đáp án trắc nghiệm là chữ cái A–D; câu điền đáp án chứa đáp án đúng dạng text.", ""]
    (OUT / "README.md").write_text("\n".join(lines), encoding="utf-8")
    print(f"topics={len(TOPICS)} questions={len(QUESTIONS)} by_subject={dict(by_subject)}")

if __name__ == "__main__":
    main()

package main

// Test v0.9 tính năng 6/8/9: giám sát phòng thi (đếm vi phạm, cảnh báo,
// tự nộp + đánh dấu, nhật ký, xếp hạng lớp), báo cáo nâng cao (theo môn/
// chuyên đề/xu hướng/cảnh báo, text/HTML, gửi Telegram/email/Zalo không
// lộ bí mật), nhập đề CSV/text/docx/xlsx/pdf (mẫu tạo ngay trong test),
// xem trước + lỗi từng câu, lưu ngân hàng, trộn đề theo seed, in phiếu
// đề/đáp án riêng.

import (
	"archive/zip"
	"bytes"
	"compress/zlib"
	"encoding/json"
	"fmt"
	"html"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const v09TestAdminToken = "v09-test-admin-token"

func v09TeacherServer(t *testing.T) (*App, *httptest.Server) {
	t.Helper()
	a, err := loadApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a.tokens[v09TestAdminToken] = time.Now().Add(time.Hour)
	mux := http.NewServeMux()
	a.registerV09Teacher(mux)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return a, srv
}

func v09MustPost(t *testing.T, url, token string, body any) map[string]any {
	t.Helper()
	code, raw := postTok(t, url, token, body)
	if code != 200 {
		t.Fatalf("POST %s = %d: %s", url, code, raw)
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func v09MustGet(t *testing.T, url, token string) (map[string]any, []byte) {
	t.Helper()
	code, raw := getTok(t, url, token)
	if code != 200 {
		t.Fatalf("GET %s = %d: %s", url, code, raw)
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	return out, raw
}

// Phòng thi dựng tay (đang thi) để test giám sát mà không cần routes cũ.
func v09MakeRoom(t *testing.T, a *App) (*ExamRoom, *RoomParticipant, *RoomParticipant) {
	t.Helper()
	var eqs []ExamQuestion
	for _, q := range a.allQuestions() {
		if q.Subject == "toan" && q.Type == "trac-nghiem" && len(q.Options) == 4 {
			eqs = append(eqs, ExamQuestion{q, 2})
			if len(eqs) == 5 {
				break
			}
		}
	}
	if len(eqs) < 5 {
		t.Fatal("ngân hàng không đủ câu trắc nghiệm Toán để dựng phòng")
	}
	now := time.Now()
	an := &RoomParticipant{ID: "hs-an", Name: "An", Class: "9A1", Token: "tok-an", JoinedAt: now}
	binh := &RoomParticipant{ID: "hs-binh", Name: "Bình", Class: "9A1", Token: "tok-binh", JoinedAt: now}
	rm := &ExamRoom{Code: "ABC123", HostToken: "host-1", Title: "Kiểm tra Toán",
		Subject: "toan", Minutes: 15, MaxPeople: 40, Questions: eqs,
		Status: "dang-thi", CreatedAt: now, StartedAt: now,
		Deadline: now.Add(15 * time.Minute), People: []*RoomParticipant{an, binh}}
	a.rooms = map[string]*ExamRoom{rm.Code: rm}
	return rm, an, binh
}

func TestV09TeacherProctorViolationAutoSubmit(t *testing.T) {
	a, srv := v09TeacherServer(t)
	rm, an, _ := v09MakeRoom(t, a)

	// Chưa đăng nhập quản trị thì không đặt ngưỡng được; ngưỡng sai bị chặn.
	if code, _ := postTok(t, srv.URL+"/api/v09/proctor/config", "",
		map[string]any{"code": rm.Code, "warn_at": 2, "auto_submit_at": 4}); code != 401 {
		t.Fatalf("đặt ngưỡng không quản trị phải 401, được %d", code)
	}
	if code, raw := postTok(t, srv.URL+"/api/v09/proctor/config", v09TestAdminToken,
		map[string]any{"code": rm.Code, "warn_at": 4, "auto_submit_at": 4}); code != 400 {
		t.Fatalf("ngưỡng tự nộp <= cảnh báo phải 400, được %d %s", code, raw)
	}
	cfg := v09MustPost(t, srv.URL+"/api/v09/proctor/config", v09TestAdminToken,
		map[string]any{"code": rm.Code, "warn_at": 2, "auto_submit_at": 4})
	if !strings.Contains(fmt.Sprint(cfg["limitations"]), "Không khóa được hệ điều hành") {
		t.Fatalf("phải ghi rõ giới hạn chống gian lận: %v", cfg["limitations"])
	}

	event := func(typ string, answers []map[string]any) map[string]any {
		body := map[string]any{"code": rm.Code, "participant_id": an.ID,
			"token": an.Token, "type": typ}
		if answers != nil {
			body["answers"] = answers
		}
		return v09MustPost(t, srv.URL+"/api/v09/proctor/event", "", body)
	}
	// Token sai / loại sự kiện lạ bị chặn.
	if code, _ := postTok(t, srv.URL+"/api/v09/proctor/event", "", map[string]any{
		"code": rm.Code, "participant_id": an.ID, "token": "sai", "type": "copy"}); code != 401 {
		t.Fatalf("sự kiện token sai phải 401, được %d", code)
	}
	if code, _ := postTok(t, srv.URL+"/api/v09/proctor/event", "", map[string]any{
		"code": rm.Code, "participant_id": an.ID, "token": an.Token, "type": "hack"}); code != 400 {
		t.Fatalf("loại sự kiện lạ phải 400, được %d", code)
	}

	r := event("tab-switch", nil)
	if r["count"].(float64) != 1 || r["warning"] != false {
		t.Fatalf("vi phạm 1 chưa cảnh báo: %v", r)
	}
	// Blur ngay sau chuyển tab là cùng một hành động -> không tính thêm.
	r = event("blur", nil)
	if r["count"].(float64) != 1 || r["deduped"] != true {
		t.Fatalf("blur trùng nhóm focus phải dedupe: %v", r)
	}
	r = event("copy", nil)
	if r["count"].(float64) != 2 || r["warning"] != true || r["action"] != "canh-bao" {
		t.Fatalf("đạt ngưỡng cảnh báo: %v", r)
	}
	r = event("paste", nil)
	if r["count"].(float64) != 3 || r["auto_submitted"] != false {
		t.Fatalf("vi phạm 3 chưa tự nộp: %v", r)
	}
	// Lần 4 vượt ngưỡng: tự nộp kèm đáp án đã làm + đánh dấu.
	answers := []map[string]any{}
	for _, eq := range rm.Questions {
		answers = append(answers, map[string]any{
			"question_id": eq.Question.ID, "given": ownAnswer(eq.Question)})
	}
	r = event("context-menu", answers)
	if r["count"].(float64) != 4 || r["auto_submitted"] != true ||
		r["flagged"] != true || r["submitted"] != true || r["action"] != "tu-nop" {
		t.Fatalf("vượt ngưỡng phải tự nộp + đánh dấu: %v", r)
	}
	if !an.Submitted || an.Score10 < 9 {
		t.Fatalf("bài tự nộp phải được chấm phần đã làm: submitted=%v score=%v", an.Submitted, an.Score10)
	}
	// Sự kiện sau khi nộp chỉ ghi nhật ký, không tăng đếm.
	r = event("copy", nil)
	if r["count"].(float64) != 4 || r["action"] != "sau-khi-nop" {
		t.Fatalf("sự kiện sau nộp không tính thêm: %v", r)
	}

	// Học sinh tự xem trạng thái; giáo viên xem nhật ký + xếp hạng lớp.
	st, _ := v09MustGet(t, srv.URL+"/api/v09/proctor/status?code="+rm.Code+
		"&participant_id="+an.ID+"&token="+an.Token, "")
	if st["count"].(float64) != 4 || st["auto_submitted"] != true {
		t.Fatalf("status của học sinh sai: %v", st)
	}
	logOut, _ := v09MustGet(t, srv.URL+"/api/v09/proctor/log?code="+rm.Code, v09TestAdminToken)
	summary := logOut["summary"].([]any)
	first := summary[0].(map[string]any)
	if first["name"] != "An" || first["count"].(float64) != 4 || first["flagged"] != true {
		t.Fatalf("tổng hợp vi phạm sai: %v", first)
	}
	if len(logOut["log"].([]any)) < 5 {
		t.Fatalf("nhật ký vi phạm thiếu: %v", logOut["log"])
	}
	rank, _ := v09MustGet(t, srv.URL+"/api/v09/proctor/ranking?code="+rm.Code, v09TestAdminToken)
	ranking := rank["ranking"].([]any)
	top := ranking[0].(map[string]any)
	if top["name"] != "An" || top["violations"].(float64) != 4 ||
		top["auto_submitted"] != true || top["rank_in_class"].(float64) != 1 {
		t.Fatalf("xếp hạng lớp kèm vi phạm sai: %v", top)
	}
	if rank["by_class"].(map[string]any)["9A1"] == nil {
		t.Fatalf("thiếu xếp hạng theo lớp: %v", rank["by_class"])
	}
}

func TestV09TeacherReportWarningsFormatsAndSend(t *testing.T) {
	a, srv := v09TeacherServer(t)
	now := time.Now()
	topicID := ""
	for _, tp := range a.topics {
		if tp.Subject == "toan" {
			topicID = tp.ID
			break
		}
	}
	mkAttempt := func(id, studentID string, daysAgo int, score float64, correct bool) Attempt {
		var recs []AnswerRec
		for i := 0; i < 5; i++ {
			pts := 0.0
			if correct {
				pts = 1
			}
			recs = append(recs, AnswerRec{QuestionID: fmt.Sprintf("q%d", i),
				Subject: "toan", Topic: topicID, Level: "thong-hieu",
				Type: "trac-nghiem", Correct: correct, Points: pts, MaxPoints: 1})
		}
		fin := now.AddDate(0, 0, -daysAgo)
		return Attempt{ID: id, StudentID: studentID, Kind: "luyen", Subject: "toan",
			StartedAt: fin, FinishedAt: fin, DurationSec: 600,
			Score10: score, Correct: map[bool]int{true: 5, false: 0}[correct],
			Total: 5, Answers: recs}
	}
	a.store.Students = []Student{
		{ID: "hs-1", Name: "Minh Anh", DailyGoalMin: 60, CreatedAt: now},
		{ID: "hs-2", Name: "Tuấn", DailyGoalMin: 60, CreatedAt: now},
	}
	// Nửa đầu kỳ điểm 9, nửa sau tụt còn 5 + câu sai hết -> cảnh báo tụt
	// phong độ, môn yếu, chuyên đề yếu. Tuấn chưa học bài nào.
	a.store.Attempts = []Attempt{
		mkAttempt("b1", "hs-1", 25, 9, true), mkAttempt("b2", "hs-1", 24, 9, true),
		mkAttempt("b3", "hs-1", 2, 5, false), mkAttempt("b4", "hs-1", 1, 5, false),
	}
	a.store.Classes = []Classroom{{ID: "lop-1", Name: "9A1", Code: "LOP-TEST",
		Members: []ClassMember{{ID: "tv-1", StudentID: "hs-1", Name: "Minh Anh"},
			{ID: "tv-2", StudentID: "hs-2", Name: "Tuấn"}}, CreatedAt: now}}

	out, raw := v09MustGet(t, srv.URL+"/api/v09/report/student?student_id=hs-1&days=30", v09TestAdminToken)
	rep := out["report"].(map[string]any)
	if rep["trend_label"] != "giam" || rep["attempts"].(float64) != 4 {
		t.Fatalf("xu hướng/số bài sai: %v", rep)
	}
	for _, code := range []string{"tut-phong-do", "mon-yeu", "diem-yeu"} {
		if !strings.Contains(string(raw), code) {
			t.Fatalf("thiếu cảnh báo %s: %s", code, raw)
		}
	}
	if len(rep["by_subject"].([]any)) != 3 || len(rep["trend"].([]any)) == 0 {
		t.Fatalf("thiếu điểm theo môn/xu hướng tuần: %v", rep)
	}
	// Xuất text + HTML.
	code, raw := getTok(t, srv.URL+"/api/v09/report/student?student_id=hs-1&format=text", v09TestAdminToken)
	if code != 200 || !strings.Contains(string(raw), "Báo cáo học tập") ||
		!strings.Contains(string(raw), "Cảnh báo") {
		t.Fatalf("xuất text sai: %d %s", code, raw)
	}
	code, raw = getTok(t, srv.URL+"/api/v09/report/class?class_id=lop-1&format=html", v09TestAdminToken)
	if code != 200 || !strings.Contains(string(raw), "<table") ||
		!strings.Contains(string(raw), "Minh Anh") {
		t.Fatalf("xuất HTML lớp sai: %d %s", code, raw)
	}
	// Báo cáo lớp JSON: xếp hạng + cảnh báo mức cao (Tuấn chưa học).
	out, raw = v09MustGet(t, srv.URL+"/api/v09/report/class?class_id=lop-1&days=30", v09TestAdminToken)
	crep := out["report"].(map[string]any)
	ranking := crep["ranking"].([]any)
	if ranking[0].(map[string]any)["student_name"] != "Minh Anh" {
		t.Fatalf("xếp hạng lớp sai: %v", ranking)
	}
	if !strings.Contains(string(raw), "chua-hoc") {
		t.Fatalf("thiếu cảnh báo chưa học: %s", raw)
	}
	// Không quản trị -> 401.
	if code, _ := getTok(t, srv.URL+"/api/v09/report/student?student_id=hs-1", ""); code != 401 {
		t.Fatalf("báo cáo không quản trị phải 401, được %d", code)
	}

	// Gửi Zalo: chỉ link chia sẻ thủ công, không tự gửi.
	sent := v09MustPost(t, srv.URL+"/api/v09/report/send", v09TestAdminToken,
		map[string]any{"student_id": "hs-1", "channel": "zalo", "days": 30})
	zalo := sent["results"].([]any)[0].(map[string]any)
	if zalo["sent"] != false || !strings.Contains(zalo["share_url"].(string), "zalo.me") ||
		zalo["share_text"] == "" {
		t.Fatalf("Zalo phải là chia sẻ thủ công: %v", zalo)
	}
	// Telegram chưa bật -> báo rõ, không gửi.
	sent = v09MustPost(t, srv.URL+"/api/v09/report/send", v09TestAdminToken,
		map[string]any{"student_id": "hs-1", "channel": "telegram"})
	tg := sent["results"].([]any)[0].(map[string]any)
	if tg["sent"] != false || !strings.Contains(tg["message"].(string), "chưa bật") {
		t.Fatalf("Telegram chưa bật phải báo rõ: %v", tg)
	}
	// Telegram đã cấu hình nhưng máy chủ từ chối: lỗi không được lộ token.
	fakeTG := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(401)
		fmt.Fprint(w, `{"ok":false,"description":"Unauthorized"}`)
	}))
	defer fakeTG.Close()
	oldBase := telegramBaseURL
	telegramBaseURL = fakeTG.URL
	defer func() { telegramBaseURL = oldBase }()
	enc, err := encryptSecret("SECRET-TOKEN-123")
	if err != nil {
		t.Fatal(err)
	}
	a.mu.Lock()
	a.store.ParentReport.TelegramEnabled = true
	a.store.ParentReport.TelegramChatID = "12345"
	a.store.ParentReport.TelegramTokenEnc = enc
	a.mu.Unlock()
	code, raw = postTok(t, srv.URL+"/api/v09/report/send", v09TestAdminToken,
		map[string]any{"student_id": "hs-1", "channel": "telegram"})
	if code != 200 {
		t.Fatalf("gửi Telegram lỗi máy chủ vẫn trả kết quả từng kênh: %d %s", code, raw)
	}
	if strings.Contains(string(raw), "SECRET-TOKEN-123") {
		t.Fatalf("lộ bot token trong response: %s", raw)
	}
	var sendOut map[string]any
	json.Unmarshal(raw, &sendOut)
	tg = sendOut["results"].([]any)[0].(map[string]any)
	if tg["ok"] != false || !strings.Contains(tg["message"].(string), "Telegram từ chối") {
		t.Fatalf("kết quả gửi Telegram sai: %v", tg)
	}
	// Nhật ký gửi cũng không chứa token.
	a.mu.Lock()
	for _, e := range a.store.ReportLog {
		if strings.Contains(e.Message, "SECRET-TOKEN-123") {
			t.Fatal("lộ bot token trong nhật ký gửi")
		}
	}
	a.mu.Unlock()
}

const v09SampleExamText = `Môn: Toán
Chuyên đề: Căn bậc hai
Câu 1. Căn bậc hai của 16 là?
A. 2
B. 4
C. 8
D. 16
Đáp án: B
Giải thích: 4^2 = 16.
Câu 2. 2 + 3 bằng mấy? A. 4 B. 5 C. 6 D. 7
3) Số nào là số nguyên tố?
A. 9
B. 15
C. 7
D. 21
Câu 4. Câu này chỉ có một lựa chọn?
A. Chỉ một
Đáp án: A
Câu 5. Đáp án nằm ngoài lựa chọn?
A. Một
B. Hai
Đáp án: D
ĐÁP ÁN
3. C
`

func TestV09TeacherParseTextAndCSV(t *testing.T) {
	qs := v09ParseExamText(v09SampleExamText, v09ImportDefaults{})
	if len(qs) != 5 {
		t.Fatalf("phải tách 5 câu, được %d: %+v", len(qs), qs)
	}
	if qs[0].Answer != "B" || qs[0].Subject != "toan" || qs[0].Topic != "Căn bậc hai" ||
		len(qs[0].Options) != 4 || !strings.Contains(qs[0].Explanation, "4^2") {
		t.Fatalf("câu 1 sai: %+v", qs[0])
	}
	if len(qs[1].Options) != 4 || qs[1].Options[1] != "B. 5" {
		t.Fatalf("lựa chọn cùng dòng không tách được: %+v", qs[1])
	}
	if qs[2].Answer != "C" {
		t.Fatalf("bảng đáp án cuối đề không áp cho câu 3: %+v", qs[2])
	}
	if qs[3].valid() {
		t.Fatalf("câu 1 lựa chọn phải báo lỗi: %+v", qs[3])
	}
	if qs[4].valid() || len(qs[4].Errors) == 0 {
		t.Fatalf("đáp án ngoài lựa chọn phải báo lỗi từng câu: %+v", qs[4])
	}

	csvText := "Câu hỏi;A;B;C;D;Đáp án;Giải thích;Môn;Mức độ\n" +
		"1+1 bằng mấy?;1;2;3;4;B;Một cộng một;Toán;Nhận biết\n" +
		"Thủ đô Việt Nam?;Huế;Hà Nội;Đà Nẵng;Cần Thơ;Hà Nội;;Địa lý;Thông hiểu\n" +
		"Câu thiếu lựa chọn?;;;;;A;;Toán;\n"
	qs, err := v09ParseCSVText(csvText, v09ImportDefaults{})
	if err != nil {
		t.Fatal(err)
	}
	if len(qs) != 3 || qs[0].Answer != "B" || qs[0].Level != "nhan-biet" {
		t.Fatalf("CSV dấu ; + tiêu đề VN sai: %+v", qs)
	}
	if qs[1].Answer != "B" {
		t.Fatalf("đáp án ghi bằng nội dung phải đổi thành chữ cái: %+v", qs[1])
	}
	// CSV không tiêu đề theo thứ tự cột mặc định.
	qs, err = v09ParseCSVText("2+2 bằng mấy?,3,4,5,6,B,Vì 2+2=4\n", v09ImportDefaults{Subject: "toan"})
	if err != nil || len(qs) != 1 || qs[0].Answer != "B" || len(qs[0].Options) != 4 {
		t.Fatalf("CSV không tiêu đề sai: %v %+v", err, qs)
	}
}

func v09MakeDocx(t *testing.T, lines []string) []byte {
	t.Helper()
	var body strings.Builder
	body.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` +
		`<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>`)
	for _, ln := range lines {
		body.WriteString("<w:p><w:r><w:t>" + html.EscapeString(ln) + "</w:t></w:r></w:p>")
	}
	body.WriteString("</w:body></w:document>")
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("word/document.xml")
	w.Write([]byte(body.String()))
	zw.Close()
	return buf.Bytes()
}

func v09MakeXLSXShared(t *testing.T, rows [][]string) []byte {
	t.Helper()
	sharedIdx := map[string]int{}
	var shared []string
	for _, row := range rows {
		for _, c := range row {
			if _, ok := sharedIdx[c]; !ok {
				sharedIdx[c] = len(shared)
				shared = append(shared, c)
			}
		}
	}
	var ss strings.Builder
	ss.WriteString(`<?xml version="1.0"?><sst xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">`)
	for _, s := range shared {
		ss.WriteString("<si><t>" + html.EscapeString(s) + "</t></si>")
	}
	ss.WriteString("</sst>")
	var sheet strings.Builder
	sheet.WriteString(`<?xml version="1.0"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>`)
	for ri, row := range rows {
		fmt.Fprintf(&sheet, `<row r="%d">`, ri+1)
		for ci, c := range row {
			fmt.Fprintf(&sheet, `<c r="%s%d" t="s"><v>%d</v></c>`, colName(ci), ri+1, sharedIdx[c])
		}
		sheet.WriteString("</row>")
	}
	sheet.WriteString("</sheetData></worksheet>")
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, content := range map[string]string{
		"xl/sharedStrings.xml": ss.String(), "xl/worksheets/sheet1.xml": sheet.String(),
	} {
		w, _ := zw.Create(name)
		w.Write([]byte(content))
	}
	zw.Close()
	return buf.Bytes()
}

func v09MakePDF(t *testing.T, lines []string, compress bool) []byte {
	t.Helper()
	var content strings.Builder
	content.WriteString("BT /F1 12 Tf 50 800 Td\n")
	for i, ln := range lines {
		esc := strings.NewReplacer(`\`, `\\`, "(", `\(`, ")", `\)`).Replace(ln)
		if i > 0 {
			content.WriteString("0 -20 Td\n")
		}
		fmt.Fprintf(&content, "(%s) Tj\n", esc)
	}
	content.WriteString("ET")
	stream := []byte(content.String())
	filter := ""
	if compress {
		var buf bytes.Buffer
		zw := zlib.NewWriter(&buf)
		zw.Write(stream)
		zw.Close()
		stream = buf.Bytes()
		filter = " /Filter /FlateDecode"
	}
	var pdf bytes.Buffer
	pdf.WriteString("%PDF-1.4\n1 0 obj\n<< /Type /Catalog >>\nendobj\n")
	fmt.Fprintf(&pdf, "2 0 obj\n<< /Length %d%s >>\nstream\n", len(stream), filter)
	pdf.Write(stream)
	pdf.WriteString("\nendstream\nendobj\ntrailer\n<< /Root 1 0 R >>\n%%EOF")
	return pdf.Bytes()
}

func TestV09TeacherParseDocxXlsxPdf(t *testing.T) {
	def := v09ImportDefaults{Subject: "toan"}
	lines := []string{
		"Câu 1. 3 x 3 bằng mấy?", "A. 6", "B. 9", "C. 12", "D. 3", "Đáp án: B",
		"Câu 2. 10 - 4 bằng mấy?", "A. 6", "B. 5", "C. 4", "D. 7", "Đáp án: A",
	}
	qs, format, err := v09ParseImportFile("", "de.docx", v09MakeDocx(t, lines), def)
	if err != nil || format != "docx" || len(qs) != 2 || qs[0].Answer != "B" || qs[1].Answer != "A" {
		t.Fatalf("docx sai: format=%s err=%v qs=%+v", format, err, qs)
	}

	rows := [][]string{
		{"Câu hỏi", "A", "B", "C", "D", "Đáp án", "Môn"},
		{"5 + 5 bằng mấy?", "8", "9", "10", "11", "C", "Toán"},
		{"6 + 6 bằng mấy?", "11", "12", "13", "14", "B", "Toán"},
	}
	qs, format, err = v09ParseImportFile("", "de.xlsx", v09MakeXLSXShared(t, rows), def)
	if err != nil || format != "xlsx" || len(qs) != 2 || qs[0].Answer != "C" {
		t.Fatalf("xlsx sharedStrings sai: format=%s err=%v qs=%+v", format, err, qs)
	}
	// XLSX inlineStr do chính app xuất (scoresXLSX) cũng đọc lại được.
	inline, err := scoresXLSX(rows)
	if err != nil {
		t.Fatal(err)
	}
	qs, _, err = v09ParseImportFile("xlsx", "", inline, def)
	if err != nil || len(qs) != 2 || qs[1].Answer != "B" {
		t.Fatalf("xlsx inlineStr sai: err=%v qs=%+v", err, qs)
	}

	for _, compress := range []bool{true, false} {
		qs, format, err = v09ParseImportFile("", "de.pdf", v09MakePDF(t, lines, compress), def)
		if err != nil || format != "pdf" || len(qs) != 2 || qs[0].Answer != "B" {
			t.Fatalf("pdf compress=%v sai: format=%s err=%v qs=%+v", compress, format, err, qs)
		}
	}
	// File hỏng báo lỗi rõ thay vì trả rỗng.
	if _, _, err := v09ParseImportFile("", "de.docx", []byte("khong phai zip"), def); err == nil {
		t.Fatal("docx hỏng phải báo lỗi")
	}
	if _, _, err := v09ParseImportFile("", "de.pdf", []byte("khong phai pdf"), def); err == nil {
		t.Fatal("pdf hỏng phải báo lỗi")
	}
}

func TestV09TeacherImportMixPrintHTTP(t *testing.T) {
	_, srv := v09TeacherServer(t)
	// Xem trước: không lưu, báo lỗi từng câu.
	preview := v09MustPost(t, srv.URL+"/api/v09/teacher/import", v09TestAdminToken,
		map[string]any{"format": "txt", "filename": "de.txt",
			"content_text": v09SampleExamText, "save": false})
	if preview["preview"] != true || preview["total"].(float64) != 5 ||
		preview["valid"].(float64) != 3 || preview["invalid"].(float64) != 2 {
		t.Fatalf("xem trước nhập đề sai: %v", preview)
	}
	// Lưu: chỉ câu hợp lệ vào ngân hàng; nhập lại thì trùng, không nhân đôi.
	saved := v09MustPost(t, srv.URL+"/api/v09/teacher/import", v09TestAdminToken,
		map[string]any{"format": "txt", "filename": "de.txt",
			"content_text": v09SampleExamText, "save": true})
	if saved["saved"].(float64) != 3 || saved["bank_total"].(float64) != 3 {
		t.Fatalf("lưu ngân hàng sai: %v", saved)
	}
	again := v09MustPost(t, srv.URL+"/api/v09/teacher/import", v09TestAdminToken,
		map[string]any{"format": "txt", "filename": "de.txt",
			"content_text": v09SampleExamText, "save": true})
	if again["saved"].(float64) != 0 || again["duplicates"].(float64) != 3 {
		t.Fatalf("nhập trùng phải bỏ qua: %v", again)
	}
	// Thêm câu qua multipart .docx.
	var form bytes.Buffer
	mw := multipart.NewWriter(&form)
	fw, _ := mw.CreateFormFile("file", "de2.docx")
	fw.Write(v09MakeDocx(t, []string{
		"Câu 1. 7 + 8 bằng mấy?", "A. 14", "B. 15", "C. 16", "D. 17", "Đáp án: B",
		"Câu 2. 9 + 1 bằng mấy?", "A. 9", "B. 10", "C. 11", "D. 12", "Đáp án: B",
	}))
	mw.WriteField("subject", "toan")
	mw.WriteField("save", "true")
	mw.Close()
	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/v09/teacher/import", &form)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("X-Token", v09TestAdminToken)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	var imp map[string]any
	json.NewDecoder(resp.Body).Decode(&imp)
	resp.Body.Close()
	if resp.StatusCode != 200 || imp["saved"].(float64) != 2 || imp["format"] != "docx" {
		t.Fatalf("nhập multipart docx sai: %d %v", resp.StatusCode, imp)
	}

	bank, _ := v09MustGet(t, srv.URL+"/api/v09/teacher/questions?subject=toan", v09TestAdminToken)
	if bank["total"].(float64) != 5 {
		t.Fatalf("ngân hàng giáo viên phải 5 câu: %v", bank)
	}
	// Trộn đề cùng seed hai lần -> cùng thứ tự câu; đáp án remap đúng nội dung.
	mix1 := v09MustPost(t, srv.URL+"/api/v09/teacher/mix", v09TestAdminToken,
		map[string]any{"subject": "toan", "count": 5, "seed": 42, "title": "Đề kiểm tra Toán"})
	mix2 := v09MustPost(t, srv.URL+"/api/v09/teacher/mix", v09TestAdminToken,
		map[string]any{"subject": "toan", "count": 5, "seed": 42, "title": "Đề kiểm tra Toán"})
	ids := func(m map[string]any) string {
		var parts []string
		for _, q := range m["questions"].([]any) {
			parts = append(parts, q.(map[string]any)["id"].(string))
		}
		return strings.Join(parts, ",")
	}
	if ids(mix1) != ids(mix2) {
		t.Fatalf("cùng seed phải cùng đề: %s vs %s", ids(mix1), ids(mix2))
	}
	// Câu hỏi trả về không kèm đáp án; bảng đáp án riêng có đủ.
	if strings.Contains(fmt.Sprint(mix1["questions"]), "answer") {
		t.Fatalf("danh sách câu trộn không được kèm đáp án: %v", mix1["questions"])
	}
	if len(mix1["answer_key"].([]any)) != 5 {
		t.Fatalf("bảng đáp án thiếu: %v", mix1["answer_key"])
	}
	// In phiếu đề không đáp án; in đáp án riêng; không token bị chặn.
	examID := mix1["exam_id"].(string)
	code, raw := getTok(t, srv.URL+"/print/v09/teacher-exam?id="+examID+"&mode=exam", v09TestAdminToken)
	if code != 200 || !strings.Contains(string(raw), "Câu 1.") ||
		strings.Contains(string(raw), "Đáp án —") {
		t.Fatalf("phiếu đề in sai: %d %s", code, raw)
	}
	code, raw = getTok(t, srv.URL+"/print/v09/teacher-exam?id="+examID+"&mode=answers", v09TestAdminToken)
	if code != 200 || !strings.Contains(string(raw), "Đáp án —") {
		t.Fatalf("phiếu đáp án riêng sai: %d %s", code, raw)
	}
	if code, _ := getTok(t, srv.URL+"/print/v09/teacher-exam?id="+examID+"&mode=answers", ""); code != 401 {
		t.Fatalf("in đáp án không quản trị phải 401, được %d", code)
	}
	// Trộn từ ngân hàng trống theo môn không có câu -> lỗi rõ.
	if code, raw := postTok(t, srv.URL+"/api/v09/teacher/mix", v09TestAdminToken,
		map[string]any{"subject": "anh", "count": 5, "seed": 1}); code != 400 ||
		!strings.Contains(string(raw), "Không có câu nào") {
		t.Fatalf("trộn không câu phải 400 rõ: %d %s", code, raw)
	}
}

package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func adminTok(t *testing.T, srv *httptest.Server) string {
	t.Helper()
	resp, err := http.Post(srv.URL+"/api/admin/login", "application/json",
		strings.NewReader(`{"password":"`+defaultAdminPassword+`"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var tok struct{ Token string }
	json.NewDecoder(resp.Body).Decode(&tok)
	if tok.Token == "" {
		t.Fatal("không đăng nhập được quản trị")
	}
	return tok.Token
}

func postTok(t *testing.T, url, token string, body any) (int, []byte) {
	t.Helper()
	raw, _ := json.Marshal(body)
	req, _ := http.NewRequest(http.MethodPost, url, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("X-Token", token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	out, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, out
}

func getTok(t *testing.T, url, token string) (int, []byte) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, url, nil)
	if token != "" {
		req.Header.Set("X-Token", token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	out, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, out
}

// ---- Lộ trình cá nhân hoá ----

func TestRoadmapWeaknessTargetsCountdownWeekPlan(t *testing.T) {
	a := fakeApp(t)
	now := time.Now()
	st := &a.store.Students[0]
	st.ExamDate = now.AddDate(0, 0, 20).Format("2006-01-02")
	st.TargetScores = map[string]float64{"toan": 9, "van": 8, "anh": 8.5}
	// Toán yếu rõ (2/10 đúng), Anh khá (9/10), Văn chưa học.
	mk := func(subj, topic string, correct, total int, daysAgo int) Attempt {
		at := Attempt{ID: randID("bai-"), StudentID: st.ID, Kind: "luyen", Subject: subj,
			FinishedAt: now.AddDate(0, 0, -daysAgo), DurationSec: 1800, Total: total, Correct: correct}
		for i := 0; i < total; i++ {
			ok := i < correct
			pts := 0.0
			if ok {
				pts = 1
			}
			at.Answers = append(at.Answers, AnswerRec{QuestionID: fmt.Sprintf("%s-q%d", topic, i),
				Subject: subj, Topic: topic, Level: "thong-hieu", Correct: ok, Points: pts, MaxPoints: 1})
		}
		at.Score10 = float64(correct) / float64(total) * 10
		return at
	}
	a.store.Attempts = []Attempt{
		mk("toan", "toan-t0", 2, 10, 1),
		mk("anh", "anh-t0", 9, 10, 1),
		mk("toan", "toan-t0", 1, 10, 10),
	}
	a.store.WrongBook[st.ID] = []WrongEntry{
		{QuestionID: "toan-t0-q5", Subject: "toan", Topic: "toan-t0", WrongCount: 2,
			NextReview: now.AddDate(0, 0, -1)}, // quá hạn -> đến hạn hôm nay
		{QuestionID: "toan-t0-q6", Subject: "toan", Topic: "toan-t0", WrongCount: 1,
			NextReview: now.AddDate(0, 0, 2)},
	}
	a.store.FlashProgress = map[string]map[string]FlashState{st.ID: {}}
	rm := a.buildRoadmap(st, now)
	if rm.DaysLeft != 20 || rm.Phase != "Nước rút" {
		t.Fatalf("đếm ngược/giai đoạn sai: %d %s", rm.DaysLeft, rm.Phase)
	}
	var toanGap, anhGap *SubjectGap
	for i := range rm.Targets {
		if rm.Targets[i].Subject == "toan" {
			toanGap = &rm.Targets[i]
		}
		if rm.Targets[i].Subject == "anh" {
			anhGap = &rm.Targets[i]
		}
	}
	if toanGap == nil || toanGap.Target != 9 || toanGap.Current > 2 || toanGap.Gap < 7 {
		t.Fatalf("khoảng cách mục tiêu Toán sai: %+v", toanGap)
	}
	if anhGap == nil || anhGap.Current != 9 || anhGap.Gap != -0.5 {
		t.Fatalf("khoảng cách mục tiêu Anh sai: %+v", anhGap)
	}
	if len(rm.WeakTopics) == 0 || rm.WeakTopics[0].Key != "toan-t0" {
		t.Fatalf("chuyên đề yếu nhất phải là toan-t0: %+v", rm.WeakTopics)
	}
	if rm.WrongDue != 1 || rm.FlashDue == 0 || rm.FlashTotal == 0 {
		t.Fatalf("đến hạn sai: wrongDue=%d flashDue=%d/%d", rm.WrongDue, rm.FlashDue, rm.FlashTotal)
	}
	if len(rm.WeekPlan) != 7 {
		t.Fatalf("kế hoạch tuần phải 7 ngày, được %d", len(rm.WeekPlan))
	}
	day0 := rm.WeekPlan[0]
	kinds := map[string]bool{}
	for _, it := range day0.Items {
		kinds[it.Kind] = true
	}
	if !kinds["review-due"] || !kinds["flashcard"] {
		t.Fatalf("ngày đầu phải có ôn câu sai đến hạn + flashcard: %+v", day0.Items)
	}
	// Chuyên đề yếu Toán phải xuất hiện sớm trong tuần (ưu tiên).
	foundWeak := false
	for d := 0; d < 2 && d < len(rm.WeekPlan); d++ {
		for _, it := range rm.WeekPlan[d].Items {
			if it.TopicID == "toan-t0" {
				foundWeak = true
			}
		}
	}
	if !foundWeak {
		t.Fatal("kế hoạch tuần phải ưu tiên chuyên đề yếu toan-t0 trong 2 ngày đầu")
	}
	if len(rm.Reminders) == 0 {
		t.Fatal("phải có nhắc học (câu sai/flashcard/mục tiêu phút)")
	}
	// API goals cập nhật mục tiêu từng môn + ngày thi.
	srv := httptest.NewServer(a.routes())
	defer srv.Close()
	code, raw := postTok(t, srv.URL+"/api/roadmap/goals", "", map[string]any{
		"student_id": st.ID, "exam_date": now.AddDate(0, 0, 5).Format("2006-01-02"),
		"target_scores": map[string]float64{"toan": 8.5}, "daily_goal_min": 90, "reminder_at": "20:00"})
	if code != 200 {
		t.Fatalf("goals API %d: %s", code, raw)
	}
	var rm2 Roadmap
	json.Unmarshal(raw, &rm2)
	if rm2.DaysLeft != 5 || rm2.DailyGoalMin != 90 || rm2.Targets[0].Target != 8.5 {
		t.Fatalf("goals không áp dụng: %+v", rm2)
	}
	if code, _ := postTok(t, srv.URL+"/api/roadmap/goals", "", map[string]any{
		"student_id": st.ID, "target_scores": map[string]float64{"toan": 11}}); code != 400 {
		t.Fatalf("mục tiêu >10 phải bị chặn, được %d", code)
	}
}

// ---- Báo cáo phụ huynh ----

func TestParentReportText(t *testing.T) {
	a := fakeApp(t)
	now := time.Now()
	st := &a.store.Students[0]
	a.store.Attempts = []Attempt{{ID: "bai-1", StudentID: st.ID, Kind: "thi-thu", Subject: "toan",
		FinishedAt: now.AddDate(0, 0, -1), DurationSec: 3600, Score10: 6, Correct: 6, Total: 10,
		Answers: []AnswerRec{{QuestionID: "toan-t0-q0", Subject: "toan", Topic: "toan-t0",
			Level: "nhan-biet", Correct: true, Points: 1, MaxPoints: 1}}}}
	sum := a.buildParentReport(st, now)
	if sum.Attempts != 1 || sum.AvgScore != 6 || sum.StudyMinutes != 60 {
		t.Fatalf("tóm tắt báo cáo sai: %+v", sum)
	}
	for _, want := range []string{"Minh Anh", "Tuần qua", "Toán", "Sổ câu sai", "Flashcard", "ngày đến ngày thi"} {
		if !strings.Contains(sum.Text, want) {
			t.Fatalf("báo cáo thiếu %q:\n%s", want, sum.Text)
		}
	}
}

func TestTelegramFakeAndError(t *testing.T) {
	var gotPath, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		raw, _ := io.ReadAll(r.Body)
		gotBody = string(raw)
		if strings.Contains(r.URL.Path, "bad-token") {
			w.WriteHeader(401)
			fmt.Fprint(w, `{"ok":false,"description":"Unauthorized"}`)
			return
		}
		fmt.Fprint(w, `{"ok":true,"result":{}}`)
	}))
	defer srv.Close()
	old := telegramBaseURL
	telegramBaseURL = srv.URL
	defer func() { telegramBaseURL = old }()

	if err := sendTelegram("tok-123", "999", "Xin chào phụ huynh"); err != nil {
		t.Fatal(err)
	}
	if gotPath != "/bottok-123/sendMessage" || !strings.Contains(gotBody, `"chat_id":"999"`) ||
		!strings.Contains(gotBody, "Xin chào") {
		t.Fatalf("Telegram giả lập nhận sai: %s %s", gotPath, gotBody)
	}
	err := sendTelegram("bad-token", "999", "x")
	if err == nil || !strings.Contains(err.Error(), "Unauthorized") || strings.Contains(err.Error(), "bad-token") {
		t.Fatalf("lỗi Telegram phải rõ và không lộ token: %v", err)
	}
	if err := sendTelegram("", "999", "x"); err == nil {
		t.Fatal("thiếu token phải lỗi")
	}
}

// fakeSMTP: máy chủ SMTP giả lập tối thiểu (EHLO/AUTH PLAIN/MAIL/RCPT/DATA).
func fakeSMTP(t *testing.T) (host string, port int, got *strings.Builder, closeFn func()) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	var mu strings.Builder
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func(conn net.Conn) {
				defer conn.Close()
				r := bufio.NewReader(conn)
				fmt.Fprintf(conn, "220 fake SMTP\r\n")
				inData := false
				for {
					line, err := r.ReadString('\n')
					if err != nil {
						return
					}
					if inData {
						mu.WriteString(line)
						if strings.TrimRight(line, "\r\n") == "." {
							inData = false
							fmt.Fprintf(conn, "250 OK queued\r\n")
						}
						continue
					}
					upper := strings.ToUpper(line)
					switch {
					case strings.HasPrefix(upper, "EHLO"), strings.HasPrefix(upper, "HELO"):
						fmt.Fprintf(conn, "250-fake\r\n250 AUTH PLAIN\r\n")
					case strings.HasPrefix(upper, "AUTH"):
						fmt.Fprintf(conn, "235 Authentication successful\r\n")
					case strings.HasPrefix(upper, "MAIL"), strings.HasPrefix(upper, "RCPT"),
						strings.HasPrefix(upper, "RSET"):
						fmt.Fprintf(conn, "250 OK\r\n")
					case strings.HasPrefix(upper, "DATA"):
						inData = true
						fmt.Fprintf(conn, "354 End data with <CR><LF>.<CR><LF>\r\n")
					case strings.HasPrefix(upper, "QUIT"):
						fmt.Fprintf(conn, "221 Bye\r\n")
						return
					default:
						fmt.Fprintf(conn, "250 OK\r\n")
					}
				}
			}(conn)
		}
	}()
	h, p, _ := net.SplitHostPort(ln.Addr().String())
	port, _ = strconv.Atoi(p)
	return h, port, &mu, func() { ln.Close() }
}

func TestSMTPFakeSendAndAuthError(t *testing.T) {
	host, port, got, closeFn := fakeSMTP(t)
	defer closeFn()
	cfg := ParentReportConfig{SMTPHost: host, SMTPPort: port, SMTPUser: "phuhuynh@example.com",
		SMTPFrom: "phuhuynh@example.com", SMTPTo: "me@example.com, bo@example.com", SMTPSecurity: "none"}
	if err := sendSMTPEmail(cfg, "mat-khau-ung-dung", "Báo cáo ôn thi — Minh Anh", "Nội dung báo cáo tuần."); err != nil {
		t.Fatal(err)
	}
	// Chờ dữ liệu DATA được ghi (server goroutine).
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && !strings.Contains(got.String(), "Nội dung báo cáo") {
		time.Sleep(10 * time.Millisecond)
	}
	if !strings.Contains(got.String(), "Subject: =?UTF-8?B?") || !strings.Contains(got.String(), "To: me@example.com, bo@example.com") {
		t.Fatalf("email giả lập nhận sai:\n%s", got.String())
	}
	// Host không kết nối được -> lỗi rõ.
	bad := cfg
	bad.SMTPHost, bad.SMTPPort = "127.0.0.1", 1
	if err := sendSMTPEmail(bad, "x", "s", "b"); err == nil || !strings.Contains(err.Error(), "SMTP") {
		t.Fatalf("SMTP lỗi kết nối phải báo rõ: %v", err)
	}
}

func TestReportConfigEncryptionLogAndSchedule(t *testing.T) {
	a := fakeApp(t)
	srv := httptest.NewServer(a.routes())
	defer srv.Close()
	tok := adminTok(t, srv)

	// Chưa đăng nhập quản trị không xem/sửa được cấu hình (chứa bí mật).
	if code, _ := getTok(t, srv.URL+"/api/report/config", ""); code != 401 {
		t.Fatalf("config không token phải 401, được %d", code)
	}
	code, raw := postTok(t, srv.URL+"/api/report/config", tok, map[string]any{
		"student_id": "hs-1", "telegram_enabled": true, "telegram_chat_id": "12345",
		"telegram_token": "bot-token-bi-mat", "email_enabled": true,
		"smtp_host": "smtp.example.com", "smtp_port": 587, "smtp_user": "ph@example.com",
		"smtp_pass": "smtp-pass-bi-mat", "smtp_from": "ph@example.com", "smtp_to": "me@example.com",
		"smtp_security": "starttls", "schedule_enabled": true, "weekday": 0, "send_time": "19:00"})
	if code != 200 {
		t.Fatalf("lưu config %d: %s", code, raw)
	}
	if strings.Contains(string(raw), "bot-token-bi-mat") || strings.Contains(string(raw), "smtp-pass-bi-mat") {
		t.Fatal("API không được trả lại token/mật khẩu")
	}
	if a.store.ParentReport.TelegramTokenEnc == "" || strings.Contains(a.store.ParentReport.TelegramTokenEnc, "bot-token") ||
		strings.Contains(a.store.ParentReport.SMTPPassEnc, "smtp-pass") {
		t.Fatal("token/mật khẩu phải lưu mã hoá AES-GCM")
	}
	if dec, err := decryptSecret(a.store.ParentReport.TelegramTokenEnc); err != nil || dec != "bot-token-bi-mat" {
		t.Fatalf("giải mã token: %q %v", dec, err)
	}
	// Sao lưu không chứa bí mật báo cáo.
	_, raw = getTok(t, srv.URL+"/api/backup/export", "")
	if strings.Contains(string(raw), "bot-token") || strings.Contains(string(raw), "smtp-pass") ||
		strings.Contains(string(raw), a.store.ParentReport.TelegramTokenEnc) {
		t.Fatal("sao lưu không được chứa token/mật khẩu SMTP (kể cả bản mã hoá)")
	}
	// Gửi thử qua Telegram giả lập + nhật ký.
	tg := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"ok":true,"result":{}}`)
	}))
	defer tg.Close()
	old := telegramBaseURL
	telegramBaseURL = tg.URL
	defer func() { telegramBaseURL = old }()
	code, raw = postTok(t, srv.URL+"/api/report/send", tok, map[string]any{"kind": "test", "channel": "telegram"})
	if code != 200 || !strings.Contains(string(raw), `"ok":true`) {
		t.Fatalf("gửi thử %d: %s", code, raw)
	}
	if len(a.store.ReportLog) != 1 || !a.store.ReportLog[0].OK || a.store.ReportLog[0].Kind != "test" {
		t.Fatalf("nhật ký gửi sai: %+v", a.store.ReportLog)
	}
	// Lịch: đặt mốc hôm nay đã qua -> gửi tự động một lần, không lặp.
	now := time.Now()
	a.mu.Lock()
	a.store.ParentReport.Weekday = int(now.Weekday())
	a.store.ParentReport.SendTime = now.Add(-time.Hour).Format("15:04")
	a.store.ParentReport.EmailEnabled = false
	a.store.ParentReport.LastScheduleKey = ""
	a.mu.Unlock()
	if !a.checkScheduledReport(now) {
		t.Fatal("tới lịch phải gửi báo cáo tuần tự động")
	}
	if a.checkScheduledReport(now) {
		t.Fatal("cùng mốc lịch không được gửi lặp")
	}
	last := a.store.ReportLog[len(a.store.ReportLog)-1]
	if last.Kind != "scheduled" || !last.OK {
		t.Fatalf("nhật ký lịch sai: %+v", last)
	}
}

// ---- Lớp học / giao bài / xuất điểm ----

func TestClassroomFlowCSVAssignmentExport(t *testing.T) {
	a := fakeApp(t)
	srv := httptest.NewServer(a.routes())
	defer srv.Close()
	tok := adminTok(t, srv)

	code, raw := postTok(t, srv.URL+"/api/classes", tok, map[string]any{"name": "9A1", "teacher": "Cô Lan"})
	if code != 200 {
		t.Fatalf("tạo lớp %d: %s", code, raw)
	}
	var cl Classroom
	json.Unmarshal(raw, &cl)
	if !strings.HasPrefix(cl.Code, "LOP-") || len(cl.Code) != 10 {
		t.Fatalf("mã lớp sai: %s", cl.Code)
	}
	// Nhập CSV (tiêu đề + dấu chấm phẩy kiểu Excel VN).
	code, raw = postTok(t, srv.URL+"/api/classes/import", tok, map[string]any{
		"class_id": cl.ID, "csv": "Họ tên;Mã học sinh\nNguyễn Văn An;HS01\nTrần Thị Bình;HS02\nMinh Anh;HS03\n"})
	if code != 200 || !strings.Contains(string(raw), `"added":3`) {
		t.Fatalf("nhập CSV %d: %s", code, raw)
	}
	// Minh Anh trùng hồ sơ sẵn có -> liên kết, không nhân đôi.
	if len(a.store.Students) != 3 {
		t.Fatalf("hồ sơ phải 3 (Minh Anh cũ + 2 mới), được %d", len(a.store.Students))
	}
	// Giao bài Toán chuyên đề toan-t0, 5 câu, hạn ngày mai.
	due := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	code, raw = postTok(t, srv.URL+"/api/assignments", tok, map[string]any{
		"class_id": cl.ID, "title": "Bài tập căn thức", "subject": "toan", "topic": "toan-t0",
		"count": 5, "minutes": 15, "due_date": due})
	if code != 200 {
		t.Fatalf("giao bài %d: %s", code, raw)
	}
	var asOut map[string]any
	json.Unmarshal(raw, &asOut)
	assignCode, _ := asOut["code"].(string)
	phoneCode, _ := asOut["phone_code"].(string)
	if !strings.HasPrefix(assignCode, "BAI-") || !strings.HasPrefix(phoneCode, "QDOT1.") {
		t.Fatalf("mã bài sai: %v", asOut)
	}
	pa, err := decodePhoneCode(phoneCode)
	if err != nil || pa.Code != assignCode || len(pa.QuestionIDs) != 5 {
		t.Fatalf("mã điện thoại giải sai: %+v %v", pa, err)
	}
	// Học sinh vào lớp bằng mã lớp + tên mới.
	code, raw = postTok(t, srv.URL+"/api/class/join", "", map[string]any{
		"class_code": cl.Code, "name": "Lê Văn Cường"})
	if code != 200 || !strings.Contains(string(raw), "Bài tập căn thức") {
		t.Fatalf("vào lớp %d: %s", code, raw)
	}
	var join struct {
		Student Student `json:"student"`
	}
	json.Unmarshal(raw, &join)
	if join.Student.ID == "" {
		t.Fatal("vào lớp phải tạo/liên kết hồ sơ")
	}
	if code, _ := postTok(t, srv.URL+"/api/class/join", "", map[string]any{
		"class_code": "LOP-SAI123", "name": "Ai Đó"}); code != 404 {
		t.Fatalf("mã lớp sai phải 404, được %d", code)
	}
	// Làm bài bằng mã bài ngắn.
	code, raw = postTok(t, srv.URL+"/api/assignment/start", "", map[string]any{
		"code": assignCode, "student_id": join.Student.ID})
	if code != 200 {
		t.Fatalf("bắt đầu bài giao %d: %s", code, raw)
	}
	var sess struct {
		Kind           string           `json:"kind"`
		AssignmentID   string           `json:"assignment_id"`
		AssignmentCode string           `json:"assignment_code"`
		Questions      []publicQuestion `json:"questions"`
	}
	json.Unmarshal(raw, &sess)
	if sess.Kind != "giao-bai" || len(sess.Questions) != 5 || sess.AssignmentCode != assignCode {
		t.Fatalf("phiên bài giao sai: %+v", sess)
	}
	if strings.Contains(string(raw), `"answer"`) {
		t.Fatal("đề bài giao không được lộ đáp án")
	}
	// Nộp bài: trắc nghiệm chọn B (đúng trong ngân hàng giả), dạng khác bỏ trống.
	var answers []map[string]any
	for _, q := range sess.Questions {
		given := ""
		if q.Type == "trac-nghiem" {
			given = "1"
		}
		answers = append(answers, map[string]any{"question_id": q.ID, "given": given, "points": q.Points})
	}
	code, raw = postTok(t, srv.URL+"/api/session/submit", "", map[string]any{
		"student_id": join.Student.ID, "kind": "giao-bai", "subject": "toan",
		"assignment_id": sess.AssignmentID, "assignment_code": assignCode,
		"duration_sec": 300, "answers": answers})
	if code != 200 {
		t.Fatalf("nộp bài giao %d: %s", code, raw)
	}
	if !a.assignmentDoneBy(sess.AssignmentID, join.Student.ID) {
		t.Fatal("nộp xong phải ghi nhận hoàn thành bài giao")
	}
	// Giáo viên xem chi tiết: Cường đã nộp, An chưa.
	code, raw = getTok(t, srv.URL+"/api/classes/detail?class_id="+cl.ID, tok)
	if code != 200 || !strings.Contains(string(raw), "Lê Văn Cường") ||
		!strings.Contains(string(raw), `"assignments_done":1`) {
		t.Fatalf("chi tiết lớp %d: %s", code, raw)
	}
	// Xuất CSV + XLSX.
	code, raw = getTok(t, srv.URL+"/api/classes/export?class_id="+cl.ID+"&format=csv", tok)
	if code != 200 || !strings.HasPrefix(string(raw), "\ufeff") ||
		!strings.Contains(string(raw), "Lê Văn Cường") || !strings.Contains(string(raw), "Đã nộp") ||
		!strings.Contains(string(raw), "Chưa nộp") || !strings.Contains(string(raw), "Nguyễn Văn An") {
		t.Fatalf("xuất CSV sai %d:\n%s", code, raw)
	}
	code, raw = getTok(t, srv.URL+"/api/classes/export?class_id="+cl.ID+"&format=xlsx", tok)
	if code != 200 {
		t.Fatalf("xuất XLSX %d", code)
	}
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatalf("XLSX không phải zip/OOXML: %v", err)
	}
	var sheetXML string
	for _, f := range zr.File {
		if f.Name == "xl/worksheets/sheet1.xml" {
			rc, _ := f.Open()
			b, _ := io.ReadAll(rc)
			rc.Close()
			sheetXML = string(b)
		}
	}
	if !strings.Contains(sheetXML, "Lê Văn Cường") || !strings.Contains(sheetXML, "Bài tập căn thức") {
		t.Fatalf("sheet XLSX thiếu dữ liệu điểm:\n%s", sheetXML)
	}
	// Mã điện thoại cũng mở được bài trên Windows (bài từ máy khác).
	code, raw = postTok(t, srv.URL+"/api/assignment/start", "", map[string]any{
		"code": phoneCode, "student_id": "hs-1"})
	if code != 200 || !strings.Contains(string(raw), assignCode) {
		t.Fatalf("mã điện thoại trên Windows %d: %s", code, raw)
	}
	// Không token không xuất điểm được.
	if code, _ := getTok(t, srv.URL+"/api/classes/export?class_id="+cl.ID, ""); code != 401 {
		t.Fatalf("xuất điểm không token phải 401, được %d", code)
	}
}

func TestParseMembersCSV(t *testing.T) {
	rows := parseMembersCSV("\ufeffTên,Mã\nAn,HS01\nBình,\n\nCường,HS03")
	if len(rows) != 3 || rows[0] != [2]string{"An", "HS01"} || rows[2][0] != "Cường" {
		t.Fatalf("parse CSV sai: %+v", rows)
	}
	if got := parseMembersCSV(""); len(got) != 0 {
		t.Fatalf("CSV trống phải 0 dòng: %+v", got)
	}
}

// Dữ liệu v0.3 cũ (không có field v0.4) vẫn đọc được, tiến độ giữ nguyên.
func TestLoadOldStoreV03(t *testing.T) {
	dir := t.TempDir()
	old := `{"admin_hash":"x","trial_start":123,"students":[{"id":"hs-1","name":"Minh Anh","exam_date":"2027-06-01","target_score":8,"daily_goal_min":60,"reminder_at":"19:30","created_at":"2026-12-27T00:00:00Z"}],
"attempts":[{"id":"bai-1","student_id":"hs-1","kind":"thi-thu","subject":"toan","started_at":"2026-12-27T00:00:00Z","finished_at":"2026-12-27T01:00:00Z","duration_sec":3600,"score10":7.5,"correct":30,"total":40,"answers":[]}],
"wrong_book":{},"marked":{}}`
	if err := os.WriteFile(filepath.Join(dir, "on-thi-10.json"), []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	a, err := loadApp(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(a.store.Students) != 1 || len(a.store.Attempts) != 1 || a.store.Attempts[0].Score10 != 7.5 {
		t.Fatalf("tiến độ cũ không giữ được: %+v", a.store)
	}
	rm := a.buildRoadmap(&a.store.Students[0], time.Now())
	if rm.Targets[0].Target != 8 { // target_score chung cũ áp cho từng môn
		t.Fatalf("mục tiêu cũ phải áp dụng: %+v", rm.Targets[0])
	}
}

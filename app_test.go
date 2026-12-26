package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Ngân hàng giả lập đủ lớn cho thi thử Toán 40 / Anh 50 / Văn tự luận.
func fakeBank() ([]Topic, []Question) {
	var topics []Topic
	var qs []Question
	for _, subj := range []string{"toan", "van", "anh"} {
		for ti := 0; ti < 4; ti++ {
			tid := fmt.Sprintf("%s-t%d", subj, ti)
			topics = append(topics, Topic{ID: tid, Subject: subj, Name: "Chuyên đề " + tid,
				Theory: "Lý thuyết", Formulas: []string{"f"}, Errors: []string{"e"}, Tips: []string{"t"}})
			for i := 0; i < 20; i++ {
				typ := "trac-nghiem"
				if subj == "van" && i >= 16 {
					typ = "tu-luan"
				} else if i%7 == 6 {
					typ = "dien-dap-an"
				}
				q := Question{ID: fmt.Sprintf("%s-q%d", tid, i), Subject: subj, Topic: tid,
					Level: levelOrder[i%4], Type: typ,
					Question: fmt.Sprintf("Câu %s %d?", tid, i), Explanation: "Giải thích"}
				switch typ {
				case "trac-nghiem":
					q.Options = []string{"A. một", "B. hai", "C. ba", "D. bốn"}
					q.Answer = "B"
				case "dien-dap-an":
					q.Answer = "Hà Nội|hanoi"
				case "tu-luan":
					q.Answer = "Dàn ý mẫu"
				}
				qs = append(qs, q)
			}
		}
	}
	return topics, qs
}

func fakeApp(t *testing.T) *App {
	t.Helper()
	topics, qs := fakeBank()
	a := &App{dataDir: t.TempDir(), topics: topics, questions: qs, tokens: map[string]time.Time{}}
	a.store.AdminHash = hashSecret(defaultAdminPassword)
	a.store.TrialStart = time.Now().Unix()
	a.store.WrongBook = map[string][]WrongEntry{}
	a.store.Marked = map[string][]string{}
	a.store.Students = []Student{{ID: "hs-1", Name: "Minh Anh", ExamDate: time.Now().AddDate(0, 0, 30).Format("2006-01-02"),
		DailyGoalMin: 60, ReminderAt: "00:01"}}
	return a
}

func TestBuildExamCountsAndPoints(t *testing.T) {
	_, qs := fakeBank()
	rng := rand.New(rand.NewSource(42))
	toan := buildExam(qs, "toan", rng)
	if len(toan) != 40 {
		t.Fatalf("thi thử Toán phải 40 câu, được %d", len(toan))
	}
	anh := buildExam(qs, "anh", rng)
	if len(anh) != 50 {
		t.Fatalf("thi thử Anh phải 50 câu, được %d", len(anh))
	}
	van := buildExam(qs, "van", rng)
	essays, total := 0, 0.0
	levels := map[string]int{}
	for _, eq := range van {
		total += eq.Points
		if eq.Question.Type == "tu-luan" {
			essays++
		}
		levels[eq.Question.Level]++
	}
	if essays != 2 || len(van) != 10 {
		t.Fatalf("thi thử Văn phải 8 câu ngắn + 2 tự luận, được %d câu/%d tự luận", len(van), essays)
	}
	if total < 9.99 || total > 10.01 {
		t.Fatalf("tổng điểm Văn phải 10, được %v", total)
	}
	// Trộn mức độ: đề Toán phải có đủ 4 mức.
	lv := map[string]int{}
	seen := map[string]bool{}
	for _, eq := range toan {
		lv[eq.Question.Level]++
		if seen[eq.Question.ID] {
			t.Fatal("đề trùng câu")
		}
		seen[eq.Question.ID] = true
	}
	for _, l := range levelOrder {
		if lv[l] == 0 {
			t.Fatalf("đề Toán thiếu mức %s: %v", l, lv)
		}
	}
}

func TestGradeOne(t *testing.T) {
	mc := Question{Type: "trac-nghiem", Options: []string{"A. 1", "B. 2", "C. 3", "D. 4"}, Answer: "B"}
	if r, ok := gradeOne(mc, "1", 0); !ok || r != 1 {
		t.Fatal("trắc nghiệm đúng theo chỉ số")
	}
	if _, ok := gradeOne(mc, "0", 0); ok {
		t.Fatal("trắc nghiệm sai phải 0")
	}
	mcText := Question{Type: "trac-nghiem", Options: []string{"A. mèo", "B. chó"}, Answer: "chó"}
	if _, ok := gradeOne(mcText, "1", 0); !ok {
		t.Fatal("trắc nghiệm đáp án dạng nội dung")
	}
	fill := Question{Type: "dien-dap-an", Answer: "Hà Nội|hanoi"}
	if _, ok := gradeOne(fill, "  ha noi ", 0); !ok {
		t.Fatal("điền đáp án bỏ dấu/khoảng trắng")
	}
	if _, ok := gradeOne(fill, "Huế", 0); ok {
		t.Fatal("điền đáp án sai")
	}
	essay := Question{Type: "tu-luan", Answer: "dàn ý"}
	if r, ok := gradeOne(essay, "bài viết", 0.75); r != 0.75 || !ok {
		t.Fatal("tự luận tự chấm 75%")
	}
}

func TestGradeAttemptAndWrongBook(t *testing.T) {
	a := fakeApp(t)
	var subs []Submission
	for _, q := range a.questions[:10] {
		given := "1" // B đúng cho trắc nghiệm
		if q.Type == "dien-dap-an" {
			given = "sai"
		}
		subs = append(subs, Submission{QuestionID: q.ID, Given: given, Points: 1})
	}
	recs, score, correct := a.gradeAttempt(subs)
	if len(recs) != 10 || correct == 0 || score <= 0 || score > 10 {
		t.Fatalf("chấm bài sai: recs=%d correct=%d score=%v", len(recs), correct, score)
	}
	a.updateWrongBookLocked("hs-1", recs, time.Now())
	wrong := len(a.store.WrongBook["hs-1"])
	if wrong != 10-correct {
		t.Fatalf("sổ tay phải có %d câu, được %d", 10-correct, wrong)
	}
	// Làm lại đúng hết -> sổ tay sạch.
	var redo []AnswerRec
	for _, e := range a.store.WrongBook["hs-1"] {
		redo = append(redo, AnswerRec{QuestionID: e.QuestionID, Correct: true})
	}
	a.updateWrongBookLocked("hs-1", redo, time.Now())
	if len(a.store.WrongBook["hs-1"]) != 0 {
		t.Fatal("làm lại đúng phải ra khỏi sổ tay")
	}
}

func TestProgressPlanBadges(t *testing.T) {
	a := fakeApp(t)
	now := time.Now()
	for i := 0; i < 3; i++ {
		a.store.Attempts = append(a.store.Attempts, Attempt{
			ID: fmt.Sprintf("bai-%d", i), StudentID: "hs-1", Kind: "luyen", Subject: "toan",
			FinishedAt: now.AddDate(0, 0, -i), Score10: 8.5, Correct: 17, Total: 20,
			Answers: []AnswerRec{{QuestionID: "x", Subject: "toan", Topic: "toan-t0", Level: "van-dung",
				Correct: true, Points: 8.5, MaxPoints: 10}},
		})
	}
	st := a.studentByID("hs-1")
	plan, daysLeft := a.buildPlan(st, now, 14)
	if daysLeft != 30 || len(plan) != 14 || len(plan[0].Tasks) == 0 {
		t.Fatalf("kế hoạch sai: daysLeft=%d plan=%d", daysLeft, len(plan))
	}
	badges := badgesFor(a.studentAttempts("hs-1"), 0)
	got := map[string]bool{}
	for _, b := range badges {
		got[b.ID] = b.Got
	}
	if !got["first"] || !got["score8"] || got["ten"] {
		t.Fatalf("huy hiệu sai: %v", got)
	}
	if !reminderDue(st, nil, now) {
		t.Fatal("đến giờ nhắc mà chưa học phải nhắc")
	}
}

func TestLicenseLifecycle(t *testing.T) {
	priv, label, err := unlockAdminKey(defaultAdminPassword)
	if err != nil || label != "DEV" {
		t.Fatalf("mở khóa DEV bằng mật khẩu mặc định: label=%s err=%v", label, err)
	}
	if _, _, err := unlockAdminKey("sai-mat-khau"); err == nil {
		t.Fatal("mật khẩu sai phải bị từ chối")
	}
	machine := machineID()
	if !strings.HasPrefix(machine, "QDOT-") {
		t.Fatalf("mã máy sai tiền tố: %s", machine)
	}
	now := time.Now()
	lic := License{Version: 1, Product: "quangdev-on-thi-10", ID: newLicenseID(),
		Customer: "Khách A", Plan: "6m", MachineID: machine,
		IssuedAt: now.Unix(), ExpiresAt: now.AddDate(0, 6, 0).Unix()}
	key, err := signLicense(priv, lic)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(key, "QDOT1.") {
		t.Fatalf("key sai tiền tố: %s", key[:10])
	}
	parsed, err := parseLicense(pinnedPublicKey(), `{"key":"`+key+`"}`)
	if err != nil || parsed.Customer != "Khách A" {
		t.Fatalf("parse key từ file JSON: %+v %v", parsed, err)
	}
	plans := defaultLicensePlans
	if st := evaluateLicense(now, now, &lic, machine, nil, plans); !st.CanManage || st.State != stateActive {
		t.Fatalf("key còn hạn phải active: %+v", st)
	}
	if st := evaluateLicense(now, now, &lic, "QDOT-0000-0000-0000-0000", nil, plans); st.State != stateWrongMachine || st.CanManage {
		t.Fatalf("key khác máy phải khóa quản lý: %+v", st)
	}
	expired := lic
	expired.ExpiresAt = now.AddDate(0, 0, -3).Unix()
	if st := evaluateLicense(now, now, &expired, machine, nil, plans); st.State != stateGrace || !st.CanManage {
		t.Fatalf("hết hạn 3 ngày phải ân hạn: %+v", st)
	}
	expired.ExpiresAt = now.AddDate(0, 0, -10).Unix()
	if st := evaluateLicense(now, now, &expired, machine, nil, plans); st.State != stateLocked || st.CanManage {
		t.Fatalf("qua ân hạn phải khóa quản lý: %+v", st)
	}
	// Dùng thử 30 ngày.
	if st := evaluateLicense(now, now, nil, machine, nil, plans); st.State != stateTrial || !st.CanManage {
		t.Fatalf("dùng thử: %+v", st)
	}
	if st := evaluateLicense(now.AddDate(0, 0, 40), now, nil, machine, nil, plans); st.CanManage {
		t.Fatalf("dùng thử quá 35 ngày phải khóa quản lý: %+v", st)
	}
	// Thu hồi ký số.
	signed, err := signRevocation(priv, RevocationList{Version: 1, Product: "quangdev-on-thi-10",
		IssuedAt: now.Unix(), RevokedIDs: []string{lic.ID}})
	if err != nil {
		t.Fatal(err)
	}
	if err := verifyRevocation(pinnedPublicKey(), signed); err != nil {
		t.Fatal(err)
	}
}

func TestGeminiKeyEncryption(t *testing.T) {
	enc, err := encryptSecret("api-key-bi-mat-123")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(enc, "api-key-bi-mat") {
		t.Fatal("key mã hoá không được chứa key gốc")
	}
	dec, err := decryptSecret(enc)
	if err != nil || dec != "api-key-bi-mat-123" {
		t.Fatalf("giải mã key: %q %v", dec, err)
	}
}

func TestBackupRoundTripHTTP(t *testing.T) {
	a := fakeApp(t)
	a.store.Attempts = append(a.store.Attempts, Attempt{ID: "bai-1", StudentID: "hs-1",
		Kind: "thi-thu", Subject: "anh", FinishedAt: time.Now(), Score10: 7.5, Correct: 30, Total: 50})
	a.store.WrongBook["hs-1"] = []WrongEntry{{QuestionID: "toan-t0-q1", WrongCount: 2}}
	srv := httptest.NewServer(a.routes())
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("health: %v %v", resp, err)
	}
	resp.Body.Close()

	resp, err = http.Get(srv.URL + "/api/backup/export?student_id=hs-1")
	if err != nil {
		t.Fatal(err)
	}
	var backup backupData
	json.NewDecoder(resp.Body).Decode(&backup)
	resp.Body.Close()
	if len(backup.Students) != 1 || len(backup.Attempts) != 1 {
		t.Fatalf("xuất sao lưu thiếu: %+v", backup)
	}

	// Nhập vào app trống (cần token quản trị).
	b := fakeApp(t)
	b.store.Students, b.store.Attempts = nil, nil
	srv2 := httptest.NewServer(b.routes())
	defer srv2.Close()
	login, _ := http.Post(srv2.URL+"/api/admin/login", "application/json",
		strings.NewReader(`{"password":"`+defaultAdminPassword+`"}`))
	var tok struct{ Token string }
	json.NewDecoder(login.Body).Decode(&tok)
	login.Body.Close()
	if tok.Token == "" {
		t.Fatal("đăng nhập quản trị bằng mật khẩu mặc định DEV")
	}
	body, _ := json.Marshal(map[string]any{"mode": "merge", "data": backup})
	req, _ := http.NewRequest(http.MethodPost, srv2.URL+"/api/backup/import", bytes.NewReader(body))
	req.Header.Set("X-Token", tok.Token)
	resp, err = http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("nhập sao lưu: %v %v", resp, err)
	}
	resp.Body.Close()
	if len(b.store.Students) != 1 || len(b.store.Attempts) != 1 || len(b.store.WrongBook["hs-1"]) != 1 {
		t.Fatalf("khôi phục thiếu dữ liệu: %+v", b.store)
	}
}

func TestSessionFlowHTTP(t *testing.T) {
	a := fakeApp(t)
	srv := httptest.NewServer(a.routes())
	defer srv.Close()
	// Thi thử Anh 50 câu qua API, đáp án không lộ trong đề.
	resp, err := http.Post(srv.URL+"/api/session/start", "application/json",
		strings.NewReader(`{"kind":"thi-thu","subject":"anh","student_id":"hs-1"}`))
	if err != nil {
		t.Fatal(err)
	}
	var sess struct {
		Minutes   int              `json:"minutes"`
		Questions []publicQuestion `json:"questions"`
	}
	json.NewDecoder(resp.Body).Decode(&sess)
	resp.Body.Close()
	if sess.Minutes != 60 || len(sess.Questions) != 50 {
		t.Fatalf("thi thử Anh API: %d phút %d câu", sess.Minutes, len(sess.Questions))
	}
	// Nộp bài: trả lời B (chỉ số 1) cho trắc nghiệm, điền đúng.
	var answers []Submission
	for _, q := range sess.Questions {
		given := "1"
		if q.Type == "dien-dap-an" {
			given = "Ha Noi"
		}
		answers = append(answers, Submission{QuestionID: q.ID, Given: given, Points: q.Points})
	}
	body, _ := json.Marshal(map[string]any{"student_id": "hs-1", "kind": "thi-thu",
		"subject": "anh", "answers": answers})
	resp, err = http.Post(srv.URL+"/api/session/submit", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	var result struct {
		Attempt Attempt `json:"attempt"`
		Review  []any   `json:"review"`
	}
	json.NewDecoder(resp.Body).Decode(&result)
	resp.Body.Close()
	if result.Attempt.Score10 != 10 || len(result.Review) != 50 {
		t.Fatalf("nộp bài đúng hết phải 10 điểm: %+v", result.Attempt)
	}
	if len(a.store.Attempts) != 1 {
		t.Fatal("bài làm phải được lưu vào tiến độ")
	}
}

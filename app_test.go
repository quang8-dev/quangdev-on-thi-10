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
				} else if subj == "toan" && i >= 18 {
					typ = "tu-luan" // cấu trúc tỉnh Toán có tự luận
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
	// Câu các dạng mới v0.2 (đủ để trộn đề + kiểm tra hiển thị/chấm).
	qs = append(qs,
		Question{ID: "toan-ds-1", Subject: "toan", Topic: "toan-t0", Level: "thong-hieu",
			Type: "dung-sai", Question: "Xét tính đúng sai:", Items: []string{"1+1=2", "2+2=5", "3>2", "4<1"},
			Answer: "DSDS", Explanation: "Ý 1,3 đúng"},
		Question{ID: "toan-gn-1", Subject: "toan", Topic: "toan-t1", Level: "nhan-biet",
			Type: "ghep-noi", Question: "Ghép nối:", Items: []string{"1+1", "2+2", "3+3", "4+4"},
			Options: []string{"8", "2", "6", "4"}, Answer: "1,3,2,0", Explanation: "Ghép theo kết quả"},
		Question{ID: "toan-tt-1", Subject: "toan", Topic: "toan-t2", Level: "van-dung",
			Type: "thuc-te", Question: "Mua 3 quyển vở 5000đ/quyển hết bao nhiêu?",
			Answer: "15000|15.000|15000 đồng", Explanation: "3×5000"},
		Question{ID: "toan-sx-1", Subject: "toan", Topic: "toan-t3", Level: "thong-hieu",
			Type: "sap-xep", Question: "Sắp xếp tăng dần:", Items: []string{"5", "1", "9", "3"},
			Answer: "1,3,0,2", Explanation: "1<3<5<9"},
		Question{ID: "van-dh-1", Subject: "van", Topic: "van-t0", Level: "thong-hieu",
			Type: "doc-hieu", Passage: "Đoạn văn mẫu về mùa thu.", GroupID: "van-dh-g1",
			Question: "Đoạn văn nói về mùa nào?", Options: []string{"A. Xuân", "B. Thu", "C. Hạ", "D. Đông"},
			Answer: "B", Explanation: "Mùa thu"},
		Question{ID: "van-dh-2", Subject: "van", Topic: "van-t0", Level: "nhan-biet",
			Type: "doc-hieu", Passage: "Đoạn văn mẫu về mùa thu.", GroupID: "van-dh-g1",
			Question: "Từ nào chỉ thời gian?", Options: []string{"A. Thu", "B. Lá", "C. Gió", "D. Mây"},
			Answer: "A", Explanation: "Thu"},
		Question{ID: "van-vd-1", Subject: "van", Topic: "van-t1", Level: "van-dung",
			Type: "viet-doan", Question: "Viết đoạn văn 200 chữ về tình bạn.",
			Answer: "Dàn ý đoạn văn", Rubric: []string{"Đúng chủ đề", "Có dẫn chứng", "Kết đoạn"},
			Explanation: "Tự chấm theo rubric"},
		Question{ID: "anh-pa-1", Subject: "anh", Topic: "anh-t0", Level: "nhan-biet",
			Type: "phat-am", Question: "Chọn từ có phần gạch chân phát âm khác:",
			Options: []string{"A. cat", "B. hat", "C. cake", "D. map"}, Answer: "C", Explanation: "cake /eɪ/"},
		Question{ID: "anh-ta-1", Subject: "anh", Topic: "anh-t0", Level: "nhan-biet",
			Type: "trong-am", Question: "Chọn từ có trọng âm khác:",
			Options: []string{"A. teacher", "B. student", "C. begin", "D. happy"}, Answer: "C", Explanation: "be-GIN"},
		Question{ID: "anh-dk-1", Subject: "anh", Topic: "anh-t1", Level: "thong-hieu",
			Type: "dien-khuyet", Passage: "I ___ to school by bus. She ___ by bike.",
			Question: "Điền vào chỗ trống:", Answer: "go;;goes", Explanation: "go/goes"},
		Question{ID: "anh-vlc-1", Subject: "anh", Topic: "anh-t2", Level: "van-dung",
			Type: "viet-lai-cau", Question: "Rewrite: She is too young to drive. (enough)",
			Answer:      "She is not old enough to drive|She isn't old enough to drive",
			Explanation: "not old enough"},
	)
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
	// Ôn ngắt quãng: câu sai hẹn ngày mai, chưa đến hạn thì đúng cũng
	// chưa lên vòng; đến hạn trả lời đúng mới tăng stage.
	now := time.Now()
	for _, e := range a.store.WrongBook["hs-1"] {
		if e.ReviewStage != 0 || e.dueOn(now) || !e.dueOn(now.AddDate(0, 0, 1)) {
			t.Fatalf("câu sai phải stage 0 hẹn ngày mai: %+v", e)
		}
	}
	var redo []AnswerRec
	for _, e := range a.store.WrongBook["hs-1"] {
		redo = append(redo, AnswerRec{QuestionID: e.QuestionID, Correct: true})
	}
	a.updateWrongBookLocked("hs-1", redo, now)
	if len(a.store.WrongBook["hs-1"]) != wrong {
		t.Fatal("chưa đến hạn ôn, đúng chưa ra khỏi sổ tay")
	}
	// Đến hạn (ngày mai) trả lời đúng -> stage 1, hẹn 3 ngày sau.
	a.updateWrongBookLocked("hs-1", redo, now.AddDate(0, 0, 1))
	for _, e := range a.store.WrongBook["hs-1"] {
		if e.ReviewStage != 1 || !e.dueOn(now.AddDate(0, 0, 4)) || e.dueOn(now.AddDate(0, 0, 3)) {
			t.Fatalf("đúng khi đến hạn phải lên stage 1 hẹn +3 ngày: %+v", e)
		}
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
		given := "1" // B đúng cho trắc nghiệm của ngân hàng giả
		switch q.Type {
		case "dien-dap-an":
			given = "Ha Noi"
		case "phat-am", "trong-am":
			given = "2" // C
		case "dien-khuyet":
			given = "go;;goes"
		case "viet-lai-cau":
			given = "She is not old enough to drive"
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

func TestGradeOneNewTypes(t *testing.T) {
	cases := []struct {
		name    string
		q       Question
		given   string
		self    float64
		ratio   float64
		correct bool
	}{
		{"dung-sai đủ", Question{Type: "dung-sai", Items: []string{"a", "b", "c", "d"}, Answer: "DSDS"}, "DSDS", 0, 1, true},
		{"dung-sai một phần", Question{Type: "dung-sai", Items: []string{"a", "b", "c", "d"}, Answer: "DSDS"}, "DSSS", 0, 0.75, false},
		{"dung-sai bỏ trống ý", Question{Type: "dung-sai", Items: []string{"a", "b", "c", "d"}, Answer: "DSDS"}, "D--S", 0, 0.5, false},
		{"dung-sai thường/Đ", Question{Type: "dung-sai", Answer: "DS"}, "đs", 0, 1, true},
		{"ghep-noi đủ", Question{Type: "ghep-noi", Items: []string{"a", "b", "c", "d"}, Answer: "2,0,3,1"}, "2,0,3,1", 0, 1, true},
		{"ghep-noi một phần", Question{Type: "ghep-noi", Items: []string{"a", "b", "c", "d"}, Answer: "2,0,3,1"}, "2,0,1,3", 0, 0.5, false},
		{"ghep-noi chưa chọn", Question{Type: "ghep-noi", Items: []string{"a", "b"}, Answer: "1,0"}, "-1,0", 0, 0.5, false},
		{"sap-xep đủ", Question{Type: "sap-xep", Answer: "2,0,3,1"}, "2,0,3,1", 0, 1, true},
		{"sap-xep một phần", Question{Type: "sap-xep", Answer: "2,0,3,1"}, "2,0,1,3", 0, 0.5, false},
		{"dien-khuyet đủ", Question{Type: "dien-khuyet", Answer: "là;;đi/đến"}, "la;;den", 0, 1, true},
		{"dien-khuyet một phần", Question{Type: "dien-khuyet", Answer: "go;;goes;;went"}, "go;;sai;;went", 0, 2.0 / 3, false},
		{"dien-khuyet trống", Question{Type: "dien-khuyet", Answer: "go;;goes"}, "", 0, 0, false},
		{"doc-hieu", Question{Type: "doc-hieu", Passage: "Đoạn văn", Options: []string{"A. x", "B. y"}, Answer: "B"}, "1", 0, 1, true},
		{"phat-am", Question{Type: "phat-am", Options: []string{"A. cat", "B. cake"}, Answer: "B"}, "1", 0, 1, true},
		{"trong-am sai", Question{Type: "trong-am", Options: []string{"A. teacher", "B. begin"}, Answer: "B"}, "0", 0, 0, false},
		{"thuc-te", Question{Type: "thuc-te", Answer: "15000|15.000"}, "15.000", 0, 1, true},
		{"viet-lai-cau", Question{Type: "viet-lai-cau", Answer: "She is not old enough to drive|She isn't old enough to drive"}, "she is not old enough to drive", 0, 1, true},
		{"viet-doan tự chấm", Question{Type: "viet-doan", Answer: "dàn ý", Rubric: []string{"ý"}}, "đoạn văn", 0.8, 0.8, true},
		{"viet-doan tự chấm thấp", Question{Type: "viet-doan", Answer: "dàn ý"}, "đoạn văn", 0.4, 0.4, false},
		{"dien-dap-an cũ dấu ;", Question{Type: "dien-dap-an", Answer: "Hà Nội;hanoi"}, "hanoi", 0, 1, true},
	}
	for _, c := range cases {
		ratio, correct := gradeOne(c.q, c.given, c.self)
		if ratio < c.ratio-0.001 || ratio > c.ratio+0.001 || correct != c.correct {
			t.Errorf("%s: ratio=%v correct=%v, muốn %v/%v", c.name, ratio, correct, c.ratio, c.correct)
		}
	}
}

func TestExamStructures(t *testing.T) {
	_, qs := fakeBank()
	want := map[string]map[string][3]int{ // structure -> subject -> {minutes, short, essay}
		"chung":   {"toan": {120, 40, 0}, "van": {120, 8, 2}, "anh": {60, 50, 0}},
		"ha-noi":  {"toan": {120, 32, 3}, "van": {120, 6, 2}, "anh": {60, 40, 0}},
		"tp-hcm":  {"toan": {120, 28, 4}, "van": {120, 8, 2}, "anh": {90, 40, 0}},
		"da-nang": {"toan": {120, 35, 2}, "van": {120, 6, 2}, "anh": {60, 45, 0}},
	}
	for structID, subjects := range want {
		for subj, w := range subjects {
			eqs, spec := buildExamStructure(qs, subj, structID, rand.New(rand.NewSource(7)))
			if spec.Minutes != w[0] || spec.ShortCount != w[1] || spec.EssayCount != w[2] {
				t.Fatalf("%s/%s spec sai: %+v muốn %v", structID, subj, spec, w)
			}
			essays, total := 0, 0.0
			seen := map[string]bool{}
			for _, eq := range eqs {
				total += eq.Points
				if isEssayType(eq.Question.Type) {
					essays++
				}
				if seen[eq.Question.ID] {
					t.Fatalf("%s/%s đề trùng câu %s", structID, subj, eq.Question.ID)
				}
				seen[eq.Question.ID] = true
				if eq.Question.Subject != subj {
					t.Fatalf("%s/%s lẫn môn %s", structID, subj, eq.Question.Subject)
				}
			}
			if len(eqs) != w[1]+w[2] || essays != w[2] {
				t.Fatalf("%s/%s phải %d câu/%d tự luận, được %d/%d", structID, subj, w[1]+w[2], w[2], len(eqs), essays)
			}
			if total < 9.99 || total > 10.01 {
				t.Fatalf("%s/%s tổng điểm phải 10, được %v", structID, subj, total)
			}
		}
	}
	// Cấu trúc lạ -> chung; metadata có ghi chú tham khảo.
	if structureByID("khong-co").ID != "chung" {
		t.Fatal("cấu trúc lạ phải về chung")
	}
	for _, info := range examStructuresInfo() {
		if !strings.Contains(info["note"].(string), "tham khảo") {
			t.Fatalf("cấu trúc %v thiếu ghi chú tham khảo", info["id"])
		}
	}
}

func TestMixedAndProgressive(t *testing.T) {
	_, qs := fakeBank()
	rng := rand.New(rand.NewSource(3))
	mixed := buildMixed(qs, "toan", rng)
	if len(mixed) != 20 {
		t.Fatalf("hỗn hợp Toán phải 20 câu, được %d", len(mixed))
	}
	topics := map[string]bool{}
	for _, eq := range mixed {
		topics[eq.Question.Topic] = true
		if eq.Question.Subject != "toan" {
			t.Fatal("hỗn hợp một môn không được lẫn môn")
		}
	}
	if len(topics) < 3 {
		t.Fatalf("hỗn hợp phải trộn nhiều chuyên đề, được %v", topics)
	}
	all := buildMixedAll(qs, rng)
	bySubject := map[string]int{}
	for _, eq := range all {
		bySubject[eq.Question.Subject]++
	}
	if len(all) != 30 || bySubject["toan"] != 10 || bySubject["van"] != 10 || bySubject["anh"] != 10 {
		t.Fatalf("tổng hợp 3 môn phải 10 câu/môn: %d %v", len(all), bySubject)
	}
	// Luyện tăng dần: mức độ không giảm dần.
	prog := buildPractice(qs, "toan", "toan-t0", "", 20, rng, true)
	rank := map[string]int{}
	for i, lv := range levelOrder {
		rank[lv] = i
	}
	for i := 1; i < len(prog); i++ {
		if rank[prog[i].Question.Level] < rank[prog[i-1].Question.Level] {
			t.Fatalf("tăng dần bị giảm mức ở câu %d: %s -> %s", i, prog[i-1].Question.Level, prog[i].Question.Level)
		}
	}
	if rank[prog[0].Question.Level] != 0 || rank[prog[len(prog)-1].Question.Level] != 3 {
		t.Fatal("tăng dần phải bắt đầu nhận biết, kết thúc vận dụng cao")
	}
	// Mặc định (không tăng dần) vẫn đủ số câu.
	if got := buildPractice(qs, "toan", "", "", 10, rng, false); len(got) != 10 {
		t.Fatalf("luyện thường phải 10 câu, được %d", len(got))
	}
}

func TestSpacedRepetitionStages(t *testing.T) {
	a := fakeApp(t)
	now := time.Date(2026, 12, 27, 9, 0, 0, 0, time.Local)
	wrong := []AnswerRec{{QuestionID: "q1", Subject: "toan", Topic: "toan-t0", Level: "nhan-biet"}}
	right := []AnswerRec{{QuestionID: "q1", Correct: true}}
	a.updateWrongBookLocked("hs-1", wrong, now)
	e := a.store.WrongBook["hs-1"][0]
	if e.ReviewStage != 0 || e.dueOn(now) || !e.dueOn(now.AddDate(0, 0, 1)) {
		t.Fatalf("sai lần đầu: stage0 hẹn ngày mai, được %+v", e)
	}
	// Đúng khi chưa đến hạn: không đổi.
	a.updateWrongBookLocked("hs-1", right, now)
	if a.store.WrongBook["hs-1"][0].ReviewStage != 0 {
		t.Fatal("đúng trước hạn không được lên stage")
	}
	// Lên stage 1 (+3), stage 2 (+7), stage 3 (+7), đúng nữa -> ra sổ.
	day := now.AddDate(0, 0, 1)
	for _, wantStage := range []int{1, 2, 3} {
		a.updateWrongBookLocked("hs-1", right, day)
		e = a.store.WrongBook["hs-1"][0]
		if e.ReviewStage != wantStage {
			t.Fatalf("muốn stage %d, được %+v", wantStage, e)
		}
		if e.dueOn(day) || !e.dueOn(day.AddDate(0, 0, reviewIntervals[wantStage])) {
			t.Fatalf("stage %d hẹn sai: %+v", wantStage, e)
		}
		day = day.AddDate(0, 0, reviewIntervals[wantStage])
	}
	a.updateWrongBookLocked("hs-1", right, day)
	if len(a.store.WrongBook["hs-1"]) != 0 {
		t.Fatal("đúng ở stage cuối phải ra khỏi sổ")
	}
	// Sai ở stage cao -> reset stage 0 hẹn ngày mai.
	a.store.WrongBook["hs-1"] = []WrongEntry{{QuestionID: "q2", WrongCount: 3, ReviewStage: 2,
		NextReview: now.AddDate(0, 0, -1)}}
	a.updateWrongBookLocked("hs-1", []AnswerRec{{QuestionID: "q2"}}, now)
	e = a.store.WrongBook["hs-1"][0]
	if e.ReviewStage != 0 || e.WrongCount != 4 || e.dueOn(now) || !e.dueOn(now.AddDate(0, 0, 1)) {
		t.Fatalf("sai phải reset stage 0 hẹn ngày mai: %+v", e)
	}
	// dueWrongEntries chỉ lấy câu đến hạn.
	a.store.WrongBook["hs-1"] = append(a.store.WrongBook["hs-1"],
		WrongEntry{QuestionID: "q3", WrongCount: 1}) // dữ liệu cũ: đến hạn ngay
	due := a.dueWrongEntries("hs-1", now)
	if len(due) != 1 || due[0].QuestionID != "q3" {
		t.Fatalf("đến hạn hôm nay phải là q3 (dữ liệu cũ), được %+v", due)
	}
}

func TestOldDataCompat(t *testing.T) {
	// Store v0.1: wrong entry không có next_review/review_stage,
	// question không có passage/items/rubric, attempt cũ giữ nguyên.
	raw := `{"students":[{"id":"hs-1","name":"Minh Anh","exam_date":"2027-06-01"}],
	"attempts":[{"id":"bai-1","student_id":"hs-1","kind":"thi-thu","subject":"toan",
	"finished_at":"2026-12-20T10:00:00+07:00","score10":7.5,"correct":30,"total":40,"answers":[]}],
	"wrong_book":{"hs-1":[{"question_id":"q-cu","subject":"toan","topic":"toan-t0",
	"level":"nhan-biet","wrong_count":2,"last_wrong":"2026-12-20T10:00:00+07:00"}]},
	"marked":{},"personal_questions":[{"id":"ai-1","subject":"toan","topic":"toan-t0",
	"level":"nhan-biet","type":"trac-nghiem","question":"1+1?","options":["A. 1","B. 2"],
	"answer":"B","explanation":"2","personal":true}]}`
	var store Store
	if err := json.Unmarshal([]byte(raw), &store); err != nil {
		t.Fatal(err)
	}
	if len(store.Attempts) != 1 || store.Attempts[0].Score10 != 7.5 {
		t.Fatalf("tiến độ cũ phải giữ nguyên: %+v", store.Attempts)
	}
	e := store.WrongBook["hs-1"][0]
	if !e.dueOn(time.Now()) {
		t.Fatal("câu sai dữ liệu cũ phải đến hạn ngay")
	}
	if store.PersonalQuestions[0].Passage != "" || store.PersonalQuestions[0].Items != nil {
		t.Fatal("câu cũ không có field mới phải đọc được")
	}
	// Ghi lại rồi đọc lại: field mới xuất hiện, dữ liệu cũ không mất.
	out, _ := json.Marshal(store)
	var again Store
	if err := json.Unmarshal(out, &again); err != nil || len(again.WrongBook["hs-1"]) != 1 {
		t.Fatalf("round-trip dữ liệu cũ: %v %+v", err, again.WrongBook)
	}
}

func TestPublicQuestionNewFieldsNoAnswer(t *testing.T) {
	a := fakeApp(t)
	for _, id := range []string{"van-dh-1", "van-vd-1", "anh-dk-1", "toan-ds-1"} {
		q, ok := a.questionByID(id)
		if !ok {
			t.Fatalf("thiếu câu %s", id)
		}
		pub := a.publicQ(ExamQuestion{q, 1})
		raw, _ := json.Marshal(pub)
		if strings.Contains(string(raw), `"answer"`) || strings.Contains(string(raw), `"explanation"`) {
			t.Fatalf("%s lộ answer/explanation: %s", id, raw)
		}
		if q.Answer != "" && strings.Contains(string(raw), q.Answer) && id != "van-dh-1" {
			// van-dh-1 answer "B" trùng chữ cái trong options nên bỏ qua.
			t.Fatalf("%s lộ nội dung đáp án: %s", id, raw)
		}
		switch id {
		case "van-dh-1":
			if pub.Passage == "" || pub.GroupID != "van-dh-g1" {
				t.Fatalf("doc-hieu phải có passage/group: %+v", pub)
			}
		case "van-vd-1":
			if len(pub.Rubric) != 3 {
				t.Fatalf("viet-doan phải có rubric: %+v", pub)
			}
		case "anh-dk-1":
			if pub.Blanks != 2 || pub.Passage == "" {
				t.Fatalf("dien-khuyet phải có blanks=2 + passage: %+v", pub)
			}
		case "toan-ds-1":
			if len(pub.Items) != 4 {
				t.Fatalf("dung-sai phải có 4 items: %+v", pub)
			}
		}
	}
}

func TestSessionAPINewModes(t *testing.T) {
	a := fakeApp(t)
	// Câu sai dữ liệu cũ (đến hạn ngay) cho chế độ ôn đến hạn.
	a.store.WrongBook["hs-1"] = []WrongEntry{{QuestionID: "toan-t0-q0", Subject: "toan",
		Topic: "toan-t0", Level: "nhan-biet", WrongCount: 1}}
	srv := httptest.NewServer(a.routes())
	defer srv.Close()
	start := func(body string) (int, map[string]any) {
		resp, err := http.Post(srv.URL+"/api/session/start", "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var out map[string]any
		json.NewDecoder(resp.Body).Decode(&out)
		return resp.StatusCode, out
	}
	// Thi thử cấu trúc Hà Nội môn Anh: 40 câu 60 phút.
	code, sess := start(`{"kind":"thi-thu","subject":"anh","structure":"ha-noi","student_id":"hs-1"}`)
	if code != 200 || sess["minutes"].(float64) != 60 || len(sess["questions"].([]any)) != 40 ||
		sess["structure"] != "ha-noi" || !strings.Contains(sess["structure_note"].(string), "tham khảo") {
		t.Fatalf("thi thử ha-noi sai: %d %+v", code, sess)
	}
	// Hỗn hợp một môn + tổng hợp 3 môn.
	_, sess = start(`{"kind":"hon-hop","subject":"toan","student_id":"hs-1"}`)
	if sess["minutes"].(float64) != 30 || len(sess["questions"].([]any)) != 20 {
		t.Fatalf("hỗn hợp Toán sai: %+v", sess)
	}
	_, sess = start(`{"kind":"hon-hop","subject":"tat-ca","student_id":"hs-1"}`)
	if sess["minutes"].(float64) != 45 || len(sess["questions"].([]any)) != 30 {
		t.Fatalf("tổng hợp 3 môn sai: %+v", sess)
	}
	// Luyện tăng dần qua API.
	_, sess = start(`{"kind":"luyen","subject":"toan","topic":"toan-t0","order":"tang-dan","count":20,"student_id":"hs-1"}`)
	rank := map[string]int{}
	for i, lv := range levelOrder {
		rank[lv] = i
	}
	qs := sess["questions"].([]any)
	for i := 1; i < len(qs); i++ {
		prev := qs[i-1].(map[string]any)["level"].(string)
		cur := qs[i].(map[string]any)["level"].(string)
		if rank[cur] < rank[prev] {
			t.Fatalf("API tăng dần bị giảm mức: %s -> %s", prev, cur)
		}
	}
	// Ôn câu sai đến hạn: đúng 1 câu cũ; nộp đúng -> lên stage 1.
	code, sess = start(`{"kind":"on-cau-sai","student_id":"hs-1"}`)
	if code != 200 || len(sess["questions"].([]any)) != 1 {
		t.Fatalf("ôn đến hạn sai: %d %+v", code, sess)
	}
	resp, err := http.Post(srv.URL+"/api/session/submit", "application/json",
		strings.NewReader(`{"student_id":"hs-1","kind":"on-cau-sai","subject":"toan",
		"answers":[{"question_id":"toan-t0-q0","given":"1","points":10}]}`))
	if err != nil {
		t.Fatal(err)
	}
	var result map[string]any
	json.NewDecoder(resp.Body).Decode(&result)
	resp.Body.Close()
	if result["wrong_due_count"].(float64) != 0 {
		t.Fatalf("nộp đúng câu đến hạn xong không còn câu đến hạn: %+v", result)
	}
	if e := a.store.WrongBook["hs-1"][0]; e.ReviewStage != 1 {
		t.Fatalf("đúng khi ôn phải lên stage 1: %+v", e)
	}
	// Progress trả wrong_due_count; bootstrap có cấu trúc đề + types.
	resp, err = http.Get(srv.URL + "/api/progress?student_id=hs-1")
	if err != nil {
		t.Fatal(err)
	}
	var prog map[string]any
	json.NewDecoder(resp.Body).Decode(&prog)
	resp.Body.Close()
	if prog["wrong_due_count"].(float64) != 0 || len(prog["wrong_book"].([]any)) != 1 {
		t.Fatalf("progress sai: %+v", prog["wrong_due_count"])
	}
	resp, err = http.Get(srv.URL + "/api/bootstrap")
	if err != nil {
		t.Fatal(err)
	}
	var boot map[string]any
	json.NewDecoder(resp.Body).Decode(&boot)
	resp.Body.Close()
	if boot["version"] != "0.3.0" || len(boot["exam_structures"].([]any)) != 4 ||
		boot["types"].(map[string]any)["dung-sai"] == nil {
		t.Fatalf("bootstrap v0.3 sai: version=%v structures=%v", boot["version"], boot["exam_structures"])
	}
}

func TestEmbeddedBankSize(t *testing.T) {
	var qs []Question
	if err := json.Unmarshal(embeddedQuestions, &qs); err != nil {
		t.Fatal(err)
	}
	if len(qs) < 970 {
		t.Fatalf("ngân hàng nhúng phải >=970 câu, được %d", len(qs))
	}
	var topics []Topic
	if err := json.Unmarshal(embeddedTopics, &topics); err != nil || len(topics) == 0 {
		t.Fatalf("topics nhúng: %v %d", err, len(topics))
	}
	// Mọi câu trong ngân hàng phải chấm được (không lỗi dạng lạ) và
	// câu dạng mới phải có đủ dữ liệu tối thiểu.
	for _, q := range qs {
		if !isShortType(q.Type) && !isEssayType(q.Type) {
			t.Fatalf("câu %s dạng lạ %q", q.ID, q.Type)
		}
		if q.Answer == "" {
			t.Fatalf("câu %s thiếu đáp án", q.ID)
		}
	}
}

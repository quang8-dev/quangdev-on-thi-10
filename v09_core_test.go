package main

import (
	"bytes"
	"encoding/json"
	"math"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func v09Mux(a *App) http.Handler {
	mux := http.NewServeMux()
	a.registerV09Core(mux)
	return mux
}

func v09Call(t *testing.T, h http.Handler, method, path string, body any, token string) (int, map[string]any, string) {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	if token != "" {
		req.Header.Set("X-Token", token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	raw := rec.Body.String()
	var out map[string]any
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		t.Fatalf("%s %s: JSON không đọc được (%v): %s", method, path, err, raw)
	}
	return rec.Code, out, raw
}

func TestV09CoreProvincesAndExam(t *testing.T) {
	if len(v09Provinces) < 8 {
		t.Fatalf("cần ít nhất 8 cấu trúc tỉnh/thành, có %d", len(v09Provinces))
	}
	for _, id := range []string{"chung", "ha-noi", "tp-hcm", "da-nang", "can-tho", "hai-phong", "nghe-an", "thanh-hoa"} {
		p, ok := v09ProvinceByID(id)
		if !ok {
			t.Fatalf("thiếu cấu trúc %s", id)
		}
		if p.Official || !strings.Contains(p.Disclaimer, "KHÔNG") {
			t.Fatalf("%s phải ghi rõ mô phỏng không chính thức", id)
		}
		for _, subj := range []string{"toan", "van", "anh"} {
			spec, ok := p.Subjects[subj]
			if !ok || spec.TotalCount != spec.ShortCount+spec.EssayCount || spec.TotalPoints != 10 || spec.Minutes <= 0 {
				t.Fatalf("%s/%s spec sai: %+v", id, subj, spec)
			}
		}
	}
	// Mọi cấu trúc dựng đúng số câu + tổng điểm 10 từ ngân hàng giả lập.
	_, qs := fakeBank()
	for _, p := range v09Provinces {
		for _, subj := range []string{"toan", "van", "anh"} {
			spec := p.Subjects[subj]
			eqs, err := v09BuildProvinceExam(qs, subj, spec, rand.New(rand.NewSource(7)))
			if err != nil {
				t.Fatalf("%s/%s: %v", p.ID, subj, err)
			}
			if len(eqs) != spec.TotalCount {
				t.Fatalf("%s/%s: %d câu, cần %d", p.ID, subj, len(eqs), spec.TotalCount)
			}
			total := 0.0
			seen := map[string]bool{}
			for _, eq := range eqs {
				total += eq.Points
				if seen[eq.Question.ID] {
					t.Fatalf("%s/%s trùng câu %s", p.ID, subj, eq.Question.ID)
				}
				seen[eq.Question.ID] = true
				if eq.Question.Subject != subj {
					t.Fatalf("%s/%s lẫn môn %s", p.ID, subj, eq.Question.Subject)
				}
			}
			if math.Abs(total-10) > 1e-9 {
				t.Fatalf("%s/%s tổng điểm %v, cần 10", p.ID, subj, total)
			}
		}
	}
	// Thiếu câu: lỗi rõ, không phát đề thiếu.
	if _, err := v09BuildProvinceExam(qs[:5], "toan", v09Provinces[0].Subjects["toan"], rand.New(rand.NewSource(1))); err == nil {
		t.Fatal("ngân hàng thiếu câu phải trả lỗi")
	}

	a := fakeApp(t)
	h := v09Mux(a)
	code, out, _ := v09Call(t, h, "GET", "/api/v09/provinces", nil, "")
	if code != 200 || out["official"] != false {
		t.Fatalf("provinces: %d %+v", code, out)
	}
	body := map[string]any{"province_id": "nghe-an", "subject": "toan", "seed": 42}
	code, out, raw := v09Call(t, h, "POST", "/api/v09/province-exam", body, "")
	if code != 200 {
		t.Fatalf("province-exam: %d %s", code, raw)
	}
	if out["minutes"].(float64) != 120 || out["official"] != false {
		t.Fatalf("metadata đề sai: %+v", out)
	}
	questions := out["questions"].([]any)
	if len(questions) != 29 { // Nghệ An Toán mô phỏng: 25 ngắn + 4 tự luận
		t.Fatalf("đề Nghệ An Toán %d câu, cần 29", len(questions))
	}
	if strings.Contains(raw, `"answer":`) || strings.Contains(raw, `"explanation":`) {
		t.Fatal("đề theo tỉnh không được lộ đáp án/giải thích")
	}
	// Cùng seed -> cùng đề (thứ tự id giống nhau).
	_, out2, _ := v09Call(t, h, "POST", "/api/v09/province-exam", body, "")
	q2 := out2["questions"].([]any)
	for i := range questions {
		if questions[i].(map[string]any)["id"] != q2[i].(map[string]any)["id"] {
			t.Fatalf("cùng seed phải cho cùng đề, lệch ở câu %d", i)
		}
	}
	if code, _, _ := v09Call(t, h, "POST", "/api/v09/province-exam",
		map[string]any{"province_id": "khong-co", "subject": "toan"}, ""); code != 400 {
		t.Fatalf("tỉnh lạ phải 400, được %d", code)
	}
	if code, _, _ := v09Call(t, h, "POST", "/api/v09/province-exam",
		map[string]any{"province_id": "ha-noi", "subject": "ly"}, ""); code != 400 {
		t.Fatalf("môn lạ phải 400, được %d", code)
	}
}

func TestV09CorePrediction(t *testing.T) {
	now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.Local)
	var attempts []Attempt
	// Toán tiến bộ dần, bài gần đây điểm cao; Văn ít bài; Anh chưa có.
	scores := []float64{5, 5.5, 6, 6.5, 7, 7.5, 8, 8}
	for i, s := range scores {
		attempts = append(attempts, Attempt{StudentID: "hs-1", Kind: "thi-thu",
			Subject: "toan", Score10: s, Total: 40,
			FinishedAt: now.AddDate(0, 0, -7*(len(scores)-1-i))})
	}
	attempts = append(attempts, Attempt{StudentID: "hs-1", Kind: "luyen",
		Subject: "van", Score10: 6, Total: 10, FinishedAt: now.AddDate(0, 0, -1)})
	rep := v09Predict("hs-1", attempts, map[string]float64{"toan": 8, "van": 7.5, "anh": 8}, now)
	toan := rep.Subjects[0]
	if toan.Predicted == nil || *toan.Predicted <= toan.SimpleAvg {
		t.Fatalf("trọng số gần đây phải kéo dự đoán lên trên trung bình thường: %+v", toan)
	}
	if toan.Lower == nil || toan.Upper == nil || *toan.Lower > *toan.Predicted || *toan.Upper < *toan.Predicted {
		t.Fatalf("khoảng tin cậy sai: %+v", toan)
	}
	if toan.Trend != "tang" || toan.TrendPer30Days <= 0 {
		t.Fatalf("xu hướng phải tăng: %+v", toan)
	}
	if toan.Confidence != "cao" || toan.ChanceTarget == nil {
		t.Fatalf("8 bài thi thử phải tin cậy cao + có xác suất mục tiêu: %+v", toan)
	}
	anh := rep.Subjects[2]
	if anh.Predicted != nil || anh.Attempts != 0 {
		t.Fatalf("chưa có bài thì predicted phải nil: %+v", anh)
	}
	if rep.Overall == nil {
		t.Fatal("overall phải có khi ít nhất một môn có dữ liệu")
	}

	a := fakeApp(t)
	a.store.Attempts = attempts
	a.store.Students[0].TargetScores = map[string]float64{"toan": 8}
	code, out, raw := v09Call(t, v09Mux(a), "GET", "/api/v09/score-prediction?student_id=hs-1", nil, "")
	if code != 200 || out["overall_predicted"] == nil || len(out["subjects"].([]any)) != 3 {
		t.Fatalf("prediction handler: %d %s", code, raw)
	}
	if code, _, _ := v09Call(t, v09Mux(a), "GET", "/api/v09/score-prediction?student_id=khong-co", nil, ""); code != 404 {
		t.Fatalf("học sinh lạ phải 404, được %d", code)
	}
}

func TestV09CoreRoadmap(t *testing.T) {
	now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.Local)
	topics, _ := fakeBank()
	st := Student{ID: "hs-1", Name: "Minh Anh", DailyGoalMin: 60, ReminderAt: "19:00",
		ExamDate: now.AddDate(0, 0, 120).Format("2006-01-02")}
	var recs []AnswerRec
	for i := 0; i < 10; i++ {
		recs = append(recs, AnswerRec{QuestionID: "x", Subject: "toan", Topic: "toan-t0",
			Correct: i < 3, Points: map[bool]float64{true: 1, false: 0}[i < 3], MaxPoints: 1})
	}
	attempts := []Attempt{{StudentID: "hs-1", Subject: "toan", Kind: "thi-thu",
		Score10: 5, Total: 10, FinishedAt: now, Answers: recs}}
	wrong := []WrongEntry{{QuestionID: "toan-t0-q0", Subject: "toan", Topic: "toan-t0",
		WrongCount: 3, LastWrong: now, NextReview: now}}
	for _, days := range []int{30, 60, 90} {
		plan := v09BuildRoadmapPlan(v09RoadmapInput{Student: st, Topics: topics,
			Attempts: attempts, Wrong: wrong, Days: days, Now: now})
		if plan.PlanDays != days || len(plan.Days) != days || len(plan.Reminders) != days {
			t.Fatalf("lộ trình %d ngày sai độ dài: plan=%d days=%d reminders=%d",
				days, plan.PlanDays, len(plan.Days), len(plan.Reminders))
		}
		if plan.DaysLeft != 120 || plan.ExamAssumed {
			t.Fatalf("đếm ngược sai: %+v", plan.DaysLeft)
		}
		wantCheckpoints := days / 7
		if len(plan.Checkpoints) != wantCheckpoints {
			t.Fatalf("lộ trình %d ngày: %d kiểm tra định kỳ, cần %d", days, len(plan.Checkpoints), wantCheckpoints)
		}
		for _, cp := range plan.Checkpoints {
			if cp.DayIndex%7 != 0 || cp.CheckpointOf == "" {
				t.Fatalf("checkpoint sai vị trí/môn: %+v", cp)
			}
		}
		if len(plan.Weeks) != (days+6)/7 {
			t.Fatalf("số tuần sai: %d", len(plan.Weeks))
		}
		if len(plan.FocusTopics) == 0 || plan.FocusTopics[0].TopicID != "toan-t0" {
			t.Fatalf("chuyên đề yếu nhất phải đứng đầu focus: %+v", plan.FocusTopics)
		}
		if plan.Days[0].Reminder.Time != "19:00" || len(plan.Days[0].Items) == 0 {
			t.Fatalf("ngày đầu thiếu nhắc/nhiệm vụ: %+v", plan.Days[0])
		}
	}
	// Ngày thi gần hơn kỳ yêu cầu: rút kế hoạch tới ngày thi, ngày cuối là ngày thi.
	st.ExamDate = now.AddDate(0, 0, 10).Format("2006-01-02")
	plan := v09BuildRoadmapPlan(v09RoadmapInput{Student: st, Topics: topics, Days: 90, Now: now})
	if plan.PlanDays != 11 || plan.Days[10].Phase != "Ngày thi" || plan.Days[10].DaysToExam != 0 {
		t.Fatalf("rút kế hoạch theo ngày thi sai: planDays=%d last=%+v", plan.PlanDays, plan.Days[len(plan.Days)-1])
	}
	// Chưa đặt ngày thi: giả định cuối kỳ.
	st.ExamDate = ""
	plan = v09BuildRoadmapPlan(v09RoadmapInput{Student: st, Topics: topics, Days: 30, Now: now})
	if !plan.ExamAssumed || plan.PlanDays != 30 {
		t.Fatalf("giả định ngày thi sai: %+v", plan.ExamAssumed)
	}

	a := fakeApp(t) // ngày thi +30 ngày
	h := v09Mux(a)
	code, out, raw := v09Call(t, h, "POST", "/api/v09/roadmap",
		map[string]any{"student_id": "hs-1", "days": 30}, "")
	if code != 200 || out["plan_days"].(float64) != 30 || len(out["days"].([]any)) != 30 {
		t.Fatalf("roadmap handler: %d %s", code, raw)
	}
	if code, _, _ := v09Call(t, h, "POST", "/api/v09/roadmap",
		map[string]any{"student_id": "hs-1", "days": 45}, ""); code != 400 {
		t.Fatalf("days=45 phải 400, được %d", code)
	}
	code, out, _ = v09Call(t, h, "GET", "/api/v09/roadmap?student_id=hs-1&days=60", nil, "")
	if code != 200 || out["requested_days"].(float64) != 60 {
		t.Fatalf("roadmap GET sai: %d %+v", code, out["requested_days"])
	}
}

func TestV09CoreWrongAdvanced(t *testing.T) {
	now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.Local)
	q := Question{ID: "q1", Subject: "toan", Topic: "toan-t0", Level: "thong-hieu", Type: "trac-nghiem"}
	st := v09WrongState{StudentID: "hs-1"}
	st = v09ApplyWrongReview(st, q, true, now)
	st = v09ApplyWrongReview(st, q, true, now)
	if st.Streak != 2 || st.Graduated {
		t.Fatalf("2 lần đúng chưa tốt nghiệp: %+v", st)
	}
	st = v09ApplyWrongReview(st, q, false, now)
	if st.Streak != 0 || st.Graduated {
		t.Fatalf("sai phải reset streak: %+v", st)
	}
	for i := 0; i < 3; i++ {
		st = v09ApplyWrongReview(st, q, true, now)
	}
	if st.Streak != 3 || !st.Graduated || !st.NextDueAt.IsZero() {
		t.Fatalf("đủ 3 liên tiếp phải tốt nghiệp: %+v", st)
	}

	a := fakeApp(t)
	// Hai câu sai: một quá hạn sai nhiều (ưu tiên trước), một chưa đến hạn.
	a.store.WrongBook["hs-1"] = []WrongEntry{
		{QuestionID: "toan-t0-q0", Subject: "toan", Topic: "toan-t0", Level: "nhan-biet",
			WrongCount: 5, LastWrong: now.AddDate(0, 0, -10), NextReview: now.AddDate(0, 0, -3)},
		{QuestionID: "anh-t0-q0", Subject: "anh", Topic: "anh-t0", Level: "nhan-biet",
			WrongCount: 1, LastWrong: now, NextReview: now.AddDate(0, 0, 5)},
	}
	h := v09Mux(a)
	code, out, raw := v09Call(t, h, "GET", "/api/v09/wrong-advanced?student_id=hs-1", nil, "")
	if code != 200 {
		t.Fatalf("wrong-advanced: %d %s", code, raw)
	}
	queue := out["queue"].([]any)
	if len(queue) != 2 || queue[0].(map[string]any)["question"].(map[string]any)["id"] != "toan-t0-q0" {
		t.Fatalf("hàng đợi phải ưu tiên quá hạn/sai nhiều trước: %s", raw)
	}
	if strings.Contains(raw, `"answer":`) {
		t.Fatal("hàng đợi câu sai không được lộ đáp án")
	}
	groups := out["groups"].(map[string]any)
	for _, k := range []string{"by_topic", "by_type", "by_subject", "by_level"} {
		if len(groups[k].([]any)) == 0 {
			t.Fatalf("thiếu gom nhóm %s", k)
		}
	}
	review := func(correct bool) map[string]any {
		code, out, raw := v09Call(t, h, "POST", "/api/v09/wrong-advanced/review",
			map[string]any{"student_id": "hs-1", "question_id": "toan-t0-q0", "correct": correct}, "")
		if code != 200 {
			t.Fatalf("review: %d %s", code, raw)
		}
		return out
	}
	if out := review(true); out["streak"].(float64) != 1 || out["graduated"] != false {
		t.Fatalf("streak 1 sai: %+v", out)
	}
	if out := review(false); out["streak"].(float64) != 0 {
		t.Fatalf("sai phải reset streak qua handler: %+v", out)
	}
	review(true)
	review(true)
	out = review(true)
	if out["graduated"] != true || out["queue_left"].(float64) != 1 {
		t.Fatalf("tốt nghiệp sau 3 liên tiếp sai: %+v", out)
	}
	for _, e := range a.store.WrongBook["hs-1"] {
		if e.QuestionID == "toan-t0-q0" {
			t.Fatal("câu tốt nghiệp phải bị xóa khỏi sổ sai cũ")
		}
	}
	// Ôn lại câu đã tốt nghiệp: 404. Chấm bằng given cho câu còn lại.
	if code, _, _ := v09Call(t, h, "POST", "/api/v09/wrong-advanced/review",
		map[string]any{"student_id": "hs-1", "question_id": "toan-t0-q0", "correct": true}, ""); code != 404 {
		t.Fatalf("ôn câu đã tốt nghiệp phải 404, được %d", code)
	}
	code, out, raw = v09Call(t, h, "POST", "/api/v09/wrong-advanced/review",
		map[string]any{"student_id": "hs-1", "question_id": "anh-t0-q0", "given": "B"}, "")
	if code != 200 || out["correct"] != true || out["streak"].(float64) != 1 {
		t.Fatalf("chấm bằng given sai: %d %s", code, raw)
	}
	// Bền vững: file riêng tồn tại và đọc lại được streak/tốt nghiệp.
	if _, err := os.Stat(filepath.Join(a.dataDir, v09CoreFile)); err != nil {
		t.Fatalf("thiếu file trạng thái v09-core.json: %v", err)
	}
	v09CoreMu.Lock()
	state := v09LoadStateLocked(a.dataDir)
	v09CoreMu.Unlock()
	if !state.Wrong["hs-1"]["toan-t0-q0"].Graduated || state.Wrong["hs-1"]["anh-t0-q0"].Streak != 1 {
		t.Fatalf("trạng thái bền sai: %+v", state.Wrong["hs-1"])
	}
}

func TestV09CorePlansEntitlement(t *testing.T) {
	if len(v09Tiers) != 3 {
		t.Fatalf("cần 3 gói học sinh/giáo viên/trung tâm, có %d", len(v09Tiers))
	}
	for _, tier := range v09Tiers {
		if tier.PriceVND <= 0 || !strings.Contains(tier.PriceNote, "chờ chốt") || !tier.MonthlyPacks {
			t.Fatalf("gói %s thiếu giá gợi ý chờ chốt/gói đề tháng: %+v", tier.ID, tier)
		}
	}
	trial := LicenseStatus{State: stateTrial, Plan: "trial", CanManage: true, KeyLabel: keyLabel()}
	ent := v09CheckEntitlement(trial, "lop-hoc", 30, 2)
	if !ent.Allowed || ent.CurrentTier != "trial" {
		t.Fatalf("trial đầy đủ như giáo viên phải được dùng lop-hoc: %+v", ent)
	}
	ent = v09CheckEntitlement(trial, "quan-ly-trung-tam", 30, 2)
	if ent.Allowed || ent.UpgradeTo != "center" {
		t.Fatalf("trial không gồm quản lý trung tâm, phải gợi ý center: %+v", ent)
	}
	student := LicenseStatus{State: stateActive, Plan: "1y", CanManage: true}
	if ent = v09CheckEntitlement(student, "de-tinh", 1, 0); !ent.Allowed || ent.CurrentTier != "student" {
		t.Fatalf("key thời hạn cũ = gói học sinh, được dùng de-tinh: %+v", ent)
	}
	if ent = v09CheckEntitlement(student, "giao-bai", 1, 0); ent.Allowed || ent.UpgradeTo != "teacher" {
		t.Fatalf("học sinh không được giao-bai: %+v", ent)
	}
	if ent = v09CheckEntitlement(student, "de-tinh", 5, 0); ent.Allowed || ent.WithinLimits {
		t.Fatalf("học sinh vượt 1 hồ sơ phải bị chặn giới hạn: %+v", ent)
	}
	teacher := LicenseStatus{State: stateActive, Plan: "teacher-1y", CanManage: true}
	if ent = v09CheckEntitlement(teacher, "giao-bai", 60, 5); !ent.Allowed || ent.CurrentTier != "teacher" {
		t.Fatalf("key teacher-* phải mở gói giáo viên: %+v", ent)
	}
	center := LicenseStatus{State: stateActive, Plan: "center-1y", CanManage: true}
	if ent = v09CheckEntitlement(center, "quan-ly-trung-tam", 500, 30); !ent.Allowed {
		t.Fatalf("key center-* phải mở quản lý trung tâm: %+v", ent)
	}
	locked := LicenseStatus{State: stateLocked, Plan: "1y", CanManage: false}
	if ent = v09CheckEntitlement(locked, "luyen-co-ban", 1, 0); !ent.Allowed {
		t.Fatalf("hết hạn vẫn luyện cơ bản: %+v", ent)
	}
	if ent = v09CheckEntitlement(locked, "de-tinh", 1, 0); ent.Allowed || ent.CurrentTier != "basic" {
		t.Fatalf("hết hạn phải khóa tính năng nâng cao: %+v", ent)
	}
	if ent = v09CheckEntitlement(trial, "tinh-nang-la", 1, 0); ent.Allowed || ent.FeatureKnown {
		t.Fatalf("tính năng lạ phải bị từ chối rõ: %+v", ent)
	}
	if keyLabel() == "DEV" && ent.DevKeyWarning == "" {
		t.Fatal("khóa DEV phải có cảnh báo đổi khóa chính thức")
	}

	a := fakeApp(t) // trial mới
	h := v09Mux(a)
	code, out, raw := v09Call(t, h, "GET", "/api/v09/plans", nil, "")
	if code != 200 || len(out["tiers"].([]any)) != 3 || out["current_tier"] != "trial" {
		t.Fatalf("plans handler: %d %s", code, raw)
	}
	code, out, raw = v09Call(t, h, "POST", "/api/v09/entitlement/check",
		map[string]any{"feature": "lo-trinh-30-60-90"}, "")
	if code != 200 || out["allowed"] != true {
		t.Fatalf("entitlement handler: %d %s", code, raw)
	}
}

func v09TestPack() v09PackInput {
	qs := []Question{
		{ID: "pack-2026-07-toan-1", Subject: "toan", Topic: "toan-t0", Level: "thong-hieu",
			Type: "trac-nghiem", Question: "2+2 bằng mấy?", Options: []string{"A. 3", "B. 4", "C. 5", "D. 6"},
			Answer: "B", Explanation: "2+2=4"},
		{ID: "pack-2026-07-anh-1", Subject: "anh", Topic: "anh-t0", Level: "nhan-biet",
			Type: "trac-nghiem", Question: "Choose: I ___ a student.", Options: []string{"A. am", "B. is", "C. are", "D. be"},
			Answer: "A", Explanation: "I am"},
	}
	return v09PackInput{PackID: "goi-de-2026-07", Name: "Gói đề tháng 7/2026",
		Version: "2026.07.1", Month: "2026-07", ReleasedAt: "2026-07-01",
		Description: "Gói đề cập nhật hằng tháng", Questions: qs,
		ChecksumSHA256: v09PackChecksum(qs)}
}

func TestV09CoreQuestionPacks(t *testing.T) {
	pack := v09TestPack()
	if errs, _, computed := v09ValidatePack(pack, map[string]bool{}); len(errs) != 0 || computed != pack.ChecksumSHA256 {
		t.Fatalf("gói hợp lệ bị báo lỗi: %v", errs)
	}
	bad := pack
	bad.ChecksumSHA256 = strings.Repeat("0", 64)
	if errs, _, _ := v09ValidatePack(bad, map[string]bool{}); len(errs) == 0 {
		t.Fatal("checksum sai phải bị báo lỗi")
	}
	dup := pack
	dup.Questions = append(append([]Question(nil), pack.Questions...), pack.Questions[0])
	dup.ChecksumSHA256 = v09PackChecksum(dup.Questions)
	if errs, _, _ := v09ValidatePack(dup, map[string]bool{}); len(errs) == 0 {
		t.Fatal("trùng id trong gói phải bị báo lỗi")
	}
	if errs, _, _ := v09ValidatePack(pack, map[string]bool{"pack-2026-07-toan-1": true}); len(errs) == 0 {
		t.Fatal("trùng id với ngân hàng phải bị báo lỗi")
	}
	schemaBad := pack
	schemaBad.Month = "07/2026"
	schemaBad.Questions = []Question{{ID: "x1", Subject: "ly", Topic: "", Level: "kho",
		Type: "la", Question: "", Answer: ""}}
	schemaBad.ChecksumSHA256 = v09PackChecksum(schemaBad.Questions)
	if errs, _, _ := v09ValidatePack(schemaBad, map[string]bool{}); len(errs) < 5 {
		t.Fatalf("schema sai phải báo nhiều lỗi, được %v", errs)
	}

	a := fakeApp(t)
	a.tokens["tok-admin"] = time.Now().Add(time.Hour)
	h := v09Mux(a)
	code, out, raw := v09Call(t, h, "POST", "/api/v09/question-packs/check", pack, "")
	if code != 200 || out["valid"] != true || out["question_count"].(float64) != 2 {
		t.Fatalf("pack check: %d %s", code, raw)
	}
	// Import cần quản trị.
	if code, _, _ := v09Call(t, h, "POST", "/api/v09/question-packs/import", pack, ""); code != 401 {
		t.Fatalf("import không token phải 401, được %d", code)
	}
	// Checksum sai: 400 và không lưu.
	if code, _, _ := v09Call(t, h, "POST", "/api/v09/question-packs/import", bad, "tok-admin"); code != 400 {
		t.Fatalf("import checksum sai phải 400, được %d", code)
	}
	code, out, raw = v09Call(t, h, "POST", "/api/v09/question-packs/import", pack, "tok-admin")
	if code != 200 || out["ok"] != true {
		t.Fatalf("pack import: %d %s", code, raw)
	}
	if code, _, _ := v09Call(t, h, "POST", "/api/v09/question-packs/import", pack, "tok-admin"); code != 409 {
		t.Fatalf("import lại cùng pack+version phải 409, được %d", code)
	}
	code, out, raw = v09Call(t, h, "GET", "/api/v09/question-packs", nil, "")
	if code != 200 || out["pack_count"].(float64) != 1 || out["imported_questions"].(float64) != 2 ||
		out["latest_month"] != "2026-07" {
		t.Fatalf("pack list: %d %s", code, raw)
	}
	if strings.Contains(raw, `"answer":`) {
		t.Fatal("danh sách gói đề không được kèm đáp án")
	}
	// Câu đã nhập dùng được: có trong pool tạo đề/hàng đợi.
	found := false
	for _, q := range a.v09PoolSnapshot() {
		if q.ID == "pack-2026-07-toan-1" {
			found = true
		}
	}
	if !found {
		t.Fatal("câu gói đề đã nhập phải vào pool dùng được")
	}
}

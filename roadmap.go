package main

// v0.4 — Lộ trình cá nhân hoá: phân tích điểm yếu theo môn/chuyên đề/mức
// độ từ lịch sử làm bài, mục tiêu điểm từng môn, đếm ngược ngày thi, kế
// hoạch tuần tự điều chỉnh (tính lại mỗi lần mở từ tiến độ mới nhất: ưu
// tiên chuyên đề yếu + câu sai ngắt quãng đến hạn + flashcard chưa thuộc)
// và nhắc học trong app. Android tính tương tự từ tiến độ local.

import (
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"
)

// targetFor: mục tiêu điểm của một môn (ưu tiên target_scores, sau đó
// target_score chung của dữ liệu cũ, mặc định 8).
func targetFor(st *Student, subject string) float64 {
	if st != nil && st.TargetScores != nil {
		if v, ok := st.TargetScores[subject]; ok && v > 0 {
			return v
		}
	}
	if st != nil && st.TargetScore > 0 {
		return st.TargetScore
	}
	return 8
}

type SubjectGap struct {
	Subject    string  `json:"subject"`
	Name       string  `json:"name"`
	Target     float64 `json:"target"`
	Current    float64 `json:"current"` // ước lượng thang 10 từ % điểm đã đạt; -1 = chưa có dữ liệu
	Gap        float64 `json:"gap"`     // target - current (dương = còn thiếu)
	Percent    float64 `json:"percent"`
	Total      int     `json:"total"`
	Correct    int     `json:"correct"`
	WeakTopics int     `json:"weak_topics"`
}

type PlanItem struct {
	Kind      string `json:"kind"` // weak-topic|review-due|flashcard|mixed|exam|rest|new-topic
	Subject   string `json:"subject,omitempty"`
	TopicID   string `json:"topic_id,omitempty"`
	TopicName string `json:"topic_name,omitempty"`
	Title     string `json:"title"`
	Count     int    `json:"count,omitempty"`
	Minutes   int    `json:"minutes"`
	Reason    string `json:"reason,omitempty"`
}

type RoadmapDay struct {
	Date    string     `json:"date"`
	Weekday string     `json:"weekday"`
	Minutes int        `json:"minutes"`
	Items   []PlanItem `json:"items"`
}

type Roadmap struct {
	StudentID     string       `json:"student_id"`
	StudentName   string       `json:"student_name"`
	ExamDate      string       `json:"exam_date"`
	DaysLeft      int          `json:"days_left"` // -1 chưa đặt ngày thi
	Phase         string       `json:"phase"`
	PhaseNote     string       `json:"phase_note"`
	Targets       []SubjectGap `json:"targets"`
	BySubject     []StatBucket `json:"by_subject"`
	ByTopic       []StatBucket `json:"by_topic"` // yếu nhất trước
	ByLevel       []StatBucket `json:"by_level"`
	WeakTopics    []StatBucket `json:"weak_topics"` // <60% và đủ dữ liệu
	UntriedTopics []string     `json:"untried_topics"`
	AttemptsCount int          `json:"attempts_count"`
	AvgScore      float64      `json:"avg_score"`
	Trend7        float64      `json:"trend_7d"` // điểm TB 7 ngày gần nhất trừ 7 ngày trước
	StudyMinToday int          `json:"study_min_today"`
	StudyMinWeek  int          `json:"study_min_week"`
	DailyGoalMin  int          `json:"daily_goal_min"`
	WrongDue      int          `json:"wrong_due"`
	WrongTotal    int          `json:"wrong_total"`
	FlashDue      int          `json:"flash_due"`
	FlashKnown    int          `json:"flash_known"`
	FlashTotal    int          `json:"flash_total"`
	WeekPlan      []RoadmapDay `json:"week_plan"`
	Reminders     []string     `json:"reminders"`
	ReminderDue   bool         `json:"reminder_due"`
	GeneratedAt   time.Time    `json:"generated_at"`
	Note          string       `json:"note"`
}

func phaseFor(daysLeft int) (string, string) {
	switch {
	case daysLeft < 0:
		return "Chưa đặt ngày thi", "Đặt ngày thi để app đếm ngược và xếp nhịp ôn phù hợp."
	case daysLeft == 0:
		return "Ngày thi", "Chỉ xem lại công thức/mẹo, chuẩn bị giấy tờ, ngủ sớm."
	case daysLeft <= 7:
		return "Tuần cuối", "Ưu tiên thi thử bấm giờ, ôn câu sai đến hạn và flashcard; không học chuyên đề mới nặng."
	case daysLeft <= 30:
		return "Nước rút", "Tăng đề hỗn hợp/thi thử, vá chuyên đề yếu nhất, giữ ôn ngắt quãng mỗi ngày."
	case daysLeft <= 90:
		return "Tăng tốc", "Vá điểm yếu theo chuyên đề, mỗi tuần ít nhất một đề thi thử bấm giờ."
	default:
		return "Xây nền", "Học chắc kiến thức từng chuyên đề, luyện đều 3 môn, flashcard mỗi ngày."
	}
}

// topicPriority xếp chuyên đề cần ôn trước: yếu nhất + khoảng cách tới
// mục tiêu môn + chưa học (điểm giữa) — dùng cho kế hoạch tuần.
func (a *App) topicPriority(st *Student, recs []AnswerRec) []Topic {
	stat := map[string]StatBucket{}
	for _, b := range bucketize(recs, func(r AnswerRec) (string, string) { return r.Topic, r.Topic }) {
		stat[b.Key] = b
	}
	subjStat := map[string]StatBucket{}
	for _, b := range bucketize(recs, func(r AnswerRec) (string, string) { return r.Subject, r.Subject }) {
		subjStat[b.Key] = b
	}
	topics := append([]Topic(nil), a.topics...)
	score := func(t Topic) float64 {
		// Thấp = ưu tiên trước. Yếu (percent thấp) kéo xuống; môn còn
		// xa mục tiêu kéo xuống thêm; chưa học đặt giữa (55).
		p := 55.0
		if b, ok := stat[t.ID]; ok && b.Total > 0 {
			p = b.Percent
			if b.Total < 5 {
				p = (p + 55) / 2 // ít dữ liệu: chưa kết luận vội
			}
		}
		if sb, ok := subjStat[t.Subject]; ok && sb.Total > 0 {
			gap := targetFor(st, t.Subject) - sb.Percent/10
			if gap > 0 {
				p -= gap * 4
			}
		}
		return p
	}
	sort.SliceStable(topics, func(i, j int) bool { return score(topics[i]) < score(topics[j]) })
	return topics
}

func (a *App) buildRoadmap(st *Student, now time.Time) Roadmap {
	attempts := a.studentAttempts(st.ID)
	var recs []AnswerRec
	for _, at := range attempts {
		recs = append(recs, at.Answers...)
	}
	bySubject := bucketize(recs, func(r AnswerRec) (string, string) { return r.Subject, subjectNames[r.Subject] })
	byTopic := bucketize(recs, func(r AnswerRec) (string, string) {
		name := r.Topic
		if t, ok := a.topicByID(r.Topic); ok {
			name = subjectNames[t.Subject] + " — " + t.Name
		}
		return r.Topic, name
	})
	byLevel := bucketize(recs, func(r AnswerRec) (string, string) { return r.Level, levelNames[r.Level] })
	if bySubject == nil {
		bySubject = []StatBucket{}
	}
	if byTopic == nil {
		byTopic = []StatBucket{}
	}
	if byLevel == nil {
		byLevel = []StatBucket{}
	}
	subjBucket := map[string]StatBucket{}
	for _, b := range bySubject {
		subjBucket[b.Key] = b
	}
	weak := []StatBucket{}
	weakBySubject := map[string]int{}
	tried := map[string]bool{}
	for _, b := range byTopic {
		tried[b.Key] = true
		if b.Total >= 3 && b.Percent < 60 {
			weak = append(weak, b)
			if t, ok := a.topicByID(b.Key); ok {
				weakBySubject[t.Subject]++
			}
		}
	}
	untried := []string{}
	for _, t := range a.topics {
		if !tried[t.ID] {
			untried = append(untried, subjectNames[t.Subject]+" — "+t.Name)
		}
	}
	targets := []SubjectGap{}
	for _, s := range []string{"toan", "van", "anh"} {
		g := SubjectGap{Subject: s, Name: subjectNames[s], Target: targetFor(st, s),
			Current: -1, WeakTopics: weakBySubject[s]}
		if b, ok := subjBucket[s]; ok && b.Total > 0 {
			g.Percent, g.Total, g.Correct = b.Percent, b.Total, b.Correct
			g.Current = round2(b.Percent / 10)
			g.Gap = round2(g.Target - g.Current)
		}
		targets = append(targets, g)
	}
	// Đếm ngược + xu hướng + thời gian học.
	daysLeft := -1
	if exam, err := time.ParseInLocation("2006-01-02", st.ExamDate, now.Location()); err == nil {
		today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		daysLeft = int(exam.Sub(today).Hours() / 24)
	}
	phase, phaseNote := phaseFor(daysLeft)
	avg, trend := 0.0, 0.0
	studyToday, studyWeek := 0, 0
	var recent, prev []float64
	for _, at := range attempts {
		avg += at.Score10
		age := now.Sub(at.FinishedAt)
		if age <= 7*24*time.Hour {
			recent = append(recent, at.Score10)
			studyWeek += at.DurationSec
		} else if age <= 14*24*time.Hour {
			prev = append(prev, at.Score10)
		}
		if at.FinishedAt.Format("2006-01-02") == now.Format("2006-01-02") {
			studyToday += at.DurationSec
		}
	}
	if len(attempts) > 0 {
		avg = round2(avg / float64(len(attempts)))
	}
	mean := func(xs []float64) (float64, bool) {
		if len(xs) == 0 {
			return 0, false
		}
		s := 0.0
		for _, x := range xs {
			s += x
		}
		return s / float64(len(xs)), true
	}
	if r, ok1 := mean(recent); ok1 {
		if p, ok2 := mean(prev); ok2 {
			trend = round2(r - p)
		}
	}
	goal := st.DailyGoalMin
	if goal <= 0 {
		goal = 60
	}
	wrongDue := len(a.dueWrongEntries(st.ID, now))
	fc := a.flashCounts(st.ID)
	flashDue, _ := fc["due"].(int)
	flashKnown, _ := fc["known"].(int)
	flashTotal, _ := fc["total"].(int)

	week := a.buildWeekPlan(st, now, goal, daysLeft, recs)
	reminders := []string{}
	if reminderDue(st, attempts, now) {
		reminders = append(reminders, fmt.Sprintf("Đến giờ nhắc học (%s) mà hôm nay chưa làm bài nào.", st.ReminderAt))
	}
	if studyToday/60 < goal {
		reminders = append(reminders, fmt.Sprintf("Hôm nay đã học khoảng %d/%d phút mục tiêu.", studyToday/60, goal))
	}
	if wrongDue > 0 {
		reminders = append(reminders, fmt.Sprintf("%d câu sai đến hạn ôn ngắt quãng hôm nay.", wrongDue))
	}
	if flashDue > 0 {
		reminders = append(reminders, fmt.Sprintf("%d flashcard đến hạn/chưa thuộc.", flashDue))
	}
	if daysLeft >= 0 && daysLeft <= 30 {
		reminders = append(reminders, fmt.Sprintf("Còn %d ngày đến ngày thi — giai đoạn %s.", daysLeft, phase))
	}
	for _, as := range a.store.Assignments {
		if as.DueDate == "" {
			continue
		}
		// Bài giao cho lớp của học sinh, chưa nộp, hạn trong 3 ngày.
		if !a.studentInClass(st.ID, as.ClassID) || a.assignmentDoneBy(as.ID, st.ID) {
			continue
		}
		if due, err := time.ParseInLocation("2006-01-02", as.DueDate, now.Location()); err == nil {
			d := int(due.Sub(time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())).Hours() / 24)
			if d >= 0 && d <= 3 {
				reminders = append(reminders, fmt.Sprintf("Bài giao \"%s\" (mã %s) hạn nộp %s — còn %d ngày.", as.Title, as.Code, as.DueDate, d))
			} else if d < 0 {
				reminders = append(reminders, fmt.Sprintf("Bài giao \"%s\" (mã %s) đã quá hạn %s, chưa nộp.", as.Title, as.Code, as.DueDate))
			}
		}
	}
	return Roadmap{
		StudentID: st.ID, StudentName: st.Name, ExamDate: st.ExamDate,
		DaysLeft: daysLeft, Phase: phase, PhaseNote: phaseNote,
		Targets: targets, BySubject: bySubject, ByTopic: byTopic, ByLevel: byLevel,
		WeakTopics: weak, UntriedTopics: untried,
		AttemptsCount: len(attempts), AvgScore: avg, Trend7: trend,
		StudyMinToday: studyToday / 60, StudyMinWeek: studyWeek / 60,
		DailyGoalMin: goal, WrongDue: wrongDue, WrongTotal: len(a.store.WrongBook[st.ID]),
		FlashDue: flashDue, FlashKnown: flashKnown, FlashTotal: flashTotal,
		WeekPlan: week, Reminders: reminders,
		ReminderDue: reminderDue(st, attempts, now), GeneratedAt: now,
		Note: "Kế hoạch tự điều chỉnh: tính lại mỗi lần mở từ lịch sử mới nhất (chuyên đề yếu, câu sai đến hạn, flashcard chưa thuộc, khoảng cách tới mục tiêu từng môn).",
	}
}

// buildWeekPlan: 7 ngày từ hôm nay. Mỗi ngày: ôn câu sai đến hạn (dự báo
// theo NextReview) + flashcard + 1-2 chuyên đề ưu tiên yếu; cuối tuần /
// nước rút thêm đề hỗn hợp hoặc thi thử; ngày thi/ngày trước thi nhẹ.
func (a *App) buildWeekPlan(st *Student, now time.Time, goal, daysLeft int, recs []AnswerRec) []RoadmapDay {
	ordered := a.topicPriority(st, recs)
	topicStat := map[string]StatBucket{}
	for _, b := range bucketize(recs, func(r AnswerRec) (string, string) { return r.Topic, r.Topic }) {
		topicStat[b.Key] = b
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	days := []RoadmapDay{}
	topicIdx := 0
	for d := 0; d < 7; d++ {
		date := today.AddDate(0, 0, d)
		day := RoadmapDay{Date: date.Format("2006-01-02"), Weekday: weekdayVN[int(date.Weekday())]}
		remain := -999
		if daysLeft >= 0 {
			remain = daysLeft - d
		}
		switch {
		case remain == 0:
			day.Items = append(day.Items, PlanItem{Kind: "rest", Title: "Ngày thi: xem lại công thức + mẹo, chuẩn bị giấy tờ, ngủ sớm", Minutes: 15})
		case remain == 1:
			day.Items = append(day.Items,
				PlanItem{Kind: "flashcard", Title: "Ôn nhẹ flashcard chưa thuộc", Count: 20, Minutes: 15},
				PlanItem{Kind: "review-due", Title: "Xem lại sổ tay câu sai", Minutes: 20})
		default:
			// Câu sai đến hạn vào đúng ngày đó (dự báo lịch ngắt quãng).
			dueCount := 0
			for _, e := range a.store.WrongBook[st.ID] {
				dueDay := e.NextReview
				if dueDay.IsZero() {
					dueDay = today
				}
				dd := time.Date(dueDay.Year(), dueDay.Month(), dueDay.Day(), 0, 0, 0, 0, now.Location())
				if d == 0 && !dd.After(today) || dd.Equal(date) {
					dueCount++
				}
			}
			if dueCount > 0 {
				day.Items = append(day.Items, PlanItem{Kind: "review-due",
					Title: fmt.Sprintf("Ôn %d câu sai đến hạn (ngắt quãng)", dueCount),
					Count: dueCount, Minutes: minInt(30, 5+dueCount*2),
					Reason: "Đến hạn theo lịch 1/3/7 ngày"})
			}
			// Flashcard: mỗi ngày một ít thẻ chưa thuộc/đến hạn.
			fc := a.flashCounts(st.ID)
			if due, _ := fc["due"].(int); due > 0 {
				n := minInt(20, due)
				day.Items = append(day.Items, PlanItem{Kind: "flashcard",
					Title: fmt.Sprintf("Flashcard: %d thẻ đến hạn/chưa thuộc", n),
					Count: n, Minutes: 10, Reason: "Công thức Toán + từ vựng Anh + dẫn chứng Văn"})
			}
			// Chuyên đề ưu tiên: 2/ngày (1 khi goal nhỏ), xoay theo thứ tự yếu trước.
			nTopics := 2
			if goal < 45 {
				nTopics = 1
			}
			for k := 0; k < nTopics && len(ordered) > 0; k++ {
				t := ordered[topicIdx%len(ordered)]
				topicIdx++
				kind, reason := "weak-topic", ""
				if b, ok := topicStat[t.ID]; ok && b.Total > 0 {
					reason = fmt.Sprintf("Hiện đạt %.0f%% (%d/%d câu đúng), mục tiêu môn %.1f", b.Percent, b.Correct, b.Total, targetFor(st, t.Subject))
					if b.Percent >= 80 {
						kind = "new-topic"
						reason = "Đã khá vững — luyện giữ phong độ/mức khó hơn"
					}
				} else {
					kind = "new-topic"
					reason = "Chưa luyện chuyên đề này"
				}
				day.Items = append(day.Items, PlanItem{Kind: kind, Subject: t.Subject,
					TopicID: t.ID, TopicName: t.Name,
					Title: subjectNames[t.Subject] + " — " + t.Name + ": đọc lý thuyết + luyện 10 câu",
					Count: 10, Minutes: maxInt(15, goal/3), Reason: reason})
			}
			// Đề hỗn hợp/thi thử: Chủ nhật luôn có; nước rút thêm thứ Tư.
			if date.Weekday() == time.Sunday || (daysLeft >= 0 && daysLeft <= 30 && date.Weekday() == time.Wednesday) {
				subj := []string{"toan", "van", "anh"}[(d/2)%3]
				// Ưu tiên môn xa mục tiêu nhất cho đề thi thử.
				subj = a.weakestSubject(st, recs)
				day.Items = append(day.Items, PlanItem{Kind: "exam", Subject: subj,
					Title:   "Thi thử " + subjectNames[subj] + " bấm giờ như thật + xem lại câu sai",
					Minutes: specFor(subj).Minutes, Reason: "Đo tiến độ so với mục tiêu " + fmt.Sprintf("%.1f", targetFor(st, subj))})
			} else if d%2 == 0 {
				day.Items = append(day.Items, PlanItem{Kind: "mixed",
					Title: "Test nhanh 15 phút (môn yếu nhất)", Subject: a.weakestSubject(st, recs),
					Minutes: 15, Reason: "Giữ nhịp làm bài bấm giờ"})
			}
		}
		for _, it := range day.Items {
			day.Minutes += it.Minutes
		}
		days = append(days, day)
	}
	return days
}

func (a *App) weakestSubject(st *Student, recs []AnswerRec) string {
	best, bestGap := "toan", -1e9
	stats := map[string]StatBucket{}
	for _, b := range bucketize(recs, func(r AnswerRec) (string, string) { return r.Subject, r.Subject }) {
		stats[b.Key] = b
	}
	for _, s := range []string{"toan", "van", "anh"} {
		cur := 5.0 // chưa có dữ liệu coi như giữa
		if b, ok := stats[s]; ok && b.Total > 0 {
			cur = b.Percent / 10
		}
		if gap := targetFor(st, s) - cur; gap > bestGap {
			best, bestGap = s, gap
		}
	}
	return best
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// ---- API ----

func (a *App) roadmap(w http.ResponseWriter, r *http.Request) {
	studentID := r.URL.Query().Get("student_id")
	a.mu.Lock()
	defer a.mu.Unlock()
	st := a.studentByID(studentID)
	if st == nil {
		writeErr(w, 404, "Chưa chọn hồ sơ học sinh")
		return
	}
	writeJSON(w, a.buildRoadmap(st, time.Now()))
}

// roadmapGoals: cập nhật ngày thi + mục tiêu từng môn + phút/ngày + giờ nhắc.
func (a *App) roadmapGoals(w http.ResponseWriter, r *http.Request) {
	var in struct {
		StudentID    string             `json:"student_id"`
		ExamDate     string             `json:"exam_date"`
		TargetScores map[string]float64 `json:"target_scores"`
		DailyGoalMin int                `json:"daily_goal_min"`
		ReminderAt   string             `json:"reminder_at"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, "Dữ liệu mục tiêu không đọc được")
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	st := a.studentByID(in.StudentID)
	if st == nil {
		writeErr(w, 404, "Chưa chọn hồ sơ học sinh")
		return
	}
	if in.ExamDate != "" {
		if _, err := time.Parse("2006-01-02", in.ExamDate); err != nil {
			writeErr(w, 400, "Ngày thi cần dạng YYYY-MM-DD")
			return
		}
		st.ExamDate = in.ExamDate
	}
	if len(in.TargetScores) > 0 {
		if st.TargetScores == nil {
			st.TargetScores = map[string]float64{}
		}
		for s, v := range in.TargetScores {
			if subjectNames[s] == "" {
				continue
			}
			if v < 0 || v > 10 {
				writeErr(w, 400, "Mục tiêu điểm từng môn cần trong khoảng 0–10")
				return
			}
			st.TargetScores[s] = v
		}
	}
	if in.DailyGoalMin > 0 {
		st.DailyGoalMin = in.DailyGoalMin
	}
	if strings.TrimSpace(in.ReminderAt) != "" {
		st.ReminderAt = strings.TrimSpace(in.ReminderAt)
	}
	a.saveLocked()
	writeJSON(w, a.buildRoadmap(st, time.Now()))
}

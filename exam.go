package main

// Trộn đề, chấm điểm, tiến độ, kế hoạch ôn, huy hiệu.

import (
	"math"
	"math/rand"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// ---- Chuẩn hóa đáp án điền / so khớp ----

var vnFold = map[rune]rune{}

func init() {
	groups := map[rune]string{
		'a': "àáảãạăằắẳẵặâầấẩẫậä",
		'e': "èéẻẽẹêềếểễệë",
		'i': "ìíỉĩịï",
		'o': "òóỏõọôồốổỗộơờớởỡợö",
		'u': "ùúủũụưừứửữựü",
		'y': "ỳýỷỹỵ",
		'd': "đ",
	}
	for base, chars := range groups {
		for _, c := range chars {
			vnFold[c] = base
			vnFold[unicode.ToUpper(c)] = base
		}
	}
}

// normalizeAnswer: thường hóa, bỏ dấu tiếng Việt, gọn khoảng trắng,
// bỏ dấu câu cuối — để chấm "dien-dap-an" khoan dung với cách gõ.
func normalizeAnswer(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	lastSpace := false
	for _, r := range s {
		if f, ok := vnFold[r]; ok {
			r = f
		}
		if unicode.IsSpace(r) {
			if lastSpace {
				continue
			}
			lastSpace = true
			b.WriteRune(' ')
			continue
		}
		lastSpace = false
		b.WriteRune(r)
	}
	out := strings.TrimSpace(b.String())
	out = strings.Trim(out, " .;,")
	// Số thập phân: 1,5 == 1.5
	if strings.Count(out, ",") == 1 && !strings.Contains(out, " ") {
		if _, err := strconv.ParseFloat(strings.Replace(out, ",", ".", 1), 64); err == nil {
			out = strings.Replace(out, ",", ".", 1)
		}
	}
	return out
}

// stripOptionPrefix bỏ "A. " / "A) " đầu lựa chọn.
func stripOptionPrefix(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && s[0] >= 'A' && s[0] <= 'D' && (s[1] == '.' || s[1] == ')') {
		return strings.TrimSpace(s[2:])
	}
	return s
}

// gradeOne chấm một câu. given: với trắc nghiệm là chỉ số lựa chọn dạng
// chuỗi "0".."3" hoặc chữ cái; điền đáp án là text; tự luận dùng selfScore
// (0..1, học sinh tự chấm theo đáp án mẫu) — trả tỉ lệ điểm 0..1.
func gradeOne(q Question, given string, selfScore float64) (ratio float64, correct bool) {
	switch q.Type {
	case "trac-nghiem":
		idx := -1
		g := strings.TrimSpace(given)
		if len(g) == 1 && g[0] >= 'A' && g[0] <= 'D' {
			idx = int(g[0] - 'A')
		} else if n, err := strconv.Atoi(g); err == nil {
			idx = n
		}
		if idx < 0 || idx >= len(q.Options) {
			return 0, false
		}
		ans := strings.TrimSpace(q.Answer)
		if len(ans) == 1 && ans[0] >= 'A' && ans[0] <= 'D' {
			correct = idx == int(ans[0]-'A')
		} else {
			correct = normalizeAnswer(stripOptionPrefix(q.Options[idx])) == normalizeAnswer(stripOptionPrefix(ans))
		}
	case "dien-dap-an":
		g := normalizeAnswer(given)
		if g == "" {
			return 0, false
		}
		for _, alt := range strings.FieldsFunc(q.Answer, func(r rune) bool { return r == '|' || r == ';' }) {
			if g == normalizeAnswer(alt) {
				correct = true
				break
			}
		}
	case "tu-luan":
		if selfScore < 0 {
			selfScore = 0
		}
		if selfScore > 1 {
			selfScore = 1
		}
		// Có bài viết nhưng chưa tự chấm: tính 0, giao diện nhắc tự chấm.
		return selfScore, selfScore >= 0.5
	default:
		return 0, false
	}
	if correct {
		return 1, true
	}
	return 0, false
}

// ---- Trộn đề ----

type ExamQuestion struct {
	Question Question `json:"question"`
	Points   float64  `json:"points"`
}

// levelQuota chia số câu theo tỉ lệ mức độ đề vào 10:
// nhận biết 30%, thông hiểu 30%, vận dụng 25%, vận dụng cao 15%.
func levelQuota(total int) map[string]int {
	ratios := map[string]float64{"nhan-biet": 0.30, "thong-hieu": 0.30, "van-dung": 0.25, "van-dung-cao": 0.15}
	out := map[string]int{}
	assigned := 0
	for _, lv := range levelOrder {
		out[lv] = int(math.Round(float64(total) * ratios[lv]))
		assigned += out[lv]
	}
	for assigned > total {
		for i := len(levelOrder) - 1; i >= 0 && assigned > total; i-- {
			if out[levelOrder[i]] > 0 {
				out[levelOrder[i]]--
				assigned--
			}
		}
	}
	for assigned < total {
		for _, lv := range levelOrder {
			if assigned >= total {
				break
			}
			out[lv]++
			assigned++
		}
	}
	return out
}

// pickQuestions chọn n câu từ pool: ưu tiên đủ quota mức độ, xoay vòng
// chuyên đề để đề phủ rộng; thiếu mức nào thì bù bằng mức khác.
// rng truyền vào để test xác định được.
func pickQuestions(pool []Question, n int, rng *rand.Rand) []Question {
	if n <= 0 || len(pool) == 0 {
		return nil
	}
	if n > len(pool) {
		n = len(pool)
	}
	shuffled := append([]Question(nil), pool...)
	rng.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })
	quota := levelQuota(n)
	used := map[string]bool{}
	topicCount := map[string]int{}
	var out []Question
	// Vòng 1: theo quota mức độ, ưu tiên chuyên đề ít câu nhất.
	for _, lv := range levelOrder {
		for quota[lv] > 0 {
			best := -1
			for i, q := range shuffled {
				if used[q.ID] || q.Level != lv {
					continue
				}
				if best < 0 || topicCount[q.Topic] < topicCount[shuffled[best].Topic] {
					best = i
				}
			}
			if best < 0 {
				break
			}
			q := shuffled[best]
			used[q.ID] = true
			topicCount[q.Topic]++
			out = append(out, q)
			quota[lv]--
		}
	}
	// Vòng 2: bù cho đủ n (ngân hàng thiếu mức độ nào đó).
	for _, q := range shuffled {
		if len(out) >= n {
			break
		}
		if !used[q.ID] {
			used[q.ID] = true
			out = append(out, q)
		}
	}
	// Xáo lại thứ tự trình bày để mức độ không xếp khối.
	rng.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	return out
}

func filterQuestions(pool []Question, subject, topic, level string, types map[string]bool) []Question {
	var out []Question
	for _, q := range pool {
		if subject != "" && q.Subject != subject {
			continue
		}
		if topic != "" && q.Topic != topic {
			continue
		}
		if level != "" && q.Level != level {
			continue
		}
		if types != nil && !types[q.Type] {
			continue
		}
		out = append(out, q)
	}
	return out
}

// examSpec: cấu trúc thi thử theo môn.
type examSpec struct {
	Minutes     int
	ShortCount  int // trắc nghiệm + điền đáp án
	EssayCount  int // tự luận
	Description string
}

func specFor(subject string) examSpec {
	switch subject {
	case "toan":
		return examSpec{120, 40, 0, "Toán: 40 câu, 120 phút, trộn chuyên đề và mức độ"}
	case "anh":
		return examSpec{60, 50, 0, "Tiếng Anh: 50 câu, 60 phút, trộn chuyên đề và mức độ"}
	case "van":
		return examSpec{120, 8, 2, "Ngữ văn: đọc hiểu + tiếng Việt (câu ngắn) và nghị luận tự luận, 120 phút"}
	}
	return examSpec{15, 10, 0, "Test nhanh"}
}

// buildExam dựng đề thi thử: điểm tổng thang 10.
// Văn: câu ngắn chia 4 điểm, tự luận 2 + 4 điểm (đoạn + bài) như đề thật;
// thiếu câu tự luận thì câu ngắn chia đủ 10. Toán/Anh chia đều.
func buildExam(pool []Question, subject string, rng *rand.Rand) []ExamQuestion {
	spec := specFor(subject)
	short := pickQuestions(filterQuestions(pool, subject, "", "", map[string]bool{"trac-nghiem": true, "dien-dap-an": true}), spec.ShortCount, rng)
	var essays []Question
	if spec.EssayCount > 0 {
		essays = pickQuestions(filterQuestions(pool, subject, "", "", map[string]bool{"tu-luan": true}), spec.EssayCount, rng)
	}
	var out []ExamQuestion
	if subject == "van" && len(essays) > 0 {
		shortPoints := 4.0
		if len(short) == 0 {
			shortPoints = 0
		}
		for _, q := range short {
			out = append(out, ExamQuestion{q, shortPoints / float64(len(short))})
		}
		essayPoints := []float64{2, 4}
		if len(essays) == 1 {
			essayPoints = []float64{10 - shortPoints}
		}
		for i, q := range essays {
			out = append(out, ExamQuestion{q, essayPoints[i]})
		}
		return out
	}
	all := append(short, essays...)
	if len(all) == 0 {
		return nil
	}
	for _, q := range all {
		out = append(out, ExamQuestion{q, 10.0 / float64(len(all))})
	}
	return out
}

// buildQuickTest: test nhanh 15 phút, 10 câu ngắn (Văn thêm 1 tự luận ngắn
// nếu có, tính điểm như câu thường để tự chấm nhanh).
func buildQuickTest(pool []Question, subject string, rng *rand.Rand) []ExamQuestion {
	qs := pickQuestions(filterQuestions(pool, subject, "", "", nil), 10, rng)
	var out []ExamQuestion
	for _, q := range qs {
		out = append(out, ExamQuestion{q, 10.0 / float64(len(qs))})
	}
	return out
}

// buildPractice: luyện theo chuyên đề + mức độ (để trống = tất cả).
func buildPractice(pool []Question, subject, topic, level string, count int, rng *rand.Rand) []ExamQuestion {
	if count <= 0 {
		count = 10
	}
	if count > 50 {
		count = 50
	}
	qs := pickQuestions(filterQuestions(pool, subject, topic, level, nil), count, rng)
	var out []ExamQuestion
	for _, q := range qs {
		out = append(out, ExamQuestion{q, 10.0 / float64(len(qs))})
	}
	return out
}

// ---- Chấm bài nộp ----

type Submission struct {
	QuestionID string  `json:"question_id"`
	Given      string  `json:"given"`
	SelfScore  float64 `json:"self_score"` // 0..1 cho tự luận
	Points     float64 `json:"points"`     // điểm tối đa câu (theo đề đã phát)
}

// gradeAttempt chấm toàn bài, trả AnswerRec + điểm thang 10.
// Câu không thuộc ngân hàng bị bỏ qua; Points<=0 thì chia đều 10.
func (a *App) gradeAttempt(subs []Submission) (recs []AnswerRec, score10 float64, correct int) {
	totalMax := 0.0
	for _, s := range subs {
		if s.Points > 0 {
			totalMax += s.Points
		}
	}
	equal := 0.0
	if totalMax <= 0 && len(subs) > 0 {
		equal = 10.0 / float64(len(subs))
		totalMax = 10
	}
	got := 0.0
	for _, s := range subs {
		q, ok := a.questionByID(s.QuestionID)
		if !ok {
			continue
		}
		max := s.Points
		if max <= 0 {
			max = equal
		}
		ratio, isCorrect := gradeOne(q, s.Given, s.SelfScore)
		pts := ratio * max
		got += pts
		if isCorrect {
			correct++
		}
		recs = append(recs, AnswerRec{
			QuestionID: q.ID, Subject: q.Subject, Topic: q.Topic, Level: q.Level,
			Type: q.Type, Given: s.Given, Correct: isCorrect,
			Points: round2(pts), MaxPoints: round2(max), SelfGraded: q.Type == "tu-luan",
		})
	}
	if totalMax > 0 {
		score10 = round2(got / totalMax * 10)
	}
	return recs, score10, correct
}

func round2(f float64) float64 { return math.Round(f*100) / 100 }

// updateWrongBookLocked: câu sai vào sổ tay, câu đúng (làm lại) ra khỏi sổ.
func (a *App) updateWrongBookLocked(studentID string, recs []AnswerRec, now time.Time) {
	entries := a.store.WrongBook[studentID]
	byID := map[string]int{}
	for i, e := range entries {
		byID[e.QuestionID] = i
	}
	for _, r := range recs {
		if r.Correct {
			if idx, ok := byID[r.QuestionID]; ok {
				entries[idx].WrongCount = 0 // đánh dấu xóa ở dưới
			}
			continue
		}
		if idx, ok := byID[r.QuestionID]; ok {
			entries[idx].WrongCount++
			entries[idx].LastWrong = now
		} else {
			byID[r.QuestionID] = len(entries)
			entries = append(entries, WrongEntry{
				QuestionID: r.QuestionID, Subject: r.Subject, Topic: r.Topic,
				Level: r.Level, WrongCount: 1, LastWrong: now,
			})
		}
	}
	var kept []WrongEntry
	for _, e := range entries {
		if e.WrongCount > 0 {
			kept = append(kept, e)
		}
	}
	a.store.WrongBook[studentID] = kept
}

// ---- Tiến độ ----

type StatBucket struct {
	Key     string  `json:"key"`
	Name    string  `json:"name"`
	Total   int     `json:"total"`
	Correct int     `json:"correct"`
	Percent float64 `json:"percent"` // % điểm đạt / điểm tối đa
	Points  float64 `json:"points"`
	Max     float64 `json:"max"`
}

func bucketize(recs []AnswerRec, keyOf func(AnswerRec) (string, string)) []StatBucket {
	m := map[string]*StatBucket{}
	for _, r := range recs {
		k, name := keyOf(r)
		b, ok := m[k]
		if !ok {
			b = &StatBucket{Key: k, Name: name}
			m[k] = b
		}
		b.Total++
		if r.Correct {
			b.Correct++
		}
		b.Points += r.Points
		b.Max += r.MaxPoints
	}
	var out []StatBucket
	for _, b := range m {
		if b.Max > 0 {
			b.Percent = round2(b.Points / b.Max * 100)
		}
		b.Points = round2(b.Points)
		b.Max = round2(b.Max)
		out = append(out, *b)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Percent < out[j].Percent })
	return out
}

func (a *App) studentAttempts(studentID string) []Attempt {
	var out []Attempt
	for _, at := range a.store.Attempts {
		if at.StudentID == studentID {
			out = append(out, at)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].FinishedAt.After(out[j].FinishedAt) })
	return out
}

type Badge struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Desc string `json:"desc"`
	Got  bool   `json:"got"`
}

func badgesFor(attempts []Attempt, wrongLeft int) []Badge {
	totalCorrect, best := 0, 0.0
	days := map[string]bool{}
	subjects := map[string]bool{}
	for _, at := range attempts {
		totalCorrect += at.Correct
		if at.Score10 > best {
			best = at.Score10
		}
		days[at.FinishedAt.Format("2006-01-02")] = true
		subjects[at.Subject] = true
	}
	return []Badge{
		{"first", "Khởi động", "Hoàn thành bài đầu tiên", len(attempts) >= 1},
		{"ten", "Chăm chỉ", "Hoàn thành 10 bài", len(attempts) >= 10},
		{"fifty", "Bền bỉ", "Hoàn thành 50 bài", len(attempts) >= 50},
		{"score8", "Điểm 8+", "Đạt từ 8.0 trong một bài", best >= 8},
		{"score95", "Xuất sắc", "Đạt từ 9.5 trong một bài", best >= 9.5},
		{"correct100", "100 câu đúng", "Trả lời đúng tổng cộng 100 câu", totalCorrect >= 100},
		{"all-subjects", "Đủ 3 môn", "Đã làm bài cả Toán, Văn và Anh", len(subjects) >= 3},
		{"streak7", "7 ngày học", "Học vào 7 ngày khác nhau", len(days) >= 7},
		{"clean-wrong", "Sổ tay sạch", "Làm đúng hết câu trong sổ tay câu sai (sau ít nhất 5 bài)", len(attempts) >= 5 && wrongLeft == 0},
	}
}

// ---- Kế hoạch ôn theo ngày ----

type PlanDay struct {
	Date     string   `json:"date"`
	Weekday  string   `json:"weekday"`
	Tasks    []string `json:"tasks"`
	TopicIDs []string `json:"topic_ids"`
}

var weekdayVN = []string{"Chủ nhật", "Thứ hai", "Thứ ba", "Thứ tư", "Thứ năm", "Thứ sáu", "Thứ bảy"}

// buildPlan: từ hôm nay đến ngày thi, mỗi ngày 2 chuyên đề (ưu tiên yếu
// nhất trước, xoay vòng 3 môn), kèm test nhanh/thi thử cuối tuần.
// Trả tối đa maxDays ngày đầu + tổng số ngày còn lại.
func (a *App) buildPlan(st *Student, now time.Time, maxDays int) (days []PlanDay, daysLeft int) {
	exam, err := time.ParseInLocation("2006-01-02", st.ExamDate, now.Location())
	if err != nil {
		return nil, -1
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	daysLeft = int(exam.Sub(today).Hours() / 24)
	if daysLeft < 0 {
		return nil, daysLeft
	}
	// Xếp chuyên đề: yếu nhất (theo % điểm) trước, chưa học xếp giữa.
	var recs []AnswerRec
	for _, at := range a.studentAttempts(st.ID) {
		recs = append(recs, at.Answers...)
	}
	topicStat := map[string]StatBucket{}
	for _, b := range bucketize(recs, func(r AnswerRec) (string, string) { return r.Topic, r.Topic }) {
		topicStat[b.Key] = b
	}
	topics := append([]Topic(nil), a.topics...)
	sort.SliceStable(topics, func(i, j int) bool {
		si, oki := topicStat[topics[i].ID]
		sj, okj := topicStat[topics[j].ID]
		pi, pj := 50.0, 50.0
		if oki {
			pi = si.Percent
		}
		if okj {
			pj = sj.Percent
		}
		return pi < pj
	})
	if len(topics) == 0 {
		return nil, daysLeft
	}
	goal := st.DailyGoalMin
	if goal <= 0 {
		goal = 60
	}
	total := daysLeft + 1
	if maxDays > 0 && total > maxDays {
		total = maxDays
	}
	for d := 0; d < total; d++ {
		date := today.AddDate(0, 0, d)
		day := PlanDay{Date: date.Format("2006-01-02"), Weekday: weekdayVN[int(date.Weekday())]}
		remain := daysLeft - d
		switch {
		case remain == 0:
			day.Tasks = []string{"Ngày thi! Chỉ xem lại công thức và mẹo, nghỉ ngơi, ngủ sớm."}
		case remain == 1:
			day.Tasks = []string{"Ôn nhẹ: xem sổ tay câu sai + công thức các chuyên đề", "Chuẩn bị giấy tờ, dụng cụ thi"}
		case date.Weekday() == time.Sunday:
			subj := []string{"toan", "van", "anh"}[(d/7)%3]
			day.Tasks = []string{
				"Thi thử " + subjectNames[subj] + " bấm giờ như thật (" + strconv.Itoa(specFor(subj).Minutes) + " phút)",
				"Xem lại đáp án, ghi câu sai vào sổ tay",
			}
		default:
			for k := 0; k < 2; k++ {
				t := topics[(d*2+k)%len(topics)]
				day.TopicIDs = append(day.TopicIDs, t.ID)
				day.Tasks = append(day.Tasks, subjectNames[t.Subject]+" — "+t.Name+": đọc lý thuyết + luyện 10 câu")
			}
			day.Tasks = append(day.Tasks, "Test nhanh 15 phút một môn bất kỳ")
		}
		day.Tasks = append(day.Tasks, "Mục tiêu hôm nay: khoảng "+strconv.Itoa(goal)+" phút")
		days = append(days, day)
	}
	return days, daysLeft
}

// reminderDue: đến giờ nhắc mà hôm nay chưa làm bài nào.
func reminderDue(st *Student, attempts []Attempt, now time.Time) bool {
	if st.ReminderAt == "" {
		return false
	}
	if now.Format("15:04") < st.ReminderAt {
		return false
	}
	today := now.Format("2006-01-02")
	for _, at := range attempts {
		if at.FinishedAt.Format("2006-01-02") == today {
			return false
		}
	}
	return true
}

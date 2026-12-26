package main

// v0.3: flashcard (công thức Toán / từ vựng Anh / dẫn chứng Văn) ôn ngắt
// quãng 1/3/7 ngày, nghe tiếng Anh bằng TTS của máy (chép chính tả +
// điền từ), sổ tay công thức + phiếu bài tập in/PDF, kho đề mẫu theo cấu
// trúc tỉnh/năm tự biên soạn theo ma trận (seed cố định, đề ổn định).
// Dữ liệu tự biên soạn nhúng ở data/study.json (sinh bởi
// data/generate_study.py); thẻ công thức Toán lấy từ formulas của topics.

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"html"
	"math/rand"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

type VocabItem struct {
	ID      string `json:"id"`
	Theme   string `json:"theme"`
	Word    string `json:"word"`
	Pos     string `json:"pos"`
	Meaning string `json:"meaning"`
	Example string `json:"example"`
}

type LiteratureCard struct {
	ID     string `json:"id"`
	Work   string `json:"work"`
	Author string `json:"author"`
	Front  string `json:"front"`
	Back   string `json:"back"`
}

type ListeningItem struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Level  string `json:"level"`
	Text   string `json:"text"`
	Cloze  string `json:"cloze"`
	Answer string `json:"answer"`
}

type StudyData struct {
	Vocab      []VocabItem      `json:"vocab"`
	Literature []LiteratureCard `json:"literature"`
	Listening  []ListeningItem  `json:"listening"`
}

func loadStudyData() StudyData {
	var s StudyData
	_ = json.Unmarshal(embeddedStudy, &s)
	return s
}

// ---- Flashcard ----

type Flashcard struct {
	ID    string `json:"id"`
	Deck  string `json:"deck"` // toan | anh | van
	Topic string `json:"topic"`
	Front string `json:"front"`
	Back  string `json:"back"`
	Extra string `json:"extra,omitempty"`
}

// FlashState: tiến độ một thẻ của một học sinh. Stage 0..3 với mốc ôn
// 1/3/7/7 ngày; Known=true khi đã thuộc ở mốc cuối (không còn đến hạn).
type FlashState struct {
	Stage      int       `json:"stage"`
	Known      bool      `json:"known"`
	NextReview time.Time `json:"next_review,omitempty"`
	Reviews    int       `json:"reviews"`
	LastReview time.Time `json:"last_review,omitempty"`
}

var flashIntervals = []int{1, 3, 7, 7} // ngày, theo stage

// nextFlashState: đánh dấu thuộc/chưa thuộc.
//   - Chưa thuộc: reset stage 0, hẹn ôn lại sau 1 ngày.
//   - Thuộc: lên stage kế tiếp, hẹn sau 1 → 3 → 7 ngày; thuộc ở stage
//     cuối (3) thì Known=true, không hẹn nữa.
func nextFlashState(prev FlashState, known bool, now time.Time) FlashState {
	st := prev
	st.Reviews++
	st.LastReview = now
	if !known {
		st.Stage = 0
		st.Known = false
		st.NextReview = now.AddDate(0, 0, flashIntervals[0])
		return st
	}
	if prev.Reviews == 0 {
		st.Stage = 0
		st.Known = false
		st.NextReview = now.AddDate(0, 0, flashIntervals[0])
		return st
	}
	if prev.Stage >= len(flashIntervals)-1 {
		st.Stage = len(flashIntervals) - 1
		st.Known = true
		st.NextReview = time.Time{}
		return st
	}
	st.Stage = prev.Stage + 1
	st.Known = false
	st.NextReview = now.AddDate(0, 0, flashIntervals[st.Stage])
	return st
}

func (s FlashState) dueOn(now time.Time) bool {
	if s.Known {
		return false
	}
	if s.Reviews == 0 || s.NextReview.IsZero() {
		return true // thẻ mới chưa học
	}
	loc := now.Location()
	dueDay := time.Date(s.NextReview.Year(), s.NextReview.Month(), s.NextReview.Day(), 0, 0, 0, 0, loc)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	return !dueDay.After(today)
}

// flashcards dựng 3 bộ thẻ: công thức Toán (từ topics), từ vựng Anh và
// dẫn chứng Văn (từ data/study.json).
func (a *App) flashcards() []Flashcard {
	var out []Flashcard
	for _, t := range a.topics {
		if t.Subject != "toan" {
			continue
		}
		for i, f := range t.Formulas {
			out = append(out, Flashcard{
				ID: fmt.Sprintf("fc-toan-%s-%d", t.ID, i+1), Deck: "toan", Topic: t.Name,
				Front: "Công thức / ghi nhớ — " + t.Name + " (thẻ " + strconv.Itoa(i+1) + "/" + strconv.Itoa(len(t.Formulas)) + "). Tự nhớ rồi lật thẻ!",
				Back:  f,
				Extra: "Ví dụ: " + t.Example.Q + " → " + t.Example.A,
			})
		}
	}
	for _, v := range a.study.Vocab {
		out = append(out, Flashcard{
			ID: "fc-" + v.ID, Deck: "anh", Topic: v.Theme,
			Front: v.Word + " (" + v.Pos + ")",
			Back:  v.Meaning,
			Extra: "Ví dụ: " + v.Example,
		})
	}
	for _, l := range a.study.Literature {
		out = append(out, Flashcard{
			ID: "fc-" + l.ID, Deck: "van", Topic: l.Work + " — " + l.Author,
			Front: l.Front, Back: l.Back,
		})
	}
	return out
}

func (a *App) flashCounts(studentID string) map[string]any {
	now := time.Now()
	byDeck := map[string]int{}
	due, known := 0, 0
	states := a.store.FlashProgress[studentID]
	for _, c := range a.flashcards() {
		byDeck[c.Deck]++
		st := states[c.ID]
		if st.Known {
			known++
		} else if st.dueOn(now) {
			due++
		}
	}
	return map[string]any{"by_deck": byDeck, "total": len(a.flashcards()), "due": due, "known": known}
}

func (a *App) flashcardsList(w http.ResponseWriter, r *http.Request) {
	studentID := r.URL.Query().Get("student_id")
	deck := r.URL.Query().Get("deck")
	topic := r.URL.Query().Get("topic")
	dueOnly := r.URL.Query().Get("due") == "1"
	shuffle := r.URL.Query().Get("shuffle") == "1"
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now()
	states := a.store.FlashProgress[studentID]
	type cardOut struct {
		Flashcard
		State FlashState `json:"state"`
		Due   bool       `json:"due"`
	}
	var cards []cardOut
	topicsSeen := map[string]bool{}
	var topics []string
	for _, c := range a.flashcards() {
		if deck != "" && c.Deck != deck {
			continue
		}
		if !topicsSeen[c.Topic] {
			topicsSeen[c.Topic] = true
			topics = append(topics, c.Topic)
		}
		if topic != "" && c.Topic != topic {
			continue
		}
		st := states[c.ID]
		if dueOnly && !st.dueOn(now) {
			continue
		}
		cards = append(cards, cardOut{c, st, st.dueOn(now)})
	}
	if shuffle {
		rng := rand.New(rand.NewSource(now.UnixNano()))
		rng.Shuffle(len(cards), func(i, j int) { cards[i], cards[j] = cards[j], cards[i] })
	}
	if cards == nil {
		cards = []cardOut{}
	}
	writeJSON(w, map[string]any{"cards": cards, "topics": topics,
		"counts": a.flashCounts(studentID),
		"note":   "Đánh dấu Thuộc để giãn mốc ôn 1 → 3 → 7 ngày; Chưa thuộc hẹn ôn lại ngày mai."})
}

func (a *App) flashMark(w http.ResponseWriter, r *http.Request) {
	var in struct {
		StudentID string `json:"student_id"`
		CardID    string `json:"card_id"`
		Known     bool   `json:"known"`
	}
	readJSON(r, &in)
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.studentByID(in.StudentID) == nil {
		writeErr(w, 400, "Chọn hồ sơ học sinh trước nhé")
		return
	}
	found := false
	for _, c := range a.flashcards() {
		if c.ID == in.CardID {
			found = true
			break
		}
	}
	if !found {
		writeErr(w, 404, "Không tìm thấy thẻ flashcard")
		return
	}
	if a.store.FlashProgress == nil {
		a.store.FlashProgress = map[string]map[string]FlashState{}
	}
	if a.store.FlashProgress[in.StudentID] == nil {
		a.store.FlashProgress[in.StudentID] = map[string]FlashState{}
	}
	st := nextFlashState(a.store.FlashProgress[in.StudentID][in.CardID], in.Known, time.Now())
	a.store.FlashProgress[in.StudentID][in.CardID] = st
	a.saveLocked()
	writeJSON(w, map[string]any{"ok": true, "state": st, "counts": a.flashCounts(in.StudentID)})
}

// ---- Nghe tiếng Anh (TTS trên máy) ----

type ListeningRec struct {
	ItemID string    `json:"item_id"`
	Mode   string    `json:"mode"` // dictation | cloze
	Ratio  float64   `json:"ratio"`
	At     time.Time `json:"at"`
}

// normalizeWords: tách từ tiếng Anh để chấm chép chính tả (thường hóa,
// bỏ dấu câu, gọn khoảng trắng).
func normalizeWords(s string) []string {
	s = strings.ToLower(s)
	s = strings.ReplaceAll(s, "’", "'")
	var b strings.Builder
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '\'' || unicode.IsSpace(r) {
			b.WriteRune(r)
		} else {
			b.WriteRune(' ')
		}
	}
	return strings.Fields(b.String())
}

// gradeDictation: tỉ lệ từ đúng theo dãy con chung dài nhất (LCS) trên
// tổng số từ của bài nghe — thiếu/thừa/đảo từ đều bị trừ điểm.
func gradeDictation(text, given string) float64 {
	want, got := normalizeWords(text), normalizeWords(given)
	if len(want) == 0 || len(got) == 0 {
		return 0
	}
	// LCS cổ điển, bài nghe ngắn nên bảng DP nhỏ.
	dp := make([][]int, len(want)+1)
	for i := range dp {
		dp[i] = make([]int, len(got)+1)
	}
	for i := 1; i <= len(want); i++ {
		for j := 1; j <= len(got); j++ {
			if want[i-1] == got[j-1] {
				dp[i][j] = dp[i-1][j-1] + 1
			} else if dp[i-1][j] >= dp[i][j-1] {
				dp[i][j] = dp[i-1][j]
			} else {
				dp[i][j] = dp[i][j-1]
			}
		}
	}
	return float64(dp[len(want)][len(got)]) / float64(len(want))
}

func gradeCloze(answer, given string) bool {
	g := strings.Join(normalizeWords(given), " ")
	return g != "" && g == strings.Join(normalizeWords(answer), " ")
}

func (a *App) listeningList(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	// Không gửi text/answer trước khi chấm (chép chính tả phải nghe thật);
	// cloze gửi câu có chỗ trống để điền từ còn thiếu.
	items := []map[string]any{}
	for _, it := range a.study.Listening {
		items = append(items, map[string]any{"id": it.ID, "title": it.Title,
			"level": it.Level, "cloze": it.Cloze, "word_count": len(normalizeWords(it.Text))})
	}
	writeJSON(w, map[string]any{"items": items,
		"note": "Bài nghe đọc bằng giọng đọc (TTS) của máy/trình duyệt — cần có giọng tiếng Anh trên máy. Chỉnh tốc độ đọc rồi bấm Nghe."})
}

// listeningText gửi văn bản bài nghe cho TTS của trình duyệt đọc (giao
// diện không hiển thị; học sinh nghe rồi mới chép/điền, chấm mới hiện đáp án).
func (a *App) listeningText(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, it := range a.study.Listening {
		if it.ID == r.URL.Query().Get("id") {
			writeJSON(w, map[string]any{"id": it.ID, "text": it.Text})
			return
		}
	}
	writeErr(w, 404, "Không tìm thấy bài nghe")
}

func (a *App) listeningCheck(w http.ResponseWriter, r *http.Request) {
	var in struct {
		StudentID string `json:"student_id"`
		ItemID    string `json:"item_id"`
		Mode      string `json:"mode"`
		Given     string `json:"given"`
	}
	readJSON(r, &in)
	a.mu.Lock()
	defer a.mu.Unlock()
	var item *ListeningItem
	for i := range a.study.Listening {
		if a.study.Listening[i].ID == in.ItemID {
			item = &a.study.Listening[i]
			break
		}
	}
	if item == nil {
		writeErr(w, 404, "Không tìm thấy bài nghe")
		return
	}
	ratio, correct := 0.0, false
	if in.Mode == "cloze" {
		correct = gradeCloze(item.Answer, in.Given)
		if correct {
			ratio = 1
		}
	} else {
		in.Mode = "dictation"
		ratio = gradeDictation(item.Text, in.Given)
		correct = ratio >= 0.99
	}
	if a.studentByID(in.StudentID) != nil {
		if a.store.ListeningLog == nil {
			a.store.ListeningLog = map[string][]ListeningRec{}
		}
		a.store.ListeningLog[in.StudentID] = append(a.store.ListeningLog[in.StudentID],
			ListeningRec{ItemID: item.ID, Mode: in.Mode, Ratio: round2(ratio), At: time.Now()})
		a.saveLocked()
	}
	writeJSON(w, map[string]any{"correct": correct, "ratio": round2(ratio),
		"text": item.Text, "answer": item.Answer, "cloze": item.Cloze})
}

// ---- Kho đề mẫu theo cấu trúc tỉnh/năm (ma trận + seed cố định) ----

const examBankDisclaimer = "Đề mẫu tự biên soạn theo cấu trúc tham khảo, không phải đề chính thức của Sở GD&ĐT."

type ExamSet struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	StructureID string `json:"structure_id"`
	Structure   string `json:"structure"`
	Year        string `json:"year"`
	Subject     string `json:"subject"`
	Seed        int64  `json:"seed"`
	Minutes     int    `json:"minutes"`
	ShortCount  int    `json:"short_count"`
	EssayCount  int    `json:"essay_count"`
	Note        string `json:"note"`
}

var examBankYears = []string{"2024-2025", "2025-2026", "2026-2027"}
var examBankStructures = []string{"ha-noi", "tp-hcm", "da-nang"}

func seedOf(s string) int64 {
	h := fnv.New64a()
	h.Write([]byte("quangdev-on-thi-10|" + s))
	return int64(h.Sum64() % 1_000_000_007)
}

// examBankSets: bộ đề mẫu đặt tên theo cấu trúc tham khảo Hà Nội/TP.HCM/
// Đà Nẵng + năm học, mỗi môn một đề, seed cố định để đề ổn định.
func examBankSets() []ExamSet {
	var out []ExamSet
	for _, sid := range examBankStructures {
		st := structureByID(sid)
		for _, year := range examBankYears {
			for _, subj := range []string{"toan", "van", "anh"} {
				spec := st.Specs[subj]
				id := fmt.Sprintf("%s-%s-%s", sid, year, subj)
				out = append(out, ExamSet{
					ID: id, StructureID: sid, Structure: st.Name, Year: year, Subject: subj,
					Name: fmt.Sprintf("Đề mẫu %s — cấu trúc tham khảo %s, năm học %s",
						subjectNames[subj], strings.TrimSuffix(st.Name, " (tham khảo)"), year),
					Seed: seedOf(id), Minutes: spec.Minutes,
					ShortCount: spec.ShortCount, EssayCount: spec.EssayCount,
					Note: examBankDisclaimer,
				})
			}
		}
	}
	return out
}

func examSetByID(id string) (ExamSet, bool) {
	for _, s := range examBankSets() {
		if s.ID == id {
			return s, true
		}
	}
	return ExamSet{}, false
}

// topicAllocation chia số câu ngắn cho các chuyên đề của môn càng đều
// càng tốt; phần dư xoay vòng theo seed để mỗi bộ đề ma trận cố định
// nhưng khác nhau giữa các năm/cấu trúc.
func topicAllocation(topics []Topic, total int, seed int64) map[string]int {
	out := map[string]int{}
	if len(topics) == 0 || total <= 0 {
		return out
	}
	base, rem := total/len(topics), total%len(topics)
	start := int(seed % int64(len(topics)))
	if start < 0 {
		start = -start
	}
	for i, t := range topics {
		out[t.ID] = base
		// rem chuyên đề đầu tiên tính từ vị trí xoay seed được +1 câu.
		pos := (i - start + len(topics)) % len(topics)
		if pos < rem {
			out[t.ID]++
		}
	}
	return out
}

// examMatrix mô tả ma trận của một bộ đề: số câu ngắn theo chuyên đề +
// quota mức độ theo tỉ lệ cấu trúc.
func (a *App) examMatrix(set ExamSet) map[string]any {
	var topics []Topic
	for _, t := range a.topics {
		if t.Subject == set.Subject {
			topics = append(topics, t)
		}
	}
	alloc := topicAllocation(topics, set.ShortCount, set.Seed)
	rows := []map[string]any{}
	for _, t := range topics {
		rows = append(rows, map[string]any{"topic": t.ID, "topic_name": t.Name, "short_count": alloc[t.ID]})
	}
	spec := specForStructure(set.StructureID, set.Subject)
	return map[string]any{"topics": rows, "level_quota": levelQuotaRatios(set.ShortCount, spec.Ratios),
		"essay_count": set.EssayCount, "seed": set.Seed}
}

// buildMatrixExam sinh đề từ ngân hàng theo ma trận chuyên đề/mức độ cố
// định của bộ đề, dùng seed lưu sẵn nên cùng bộ đề luôn ra cùng câu hỏi.
func (a *App) buildMatrixExam(set ExamSet) []ExamQuestion {
	spec := specForStructure(set.StructureID, set.Subject)
	rng := rand.New(rand.NewSource(set.Seed))
	pool := a.allQuestions()
	var topics []Topic
	for _, t := range a.topics {
		if t.Subject == set.Subject {
			topics = append(topics, t)
		}
	}
	alloc := topicAllocation(topics, spec.ShortCount, set.Seed)
	quota := levelQuotaRatios(spec.ShortCount, spec.Ratios)
	used := map[string]bool{}
	var short []Question
	// Bốc theo từng chuyên đề đúng số câu ma trận, ưu tiên mức độ còn quota.
	for _, t := range topics {
		cands := filterQuestions(pool, set.Subject, t.ID, "", shortTypeSet())
		sort.Slice(cands, func(i, j int) bool { return cands[i].ID < cands[j].ID })
		rng.Shuffle(len(cands), func(i, j int) { cands[i], cands[j] = cands[j], cands[i] })
		need := alloc[t.ID]
		for need > 0 {
			best := -1
			for i, q := range cands {
				if used[q.ID] {
					continue
				}
				if best < 0 || quota[q.Level] > quota[cands[best].Level] {
					best = i
				}
			}
			if best < 0 {
				break
			}
			q := cands[best]
			used[q.ID] = true
			if quota[q.Level] > 0 {
				quota[q.Level]--
			}
			short = append(short, q)
			need--
		}
	}
	// Chuyên đề thiếu câu: bù từ chuyên đề khác cùng môn.
	if len(short) < spec.ShortCount {
		rest := filterQuestions(pool, set.Subject, "", "", shortTypeSet())
		sort.Slice(rest, func(i, j int) bool { return rest[i].ID < rest[j].ID })
		rng.Shuffle(len(rest), func(i, j int) { rest[i], rest[j] = rest[j], rest[i] })
		for _, q := range rest {
			if len(short) >= spec.ShortCount {
				break
			}
			if !used[q.ID] {
				used[q.ID] = true
				short = append(short, q)
			}
		}
	}
	var essays []Question
	if spec.EssayCount > 0 {
		cands := filterQuestions(pool, set.Subject, "", "", essayTypeSet())
		sort.Slice(cands, func(i, j int) bool { return cands[i].ID < cands[j].ID })
		rng.Shuffle(len(cands), func(i, j int) { cands[i], cands[j] = cands[j], cands[i] })
		for _, q := range cands {
			if len(essays) >= spec.EssayCount {
				break
			}
			if !used[q.ID] {
				used[q.ID] = true
				essays = append(essays, q)
			}
		}
	}
	if len(short) == 0 && len(essays) == 0 {
		return nil
	}
	var out []ExamQuestion
	if len(short) == 0 || len(essays) == 0 || spec.ShortPoints <= 0 {
		all := append(short, essays...)
		for _, q := range all {
			out = append(out, ExamQuestion{q, 10.0 / float64(len(all))})
		}
		return reorderGroups(out)
	}
	for _, q := range short {
		out = append(out, ExamQuestion{q, spec.ShortPoints / float64(len(short))})
	}
	essayTotal := 10 - spec.ShortPoints
	weights := make([]float64, len(essays))
	for i := range weights {
		weights[i] = 1
	}
	if set.Subject == "van" && len(essays) == 2 {
		weights = []float64{1, 2}
	}
	wSum := 0.0
	for _, w := range weights {
		wSum += w
	}
	for i, q := range essays {
		out = append(out, ExamQuestion{q, essayTotal * weights[i] / wSum})
	}
	return reorderGroups(out)
}

func (a *App) examBankList(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	sets := []map[string]any{}
	for _, s := range examBankSets() {
		sets = append(sets, map[string]any{"set": s, "matrix": a.examMatrix(s)})
	}
	writeJSON(w, map[string]any{"sets": sets, "note": examBankDisclaimer})
}

// ---- Sổ tay công thức + phiếu bài tập in/PDF ----

// buildWorksheet chọn câu cho phiếu bài tập theo môn/chuyên đề/số câu/
// mức độ; seed cố định thì phiếu ổn định (in lại ra cùng câu).
func buildWorksheet(pool []Question, subject, topic, level string, count int, seed int64) []Question {
	if count <= 0 {
		count = 10
	}
	if count > 60 {
		count = 60
	}
	cands := filterQuestions(pool, subject, topic, level, nil)
	sort.Slice(cands, func(i, j int) bool { return cands[i].ID < cands[j].ID })
	rng := rand.New(rand.NewSource(seed))
	if level != "" {
		rng.Shuffle(len(cands), func(i, j int) { cands[i], cands[j] = cands[j], cands[i] })
		if count < len(cands) {
			cands = cands[:count]
		}
		return cands
	}
	return pickQuestions(cands, count, rng)
}

// answerText: đáp án dạng chữ dễ đọc cho trang đáp án cuối phiếu in.
func answerText(q Question) string {
	switch q.Type {
	case "trac-nghiem", "doc-hieu", "phat-am", "trong-am":
		ans := strings.TrimSpace(q.Answer)
		if len(ans) == 1 && ans[0] >= 'A' && ans[0] <= 'H' {
			idx := int(ans[0] - 'A')
			if idx < len(q.Options) {
				return ans + ". " + stripOptionPrefix(q.Options[idx])
			}
		}
		return ans
	case "dung-sai":
		parts := []string{}
		for i, c := range parseDungSai(q.Answer) {
			v := "Sai"
			if c == 'D' {
				v = "Đúng"
			}
			parts = append(parts, fmt.Sprintf("%d. %s", i+1, v))
		}
		return strings.Join(parts, " · ")
	case "ghep-noi":
		parts := []string{}
		for i, idx := range parseIndexList(q.Answer) {
			left := fmt.Sprintf("Ý %d", i+1)
			if i < len(q.Items) {
				left = q.Items[i]
			}
			right := "—"
			if idx >= 0 && idx < len(q.Options) {
				right = stripOptionPrefix(q.Options[idx])
			}
			parts = append(parts, left+" → "+right)
		}
		return strings.Join(parts, " · ")
	case "sap-xep":
		els := q.Items
		if len(els) == 0 {
			els = q.Options
		}
		parts := []string{}
		for _, idx := range parseIndexList(q.Answer) {
			if idx >= 0 && idx < len(els) {
				parts = append(parts, stripOptionPrefix(els[idx]))
			}
		}
		return strings.Join(parts, " → ")
	case "dien-khuyet":
		return strings.Join(strings.Split(q.Answer, ";;"), " | ")
	default:
		return strings.Join(strings.Split(q.Answer, "|"), " / ")
	}
}

const printCSS = `<style>
body{font-family:system-ui,"Segoe UI",Arial,sans-serif;color:#16213c;max-width:820px;margin:24px auto;padding:0 18px;line-height:1.55}
h1{color:#0b1f4b;font-size:22px}h2{color:#14306e;font-size:17px;margin-top:22px}
.meta{color:#5b6b8c}.q{margin:16px 0;page-break-inside:avoid}.q b.no{color:#0b1f4b}
.passage{background:#fffbeb;border-left:4px solid #d97706;padding:10px 14px;white-space:pre-wrap}
.opts{margin:6px 0 6px 18px}.blank{border-bottom:1px dotted #888;min-height:26px;margin:8px 0}
.toolbar{background:#e8eefc;border-radius:12px;padding:12px 14px;margin-bottom:16px}
button{background:#2563eb;color:#fff;border:0;padding:10px 18px;border-radius:10px;font-size:15px;cursor:pointer}
.answer-key{page-break-before:always}.formula{background:#f6f8ff;border-radius:10px;padding:10px 14px;margin:8px 0}
@media print{.toolbar{display:none}body{margin:0}}
</style>`

func printPage(title, body string) string {
	return `<!DOCTYPE html><html lang="vi"><head><meta charset="utf-8">` +
		`<meta name="viewport" content="width=device-width, initial-scale=1"><title>` +
		html.EscapeString(title) + ` — QuangDev Ôn Thi 10</title>` + printCSS + `</head><body>` +
		`<div class="toolbar"><b>Trang in QuangDev Ôn Thi 10.</b> Bấm nút để in hoặc lưu PDF ` +
		`(chọn máy in “Save as PDF / Microsoft Print to PDF”). Đáp án nằm ở trang cuối — ` +
		`in riêng phần đề cho học sinh nếu cần.<br><br><button onclick="window.print()">🖨 In / Lưu PDF</button></div>` +
		body + `</body></html>`
}

func questionHTML(q Question, no int, points float64) string {
	var b strings.Builder
	b.WriteString(`<div class="q"><b class="no">Câu ` + strconv.Itoa(no) + `.</b> `)
	if points > 0 {
		b.WriteString(`<span class="meta">(` + strconv.FormatFloat(round2(points), 'f', -1, 64) + ` điểm · ` +
			html.EscapeString(levelNames[q.Level]) + `)</span> `)
	}
	if q.Passage != "" {
		b.WriteString(`<div class="passage">` + html.EscapeString(q.Passage) + `</div>`)
	}
	b.WriteString(html.EscapeString(q.Question))
	if len(q.Items) > 0 {
		b.WriteString(`<div class="opts">`)
		for i, it := range q.Items {
			b.WriteString(strconv.Itoa(i+1) + `. ` + html.EscapeString(it) + `<br>`)
		}
		b.WriteString(`</div>`)
	}
	if len(q.Options) > 0 {
		b.WriteString(`<div class="opts">`)
		for i, o := range q.Options {
			label := stripOptionPrefix(o)
			if q.Type == "ghep-noi" || q.Type == "sap-xep" {
				b.WriteString(strconv.Itoa(i+1) + `. ` + html.EscapeString(label) + `<br>`)
			} else {
				b.WriteString(string(rune('A'+i)) + `. ` + html.EscapeString(label) + `<br>`)
			}
		}
		b.WriteString(`</div>`)
	}
	if isEssayType(q.Type) {
		for i := 0; i < 6; i++ {
			b.WriteString(`<div class="blank"></div>`)
		}
	} else if len(q.Options) == 0 {
		b.WriteString(`<div class="blank"></div>`)
	}
	b.WriteString(`</div>`)
	return b.String()
}

func answerKeyHTML(qs []Question) string {
	var b strings.Builder
	b.WriteString(`<div class="answer-key"><h1>Đáp án + lời giải</h1>`)
	for i, q := range qs {
		b.WriteString(`<div class="q"><b class="no">Câu ` + strconv.Itoa(i+1) + `.</b> <b>` +
			html.EscapeString(answerText(q)) + `</b>`)
		if q.Explanation != "" {
			b.WriteString(`<br>` + html.EscapeString(q.Explanation))
		}
		if len(q.Rubric) > 0 {
			b.WriteString(`<br><span class="meta">Tiêu chí chấm: ` +
				html.EscapeString(strings.Join(q.Rubric, "; ")) + `</span>`)
		}
		b.WriteString(`</div>`)
	}
	b.WriteString(`</div>`)
	return b.String()
}

// formulasHTML: sổ tay công thức theo chuyên đề (trang in).
func (a *App) formulasHTML(subject, topicID string) string {
	var b strings.Builder
	title := "Sổ tay công thức"
	if subjectNames[subject] != "" {
		title += " — " + subjectNames[subject]
	}
	b.WriteString(`<h1>` + html.EscapeString(title) + `</h1><p class="meta">QuangDev Ôn Thi 10 v` + version + `</p>`)
	for _, t := range a.topics {
		if subject != "" && t.Subject != subject {
			continue
		}
		if topicID != "" && t.ID != topicID {
			continue
		}
		b.WriteString(`<h2>` + html.EscapeString(subjectNames[t.Subject]+" — "+t.Name) + `</h2>`)
		b.WriteString(`<p>` + html.EscapeString(t.Theory) + `</p>`)
		for _, f := range t.Formulas {
			b.WriteString(`<div class="formula">` + html.EscapeString(f) + `</div>`)
		}
		if t.Example.Q != "" {
			b.WriteString(`<p><b>Ví dụ:</b> ` + html.EscapeString(t.Example.Q) +
				`<br><b>Lời giải:</b> ` + html.EscapeString(t.Example.A) + `</p>`)
		}
		if len(t.Errors) > 0 {
			b.WriteString(`<p><b>Lỗi hay mắc:</b> ` + html.EscapeString(strings.Join(t.Errors, "; ")) + `</p>`)
		}
		if len(t.Tips) > 0 {
			b.WriteString(`<p><b>Mẹo:</b> ` + html.EscapeString(strings.Join(t.Tips, "; ")) + `</p>`)
		}
	}
	return printPage(title, b.String())
}

// worksheetHTML: phiếu bài tập + đáp án riêng trang cuối.
func worksheetHTML(title, subtitle string, qs []Question, points []float64) string {
	var b strings.Builder
	b.WriteString(`<h1>` + html.EscapeString(title) + `</h1>`)
	b.WriteString(`<p class="meta">` + html.EscapeString(subtitle) + `</p>`)
	b.WriteString(`<p>Họ và tên: ………………………………………… Lớp: ……… Ngày: …/…/……</p>`)
	for i, q := range qs {
		p := 0.0
		if i < len(points) {
			p = points[i]
		}
		b.WriteString(questionHTML(q, i+1, p))
	}
	b.WriteString(answerKeyHTML(qs))
	return printPage(title, b.String())
}

func (a *App) printFormulas(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, a.formulasHTML(r.URL.Query().Get("subject"), r.URL.Query().Get("topic")))
}

func (a *App) printWorksheet(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	subject, topic, level := q.Get("subject"), q.Get("topic"), q.Get("level")
	count, _ := strconv.Atoi(q.Get("count"))
	seed, err := strconv.ParseInt(q.Get("seed"), 10, 64)
	if err != nil || seed == 0 {
		seed = time.Now().UnixNano() % 1_000_000_007
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	qs := buildWorksheet(a.allQuestions(), subject, topic, level, count, seed)
	title := "Phiếu bài tập"
	if subjectNames[subject] != "" {
		title += " " + subjectNames[subject]
	}
	if t, ok := a.topicByID(topic); ok {
		title += " — " + t.Name
	}
	sub := fmt.Sprintf("%d câu · QuangDev Ôn Thi 10 · mã phiếu (seed) %d — nhập lại seed này để in đúng phiếu cũ", len(qs), seed)
	if levelNames[level] != "" {
		sub += " · mức độ " + levelNames[level]
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, worksheetHTML(title, sub, qs, nil))
}

func (a *App) printExamSet(w http.ResponseWriter, r *http.Request) {
	set, ok := examSetByID(r.URL.Query().Get("id"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	eqs := a.buildMatrixExam(set)
	qs := make([]Question, len(eqs))
	points := make([]float64, len(eqs))
	for i, eq := range eqs {
		qs[i], points[i] = eq.Question, eq.Points
	}
	sub := fmt.Sprintf("Thời gian làm bài: %d phút · %d câu · seed %d · %s",
		set.Minutes, len(qs), set.Seed, examBankDisclaimer)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, worksheetHTML(set.Name, sub, qs, points))
}

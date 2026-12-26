package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// App thật từ dữ liệu nhúng (topics/questions/study) để test v0.3.
func realApp(t *testing.T) *App {
	t.Helper()
	a, err := loadApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a.store.Students = []Student{{ID: "hs-1", Name: "Minh Anh", DailyGoalMin: 60}}
	return a
}

func TestStudyDataAndFlashcards(t *testing.T) {
	a := realApp(t)
	if len(a.study.Vocab) < 300 {
		t.Fatalf("từ vựng phải >=300, được %d", len(a.study.Vocab))
	}
	seen := map[string]bool{}
	themes := map[string]bool{}
	for _, v := range a.study.Vocab {
		if v.Word == "" || v.Meaning == "" || v.Example == "" || v.Theme == "" {
			t.Fatalf("từ vựng thiếu trường: %+v", v)
		}
		if seen[v.Word] {
			t.Fatalf("từ vựng trùng: %s", v.Word)
		}
		seen[v.Word] = true
		themes[v.Theme] = true
	}
	if len(themes) < 8 {
		t.Fatalf("từ vựng phải theo nhiều chủ đề, được %d", len(themes))
	}
	if len(a.study.Literature) < 20 || len(a.study.Listening) < 20 {
		t.Fatalf("dẫn chứng Văn %d, bài nghe %d", len(a.study.Literature), len(a.study.Listening))
	}
	for _, it := range a.study.Listening {
		if !strings.Contains(it.Text, it.Answer) || !strings.Contains(it.Cloze, "_____") {
			t.Fatalf("bài nghe %s cloze/answer không khớp text", it.ID)
		}
	}
	cards := a.flashcards()
	byDeck := map[string]int{}
	ids := map[string]bool{}
	for _, c := range cards {
		byDeck[c.Deck]++
		if ids[c.ID] || c.Front == "" || c.Back == "" {
			t.Fatalf("thẻ lỗi/trùng id: %+v", c)
		}
		ids[c.ID] = true
	}
	// Toán: tổng formulas của các chuyên đề Toán; Anh = từ vựng; Văn = dẫn chứng.
	wantToan := 0
	for _, tp := range a.topics {
		if tp.Subject == "toan" {
			wantToan += len(tp.Formulas)
		}
	}
	if byDeck["toan"] != wantToan || byDeck["anh"] != len(a.study.Vocab) ||
		byDeck["van"] != len(a.study.Literature) {
		t.Fatalf("số thẻ theo bộ sai: %v (toán muốn %d)", byDeck, wantToan)
	}
	t.Logf("flashcard: toán %d, anh %d, văn %d, tổng %d", byDeck["toan"], byDeck["anh"], byDeck["van"], len(cards))
}

func TestFlashSpacedRepetition(t *testing.T) {
	now := time.Date(2026, 12, 27, 10, 0, 0, 0, time.Local)
	// Chưa thuộc: hẹn ngày mai.
	st := nextFlashState(FlashState{}, false, now)
	if st.Stage != 0 || st.Known || !st.NextReview.Equal(now.AddDate(0, 0, 1)) {
		t.Fatalf("chưa thuộc phải hẹn +1 ngày: %+v", st)
	}
	// Thuộc lần đầu +1, lần hai +3, lần ba +7, lần bốn thuộc hẳn.
	st = nextFlashState(FlashState{}, true, now)
	if !st.NextReview.Equal(now.AddDate(0, 0, 1)) || st.Known {
		t.Fatalf("thuộc lần 1 phải hẹn +1: %+v", st)
	}
	st = nextFlashState(st, true, now.AddDate(0, 0, 1))
	if st.Stage != 1 || !st.NextReview.Equal(now.AddDate(0, 0, 1+3)) {
		t.Fatalf("thuộc lần 2 phải hẹn +3: %+v", st)
	}
	st = nextFlashState(st, true, now.AddDate(0, 0, 4))
	if st.Stage != 2 || !st.NextReview.Equal(now.AddDate(0, 0, 4+7)) {
		t.Fatalf("thuộc lần 3 phải hẹn +7: %+v", st)
	}
	st = nextFlashState(st, true, now.AddDate(0, 0, 11))
	if st.Stage != 3 || st.Known {
		t.Fatalf("thuộc lần 4 vào vòng cuối: %+v", st)
	}
	st = nextFlashState(st, true, now.AddDate(0, 0, 18))
	if !st.Known || st.dueOn(now.AddDate(0, 0, 365)) {
		t.Fatalf("thuộc ở vòng cuối phải Known và không đến hạn nữa: %+v", st)
	}
	// Sai giữa chừng reset về +1.
	st = nextFlashState(FlashState{Stage: 2, Reviews: 3}, false, now)
	if st.Stage != 0 || st.Known || !st.NextReview.Equal(now.AddDate(0, 0, 1)) {
		t.Fatalf("sai phải reset +1: %+v", st)
	}
	if !(FlashState{}).dueOn(now) {
		t.Fatal("thẻ mới phải đến hạn")
	}
}

func TestListeningGrading(t *testing.T) {
	text := "My school is near my house, so I walk there every morning."
	if r := gradeDictation(text, text); r != 1 {
		t.Fatalf("chép đúng nguyên văn phải 1, được %v", r)
	}
	if r := gradeDictation(text, "my school is near my house so i walk there every morning"); r != 1 {
		t.Fatalf("chép đúng bỏ dấu câu/hoa thường phải 1, được %v", r)
	}
	if r := gradeDictation(text, "My school is near my house"); r <= 0 || r >= 1 {
		t.Fatalf("chép thiếu phải điểm một phần, được %v", r)
	}
	if r := gradeDictation(text, "completely different words here"); r != 0 {
		t.Fatalf("chép sai hẳn phải 0, được %v", r)
	}
	if !gradeCloze("walk", " Walk ") || gradeCloze("walk", "run") || gradeCloze("walk", "") {
		t.Fatal("chấm điền từ sai")
	}
}

func TestWorksheetAndFormulasPrint(t *testing.T) {
	a := realApp(t)
	qs1 := buildWorksheet(a.allQuestions(), "toan", "can-thuc", "", 10, 12345)
	qs2 := buildWorksheet(a.allQuestions(), "toan", "can-thuc", "", 10, 12345)
	if len(qs1) != 10 || len(qs2) != 10 {
		t.Fatalf("phiếu phải 10 câu: %d %d", len(qs1), len(qs2))
	}
	for i := range qs1 {
		if qs1[i].ID != qs2[i].ID || qs1[i].Subject != "toan" || qs1[i].Topic != "can-thuc" {
			t.Fatalf("phiếu seed cố định phải ổn định/đúng lọc: %s vs %s", qs1[i].ID, qs2[i].ID)
		}
	}
	lv := buildWorksheet(a.allQuestions(), "anh", "", "van-dung-cao", 8, 99)
	for _, q := range lv {
		if q.Level != "van-dung-cao" || q.Subject != "anh" {
			t.Fatalf("phiếu lọc mức độ sai: %+v", q)
		}
	}
	htmlOut := worksheetHTML("Phiếu bài tập Toán", "10 câu", qs1, nil)
	if !strings.Contains(htmlOut, "Câu 1.") || !strings.Contains(htmlOut, "Đáp án + lời giải") ||
		!strings.Contains(htmlOut, "page-break-before") || !strings.Contains(htmlOut, "window.print()") {
		t.Fatal("phiếu in thiếu câu hỏi/đáp án trang cuối/nút in")
	}
	// Đáp án nằm sau toàn bộ phần đề.
	if strings.Index(htmlOut, "<h1>Đáp án + lời giải</h1>") < strings.Index(htmlOut, "Câu 10.") {
		t.Fatal("đáp án phải ở trang cuối, sau câu cuối")
	}
	f := a.formulasHTML("toan", "")
	if !strings.Contains(f, "Sổ tay công thức — Toán") || !strings.Contains(f, "Căn thức") {
		t.Fatal("sổ tay công thức Toán thiếu chuyên đề")
	}
}

func TestExamBankMatrixDeterministic(t *testing.T) {
	a := realApp(t)
	sets := examBankSets()
	// 3 cấu trúc tỉnh x 3 năm học x 3 môn.
	if len(sets) != 27 {
		t.Fatalf("kho đề phải 27 bộ, được %d", len(sets))
	}
	for _, s := range sets {
		if s.Seed == 0 || !strings.Contains(s.Name, s.Year) ||
			!strings.Contains(s.Note, "không phải đề chính thức") {
			t.Fatalf("bộ đề thiếu seed/năm/ghi chú tự biên soạn: %+v", s)
		}
	}
	set, ok := examSetByID("ha-noi-2025-2026-toan")
	if !ok {
		t.Fatal("thiếu bộ đề Hà Nội 2025-2026 Toán")
	}
	eqs1, eqs2 := a.buildMatrixExam(set), a.buildMatrixExam(set)
	if len(eqs1) != set.ShortCount+set.EssayCount || len(eqs1) != len(eqs2) {
		t.Fatalf("đề ma trận sai số câu: %d muốn %d", len(eqs1), set.ShortCount+set.EssayCount)
	}
	total := 0.0
	topicCount := map[string]int{}
	for i := range eqs1 {
		if eqs1[i].Question.ID != eqs2[i].Question.ID {
			t.Fatal("cùng seed phải ra cùng đề (ổn định)")
		}
		total += eqs1[i].Points
		if isShortType(eqs1[i].Question.Type) {
			topicCount[eqs1[i].Question.Topic]++
		}
	}
	if total < 9.99 || total > 10.01 {
		t.Fatalf("đề ma trận tổng điểm phải 10, được %v", total)
	}
	// Ma trận chuyên đề: số câu ngắn từng chuyên đề khớp allocation.
	matrix := a.examMatrix(set)
	for _, row := range matrix["topics"].([]map[string]any) {
		if topicCount[row["topic"].(string)] != row["short_count"].(int) {
			t.Fatalf("ma trận chuyên đề %s: đề có %d, ma trận %d",
				row["topic"], topicCount[row["topic"].(string)], row["short_count"])
		}
	}
	// Bộ đề khác năm phải khác seed (đề khác nhau).
	other, _ := examSetByID("ha-noi-2026-2027-toan")
	if other.Seed == set.Seed {
		t.Fatal("bộ đề khác năm phải khác seed")
	}
	// Văn có tự luận, Anh toàn câu ngắn.
	van, _ := examSetByID("tp-hcm-2025-2026-van")
	essays := 0
	for _, eq := range a.buildMatrixExam(van) {
		if isEssayType(eq.Question.Type) {
			essays++
		}
	}
	if essays != van.EssayCount {
		t.Fatalf("đề Văn TP.HCM phải %d tự luận, được %d", van.EssayCount, essays)
	}
}

func TestStudyAPIHTTP(t *testing.T) {
	a := realApp(t)
	srv := httptest.NewServer(a.routes())
	defer srv.Close()
	get := func(path string) map[string]any {
		resp, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var out map[string]any
		json.NewDecoder(resp.Body).Decode(&out)
		return out
	}
	post := func(path string, body any) map[string]any {
		raw, _ := json.Marshal(body)
		resp, err := http.Post(srv.URL+path, "application/json", bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var out map[string]any
		json.NewDecoder(resp.Body).Decode(&out)
		return out
	}
	health := get("/api/health")
	if health["version"] != "0.7.1" || health["vocab"].(float64) < 300 ||
		health["exam_sets"].(float64) != 27 {
		t.Fatalf("health v0.4 sai: %v", health)
	}
	fl := get("/api/flashcards?student_id=hs-1&deck=anh")
	cards := fl["cards"].([]any)
	if len(cards) < 300 {
		t.Fatalf("flashcard Anh qua API phải >=300, được %d", len(cards))
	}
	cardID := cards[0].(map[string]any)["id"].(string)
	marked := post("/api/flashcards/mark", map[string]any{
		"student_id": "hs-1", "card_id": cardID, "known": true})
	if marked["ok"] != true {
		t.Fatalf("đánh dấu flashcard lỗi: %v", marked)
	}
	lis := get("/api/listening")
	items := lis["items"].([]any)
	if len(items) == 0 {
		t.Fatal("không có bài nghe")
	}
	if _, leaked := items[0].(map[string]any)["text"]; leaked {
		t.Fatal("danh sách bài nghe không được lộ text trước khi chấm")
	}
	itemID := items[0].(map[string]any)["id"].(string)
	text := get("/api/listening/text?id=" + itemID)["text"].(string)
	chk := post("/api/listening/check", map[string]any{
		"student_id": "hs-1", "item_id": itemID, "mode": "dictation", "given": text})
	if chk["correct"] != true || chk["ratio"].(float64) != 1 {
		t.Fatalf("chấm chép chính tả đúng phải đạt 1: %v", chk)
	}
	bank := get("/api/exam-bank")
	if len(bank["sets"].([]any)) != 27 ||
		!strings.Contains(bank["note"].(string), "không phải đề chính thức") {
		t.Fatalf("kho đề qua API sai: %v", bank["note"])
	}
	sess := post("/api/session/start", map[string]any{
		"kind": "de-mau", "exam_set_id": "da-nang-2025-2026-anh", "student_id": "hs-1"})
	qs := sess["questions"].([]any)
	if len(qs) != 45 || !strings.Contains(sess["title"].(string), "Đà Nẵng") {
		t.Fatalf("làm đề mẫu Đà Nẵng Anh phải 45 câu: %d %v", len(qs), sess["title"])
	}
	for _, path := range []string{"/print/formulas?subject=toan",
		"/print/worksheet?subject=toan&count=5&seed=7",
		"/print/exam-set?id=ha-noi-2025-2026-anh"} {
		resp, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		buf := new(bytes.Buffer)
		buf.ReadFrom(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != 200 || !strings.Contains(buf.String(), "window.print()") {
			t.Fatalf("trang in %s lỗi: %d", path, resp.StatusCode)
		}
	}
}

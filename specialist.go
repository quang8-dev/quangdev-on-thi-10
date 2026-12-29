package main

// v0.8: chuyên mục "Đề chuyên nâng cao" — 60 đề/môn Toán, Ngữ văn,
// Tiếng Anh cho học sinh thi chuyên vào lớp 10. Đề luyện tập gốc tự
// biên soạn (data/specialist.json, sinh bởi data/generate_specialist_*.py
// + scripts/merge-specialist.py), không sao chép đề thi chính thức.
// Đáp án/giải thích chỉ trả về sau khi nộp bài; câu tự luận học sinh tự
// chấm theo rubric sau khi xem đáp án mẫu.

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"html"
	"math"
	"net/http"
	"sort"
	"strings"
	"time"
)

//go:embed data/specialist.json
var embeddedSpecialist []byte

type SpecialistQuestion struct {
	ID          string   `json:"id"`
	Type        string   `json:"type"` // trac-nghiem|dien-dap-an|viet-lai-cau|tu-luan|viet-doan
	Title       string   `json:"title"`
	Prompt      string   `json:"prompt"`
	Options     []string `json:"options"`
	Answer      string   `json:"answer"`
	Explanation string   `json:"explanation"`
	Points      float64  `json:"points"`
	Rubric      []string `json:"rubric"`
}

type SpecialistExam struct {
	ID          string               `json:"id"`
	Subject     string               `json:"subject"` // toan|van|anh
	Title       string               `json:"title"`
	Topic       string               `json:"topic"`
	Difficulty  string               `json:"difficulty"` // Khó|Rất khó|Chuyên sâu
	TimeMinutes int                  `json:"time_minutes"`
	TotalScore  float64              `json:"total_score"`
	Structure   string               `json:"structure"`
	Questions   []SpecialistQuestion `json:"questions"`
}

type SpecialistData struct {
	Note  string           `json:"note"`
	Exams []SpecialistExam `json:"exams"`
}

type SpecialistRec struct {
	ExamID      string             `json:"exam_id"`
	Subject     string             `json:"subject"`
	Score10     float64            `json:"score10"`
	AutoScore   float64            `json:"auto_score"`
	SelfScore   float64            `json:"self_score"`
	DurationSec int                `json:"duration_sec"`
	FinishedAt  time.Time          `json:"finished_at"`
	Given       map[string]string  `json:"given,omitempty"`
	SelfScores  map[string]float64 `json:"self_scores,omitempty"`
}

var specialistData = func() SpecialistData {
	var d SpecialistData
	_ = json.Unmarshal(embeddedSpecialist, &d)
	return d
}()

func specialistExamByID(id string) (SpecialistExam, bool) {
	for _, e := range specialistData.Exams {
		if e.ID == id {
			return e, true
		}
	}
	return SpecialistExam{}, false
}

func specialistAutoType(t string) bool {
	return t == "trac-nghiem" || t == "dien-dap-an" || t == "viet-lai-cau"
}

// gradeSpecialistAuto chấm câu tự động; trả điểm đạt (0..points).
func gradeSpecialistAuto(q SpecialistQuestion, given string) float64 {
	g := strings.TrimSpace(given)
	if g == "" {
		return 0
	}
	if q.Type == "trac-nghiem" {
		ans := strings.ToUpper(strings.TrimSpace(q.Answer))
		got := strings.ToUpper(g)
		if len(got) > 1 { // học sinh gõ cả nội dung lựa chọn
			for i, opt := range q.Options {
				if normalizeAnswer(stripOptionPrefix(opt)) == normalizeAnswer(g) {
					got = string(rune('A' + i))
					break
				}
			}
		}
		if got == ans {
			return q.Points
		}
		return 0
	}
	// Điền đáp án / viết lại câu: so khớp thường hoá, chấp nhận các
	// phương án ngăn bằng "|" và bỏ dấu câu cuối.
	ng := normalizeAnswer(strings.TrimRight(g, ".!?"))
	for _, alt := range strings.Split(q.Answer, "|") {
		if ng == normalizeAnswer(strings.TrimRight(strings.TrimSpace(alt), ".!?")) {
			return q.Points
		}
	}
	return 0
}

func (a *App) specialistList(w http.ResponseWriter, r *http.Request) {
	subject := r.URL.Query().Get("subject")
	diff := r.URL.Query().Get("difficulty")
	q := normalizeAnswer(r.URL.Query().Get("q"))
	studentID := r.URL.Query().Get("student_id")
	a.mu.Lock()
	defer a.mu.Unlock()
	best := map[string]float64{}
	count := map[string]int{}
	for _, rec := range a.store.SpecialistLog[studentID] {
		count[rec.ExamID]++
		if rec.Score10 > best[rec.ExamID] {
			best[rec.ExamID] = rec.Score10
		}
	}
	type item struct {
		ID          string  `json:"id"`
		Subject     string  `json:"subject"`
		Title       string  `json:"title"`
		Topic       string  `json:"topic"`
		Difficulty  string  `json:"difficulty"`
		TimeMinutes int     `json:"time_minutes"`
		TotalScore  float64 `json:"total_score"`
		Structure   string  `json:"structure"`
		Questions   int     `json:"questions"`
		Attempts    int     `json:"attempts"`
		BestScore   float64 `json:"best_score"`
	}
	items := []item{}
	counts := map[string]int{}
	topics := map[string]bool{}
	for _, e := range specialistData.Exams {
		counts[e.Subject]++
		topics[e.Topic] = true
		if subject != "" && e.Subject != subject {
			continue
		}
		if diff != "" && e.Difficulty != diff {
			continue
		}
		if q != "" && !strings.Contains(normalizeAnswer(e.Title+" "+e.Topic+" "+e.Structure), q) {
			continue
		}
		items = append(items, item{e.ID, e.Subject, e.Title, e.Topic, e.Difficulty,
			e.TimeMinutes, e.TotalScore, e.Structure, len(e.Questions),
			count[e.ID], best[e.ID]})
	}
	topicList := []string{}
	for t := range topics {
		topicList = append(topicList, t)
	}
	sort.Strings(topicList)
	writeJSON(w, map[string]any{"note": specialistData.Note, "counts": counts,
		"topics": topicList, "exams": items})
}

// specialistExam trả đề KHÔNG kèm đáp án/giải thích/rubric.
func (a *App) specialistExam(w http.ResponseWriter, r *http.Request) {
	e, ok := specialistExamByID(r.URL.Query().Get("id"))
	if !ok {
		http.Error(w, `{"error":"Không tìm thấy đề"}`, http.StatusNotFound)
		return
	}
	qs := make([]map[string]any, 0, len(e.Questions))
	for _, qq := range e.Questions {
		qs = append(qs, map[string]any{"id": qq.ID, "type": qq.Type,
			"title": qq.Title, "prompt": qq.Prompt, "options": qq.Options,
			"points": qq.Points, "auto": specialistAutoType(qq.Type)})
	}
	writeJSON(w, map[string]any{"id": e.ID, "subject": e.Subject,
		"title": e.Title, "topic": e.Topic, "difficulty": e.Difficulty,
		"time_minutes": e.TimeMinutes, "total_score": e.TotalScore,
		"structure": e.Structure, "questions": qs})
}

type specialistSubmitReq struct {
	StudentID   string             `json:"student_id"`
	ExamID      string             `json:"exam_id"`
	Answers     map[string]string  `json:"answers"`
	SelfScores  map[string]float64 `json:"self_scores"`
	DurationSec int                `json:"duration_sec"`
	Save        bool               `json:"save"` // false: chỉ chấm xem giải thích; true: lưu sau tự chấm
}

func (a *App) specialistSubmit(w http.ResponseWriter, r *http.Request) {
	var req specialistSubmitReq
	if err := readJSON(r, &req); err != nil {
		http.Error(w, `{"error":"Dữ liệu không hợp lệ"}`, http.StatusBadRequest)
		return
	}
	e, ok := specialistExamByID(req.ExamID)
	if !ok {
		http.Error(w, `{"error":"Không tìm thấy đề"}`, http.StatusNotFound)
		return
	}
	auto, self, maxAuto, maxSelf := 0.0, 0.0, 0.0, 0.0
	review := []map[string]any{}
	for _, qq := range e.Questions {
		given := req.Answers[qq.ID]
		row := map[string]any{"id": qq.ID, "type": qq.Type, "title": qq.Title,
			"prompt": qq.Prompt, "options": qq.Options, "given": given,
			"answer": qq.Answer, "explanation": qq.Explanation,
			"rubric": qq.Rubric, "points": qq.Points,
			"auto": specialistAutoType(qq.Type)}
		if specialistAutoType(qq.Type) {
			pts := gradeSpecialistAuto(qq, given)
			auto += pts
			maxAuto += qq.Points
			row["earned"] = pts
			row["correct"] = pts >= qq.Points-1e-9
		} else {
			maxSelf += qq.Points
			s := req.SelfScores[qq.ID]
			if s < 0 {
				s = 0
			}
			if s > qq.Points {
				s = qq.Points
			}
			self += s
			row["earned"] = s
		}
		review = append(review, row)
	}
	total := auto + self
	score10 := 0.0
	if e.TotalScore > 0 {
		score10 = math.Round(total/e.TotalScore*100) / 10
	}
	if req.Save && req.StudentID != "" {
		a.mu.Lock()
		if a.store.SpecialistLog == nil {
			a.store.SpecialistLog = map[string][]SpecialistRec{}
		}
		rec := SpecialistRec{ExamID: e.ID, Subject: e.Subject,
			Score10: score10, AutoScore: auto, SelfScore: self,
			DurationSec: req.DurationSec, FinishedAt: time.Now(),
			Given: req.Answers, SelfScores: req.SelfScores}
		log := append(a.store.SpecialistLog[req.StudentID], rec)
		if len(log) > 500 {
			log = log[len(log)-500:]
		}
		a.store.SpecialistLog[req.StudentID] = log
		// Ghi thêm vào lịch sử bài làm chung để tiến độ/báo cáo thấy.
		a.store.Attempts = append(a.store.Attempts, Attempt{
			ID: randID("att-"), StudentID: req.StudentID, Kind: "de-chuyen",
			Subject: e.Subject, Topic: e.Title,
			StartedAt:  time.Now().Add(-time.Duration(req.DurationSec) * time.Second),
			FinishedAt: time.Now(), DurationSec: req.DurationSec,
			Score10: score10, Total: len(e.Questions)})
		a.saveLocked()
		a.mu.Unlock()
	}
	writeJSON(w, map[string]any{"exam_id": e.ID, "title": e.Title,
		"auto_score": auto, "max_auto": maxAuto, "self_score": self,
		"max_self": maxSelf, "total": total, "total_score": e.TotalScore,
		"score10": score10, "review": review})
}

// printSpecialist: phiếu in/PDF. answers=1 in đáp án + giải thích ở
// trang riêng sau đề; mặc định chỉ in đề (không lộ đáp án).
func (a *App) printSpecialist(w http.ResponseWriter, r *http.Request) {
	e, ok := specialistExamByID(r.URL.Query().Get("id"))
	if !ok {
		http.Error(w, "Không tìm thấy đề", http.StatusNotFound)
		return
	}
	withAns := r.URL.Query().Get("answers") == "1"
	var b strings.Builder
	b.WriteString(`<!DOCTYPE html><html lang="vi"><head><meta charset="utf-8"><title>` +
		html.EscapeString(e.Title) + `</title><style>
body{font-family:"Times New Roman",serif;max-width:800px;margin:24px auto;padding:0 20px;line-height:1.55;color:#111}
h1{font-size:20px;text-align:center}h2{font-size:16px;margin-top:26px}
.meta{text-align:center;color:#444}.q{margin:16px 0;page-break-inside:avoid}
pre{white-space:pre-wrap;font-family:inherit;margin:4px 0}
.ans{background:#f4f7fb;border:1px solid #ccd;padding:10px 14px;margin:8px 0}
@media print{button{display:none}.pagebreak{page-break-before:always}}
</style></head><body><button onclick="window.print()">🖨 In / Lưu PDF</button>`)
	fmt.Fprintf(&b, "<h1>QUANGDEV ÔN THI 10 — ĐỀ CHUYÊN NÂNG CAO</h1><h1>%s</h1>"+
		"<p class=\"meta\">Môn: %s · Chủ đề: %s · Mức độ: %s<br>Thời gian: %d phút · Thang điểm: %.0f · %s</p>"+
		"<p class=\"meta\"><i>Đề luyện tập gốc tự biên soạn theo cấu trúc tham khảo thi chuyên vào lớp 10, không phải đề thi chính thức.</i></p>",
		html.EscapeString(e.Title), html.EscapeString(subjectNames[e.Subject]),
		html.EscapeString(e.Topic), html.EscapeString(e.Difficulty),
		e.TimeMinutes, e.TotalScore, html.EscapeString(e.Structure))
	for i, qq := range e.Questions {
		fmt.Fprintf(&b, "<div class=\"q\"><b>Câu %d. %s</b> (%.2g điểm)<pre>%s</pre>",
			i+1, html.EscapeString(qq.Title), qq.Points, html.EscapeString(qq.Prompt))
		for j, opt := range qq.Options {
			fmt.Fprintf(&b, "<div>%s. %s</div>", string(rune('A'+j)),
				html.EscapeString(stripOptionPrefix(opt)))
		}
		b.WriteString("</div>")
	}
	if withAns {
		b.WriteString("<div class=\"pagebreak\"></div><h1>ĐÁP ÁN & GIẢI THÍCH CHI TIẾT</h1>")
		for i, qq := range e.Questions {
			fmt.Fprintf(&b, "<h2>Câu %d. %s (%.2g điểm)</h2><div class=\"ans\"><b>Đáp án:</b><pre>%s</pre></div>"+
				"<b>Giải thích:</b><pre>%s</pre>", i+1, html.EscapeString(qq.Title),
				qq.Points, html.EscapeString(qq.Answer), html.EscapeString(qq.Explanation))
			if len(qq.Rubric) > 0 {
				b.WriteString("<b>Tiêu chí chấm:</b><ul>")
				for _, rb := range qq.Rubric {
					b.WriteString("<li>" + html.EscapeString(rb) + "</li>")
				}
				b.WriteString("</ul>")
			}
		}
	}
	b.WriteString("</body></html>")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(b.String()))
}

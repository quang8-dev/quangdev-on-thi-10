package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"quangdev-on-thi-10/internal/qrcode"
)

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	w.WriteHeader(code)
	writeJSON(w, map[string]any{"error": msg})
}

func readJSON(r *http.Request, v any) error {
	defer r.Body.Close()
	return json.NewDecoder(http.MaxBytesReader(nil, r.Body, 8<<20)).Decode(v)
}

func (a *App) isAdmin(r *http.Request) bool {
	tok := r.Header.Get("X-Token")
	a.mu.Lock()
	defer a.mu.Unlock()
	exp, ok := a.tokens[tok]
	return tok != "" && ok && time.Now().Before(exp)
}

// requireAdmin / requireManage trả false nếu đã ghi lỗi.
func (a *App) requireAdmin(w http.ResponseWriter, r *http.Request) bool {
	if !a.isAdmin(r) {
		writeErr(w, 401, "Cần đăng nhập quản trị")
		return false
	}
	return true
}

func (a *App) requireManage(w http.ResponseWriter, r *http.Request) bool {
	if !a.requireAdmin(w, r) {
		return false
	}
	a.mu.Lock()
	st := a.licenseStatus(time.Now())
	a.mu.Unlock()
	if !st.CanManage {
		writeErr(w, 403, "Bản quyền đã hết hạn: tính năng quản lý tạm khóa (vẫn xem kiến thức và làm bài cơ bản được). Kích hoạt key mới ở mục Bản quyền.")
		return false
	}
	return true
}

// publicQuestion: câu hỏi gửi cho giao diện — có passage/items/rubric
// để hiển thị mọi dạng câu, nhưng KHÔNG có answer/explanation (chỉ trả
// sau khi kiểm tra/nộp bài). Blanks chỉ là SỐ chỗ trống dien-khuyet.
type publicQuestion struct {
	ID        string   `json:"id"`
	Subject   string   `json:"subject"`
	Topic     string   `json:"topic"`
	TopicName string   `json:"topic_name"`
	Level     string   `json:"level"`
	Type      string   `json:"type"`
	Question  string   `json:"question"`
	Options   []string `json:"options"`
	Points    float64  `json:"points"`
	Passage   string   `json:"passage,omitempty"`
	GroupID   string   `json:"group_id,omitempty"`
	Items     []string `json:"items,omitempty"`
	Rubric    []string `json:"rubric,omitempty"`
	Blanks    int      `json:"blanks,omitempty"`
}

func (a *App) publicQ(eq ExamQuestion) publicQuestion {
	q := eq.Question
	name := q.Topic
	if t, ok := a.topicByID(q.Topic); ok {
		name = t.Name
	}
	opts := q.Options
	if opts == nil {
		opts = []string{}
	}
	items := q.Items
	// Ngân hàng thiếu items: suy ra số ý từ độ dài đáp án (chỉ số lượng,
	// không lộ nội dung đáp án) để giao diện vẫn dựng được ô trả lời.
	if len(items) == 0 {
		n := 0
		switch q.Type {
		case "dung-sai":
			n = len(parseDungSai(q.Answer))
		case "ghep-noi":
			n = len(parseIndexList(q.Answer))
		}
		for i := 0; i < n; i++ {
			items = append(items, fmt.Sprintf("Ý %d", i+1))
		}
	}
	blanks := 0
	if q.Type == "dien-khuyet" {
		blanks = len(strings.Split(q.Answer, ";;"))
	}
	return publicQuestion{
		ID: q.ID, Subject: q.Subject, Topic: q.Topic, TopicName: name,
		Level: q.Level, Type: q.Type, Question: q.Question, Options: opts,
		Points: round2(eq.Points), Passage: q.Passage, GroupID: q.GroupID,
		Items: items, Rubric: q.Rubric, Blanks: blanks,
	}
}

func (a *App) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, appHTML)
	})
	mux.HandleFunc("/icon.png", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		w.Write(iconPNG)
	})
	mux.HandleFunc("/manifest.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/manifest+json")
		fmt.Fprint(w, `{"name":"QuangDev Ôn Thi 10","short_name":"Ôn Thi 10","start_url":"/","display":"standalone","background_color":"#0b1f4b","theme_color":"#0b1f4b","icons":[{"src":"/icon.png","sizes":"512x512","type":"image/png"}]}`)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		defer a.mu.Unlock()
		writeJSON(w, map[string]any{"app": "QuangDev Ôn Thi 10", "version": version, "ok": true,
			"topics": len(a.topics), "questions": len(a.allQuestions()),
			"flashcards": len(a.flashcards()), "vocab": len(a.study.Vocab),
			"listening": len(a.study.Listening), "exam_sets": len(examBankSets()),
			"classes": len(a.store.Classes), "assignments": len(a.store.Assignments),
			"arena_scores": len(a.store.ArenaScores), "essay_prompts": len(essayPrompts), "speaking_items": len(speakingItems),
			"specialist_exams": len(specialistData.Exams)})
	})
	mux.HandleFunc("/api/shutdown", a.shutdown)
	mux.HandleFunc("/api/bootstrap", a.bootstrap)
	mux.HandleFunc("/api/admin/login", a.adminLogin)
	mux.HandleFunc("/api/admin/password", a.adminPassword)
	mux.HandleFunc("/api/student", a.saveStudent)
	mux.HandleFunc("/api/student/delete", a.deleteStudent)
	mux.HandleFunc("/api/topics", a.listTopics)
	mux.HandleFunc("/api/search", a.search)
	mux.HandleFunc("/api/session/start", a.sessionStart)
	mux.HandleFunc("/api/practice/check", a.practiceCheck)
	mux.HandleFunc("/api/session/submit", a.sessionSubmit)
	mux.HandleFunc("/api/progress", a.progress)
	mux.HandleFunc("/api/wrong/remove", a.wrongRemove)
	mux.HandleFunc("/api/wrong/note", a.wrongNote)
	mux.HandleFunc("/api/mark", a.markToggle)
	mux.HandleFunc("/api/ai/explain", a.aiExplain)
	mux.HandleFunc("/api/ai/key", a.aiKey)
	mux.HandleFunc("/api/ai/generate", a.aiGenerate)
	mux.HandleFunc("/api/ai/proxy-ping", a.aiProxyPing)
	mux.HandleFunc("/api/ai/save", a.aiSave)
	mux.HandleFunc("/api/license", a.licenseInfo)
	mux.HandleFunc("/api/license/activate", a.licenseActivate)
	mux.HandleFunc("/api/license/create", a.licenseCreate)
	mux.HandleFunc("/api/license/plans", a.licensePlansSave)
	mux.HandleFunc("/api/license/revoke", a.licenseRevoke)
	mux.HandleFunc("/api/license/revocation/import", a.revocationImport)
	mux.HandleFunc("/api/customers", a.customers)
	mux.HandleFunc("/api/flashcards", a.flashcardsList)
	mux.HandleFunc("/api/flashcards/mark", a.flashMark)
	mux.HandleFunc("/api/listening", a.listeningList)
	mux.HandleFunc("/api/listening/text", a.listeningText)
	mux.HandleFunc("/api/listening/check", a.listeningCheck)
	mux.HandleFunc("/api/exam-bank", a.examBankList)
	mux.HandleFunc("/api/specialist", a.specialistList)
	mux.HandleFunc("/api/specialist/exam", a.specialistExam)
	mux.HandleFunc("/api/specialist/submit", a.specialistSubmit)
	mux.HandleFunc("/print/specialist", a.printSpecialist)
	mux.HandleFunc("/print/formulas", a.printFormulas)
	mux.HandleFunc("/print/worksheet", a.printWorksheet)
	mux.HandleFunc("/print/exam-set", a.printExamSet)
	mux.HandleFunc("/api/roadmap", a.roadmap)
	mux.HandleFunc("/api/roadmap/goals", a.roadmapGoals)
	mux.HandleFunc("/api/report/config", a.reportConfig)
	mux.HandleFunc("/api/report/preview", a.reportPreview)
	mux.HandleFunc("/api/report/send", a.reportSend)
	mux.HandleFunc("/api/classes", a.classesList)
	mux.HandleFunc("/api/classes/delete", a.classDelete)
	mux.HandleFunc("/api/classes/members", a.classMembers)
	mux.HandleFunc("/api/classes/import", a.classImport)
	mux.HandleFunc("/api/classes/detail", a.classroomDetail)
	mux.HandleFunc("/api/classes/export", a.classExport)
	mux.HandleFunc("/api/assignments", a.assignmentsCreate)
	mux.HandleFunc("/api/class/join", a.classJoin)
	mux.HandleFunc("/api/assignment/start", a.assignmentStart)
	mux.HandleFunc("/phong", a.roomPage)
	mux.HandleFunc("/api/rooms/create", a.roomCreate)
	mux.HandleFunc("/api/rooms/join", a.roomJoin)
	mux.HandleFunc("/api/rooms/state", a.roomState)
	mux.HandleFunc("/api/rooms/start", a.roomStart)
	mux.HandleFunc("/api/rooms/close", a.roomClose)
	mux.HandleFunc("/api/rooms/submit", a.roomSubmit)
	mux.HandleFunc("/api/rooms/list", a.roomsList)
	mux.HandleFunc("/api/rooms/qr", a.roomQR)
	mux.HandleFunc("/api/duels/create", a.duelCreate)
	mux.HandleFunc("/api/duels/join", a.duelJoin)
	mux.HandleFunc("/api/duels/state", a.duelState)
	mux.HandleFunc("/api/duels/answer", a.duelAnswer)
	mux.HandleFunc("/api/duels/hotseat", a.hotseatCreate)
	mux.HandleFunc("/api/duels/hotseat/submit", a.hotseatSubmit)
	mux.HandleFunc("/api/arena/leaderboard", a.arenaLeaderboard)
	mux.HandleFunc("/api/essay/prompts", a.essayPromptsList)
	mux.HandleFunc("/api/essay/grade", a.essayGrade)
	mux.HandleFunc("/api/essay/history", a.essayHistory)
	mux.HandleFunc("/api/essay/delete", a.essayDelete)
	mux.HandleFunc("/api/speaking/items", a.speakingList)
	mux.HandleFunc("/api/speaking/score", a.speakingScore)
	mux.HandleFunc("/api/backup/export", a.backupExport)
	mux.HandleFunc("/api/backup/import", a.backupImport)
	mux.HandleFunc("/api/guide", a.guideAPI)
	mux.HandleFunc("/api/guide.md", a.guideMarkdownDownload)
	mux.HandleFunc("/print/guide", a.guidePrint)
	a.registerV09Core(mux)
	a.registerV09AI(mux)
	a.registerV09Teacher(mux)
	return mux
}

func (a *App) shutdown(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w, r) {
		return
	}
	writeJSON(w, map[string]any{"ok": true, "message": "Đang thoát hẳn QuangDev Ôn Thi 10"})
	go func() {
		time.Sleep(300 * time.Millisecond)
		os.Exit(0)
	}()
}

func (a *App) bootstrap(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	counts := map[string]int{}
	topicCounts := map[string]int{}
	for _, q := range a.allQuestions() {
		counts[q.Subject]++
		topicCounts[q.Topic]++
	}
	topicMeta := []map[string]any{}
	for _, t := range a.topics {
		topicMeta = append(topicMeta, map[string]any{"id": t.ID, "subject": t.Subject, "name": t.Name, "questions": topicCounts[t.ID]})
	}
	writeJSON(w, map[string]any{
		"version": version, "subjects": subjectNames, "levels": levelNames,
		"types": typeNames, "exam_structures": examStructuresInfo(),
		"question_counts": counts, "topics": topicMeta,
		"flashcard_counts": a.flashCounts(""), "vocab_count": len(a.study.Vocab),
		"listening_count": len(a.study.Listening), "exam_bank_count": len(examBankSets()),
		"exam_bank_note": examBankDisclaimer, "essay_prompt_count": len(essayPrompts), "speaking_count": len(speakingItems),
		"students": a.store.Students, "license": a.licenseStatus(time.Now()),
		"plans": a.store.licensePlans(), "purchase_info": a.store.purchaseInfo(),
		"gemini_set": a.store.GeminiKeyEnc != "", "gemini_model": geminiModelOf(a.store),
		"gemini_models": geminiModelSuggestions,
		"ai_mode":       aiModeOf(a.store), "proxy_url": a.store.ProxyURL,
		"proxy_code_set":      a.store.ProxyCodeEnc != "",
		"is_default_password": a.store.AdminHash == hashSecret(defaultAdminPassword),
		"machine_id":          machineID(),
	})
}

func aiModeOf(s Store) string {
	if s.AIMode == "proxy" {
		return "proxy"
	}
	return "own"
}

func geminiModelOf(s Store) string {
	// v0.6.1: dữ liệu cũ lưu model mặc định cũ gemini-2.0-flash thì
	// chuyển sang mặc định mới; model người dùng tự chọn khác giữ nguyên.
	if s.GeminiModel != "" && s.GeminiModel != "gemini-2.0-flash" {
		return s.GeminiModel
	}
	return defaultGeminiModel
}

func (a *App) adminLogin(w http.ResponseWriter, r *http.Request) {
	var in struct{ Password string }
	readJSON(r, &in)
	a.mu.Lock()
	defer a.mu.Unlock()
	if hashSecret(in.Password) != a.store.AdminHash {
		writeErr(w, 401, "Sai mật khẩu quản trị")
		return
	}
	tok := randID("tok-")
	a.tokens[tok] = time.Now().Add(12 * time.Hour)
	writeJSON(w, map[string]any{"token": tok, "is_default_password": a.store.AdminHash == hashSecret(defaultAdminPassword)})
}

func (a *App) adminPassword(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w, r) {
		return
	}
	var in struct{ Old, New string }
	readJSON(r, &in)
	if len(in.New) < 8 {
		writeErr(w, 400, "Mật khẩu mới cần ít nhất 8 ký tự")
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if hashSecret(in.Old) != a.store.AdminHash {
		writeErr(w, 401, "Mật khẩu cũ không đúng")
		return
	}
	a.store.AdminHash = hashSecret(in.New)
	a.saveLocked()
	writeJSON(w, map[string]any{"ok": true})
}

func (a *App) saveStudent(w http.ResponseWriter, r *http.Request) {
	var in Student
	if err := readJSON(r, &in); err != nil || strings.TrimSpace(in.Name) == "" {
		writeErr(w, 400, "Cần nhập tên học sinh")
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if in.ID != "" {
		if st := a.studentByID(in.ID); st != nil {
			st.Name, st.ExamDate, st.TargetScore = strings.TrimSpace(in.Name), in.ExamDate, in.TargetScore
			st.DailyGoalMin, st.ReminderAt = in.DailyGoalMin, in.ReminderAt
			if len(in.TargetScores) > 0 {
				st.TargetScores = in.TargetScores
			}
			a.saveLocked()
			writeJSON(w, st)
			return
		}
	}
	st := Student{ID: randID("hs-"), Name: strings.TrimSpace(in.Name), ExamDate: in.ExamDate,
		TargetScore: in.TargetScore, TargetScores: in.TargetScores,
		DailyGoalMin: in.DailyGoalMin, ReminderAt: in.ReminderAt, CreatedAt: time.Now()}
	if st.DailyGoalMin <= 0 {
		st.DailyGoalMin = 60
	}
	a.store.Students = append(a.store.Students, st)
	a.saveLocked()
	writeJSON(w, st)
}

func (a *App) deleteStudent(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w, r) {
		return
	}
	var in struct{ ID string }
	readJSON(r, &in)
	a.mu.Lock()
	defer a.mu.Unlock()
	var kept []Student
	for _, s := range a.store.Students {
		if s.ID != in.ID {
			kept = append(kept, s)
		}
	}
	a.store.Students = kept
	var attempts []Attempt
	for _, at := range a.store.Attempts {
		if at.StudentID != in.ID {
			attempts = append(attempts, at)
		}
	}
	a.store.Attempts = attempts
	delete(a.store.WrongBook, in.ID)
	delete(a.store.Marked, in.ID)
	delete(a.store.FlashProgress, in.ID)
	delete(a.store.ListeningLog, in.ID)
	for ci := range a.store.Classes {
		var kept []ClassMember
		for _, m := range a.store.Classes[ci].Members {
			if m.StudentID != in.ID {
				kept = append(kept, m)
			}
		}
		a.store.Classes[ci].Members = kept
	}
	if a.store.ParentReport.StudentID == in.ID {
		a.store.ParentReport.StudentID = ""
	}
	a.saveLocked()
	writeJSON(w, map[string]any{"ok": true})
}

func (a *App) listTopics(w http.ResponseWriter, r *http.Request) {
	subject, q := r.URL.Query().Get("subject"), normalizeAnswer(r.URL.Query().Get("q"))
	a.mu.Lock()
	defer a.mu.Unlock()
	counts := map[string]int{}
	for _, qu := range a.allQuestions() {
		counts[qu.Topic]++
	}
	var out []map[string]any
	for _, t := range a.topics {
		if subject != "" && t.Subject != subject {
			continue
		}
		if q != "" && !strings.Contains(normalizeAnswer(t.Name+" "+t.Theory+" "+strings.Join(t.Formulas, " ")), q) {
			continue
		}
		out = append(out, map[string]any{"topic": t, "questions": counts[t.ID]})
	}
	writeJSON(w, map[string]any{"topics": out})
}

func (a *App) search(w http.ResponseWriter, r *http.Request) {
	q := normalizeAnswer(r.URL.Query().Get("q"))
	if q == "" {
		writeJSON(w, map[string]any{"topics": []any{}, "questions": []any{}})
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	var topics []Topic
	for _, t := range a.topics {
		if strings.Contains(normalizeAnswer(t.Name+" "+t.Theory), q) {
			topics = append(topics, t)
		}
	}
	var questions []publicQuestion
	for _, qu := range a.allQuestions() {
		if strings.Contains(normalizeAnswer(qu.Question+" "+qu.Explanation), q) {
			questions = append(questions, a.publicQ(ExamQuestion{qu, 0}))
			if len(questions) >= 30 {
				break
			}
		}
	}
	writeJSON(w, map[string]any{"topics": topics, "questions": questions})
}

// sessionStart phát đề. kind: luyen | test-nhanh | thi-thu | lam-lai |
// hon-hop | on-cau-sai. Tham số v0.2: structure (chung|ha-noi|tp-hcm|
// da-nang, cho thi-thu), order ("tang-dan" luyện tăng dần độ khó) hoặc
// progressive=true. hon-hop: subject một môn = hỗn hợp liên chuyên đề
// 20 câu/30 phút; subject trống/"tat-ca" = tổng hợp 3 môn 30 câu/45 phút.
// on-cau-sai: ôn các câu sai đến hạn hôm nay theo lịch ngắt quãng.
func (a *App) sessionStart(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Kind        string   `json:"kind"`
		Subject     string   `json:"subject"`
		Topic       string   `json:"topic"`
		Level       string   `json:"level"`
		Count       int      `json:"count"`
		StudentID   string   `json:"student_id"`
		QuestionIDs []string `json:"question_ids"`
		Structure   string   `json:"structure"`
		ExamSetID   string   `json:"exam_set_id"`
		Order       string   `json:"order"`
		Progressive bool     `json:"progressive"`
	}
	readJSON(r, &in)
	a.mu.Lock()
	defer a.mu.Unlock()
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	pool := a.allQuestions()
	var eqs []ExamQuestion
	minutes := 0
	title := ""
	structure := structureByID(in.Structure)
	switch in.Kind {
	case "de-mau": // kho đề mẫu tỉnh/năm, seed cố định nên đề ổn định
		set, ok := examSetByID(in.ExamSetID)
		if !ok {
			writeErr(w, 400, "Chọn bộ đề mẫu trong Kho đề")
			return
		}
		in.Subject = set.Subject
		eqs = a.buildMatrixExam(set)
		minutes = set.Minutes
		title = set.Name
		structure = structureByID(set.StructureID)
	case "thi-thu":
		if subjectNames[in.Subject] == "" {
			writeErr(w, 400, "Chọn môn thi thử: Toán, Văn hoặc Anh")
			return
		}
		var spec examSpec
		eqs, spec = buildExamStructure(pool, in.Subject, structure.ID, rng)
		minutes = spec.Minutes
		title = "Thi thử " + subjectNames[in.Subject] + " — " + structure.Name
	case "test-nhanh":
		if subjectNames[in.Subject] == "" {
			in.Subject = "toan"
		}
		eqs = buildQuickTest(pool, in.Subject, rng)
		minutes = 15
		title = "Test nhanh 15 phút — " + subjectNames[in.Subject]
	case "hon-hop":
		if subjectNames[in.Subject] != "" {
			eqs = buildMixed(pool, in.Subject, rng)
			minutes = 30
			title = "Đề hỗn hợp liên chuyên đề — " + subjectNames[in.Subject]
		} else {
			in.Subject = "tat-ca"
			eqs = buildMixedAll(pool, rng)
			minutes = 45
			title = "Test tổng hợp 3 môn (Toán + Văn + Anh)"
		}
	case "on-cau-sai":
		due := a.dueWrongEntries(in.StudentID, time.Now())
		if len(due) == 0 {
			writeErr(w, 404, "Hôm nay không có câu sai nào đến hạn ôn. Làm bài mới hoặc làm lại toàn bộ sổ tay nhé!")
			return
		}
		if len(due) > 20 {
			due = due[:20]
		}
		for _, e := range due {
			if q, ok := a.questionByID(e.QuestionID); ok {
				eqs = append(eqs, ExamQuestion{q, 0})
			}
		}
		for i := range eqs {
			eqs[i].Points = 10.0 / float64(len(eqs))
		}
		eqs = reorderGroups(eqs)
		title = "Ôn câu sai đến hạn hôm nay"
	case "lam-lai":
		ids := in.QuestionIDs
		if len(ids) == 0 { // mặc định: sổ tay câu sai của học sinh
			for _, e := range a.store.WrongBook[in.StudentID] {
				ids = append(ids, e.QuestionID)
			}
		}
		for _, id := range ids {
			if q, ok := a.questionByID(id); ok {
				eqs = append(eqs, ExamQuestion{q, 0})
			}
		}
		rng.Shuffle(len(eqs), func(i, j int) { eqs[i], eqs[j] = eqs[j], eqs[i] })
		if len(eqs) > 20 {
			eqs = eqs[:20]
		}
		for i := range eqs {
			eqs[i].Points = 10.0 / float64(len(eqs))
		}
		eqs = reorderGroups(eqs)
		title = "Làm lại câu sai / câu khó"
	default: // luyen
		in.Kind = "luyen"
		progressive := in.Progressive || in.Order == "tang-dan"
		eqs = buildPractice(pool, in.Subject, in.Topic, in.Level, in.Count, rng, progressive)
		title = "Luyện tập"
		if t, ok := a.topicByID(in.Topic); ok {
			title += " — " + t.Name
		}
		if progressive {
			title += " (tăng dần độ khó)"
		}
	}
	if len(eqs) == 0 {
		writeErr(w, 404, "Chưa có câu hỏi phù hợp trong ngân hàng (thử bỏ lọc mức độ/chuyên đề)")
		return
	}
	qs := make([]publicQuestion, 0, len(eqs))
	for _, eq := range eqs {
		qs = append(qs, a.publicQ(eq))
	}
	writeJSON(w, map[string]any{"kind": in.Kind, "subject": in.Subject, "topic": in.Topic,
		"title": title, "minutes": minutes, "questions": qs, "started_at": time.Now(),
		"structure": structure.ID, "structure_name": structure.Name,
		"structure_note": structure.Note, "order": in.Order})
}

func (a *App) practiceCheck(w http.ResponseWriter, r *http.Request) {
	var in struct {
		QuestionID string  `json:"question_id"`
		Given      string  `json:"given"`
		SelfScore  float64 `json:"self_score"`
	}
	readJSON(r, &in)
	a.mu.Lock()
	defer a.mu.Unlock()
	q, ok := a.questionByID(in.QuestionID)
	if !ok {
		writeErr(w, 404, "Không tìm thấy câu hỏi")
		return
	}
	ratio, correct := gradeOne(q, in.Given, in.SelfScore)
	writeJSON(w, map[string]any{"correct": correct, "ratio": ratio, "answer": q.Answer,
		"explanation": q.Explanation, "self_graded": isEssayType(q.Type), "rubric": q.Rubric})
}

func (a *App) sessionSubmit(w http.ResponseWriter, r *http.Request) {
	var in struct {
		StudentID      string       `json:"student_id"`
		Kind           string       `json:"kind"`
		Subject        string       `json:"subject"`
		Topic          string       `json:"topic"`
		StartedAt      time.Time    `json:"started_at"`
		DurationSec    int          `json:"duration_sec"`
		Answers        []Submission `json:"answers"`
		AssignmentID   string       `json:"assignment_id"`
		AssignmentCode string       `json:"assignment_code"`
		ClassID        string       `json:"class_id"`
	}
	if err := readJSON(r, &in); err != nil || len(in.Answers) == 0 {
		writeErr(w, 400, "Bài nộp trống")
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	st := a.studentByID(in.StudentID)
	if st == nil {
		writeErr(w, 400, "Chọn hồ sơ học sinh trước khi nộp bài")
		return
	}
	recs, score, correct := a.gradeAttempt(in.Answers)
	if len(recs) == 0 {
		writeErr(w, 400, "Không chấm được câu nào (câu hỏi không thuộc ngân hàng)")
		return
	}
	now := time.Now()
	if in.StartedAt.IsZero() {
		in.StartedAt = now
	}
	at := Attempt{ID: randID("bai-"), StudentID: st.ID, Kind: in.Kind, Subject: in.Subject,
		Topic: in.Topic, StartedAt: in.StartedAt, FinishedAt: now, DurationSec: in.DurationSec,
		Score10: score, Correct: correct, Total: len(recs), Answers: recs,
		AssignmentID: in.AssignmentID, AssignmentCode: in.AssignmentCode, ClassID: in.ClassID}
	// Bài giao: gắn đúng lớp/mã từ bài giao trên máy (không tin client).
	if as := a.assignmentByID(in.AssignmentID); as != nil {
		at.AssignmentCode, at.ClassID = as.Code, as.ClassID
		if at.Kind == "" || at.Kind == "luyen" {
			at.Kind = "giao-bai"
		}
	}
	if at.Kind == "" {
		at.Kind = "luyen"
	}
	a.store.Attempts = append(a.store.Attempts, at)
	a.updateWrongBookLocked(st.ID, recs, now)
	a.saveLocked()
	review := []map[string]any{}
	for _, rec := range recs {
		q, _ := a.questionByID(rec.QuestionID)
		review = append(review, map[string]any{
			"question": a.publicQ(ExamQuestion{q, rec.MaxPoints}), "given": rec.Given,
			"correct": rec.Correct, "points": rec.Points, "max_points": rec.MaxPoints,
			"answer": q.Answer, "explanation": q.Explanation,
		})
	}
	writeJSON(w, map[string]any{"attempt": at, "review": review,
		"wrong_left":      len(a.store.WrongBook[st.ID]),
		"wrong_due_count": len(a.dueWrongEntries(st.ID, now))})
}

func (a *App) progress(w http.ResponseWriter, r *http.Request) {
	studentID := r.URL.Query().Get("student_id")
	a.mu.Lock()
	defer a.mu.Unlock()
	st := a.studentByID(studentID)
	if st == nil {
		writeErr(w, 404, "Chưa chọn hồ sơ học sinh")
		return
	}
	attempts := a.studentAttempts(studentID)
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
	// Lịch sử rút gọn (không kèm từng đáp án cho nhẹ), mới nhất trước.
	history := []map[string]any{}
	for _, at := range attempts {
		history = append(history, map[string]any{"id": at.ID, "kind": at.Kind, "subject": at.Subject,
			"topic": at.Topic, "finished_at": at.FinishedAt, "duration_sec": at.DurationSec,
			"score10": at.Score10, "correct": at.Correct, "total": at.Total})
		if len(history) >= 50 {
			break
		}
	}
	now := time.Now()
	wrong := []map[string]any{}
	wrongDue := []map[string]any{}
	for _, e := range a.store.WrongBook[studentID] {
		if q, ok := a.questionByID(e.QuestionID); ok {
			item := map[string]any{"entry": e, "question": a.publicQ(ExamQuestion{q, 0}),
				"answer": q.Answer, "explanation": q.Explanation, "due": e.dueOn(now)}
			wrong = append(wrong, item)
			if e.dueOn(now) {
				wrongDue = append(wrongDue, item)
			}
		}
	}
	sort.Slice(wrong, func(i, j int) bool {
		return wrong[i]["entry"].(WrongEntry).WrongCount > wrong[j]["entry"].(WrongEntry).WrongCount
	})
	sort.Slice(wrongDue, func(i, j int) bool {
		return wrongDue[i]["entry"].(WrongEntry).NextReview.Before(wrongDue[j]["entry"].(WrongEntry).NextReview)
	})
	marked := []publicQuestion{}
	for _, id := range a.store.Marked[studentID] {
		if q, ok := a.questionByID(id); ok {
			marked = append(marked, a.publicQ(ExamQuestion{q, 0}))
		}
	}
	plan, daysLeft := a.buildPlan(st, time.Now(), 14)
	avg := 0.0
	if len(attempts) > 0 {
		sum := 0.0
		for _, at := range attempts {
			sum += at.Score10
		}
		avg = round2(sum / float64(len(attempts)))
	}
	writeJSON(w, map[string]any{
		"student": st, "attempts_count": len(attempts), "avg_score": avg,
		"by_subject": bySubject, "by_topic": byTopic, "by_level": byLevel,
		"history": history, "wrong_book": wrong, "marked": marked,
		"wrong_due": wrongDue, "wrong_due_count": len(wrongDue),
		"badges": badgesFor(attempts, len(a.store.WrongBook[studentID])),
		"plan":   plan, "days_left": daysLeft,
		"reminder_due":   reminderDue(st, attempts, time.Now()),
		"essay_count":    len(a.store.EssayLog[studentID]),
		"speaking_count": len(a.store.SpeakingLog[studentID]),
	})
}

func (a *App) wrongRemove(w http.ResponseWriter, r *http.Request) {
	var in struct {
		StudentID  string `json:"student_id"`
		QuestionID string `json:"question_id"`
	}
	readJSON(r, &in)
	a.mu.Lock()
	defer a.mu.Unlock()
	var kept []WrongEntry
	for _, e := range a.store.WrongBook[in.StudentID] {
		if e.QuestionID != in.QuestionID {
			kept = append(kept, e)
		}
	}
	a.store.WrongBook[in.StudentID] = kept
	a.saveLocked()
	writeJSON(w, map[string]any{"ok": true})
}

func (a *App) wrongNote(w http.ResponseWriter, r *http.Request) {
	var in struct {
		StudentID  string `json:"student_id"`
		QuestionID string `json:"question_id"`
		Note       string `json:"note"`
	}
	readJSON(r, &in)
	a.mu.Lock()
	defer a.mu.Unlock()
	entries := a.store.WrongBook[in.StudentID]
	for i := range entries {
		if entries[i].QuestionID == in.QuestionID {
			entries[i].Note = in.Note
		}
	}
	a.store.WrongBook[in.StudentID] = entries
	a.saveLocked()
	writeJSON(w, map[string]any{"ok": true})
}

func (a *App) markToggle(w http.ResponseWriter, r *http.Request) {
	var in struct {
		StudentID  string `json:"student_id"`
		QuestionID string `json:"question_id"`
	}
	readJSON(r, &in)
	a.mu.Lock()
	defer a.mu.Unlock()
	marked := a.store.Marked[in.StudentID]
	found := false
	var kept []string
	for _, id := range marked {
		if id == in.QuestionID {
			found = true
		} else {
			kept = append(kept, id)
		}
	}
	if !found {
		kept = append(kept, in.QuestionID)
	}
	a.store.Marked[in.StudentID] = kept
	a.saveLocked()
	writeJSON(w, map[string]any{"marked": !found})
}

// ---- Trợ lý AI ----

func (a *App) aiExplain(w http.ResponseWriter, r *http.Request) {
	var in struct {
		QuestionID string `json:"question_id"`
	}
	readJSON(r, &in)
	a.mu.Lock()
	defer a.mu.Unlock()
	q, ok := a.questionByID(in.QuestionID)
	if !ok {
		writeErr(w, 404, "Không tìm thấy câu hỏi")
		return
	}
	writeJSON(w, a.offlineExplain(q))
}

func (a *App) aiKey(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w, r) {
		return
	}
	var in struct {
		Key       string `json:"key"`
		Model     string `json:"model"`
		Mode      string `json:"mode"` // own | proxy
		ProxyURL  string `json:"proxy_url"`
		ProxyCode string `json:"proxy_code"` // rỗng = giữ nguyên; "DELETE" = xoá
	}
	readJSON(r, &in)
	a.mu.Lock()
	defer a.mu.Unlock()
	if in.Mode == "proxy" || in.Mode == "own" {
		a.store.AIMode = in.Mode
	}
	if in.ProxyURL != "" {
		a.store.ProxyURL = strings.TrimRight(strings.TrimSpace(in.ProxyURL), "/")
	}
	if in.ProxyCode == "DELETE" {
		a.store.ProxyCodeEnc = ""
	} else if strings.TrimSpace(in.ProxyCode) != "" {
		enc, err := encryptSecret(strings.TrimSpace(in.ProxyCode))
		if err != nil {
			writeErr(w, 500, "Không mã hoá được mã truy cập lớp")
			return
		}
		a.store.ProxyCodeEnc = enc
	}
	if strings.TrimSpace(in.Key) == "" && in.Model == "" && in.Mode == "" && in.ProxyURL == "" && in.ProxyCode == "" {
		a.store.GeminiKeyEnc = ""
		a.saveLocked()
		writeJSON(w, map[string]any{"ok": true, "gemini_set": false})
		return
	}
	if strings.TrimSpace(in.Key) != "" {
		enc, err := encryptSecret(strings.TrimSpace(in.Key))
		if err != nil {
			writeErr(w, 500, "Không mã hoá được API key: "+err.Error())
			return
		}
		a.store.GeminiKeyEnc = enc
	}
	if in.Model != "" {
		a.store.GeminiModel = in.Model
	}
	a.saveLocked()
	// Không bao giờ trả key về giao diện.
	writeJSON(w, map[string]any{"ok": true, "gemini_set": a.store.GeminiKeyEnc != "", "gemini_model": geminiModelOf(a.store), "ai_mode": aiModeOf(a.store), "proxy_url": a.store.ProxyURL, "proxy_code_set": a.store.ProxyCodeEnc != ""})
}

// aiProxyPing kiểm tra kết nối máy chủ QuangDev bằng cấu hình đã lưu
// (hoặc địa chỉ/mã vừa nhập chưa lưu) — không tốn lượt AI.
func (a *App) aiProxyPing(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w, r) {
		return
	}
	var in struct {
		ProxyURL  string `json:"proxy_url"`
		ProxyCode string `json:"proxy_code"`
	}
	readJSON(r, &in)
	a.mu.Lock()
	client := aiClientOf(a.store)
	a.mu.Unlock()
	client.Mode = "proxy"
	if strings.TrimSpace(in.ProxyURL) != "" {
		client.ProxyURL = in.ProxyURL
	}
	if strings.TrimSpace(in.ProxyCode) != "" {
		client.ProxyCode = in.ProxyCode
	}
	note, err := proxyCall(client, "ping", "")
	if err != nil {
		writeErr(w, 502, err.Error())
		return
	}
	writeJSON(w, map[string]any{"ok": true, "note": note})
}

func (a *App) aiGenerate(w http.ResponseWriter, r *http.Request) {
	if !a.requireManage(w, r) {
		return
	}
	var in struct {
		Topic string `json:"topic"`
		Level string `json:"level"`
		Count int    `json:"count"`
	}
	readJSON(r, &in)
	a.mu.Lock()
	topic, ok := a.topicByID(in.Topic)
	client := aiClientOf(a.store)
	a.mu.Unlock()
	if !ok {
		writeErr(w, 400, "Chọn chuyên đề để sinh câu hỏi")
		return
	}
	if levelNames[in.Level] == "" {
		in.Level = "thong-hieu"
	}
	if !client.ready() {
		writeErr(w, 400, client.notReadyMsg())
		return
	}
	qs, err := generateWithAI(client, topic, in.Level, in.Count)
	if err != nil {
		writeErr(w, 502, err.Error())
		return
	}
	writeJSON(w, map[string]any{"questions": qs, "note": "Xem trước: tick câu muốn giữ rồi bấm Lưu vào ngân hàng cá nhân"})
}

func (a *App) aiSave(w http.ResponseWriter, r *http.Request) {
	if !a.requireManage(w, r) {
		return
	}
	var in struct{ Questions []Question }
	readJSON(r, &in)
	a.mu.Lock()
	defer a.mu.Unlock()
	existing := map[string]bool{}
	for _, q := range a.allQuestions() {
		existing[normalizeAnswer(q.Question)] = true
	}
	saved := 0
	for _, q := range in.Questions {
		if q.Question == "" || len(q.Options) != 4 || existing[normalizeAnswer(q.Question)] {
			continue
		}
		if _, ok := a.topicByID(q.Topic); !ok {
			continue
		}
		q.ID = randID("ai-")
		q.Type = "trac-nghiem"
		q.Personal = true
		a.store.PersonalQuestions = append(a.store.PersonalQuestions, q)
		existing[normalizeAnswer(q.Question)] = true
		saved++
	}
	a.saveLocked()
	writeJSON(w, map[string]any{"saved": saved, "personal_total": len(a.store.PersonalQuestions)})
}

// ---- Bản quyền ----

func (a *App) licenseInfo(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	writeJSON(w, map[string]any{"license": a.licenseStatus(time.Now()),
		"plans": a.store.licensePlans(), "purchase_info": a.store.purchaseInfo(),
		"machine_id": machineID()})
}

func (a *App) licenseActivate(w http.ResponseWriter, r *http.Request) {
	var in struct{ Key string }
	readJSON(r, &in)
	lic, err := parseLicense(pinnedPublicKey(), in.Key)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.store.LicenseKey = strings.TrimSpace(in.Key)
	a.saveLocked()
	st := a.licenseStatus(time.Now())
	writeJSON(w, map[string]any{"ok": true, "license": st, "activated_for": lic.Customer})
}

// licenseCreate: người bán tạo key bằng mật khẩu quản trị (mở khóa ký DEV/
// chính thức). Không chặn theo CanManage để máy người bán hết dùng thử
// vẫn tạo key được; cần đăng nhập quản trị + đúng mật khẩu.
func (a *App) licenseCreate(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w, r) {
		return
	}
	var in struct {
		Password  string `json:"password"`
		Customer  string `json:"customer"`
		Plan      string `json:"plan"`
		MachineID string `json:"machine_id"`
		Phone     string `json:"phone"`
	}
	readJSON(r, &in)
	a.mu.Lock()
	plan, ok := a.store.planByID(in.Plan)
	a.mu.Unlock()
	if !ok {
		writeErr(w, 400, "Chọn gói bản quyền")
		return
	}
	if strings.TrimSpace(in.MachineID) == "" {
		writeErr(w, 400, "Cần mã máy của khách (khách xem ở mục Bản quyền trên máy của họ)")
		return
	}
	priv, label, err := unlockAdminKey(in.Password)
	if err != nil {
		writeErr(w, 401, "Mật khẩu quản trị không mở được khóa ký ("+label+"): "+err.Error())
		return
	}
	now := time.Now()
	lic := License{Version: 1, Product: "quangdev-on-thi-10", ID: newLicenseID(),
		Customer: strings.TrimSpace(in.Customer), Plan: plan.ID,
		MachineID: strings.ToUpper(strings.TrimSpace(in.MachineID)), IssuedAt: now.Unix()}
	if plan.Months > 0 {
		lic.ExpiresAt = now.AddDate(0, plan.Months, 0).Unix()
	}
	key, err := signLicense(priv, lic)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	qrB64 := ""
	if png, err := qrcode.Encode(key, qrcode.Medium, 320); err == nil {
		qrB64 = base64.StdEncoding.EncodeToString(png)
	}
	a.mu.Lock()
	a.store.Customers = append(a.store.Customers, Customer{
		ID: randID("kh-"), Name: lic.Customer, Phone: in.Phone, Plan: plan.ID,
		AmountVND: plan.PriceVND, MachineID: lic.MachineID, LicenseID: lic.ID,
		Date: now.Format("2006-01-02"),
	})
	a.saveLocked()
	a.mu.Unlock()
	fileJSON, _ := json.MarshalIndent(map[string]any{"key": key, "customer": lic.Customer,
		"plan": plan.Name, "machine_id": lic.MachineID}, "", "  ")
	writeJSON(w, map[string]any{"key": key, "license": lic, "qr_png_base64": qrB64,
		"file_name": "QuangDevOnThi10-key-" + lic.ID + ".json", "file_content": string(fileJSON),
		"key_label": label})
}

func (a *App) licensePlansSave(w http.ResponseWriter, r *http.Request) {
	if !a.requireManage(w, r) {
		return
	}
	var in struct {
		Plans        []LicensePlan     `json:"plans"`
		PurchaseInfo map[string]string `json:"purchase_info"`
	}
	readJSON(r, &in)
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(in.Plans) > 0 {
		a.store.LicensePlans = in.Plans
	}
	if len(in.PurchaseInfo) > 0 {
		a.store.PurchaseInfo = in.PurchaseInfo
	}
	a.saveLocked()
	writeJSON(w, map[string]any{"ok": true, "plans": a.store.licensePlans()})
}

func (a *App) licenseRevoke(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w, r) {
		return
	}
	var in struct {
		Password  string `json:"password"`
		LicenseID string `json:"license_id"`
	}
	readJSON(r, &in)
	priv, _, err := unlockAdminKey(in.Password)
	if err != nil {
		writeErr(w, 401, "Mật khẩu quản trị không đúng")
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	found := false
	for _, id := range a.store.RevokedIDs {
		if id == in.LicenseID {
			found = true
		}
	}
	if !found {
		a.store.RevokedIDs = append(a.store.RevokedIDs, in.LicenseID)
	}
	a.store.RevocationIssuedAt = time.Now().Unix()
	a.saveLocked()
	signed, err := signRevocation(priv, RevocationList{Version: 1, Product: "quangdev-on-thi-10",
		IssuedAt: a.store.RevocationIssuedAt, RevokedIDs: a.store.RevokedIDs})
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, map[string]any{"ok": true, "signed_revocation": signed})
}

func (a *App) revocationImport(w http.ResponseWriter, r *http.Request) {
	var sr SignedRevocation
	if err := readJSON(r, &sr); err != nil {
		writeErr(w, 400, "Dữ liệu thu hồi không đọc được")
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	added, err := a.applyRevocation(sr)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	a.saveLocked()
	writeJSON(w, map[string]any{"ok": true, "added": added, "license": a.licenseStatus(time.Now())})
}

func (a *App) customers(w http.ResponseWriter, r *http.Request) {
	if !a.requireManage(w, r) {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	switch r.Method {
	case http.MethodGet:
		total := int64(0)
		byMonth := map[string]int64{}
		for _, c := range a.store.Customers {
			total += c.AmountVND
			if len(c.Date) >= 7 {
				byMonth[c.Date[:7]] += c.AmountVND
			}
		}
		writeJSON(w, map[string]any{"customers": a.store.Customers,
			"revenue_total": total, "revenue_by_month": byMonth})
	case http.MethodPost:
		var in Customer
		readJSON(r, &in)
		if in.ID == "" {
			in.ID = randID("kh-")
			if in.Date == "" {
				in.Date = time.Now().Format("2006-01-02")
			}
			a.store.Customers = append(a.store.Customers, in)
		} else {
			for i := range a.store.Customers {
				if a.store.Customers[i].ID == in.ID {
					a.store.Customers[i] = in
				}
			}
		}
		a.saveLocked()
		writeJSON(w, map[string]any{"ok": true})
	case http.MethodDelete:
		id := r.URL.Query().Get("id")
		var kept []Customer
		for _, c := range a.store.Customers {
			if c.ID != id {
				kept = append(kept, c)
			}
		}
		a.store.Customers = kept
		a.saveLocked()
		writeJSON(w, map[string]any{"ok": true})
	}
}

// ---- Sao lưu / khôi phục tiến độ ----

type backupData struct {
	App               string                           `json:"app"`
	Version           string                           `json:"version"`
	ExportedAt        time.Time                        `json:"exported_at"`
	Students          []Student                        `json:"students"`
	Attempts          []Attempt                        `json:"attempts"`
	WrongBook         map[string][]WrongEntry          `json:"wrong_book"`
	Marked            map[string][]string              `json:"marked"`
	PersonalQuestions []Question                       `json:"personal_questions,omitempty"`
	FlashProgress     map[string]map[string]FlashState `json:"flash_progress,omitempty"`
	ListeningLog      map[string][]ListeningRec        `json:"listening_log,omitempty"`
	Classes           []Classroom                      `json:"classes,omitempty"`
	Assignments       []Assignment                     `json:"assignments,omitempty"`
	ArenaScores       []ArenaScore                     `json:"arena_scores,omitempty"`
	EssayLog          map[string][]EssayRec            `json:"essay_log,omitempty"`
	SpeakingLog       map[string][]SpeakingRec         `json:"speaking_log,omitempty"`
}

func (a *App) backupExport(w http.ResponseWriter, r *http.Request) {
	studentID := r.URL.Query().Get("student_id")
	a.mu.Lock()
	defer a.mu.Unlock()
	b := backupData{App: "quangdev-on-thi-10", Version: version, ExportedAt: time.Now(),
		WrongBook: map[string][]WrongEntry{}, Marked: map[string][]string{},
		FlashProgress: map[string]map[string]FlashState{}, ListeningLog: map[string][]ListeningRec{},
		EssayLog: map[string][]EssayRec{}, SpeakingLog: map[string][]SpeakingRec{},
		PersonalQuestions: a.store.PersonalQuestions,
		Classes:           a.store.Classes, Assignments: a.store.Assignments,
		ArenaScores: a.store.ArenaScores}
	for _, s := range a.store.Students {
		if studentID == "" || s.ID == studentID {
			b.Students = append(b.Students, s)
			b.WrongBook[s.ID] = a.store.WrongBook[s.ID]
			b.Marked[s.ID] = a.store.Marked[s.ID]
			b.FlashProgress[s.ID] = a.store.FlashProgress[s.ID]
			b.ListeningLog[s.ID] = a.store.ListeningLog[s.ID]
			b.EssayLog[s.ID] = a.store.EssayLog[s.ID]
			b.SpeakingLog[s.ID] = a.store.SpeakingLog[s.ID]
		}
	}
	for _, at := range a.store.Attempts {
		if studentID == "" || at.StudentID == studentID {
			b.Attempts = append(b.Attempts, at)
		}
	}
	// Không xuất mật khẩu/API key/bot token/mật khẩu SMTP/bản quyền
	// trong file sao lưu tiến độ (lớp/bài giao thì có, không chứa bí mật).
	writeJSON(w, b)
}

func (a *App) backupImport(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w, r) {
		return
	}
	var in struct {
		Mode string     `json:"mode"` // merge | replace
		Data backupData `json:"data"`
	}
	if err := readJSON(r, &in); err != nil || in.Data.App != "quangdev-on-thi-10" {
		writeErr(w, 400, "File sao lưu không phải của QuangDev Ôn Thi 10")
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if in.Mode == "replace" {
		a.store.Students = in.Data.Students
		a.store.Attempts = in.Data.Attempts
		a.store.WrongBook = in.Data.WrongBook
		a.store.Marked = in.Data.Marked
		a.store.PersonalQuestions = in.Data.PersonalQuestions
		a.store.FlashProgress = in.Data.FlashProgress
		a.store.ListeningLog = in.Data.ListeningLog
		a.store.Classes = in.Data.Classes
		a.store.Assignments = in.Data.Assignments
		a.store.ArenaScores = in.Data.ArenaScores
		a.store.EssayLog = in.Data.EssayLog
		a.store.SpeakingLog = in.Data.SpeakingLog
	} else {
		studentIDs := map[string]bool{}
		for _, s := range a.store.Students {
			studentIDs[s.ID] = true
		}
		for _, s := range in.Data.Students {
			if !studentIDs[s.ID] {
				a.store.Students = append(a.store.Students, s)
			}
		}
		attemptIDs := map[string]bool{}
		for _, at := range a.store.Attempts {
			attemptIDs[at.ID] = true
		}
		for _, at := range in.Data.Attempts {
			if !attemptIDs[at.ID] {
				a.store.Attempts = append(a.store.Attempts, at)
			}
		}
		for sid, entries := range in.Data.WrongBook {
			seen := map[string]bool{}
			for _, e := range a.store.WrongBook[sid] {
				seen[e.QuestionID] = true
			}
			for _, e := range entries {
				if !seen[e.QuestionID] {
					a.store.WrongBook[sid] = append(a.store.WrongBook[sid], e)
				}
			}
		}
		for sid, ids := range in.Data.Marked {
			seen := map[string]bool{}
			for _, id := range a.store.Marked[sid] {
				seen[id] = true
			}
			for _, id := range ids {
				if !seen[id] {
					a.store.Marked[sid] = append(a.store.Marked[sid], id)
				}
			}
		}
		if a.store.FlashProgress == nil {
			a.store.FlashProgress = map[string]map[string]FlashState{}
		}
		for sid, cards := range in.Data.FlashProgress {
			if a.store.FlashProgress[sid] == nil {
				a.store.FlashProgress[sid] = map[string]FlashState{}
			}
			for cid, st := range cards {
				if _, ok := a.store.FlashProgress[sid][cid]; !ok {
					a.store.FlashProgress[sid][cid] = st
				}
			}
		}
		if a.store.ListeningLog == nil {
			a.store.ListeningLog = map[string][]ListeningRec{}
		}
		for sid, recs := range in.Data.ListeningLog {
			seen := map[string]bool{}
			for _, r := range a.store.ListeningLog[sid] {
				seen[r.ItemID+r.At.String()] = true
			}
			for _, r := range recs {
				if !seen[r.ItemID+r.At.String()] {
					a.store.ListeningLog[sid] = append(a.store.ListeningLog[sid], r)
				}
			}
		}
		classIDs := map[string]bool{}
		for _, cl := range a.store.Classes {
			classIDs[cl.ID] = true
		}
		for _, cl := range in.Data.Classes {
			if !classIDs[cl.ID] {
				a.store.Classes = append(a.store.Classes, cl)
			}
		}
		assignIDs := map[string]bool{}
		for _, as := range a.store.Assignments {
			assignIDs[as.ID] = true
		}
		for _, as := range in.Data.Assignments {
			if !assignIDs[as.ID] {
				a.store.Assignments = append(a.store.Assignments, as)
			}
		}
		if a.store.EssayLog == nil {
			a.store.EssayLog = map[string][]EssayRec{}
		}
		for sid, recs := range in.Data.EssayLog {
			seen := map[string]bool{}
			for _, r := range a.store.EssayLog[sid] {
				seen[r.ID] = true
			}
			for _, r := range recs {
				if !seen[r.ID] {
					a.store.EssayLog[sid] = append(a.store.EssayLog[sid], r)
				}
			}
		}
		if a.store.SpeakingLog == nil {
			a.store.SpeakingLog = map[string][]SpeakingRec{}
		}
		for sid, recs := range in.Data.SpeakingLog {
			seen := map[string]bool{}
			for _, r := range a.store.SpeakingLog[sid] {
				seen[r.ItemID+r.At.String()] = true
			}
			for _, r := range recs {
				if !seen[r.ItemID+r.At.String()] {
					a.store.SpeakingLog[sid] = append(a.store.SpeakingLog[sid], r)
				}
			}
		}
		qIDs := map[string]bool{}
		for _, q := range a.store.PersonalQuestions {
			qIDs[q.ID] = true
		}
		for _, q := range in.Data.PersonalQuestions {
			if !qIDs[q.ID] {
				a.store.PersonalQuestions = append(a.store.PersonalQuestions, q)
			}
		}
	}
	if a.store.WrongBook == nil {
		a.store.WrongBook = map[string][]WrongEntry{}
	}
	if a.store.Marked == nil {
		a.store.Marked = map[string][]string{}
	}
	if a.store.FlashProgress == nil {
		a.store.FlashProgress = map[string]map[string]FlashState{}
	}
	if a.store.ListeningLog == nil {
		a.store.ListeningLog = map[string][]ListeningRec{}
	}
	if a.store.EssayLog == nil {
		a.store.EssayLog = map[string][]EssayRec{}
	}
	if a.store.SpeakingLog == nil {
		a.store.SpeakingLog = map[string][]SpeakingRec{}
	}
	a.saveLocked()
	writeJSON(w, map[string]any{"ok": true, "students": len(a.store.Students), "attempts": len(a.store.Attempts)})
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	cmd.Start()
}

func main() {
	port := 8796
	if p := os.Getenv("QUANGDEV_ON_THI_10_PORT"); p != "" {
		if v, err := strconv.Atoi(p); err == nil {
			port = v
		}
	}
	app, err := loadApp(dataDir())
	if err != nil {
		fmt.Println("Lỗi dữ liệu:", err)
		os.Exit(1)
	}
	var ln net.Listener
	for p := port; p < port+10; p++ {
		ln, err = net.Listen("tcp", fmt.Sprintf("0.0.0.0:%d", p))
		if err == nil {
			port = p
			break
		}
	}
	if err != nil {
		fmt.Println("Không mở được cổng:", err)
		os.Exit(1)
	}
	app.startReportScheduler() // báo cáo phụ huynh tự động theo lịch (nếu đã cấu hình)
	url := fmt.Sprintf("http://127.0.0.1:%d/", port)
	fmt.Printf("QuangDev Ôn Thi 10 v%s đang chạy tại %s\nĐiện thoại cùng Wi-Fi mở: http://<IP-máy-tính>:%d/\nBấm nút Thoát hẳn trong app để tắt.\n", version, url, port)
	if os.Getenv("QUANGDEV_ON_THI_10_NO_BROWSER") == "" {
		openBrowser(url)
	}
	http.Serve(ln, app.routes())
}

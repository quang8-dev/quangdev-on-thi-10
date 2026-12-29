package main

// v0.9.0 (backend tính năng 2, 3, 7 — parent tích hợp routes/UI/Android):
//
//  2) AI gia sư từng câu: gợi ý 3 mức tăng dần (mức 1/2 không lộ đáp án
//     cuối, có kiểm tra rò đáp án trên nội dung AI trả về), giải thích vì
//     sao sai, và API bài tương tự cùng chuyên đề/dạng/mức (không lộ đáp
//     án). Có AI (key Gemini riêng hoặc máy chủ QuangDev/proxy qua
//     aiClient sẵn có ở ai.go) thì gọi AI; không có/lỗi thì fallback
//     offline từ explanation + theory/errors/tips của chuyên đề.
//  3) Chấm bài viết tay bằng ảnh Toán/Văn: nhận ảnh base64 (giới hạn dung
//     lượng, kiểm tra mime jpeg/png/webp bằng magic bytes). Chỉ key
//     Gemini riêng mới gửi được ảnh (vision inline_data); proxy hiện chỉ
//     hỗ trợ văn bản nên báo rõ và fallback. Ảnh chỉ xử lý trong bộ nhớ:
//     KHÔNG lưu xuống đĩa/store, KHÔNG ghi log ảnh/key. Không có key thì
//     trả hướng dẫn chụp rõ nét + rubric tự chấm + checklist trình bày.
//  7) Nghe/nói Anh nâng cao: danh sách bài nghe (study listening) kèm tốc
//     độ TTS 0.6/0.8/1.0/1.25, chấm phát âm từng từ từ transcript (mở
//     rộng scorePronunciation ở v06.go: điểm từng từ + gợi ý âm cần luyện
//     theo mẫu chữ), hội thoại AI theo chủ đề (offline fallback kịch bản
//     câu hỏi–đáp mẫu), lịch sử hội thoại ngắn lưu file JSON riêng
//     v09-ai.json trong dataDir (không lưu audio/ảnh/secret).
//
// App KHÔNG nhúng/hardcode API key nào: key/mã lớp lấy từ store đã mã hoá
// qua aiClientOf (ai.go) như các tính năng AI trước. Mọi kết quả AI đều ghi
// rõ là tham khảo, không thay điểm/nhận xét của giáo viên.

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// registerV09AI đăng ký toàn bộ route backend AI v0.9.0. Parent gọi hàm
// này trong routes() (main.go) — file này không tự sửa main.go.
func (a *App) registerV09AI(mux *http.ServeMux) {
	mux.HandleFunc("/api/v09/status", a.v09AIHandleStatus)
	// 2) Gia sư từng câu + bài tương tự.
	mux.HandleFunc("/api/v09/tutor/hint", a.v09AIHandleTutorHint)
	mux.HandleFunc("/api/v09/tutor/similar", a.v09AIHandleTutorSimilar)
	// 3) Chấm bài viết tay bằng ảnh.
	mux.HandleFunc("/api/v09/handwriting/grade", a.v09AIHandleHandwriting)
	// 7) Nghe/nói nâng cao + hội thoại.
	mux.HandleFunc("/api/v09/listening", a.v09AIHandleListening)
	mux.HandleFunc("/api/v09/listening/text", a.v09AIHandleListeningText)
	mux.HandleFunc("/api/v09/speaking/score", a.v09AIHandleSpeakingScore)
	mux.HandleFunc("/api/v09/conversation/topics", a.v09AIHandleConversationTopics)
	mux.HandleFunc("/api/v09/conversation/turn", a.v09AIHandleConversationTurn)
	mux.HandleFunc("/api/v09/conversation/history", a.v09AIHandleConversationHistory)
	mux.HandleFunc("/api/v09/conversation/clear", a.v09AIHandleConversationClear)
}

// v09AITextCall / v09AIVisionCall là điểm gọi AI duy nhất của file này,
// tách thành biến để test thay bằng giả lập (không gọi mạng thật).
// kind dùng "explain" — một trong các kind proxy đã biết (grade-essay |
// generate | explain | ping); proxy chỉ nhận văn bản.
var v09AITextCall = func(c aiClient, prompt string) (string, error) {
	return c.call("explain", prompt, 0.4)
}

var v09AIVisionCall = func(c aiClient, prompt, mime string, image []byte) (string, error) {
	return v09AIGeminiVision(c.APIKey, c.Model, prompt, mime, image)
}

const v09AINote = "Kết quả AI chỉ để tham khảo luyện tập, không thay điểm và nhận xét của giáo viên."

func v09AIMethod(w http.ResponseWriter, r *http.Request, methods ...string) bool {
	for _, m := range methods {
		if r.Method == m {
			return true
		}
	}
	writeErr(w, http.StatusMethodNotAllowed, "Phương thức không được hỗ trợ cho địa chỉ này")
	return false
}

// v09AIClient lấy cấu hình AI đã giải mã trong RAM (key/mã lớp mã hoá ở
// store, xem aiClientOf) — không ghi log, không trả ra ngoài.
func (a *App) v09AIClient() aiClient {
	a.mu.Lock()
	defer a.mu.Unlock()
	return aiClientOf(a.store)
}

func v09AITruncate(s string, maxRunes int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= maxRunes {
		return string(r)
	}
	return string(r[:maxRunes]) + "…"
}

func v09AICapList(in []string, maxItems, maxRunes int) []string {
	out := []string{}
	for _, s := range in {
		if s = v09AITruncate(s, maxRunes); s != "" {
			out = append(out, s)
		}
		if len(out) >= maxItems {
			break
		}
	}
	return out
}

// v09AIExtractJSON cắt lấy khối JSON đầu tiên trong văn bản AI trả về
// (bỏ rào markdown nếu có), giống cách parseEssayGradeJSON xử lý.
func v09AIExtractJSON(text string) string {
	text = strings.TrimSpace(text)
	if i := strings.Index(text, "{"); i >= 0 {
		text = text[i:]
	}
	if j := strings.LastIndex(text, "}"); j >= 0 {
		text = text[:j+1]
	}
	return strings.TrimSpace(text)
}

func (a *App) v09AIHandleStatus(w http.ResponseWriter, r *http.Request) {
	if !v09AIMethod(w, r, http.MethodGet) {
		return
	}
	client := a.v09AIClient()
	writeJSON(w, map[string]any{
		"ai_ready":            client.ready(),
		"ai_mode":             client.Mode, // own | proxy
		"vision_ready":        client.Mode == "own" && strings.TrimSpace(client.APIKey) != "",
		"proxy_text_only":     client.Mode == "proxy",
		"listening_speeds":    v09AIListeningSpeeds,
		"conversation_topics": len(v09AIConversationTopics),
		"note": "Chấm ảnh viết tay cần key Gemini riêng (proxy chỉ hỗ trợ văn bản). " +
			"Chưa cấu hình AI ở mục Trợ lý AI thì các tính năng v0.9 dùng bản offline. " + v09AINote,
	})
}

// ================= 2) AI gia sư từng câu =================

type v09AITutorHint struct {
	QuestionID     string   `json:"question_id"`
	Subject        string   `json:"subject"`
	TopicID        string   `json:"topic"`
	TopicName      string   `json:"topic_name"`
	Level          string   `json:"level"`
	Type           string   `json:"type"`
	HintLevel      int      `json:"hint_level"` // 1 | 2 | 3
	MaxHintLevel   int      `json:"max_hint_level"`
	NextHintLevel  int      `json:"next_hint_level"` // 0 = đã ở mức cao nhất
	Source         string   `json:"source"`          // ai | offline | offline-fallback
	AIMode         string   `json:"ai_mode"`
	AIReady        bool     `json:"ai_ready"`
	Given          string   `json:"given,omitempty"`
	Correct        *bool    `json:"correct"` // null: chưa làm / dạng tự luận không chấm tự động
	Hint           string   `json:"hint"`
	Steps          []string `json:"steps"`
	WhyWrong       string   `json:"why_wrong,omitempty"`
	Errors         []string `json:"errors,omitempty"`      // lỗi thường gặp của chuyên đề
	Tips           []string `json:"tips,omitempty"`        // mẹo của chuyên đề
	Theory         string   `json:"theory,omitempty"`      // chỉ từ mức 2
	Formulas       []string `json:"formulas,omitempty"`    // chỉ từ mức 2
	RevealsAnswer  bool     `json:"reveals_answer"`        // true chỉ ở mức 3
	Answer         string   `json:"answer,omitempty"`      // chỉ mức 3
	Explanation    string   `json:"explanation,omitempty"` // chỉ mức 3
	FallbackReason string   `json:"fallback_reason,omitempty"`
	Note           string   `json:"note"`
}

// v09AIAnswerDisplay: đáp án hiển thị ở mức 3 (trắc nghiệm kèm nội dung
// lựa chọn đúng; đáp án nhiều phương án ngăn bởi "|" hiện phương án đầu).
func v09AIAnswerDisplay(q Question) string {
	ans := strings.TrimSpace(q.Answer)
	if len(ans) == 1 && ans[0] >= 'A' && ans[0] <= 'Z' {
		if idx := int(ans[0] - 'A'); idx < len(q.Options) {
			return ans + ". " + stripOptionPrefix(q.Options[idx])
		}
		return ans
	}
	if i := strings.Index(ans, "|"); i >= 0 {
		ans = strings.TrimSpace(ans[:i])
	}
	return ans
}

var v09AIRevealRe = regexp.MustCompile(`(?i)(đáp án|phương án|kết quả|lựa chọn)\s*(đúng\s*)?(là|:|=)\s*([A-D]\b|[^.\n]{1,60})`)

// v09AILeaksAnswer kiểm tra nội dung gợi ý mức 1/2 có lộ đáp án cuối không:
// câu khẳng định "đáp án đúng là X / chọn X", hoặc đáp án tự điền xuất hiện
// nguyên văn (chuẩn hoá bỏ dấu). Lộ thì bỏ nội dung AI, dùng offline.
func v09AILeaksAnswer(q Question, text string) bool {
	if strings.TrimSpace(text) == "" {
		return false
	}
	lower := strings.ToLower(text)
	if m := v09AIRevealRe.FindStringSubmatch(lower); m != nil {
		_ = m
		return true
	}
	if regexp.MustCompile(`(?i)\b(chọn|khoanh)\s+(đáp án\s+|phương án\s+)?[a-d]\b`).MatchString(lower) {
		return true
	}
	// Câu tự điền/tính toán/viết lại: đáp án (phương án đầu) đủ dài mà xuất
	// hiện nguyên văn trong gợi ý thì coi như lộ kết quả cuối.
	if q.Type != "trac-nghiem" && q.Type != "doc-hieu" && q.Type != "phat-am" && q.Type != "trong-am" && !isEssayType(q.Type) {
		ans := v09AIAnswerDisplay(q)
		if len([]rune(normalizeAnswer(ans))) >= 3 &&
			strings.Contains(normalizeAnswer(text), normalizeAnswer(ans)) {
			return true
		}
	}
	return false
}

// v09AITutorOffline dựng gợi ý offline theo mức từ theory/errors/tips;
// mức 1/2 tuyệt đối không dùng explanation/answer của câu.
func (a *App) v09AITutorOffline(q Question, given string, correct *bool, level int) v09AITutorHint {
	topic, _ := a.topicByID(q.Topic)
	out := v09AITutorHint{
		QuestionID: q.ID, Subject: q.Subject, TopicID: q.Topic,
		TopicName: topic.Name, Level: q.Level, Type: q.Type,
		HintLevel: level, MaxHintLevel: 3, Source: "offline",
		Given: given, Correct: correct, Note: v09AINote,
		Errors: v09AICapList(topic.Errors, 3, 300),
		Tips:   v09AICapList(topic.Tips, 3, 300),
	}
	if level < 3 {
		out.NextHintLevel = level + 1
	}
	typeName := typeNames[q.Type]
	if typeName == "" {
		typeName = q.Type
	}
	switch level {
	case 1:
		out.Hint = fmt.Sprintf("Câu này thuộc chuyên đề “%s”, dạng %s, mức %s. Đừng vội tính/chọn đáp án: hãy xác định đề đang hỏi gì và dữ kiện nào đã cho.",
			topic.Name, typeName, levelNames[q.Level])
		out.Steps = []string{
			"Đọc lại đề, gạch chân yêu cầu cuối cùng của câu hỏi.",
			"Liệt kê dữ kiện đã cho và điều cần tìm/viết.",
		}
		if len(topic.Tips) > 0 {
			out.Steps = append(out.Steps, "Mẹo của chuyên đề: "+topic.Tips[0])
		}
		if len(topic.Errors) > 0 {
			out.Steps = append(out.Steps, "Cẩn thận lỗi thường gặp: "+topic.Errors[0])
		}
	case 2:
		out.Hint = "Ôn lại lý thuyết/công thức của chuyên đề bên dưới rồi áp vào từng dữ kiện của đề; làm từng bước một, chưa cần kết quả cuối."
		out.Theory = v09AITruncate(topic.Theory, 1200)
		out.Formulas = v09AICapList(topic.Formulas, 8, 300)
		out.Steps = []string{
			"Viết ra công thức/quy tắc liên quan nhất tới yêu cầu của đề.",
			"Thay dữ kiện của đề vào từng bước, kiểm tra điều kiện áp dụng (dấu, miền xác định, thì của động từ, luận điểm…).",
			"Loại dần các hướng không khớp dữ kiện; giữ lại hướng còn đứng vững rồi mới kết luận.",
		}
		if len(topic.Tips) > 1 {
			out.Steps = append(out.Steps, "Mẹo của chuyên đề: "+topic.Tips[1])
		}
	default: // 3: lộ đáp án + lời giải đầy đủ
		out.RevealsAnswer = true
		out.Answer = v09AIAnswerDisplay(q)
		out.Explanation = q.Explanation
		if strings.TrimSpace(out.Explanation) == "" {
			out.Explanation = "Câu này chưa có lời giải chi tiết trong ngân hàng; hãy đối chiếu đáp án với lý thuyết chuyên đề."
		}
		out.Theory = v09AITruncate(topic.Theory, 1200)
		out.Formulas = v09AICapList(topic.Formulas, 8, 300)
		out.Hint = "Mức gợi ý cuối — đáp án và lời giải đầy đủ ở bên dưới. Đọc xong hãy tự làm lại từ đầu không nhìn lời giải."
		out.Steps = []string{out.Explanation}
	}
	// Vì sao sai (hoặc vì sao chưa chấm được).
	switch {
	case correct != nil && *correct:
		out.WhyWrong = "Bài làm của em đã đúng. Xem gợi ý để chắc chắn em đúng vì hiểu bài, không phải đoán may."
	case correct != nil && !*correct:
		why := "Bài làm chưa khớp đáp án. "
		if len(topic.Errors) > 0 {
			why += "Lỗi học sinh hay mắc ở chuyên đề này: " + strings.Join(v09AICapList(topic.Errors, 2, 200), "; ") + ". "
		}
		if level < 3 {
			why += "Hãy đối chiếu từng bước làm của em với gợi ý ở mức này, tìm bước đầu tiên bắt đầu lệch rồi sửa từ đó; vẫn chưa ra thì xin gợi ý mức tiếp theo."
		} else {
			why += "Đối chiếu bài làm với lời giải đầy đủ để tìm bước đầu tiên bị lệch, ghi lại lỗi đó vào sổ tay lỗi sai."
		}
		out.WhyWrong = why
	case strings.TrimSpace(given) == "":
		out.WhyWrong = "Em chưa gửi bài làm nên gia sư chỉ gợi ý hướng làm; làm thử một lượt rồi gửi bài làm để được chỉ chỗ sai cụ thể."
	default:
		out.WhyWrong = "Dạng bài này không chấm đúng/sai tự động; hãy tự đối chiếu bài làm với rubric/dàn ý và các lỗi thường gặp của chuyên đề."
	}
	return out
}

func v09AITutorPrompt(q Question, topic Topic, given string, correct *bool, level int) string {
	status := "học sinh chưa gửi bài làm"
	if correct != nil && *correct {
		status = "bài làm của học sinh ĐÚNG"
	} else if correct != nil {
		status = "bài làm của học sinh SAI"
	} else if strings.TrimSpace(given) != "" {
		status = "dạng tự luận, không chấm đúng/sai tự động"
	}
	reveal := "TUYỆT ĐỐI KHÔNG nêu đáp án cuối, không nói chọn phương án nào, không viết kết quả cuối cùng; chỉ gợi ý bước tiếp theo để học sinh tự làm ra."
	if level == 3 {
		reveal = "Đây là mức gợi ý cuối: được trình bày lời giải đầy đủ từng bước và kết luận đáp án."
	}
	return fmt.Sprintf(`Bạn là gia sư ôn thi vào lớp 10 tại Việt Nam, đang kèm một học sinh làm MỘT câu hỏi.
Môn: %s. Chuyên đề: %s. Dạng câu: %s. Mức độ: %s.
Đề bài: %s
Các lựa chọn (nếu có): %s
Đáp án đúng (chỉ để bạn biết, xem quy tắc lộ đáp án bên dưới): %s
Lời giải gốc: %s
Lý thuyết chuyên đề: %s
Lỗi thường gặp: %s
Bài làm của học sinh: %s (%s)
Mức gợi ý yêu cầu: %d/3. %s
Mức 1: chỉ định hướng nhận diện dạng bài + bước đầu tiên. Mức 2: nhắc lý thuyết/công thức và các bước trung gian. Mức 3: lời giải đầy đủ.
Giải thích vì sao bài làm sai (nếu sai) bằng tiếng Việt dễ hiểu, khích lệ, không chê bai.
Chỉ trả về JSON thuần (không markdown): {"hint":"gợi ý chính 1-3 câu","steps":["bước 1","bước 2","bước 3"],"why_wrong":"vì sao sai / nhận xét bài làm, 1-3 câu"}`,
		subjectNames[q.Subject], topic.Name, typeNames[q.Type], levelNames[q.Level],
		v09AITruncate(q.Question+" "+q.Passage, 2000),
		strings.Join(q.Options, " | "),
		v09AIAnswerDisplay(q), v09AITruncate(q.Explanation, 1500),
		v09AITruncate(topic.Theory, 1200), strings.Join(topic.Errors, "; "),
		v09AITruncate(given, 1500), status, level, reveal)
}

func (a *App) v09AIHandleTutorHint(w http.ResponseWriter, r *http.Request) {
	if !v09AIMethod(w, r, http.MethodPost) {
		return
	}
	var in struct {
		QuestionID    string `json:"question_id"`
		StudentAnswer string `json:"student_answer"`
		Given         string `json:"given"` // bí danh của student_answer
		HintLevel     int    `json:"hint_level"`
		Mode          string `json:"mode"` // auto (mặc định) | offline
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, "Dữ liệu gửi lên không đọc được")
		return
	}
	given := strings.TrimSpace(in.StudentAnswer)
	if given == "" {
		given = strings.TrimSpace(in.Given)
	}
	if len([]rune(given)) > 4000 {
		writeErr(w, 400, "Bài làm quá dài (tối đa 4.000 ký tự)")
		return
	}
	level := in.HintLevel
	if level < 1 || level > 3 {
		writeErr(w, 400, "hint_level phải là 1, 2 hoặc 3")
		return
	}
	a.mu.Lock()
	q, ok := a.questionByID(strings.TrimSpace(in.QuestionID))
	topic, _ := a.topicByID(q.Topic)
	client := aiClientOf(a.store)
	a.mu.Unlock()
	if !ok {
		writeErr(w, 404, "Không tìm thấy câu hỏi (question_id không có trong ngân hàng)")
		return
	}
	var correct *bool
	if given != "" && !isEssayType(q.Type) {
		_, c := gradeOne(q, given, 0)
		correct = &c
	}
	out := a.v09AITutorOffline(q, given, correct, level)
	out.AIMode, out.AIReady = client.Mode, client.ready()

	if in.Mode == "offline" || !client.ready() {
		if in.Mode != "offline" && !client.ready() {
			out.FallbackReason = client.notReadyMsg() + " Đang dùng gợi ý offline từ lý thuyết chuyên đề."
		}
		writeJSON(w, out)
		return
	}
	text, err := v09AITextCall(client, v09AITutorPrompt(q, topic, given, correct, level))
	if err != nil {
		out.Source = "offline-fallback"
		out.FallbackReason = "Không gọi được AI (" + err.Error() + ") — đang dùng gợi ý offline."
		writeJSON(w, out)
		return
	}
	var ai struct {
		Hint     string   `json:"hint"`
		Steps    []string `json:"steps"`
		WhyWrong string   `json:"why_wrong"`
	}
	if json.Unmarshal([]byte(v09AIExtractJSON(text)), &ai) != nil || strings.TrimSpace(ai.Hint) == "" {
		// AI trả văn bản thuần: dùng làm hint nếu không lộ đáp án.
		ai.Hint = v09AITruncate(text, 1500)
		ai.Steps, ai.WhyWrong = nil, ""
	}
	joined := ai.Hint + "\n" + strings.Join(ai.Steps, "\n") + "\n" + ai.WhyWrong
	if level < 3 && v09AILeaksAnswer(q, joined) {
		out.Source = "offline-fallback"
		out.FallbackReason = "Gợi ý AI có dấu hiệu lộ đáp án ở mức " + strconv.Itoa(level) + " nên đã thay bằng gợi ý offline an toàn."
		writeJSON(w, out)
		return
	}
	out.Source = "ai"
	out.Hint = v09AITruncate(ai.Hint, 1500)
	if steps := v09AICapList(ai.Steps, 6, 600); len(steps) > 0 {
		out.Steps = steps
	}
	if strings.TrimSpace(ai.WhyWrong) != "" {
		out.WhyWrong = v09AITruncate(ai.WhyWrong, 1000)
	}
	writeJSON(w, out)
}

// ---- Bài tương tự ----

type v09AISimilarItem struct {
	publicQuestion
	SameTopic bool `json:"same_topic"`
	SameType  bool `json:"same_type"`
	SameLevel bool `json:"same_level"`
}

func (a *App) v09AIHandleTutorSimilar(w http.ResponseWriter, r *http.Request) {
	if !v09AIMethod(w, r, http.MethodGet, http.MethodPost) {
		return
	}
	questionID := r.URL.Query().Get("question_id")
	count, _ := strconv.Atoi(r.URL.Query().Get("count"))
	if r.Method == http.MethodPost {
		var in struct {
			QuestionID string `json:"question_id"`
			Count      int    `json:"count"`
		}
		if err := readJSON(r, &in); err != nil {
			writeErr(w, 400, "Dữ liệu gửi lên không đọc được")
			return
		}
		questionID, count = in.QuestionID, in.Count
	}
	if count <= 0 {
		count = 5
	}
	if count > 10 {
		count = 10
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	base, ok := a.questionByID(strings.TrimSpace(questionID))
	if !ok {
		writeErr(w, 404, "Không tìm thấy câu hỏi (question_id không có trong ngân hàng)")
		return
	}
	type scored struct {
		q     Question
		score int
	}
	var cands []scored
	baseText := normalizeAnswer(base.Question)
	for _, q := range a.allQuestions() {
		if q.ID == base.ID || q.Subject != base.Subject {
			continue
		}
		if base.GroupID != "" && q.GroupID == base.GroupID {
			continue // cùng đoạn đọc hiểu: tránh lộ đáp án qua câu anh em
		}
		if normalizeAnswer(q.Question) == baseText {
			continue
		}
		score := 0
		if q.Topic == base.Topic {
			score += 100
		}
		if q.Type == base.Type {
			score += 40
		}
		if q.Level == base.Level {
			score += 30
		}
		if score == 0 {
			continue
		}
		cands = append(cands, scored{q, score})
	}
	sort.Slice(cands, func(i, j int) bool {
		if cands[i].score != cands[j].score {
			return cands[i].score > cands[j].score
		}
		return cands[i].q.ID < cands[j].q.ID // ổn định, dễ kiểm thử
	})
	items := []v09AISimilarItem{}
	for _, c := range cands {
		if len(items) >= count {
			break
		}
		// publicQ không chứa answer/explanation.
		items = append(items, v09AISimilarItem{
			publicQuestion: a.publicQ(ExamQuestion{c.q, 0}),
			SameTopic:      c.q.Topic == base.Topic,
			SameType:       c.q.Type == base.Type,
			SameLevel:      c.q.Level == base.Level,
		})
	}
	writeJSON(w, map[string]any{
		"question_id": base.ID, "subject": base.Subject, "topic": base.Topic,
		"type": base.Type, "level": base.Level, "items": items,
		"note": "Bài tương tự ưu tiên cùng chuyên đề + dạng + mức độ; đáp án không gửi kèm, làm xong kiểm tra như câu thường.",
	})
}

// ================= 3) Chấm bài viết tay bằng ảnh =================

const v09AIMaxImageBytes = 6 << 20 // 6 MiB ảnh đã giải mã

type v09AIRubricItem struct {
	Name      string   `json:"name"`
	Max       float64  `json:"max"`
	Score     *float64 `json:"score"` // null khi offline (tự chấm)
	Checklist []string `json:"checklist"`
}

type v09AIStepError struct {
	Step       string `json:"step"`
	Error      string `json:"error"`
	Suggestion string `json:"suggestion"`
}

type v09AIHandwritingResult struct {
	Source                string            `json:"source"` // gemini-vision | offline | offline-fallback
	Subject               string            `json:"subject"`
	SubjectName           string            `json:"subject_name"`
	Prompt                string            `json:"prompt"`
	Score                 *float64          `json:"score"` // null khi offline
	MaxScore              float64           `json:"max_score"`
	Comment               string            `json:"comment"`
	Strengths             []string          `json:"strengths"`
	Improvements          []string          `json:"improvements"`
	StepErrors            []v09AIStepError  `json:"step_errors"`
	Rubric                []v09AIRubricItem `json:"rubric"`
	PresentationChecklist []string          `json:"presentation_checklist"`
	PhotoTips             []string          `json:"photo_tips"`
	Image                 map[string]any    `json:"image"` // mime/size/stored=false, không chứa dữ liệu ảnh
	FallbackReason        string            `json:"fallback_reason,omitempty"`
	Note                  string            `json:"note"`
}

var v09AIPhotoTips = []string{
	"Chụp thẳng từ trên xuống, cả trang nằm trong khung hình, không nghiêng/cắt mất dòng đầu–cuối.",
	"Đủ sáng, không bóng tay/điện thoại che chữ, không loá; chữ viết tay phải đọc rõ từng nét.",
	"Một ảnh một bài (hoặc một phần bài); bài dài chụp từng trang theo thứ tự và chấm từng ảnh.",
	"Ảnh jpeg/png/webp, tối đa 6 MB; nếu ảnh mờ hãy chụp lại gần hơn thay vì phóng to ảnh mờ.",
}

// v09AIDetectImageMime nhận diện mime từ magic bytes (không tin mime
// client khai). Trả "" nếu không phải jpeg/png/webp.
func v09AIDetectImageMime(b []byte) string {
	switch {
	case len(b) >= 3 && b[0] == 0xFF && b[1] == 0xD8 && b[2] == 0xFF:
		return "image/jpeg"
	case len(b) >= 8 && bytes.Equal(b[:8], []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1A, '\n'}):
		return "image/png"
	case len(b) >= 12 && string(b[:4]) == "RIFF" && string(b[8:12]) == "WEBP":
		return "image/webp"
	}
	return ""
}

// v09AIDecodeImage: nhận base64 thuần hoặc data URL, kiểm tra dung lượng
// và magic bytes; mime khai báo (nếu có) phải khớp magic bytes.
func v09AIDecodeImage(raw, claimedMime string) (data []byte, mime string, err error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil, "", errors.New("chưa gửi ảnh bài làm (image_base64 trống)")
	}
	if strings.HasPrefix(strings.ToLower(s), "data:") {
		comma := strings.Index(s, ",")
		if comma < 0 {
			return nil, "", errors.New("ảnh dạng data URL không hợp lệ")
		}
		meta := strings.ToLower(s[5:comma])
		if claimedMime == "" {
			claimedMime = strings.TrimSuffix(strings.Split(meta, ";")[0], "")
		}
		if !strings.Contains(meta, "base64") {
			return nil, "", errors.New("ảnh phải gửi dạng base64 (data:image/...;base64,...)")
		}
		s = s[comma+1:]
	}
	s = strings.Join(strings.Fields(s), "")
	// Ước lượng trước khi giải mã để chặn payload quá lớn.
	if len(s) > (v09AIMaxImageBytes*4/3 + 1024) {
		return nil, "", fmt.Errorf("ảnh quá lớn (tối đa %d MB) — chụp/nén lại nhỏ hơn rồi gửi", v09AIMaxImageBytes>>20)
	}
	data, err = base64.StdEncoding.DecodeString(s)
	if err != nil {
		if data, err = base64.RawStdEncoding.DecodeString(s); err != nil {
			return nil, "", errors.New("image_base64 không phải base64 hợp lệ")
		}
	}
	if len(data) == 0 {
		return nil, "", errors.New("ảnh rỗng")
	}
	if len(data) > v09AIMaxImageBytes {
		return nil, "", fmt.Errorf("ảnh quá lớn (tối đa %d MB) — chụp/nén lại nhỏ hơn rồi gửi", v09AIMaxImageBytes>>20)
	}
	mime = v09AIDetectImageMime(data)
	if mime == "" {
		return nil, "", errors.New("file gửi lên không phải ảnh jpeg/png/webp (kiểm tra magic bytes không khớp) — hãy chụp/chọn lại ảnh bài làm")
	}
	if cm := strings.ToLower(strings.TrimSpace(claimedMime)); cm != "" && cm != mime {
		return nil, "", fmt.Errorf("mime_type khai báo (%s) không khớp nội dung ảnh thật (%s)", cm, mime)
	}
	return data, mime, nil
}

func v09AIHandwritingRubric(subject string, maxScore float64) []v09AIRubricItem {
	scale := func(w float64) float64 { return round2(maxScore * w) }
	if subject == "van" {
		out := []v09AIRubricItem{}
		for _, c := range essayCriteria { // thang 10 sẵn có ở v06.go
			out = append(out, v09AIRubricItem{
				Name: c.Name, Max: round2(maxScore * c.Max / 10),
				Checklist: append([]string{}, c.Rubric...),
			})
		}
		return out
	}
	return []v09AIRubricItem{ // Toán
		{Name: "Đọc đề & hướng giải", Max: scale(0.25), Checklist: []string{
			"Ghi đúng giả thiết/kết luận hoặc điều kiện xác định (nếu có)",
			"Chọn đúng định lí/công thức/phương pháp cho dạng bài"}},
		{Name: "Biến đổi & tính toán từng bước", Max: scale(0.40), Checklist: []string{
			"Mỗi dòng biến đổi có căn cứ, không nhảy bước khó hiểu",
			"Không sai dấu, sai số học, quên điều kiện khi bình phương/chia hai vế"}},
		{Name: "Kết luận & kiểm tra lại", Max: scale(0.20), Checklist: []string{
			"Đối chiếu nghiệm/kết quả với điều kiện của đề, loại nghiệm ngoại lai",
			"Kết luận rõ ràng, đúng đơn vị (nếu bài toán thực tế)"}},
		{Name: "Trình bày", Max: scale(0.15), Checklist: []string{
			"Chữ rõ, thẳng hàng, hình vẽ (nếu có) ghi đủ kí hiệu",
			"Không tẩy xoá lem, không viết tắt gây hiểu nhầm"}},
	}
}

func v09AIPresentationChecklist(subject string) []string {
	if subject == "van" {
		return []string{
			"Chia đoạn rõ: mở bài / thân bài (mỗi ý một đoạn) / kết bài, lùi đầu dòng mỗi đoạn",
			"Viết hoa đầu câu, tên riêng/tên tác phẩm; dấu câu đúng chỗ",
			"Không viết tắt, không dùng ngôn ngữ mạng; chữ đọc rõ, không lem tẩy xoá",
			"Dẫn chứng ghi đúng tên tác phẩm/tác giả, trích thơ/văn đúng nguyên văn",
		}
	}
	return []string{
		"Mỗi bước biến đổi một dòng, dấu bằng thẳng hàng, ghi căn cứ ở bước quan trọng",
		"Điều kiện xác định/điều kiện của ẩn ghi ngay đầu bài và đối chiếu ở kết luận",
		"Hình vẽ (hình học): vẽ bằng thước, ghi đủ điểm/góc/cạnh được dùng trong chứng minh",
		"Không tẩy xoá lem, không bỏ sót đơn vị, kết luận đóng khung/gạch chân rõ ràng",
	}
}

func v09AIHandwritingOffline(subject, prompt, mime string, size int, maxScore float64) v09AIHandwritingResult {
	return v09AIHandwritingResult{
		Source: "offline", Subject: subject, SubjectName: subjectNames[subject],
		Prompt: prompt, MaxScore: maxScore,
		Comment:   "Chưa chấm tự động được từ ảnh ở chế độ offline — hãy tự chấm theo rubric bên dưới: đọc lại bài trong ảnh, tick từng mục đạt, cộng điểm từng tiêu chí. Nhập key Gemini riêng ở mục Trợ lý AI để AI đọc ảnh và chấm từng bước.",
		Strengths: []string{}, Improvements: []string{}, StepErrors: []v09AIStepError{},
		Rubric:                v09AIHandwritingRubric(subject, maxScore),
		PresentationChecklist: v09AIPresentationChecklist(subject),
		PhotoTips:             v09AIPhotoTips,
		Image:                 map[string]any{"mime_type": mime, "size_bytes": size, "stored": false},
		Note:                  "Ảnh chỉ xử lý trong bộ nhớ, không lưu xuống đĩa/store/log. " + v09AINote,
	}
}

func v09AIHandwritingPrompt(subject, prompt string, maxScore float64) string {
	rubric := v09AIHandwritingRubric(subject, maxScore)
	var rb strings.Builder
	for _, it := range rubric {
		fmt.Fprintf(&rb, "- %s: tối đa %.2f điểm\n", it.Name, it.Max)
	}
	return fmt.Sprintf(`Bạn là giáo viên %s lớp 9 tại Việt Nam. Ảnh đính kèm là bài làm viết tay của học sinh ôn thi vào lớp 10.
Đề bài: %s
Thang điểm tối đa: %.2f. Tiêu chí:
%s
Hãy đọc chữ viết tay trong ảnh và chấm nghiêm túc nhưng khích lệ. Nếu ảnh mờ/không đọc được một phần, nói rõ phần nào không đọc được thay vì đoán. Chỉ dựa trên bài trong ảnh.
Chỉ trả về JSON thuần (không markdown), đúng cấu trúc:
{"score":7.5,"comment":"nhận xét chung 2-4 câu tiếng Việt","strengths":["điểm mạnh"],"improvements":["điểm cần sửa"],"step_errors":[{"step":"bước/dòng/đoạn có lỗi","error":"lỗi cụ thể","suggestion":"cách sửa"}],"rubric":[{"name":"tên tiêu chí đúng như trên","score":2.0,"checklist":["nhận xét ngắn theo tiêu chí"]}]}`,
		subjectNames[subject], prompt, maxScore, rb.String())
}

func v09AIParseHandwriting(text, subject, prompt, mime string, size int, maxScore float64) (v09AIHandwritingResult, error) {
	var raw struct {
		Score        *float64         `json:"score"`
		Comment      string           `json:"comment"`
		Strengths    []string         `json:"strengths"`
		Improvements []string         `json:"improvements"`
		StepErrors   []v09AIStepError `json:"step_errors"`
		Rubric       []struct {
			Name      string   `json:"name"`
			Score     *float64 `json:"score"`
			Checklist []string `json:"checklist"`
		} `json:"rubric"`
	}
	if err := json.Unmarshal([]byte(v09AIExtractJSON(text)), &raw); err != nil {
		return v09AIHandwritingResult{}, errors.New("AI trả về không đúng định dạng chấm bài viết tay")
	}
	if raw.Score == nil && strings.TrimSpace(raw.Comment) == "" {
		return v09AIHandwritingResult{}, errors.New("AI không trả về kết quả chấm bài viết tay")
	}
	out := v09AIHandwritingOffline(subject, prompt, mime, size, maxScore)
	out.Source = "gemini-vision"
	out.Comment = v09AITruncate(raw.Comment, 2000)
	out.Strengths = v09AICapList(raw.Strengths, 6, 400)
	out.Improvements = v09AICapList(raw.Improvements, 6, 400)
	out.StepErrors = []v09AIStepError{}
	for _, se := range raw.StepErrors {
		out.StepErrors = append(out.StepErrors, v09AIStepError{
			Step: v09AITruncate(se.Step, 300), Error: v09AITruncate(se.Error, 500),
			Suggestion: v09AITruncate(se.Suggestion, 500)})
		if len(out.StepErrors) >= 12 {
			break
		}
	}
	if raw.Score != nil {
		s := math.Max(0, math.Min(maxScore, *raw.Score))
		s = round2(s)
		out.Score = &s
	}
	// Gắn điểm từng tiêu chí AI chấm vào rubric chuẩn (kẹp theo tối đa).
	byName := map[string]int{}
	for i, it := range out.Rubric {
		byName[strings.ToLower(it.Name)] = i
	}
	for _, r := range raw.Rubric {
		i, ok := byName[strings.ToLower(strings.TrimSpace(r.Name))]
		if !ok {
			continue
		}
		if r.Score != nil {
			s := round2(math.Max(0, math.Min(out.Rubric[i].Max, *r.Score)))
			out.Rubric[i].Score = &s
		}
		if cl := v09AICapList(r.Checklist, 4, 300); len(cl) > 0 {
			out.Rubric[i].Checklist = cl
		}
	}
	out.Note = "Điểm do AI đọc ảnh viết tay chấm — chỉ tham khảo để sửa bài, không thay điểm của giáo viên. " +
		"Ảnh chỉ xử lý trong bộ nhớ (gửi tới Gemini bằng key của bạn khi chấm), không lưu xuống đĩa/store/log."
	return out, nil
}

// v09AIGeminiVision gọi Gemini kèm ảnh inline_data (chỉ key riêng; proxy
// text-only không đi qua đây). Không ghi log key/ảnh; lỗi không chứa ảnh.
func v09AIGeminiVision(apiKey, model, prompt, mime string, image []byte) (string, error) {
	if strings.TrimSpace(apiKey) == "" {
		return "", errors.New("chưa nhập API key Gemini (mục Trợ lý AI → nhập key của bạn)")
	}
	if model == "" {
		model = defaultGeminiModel
	}
	body, _ := json.Marshal(map[string]any{
		"contents": []any{map[string]any{"parts": []any{
			map[string]any{"text": prompt},
			map[string]any{"inline_data": map[string]any{
				"mime_type": mime,
				"data":      base64.StdEncoding.EncodeToString(image),
			}},
		}}},
		"generationConfig": geminiGenerationConfig(model, 0.3),
	})
	url := geminiBaseURL + "/v1beta/models/" + model + ":generateContent"
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", apiKey)
	client := &http.Client{Timeout: 120 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("không gọi được Gemini (kiểm tra mạng): %v", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if resp.StatusCode != http.StatusOK {
		var e struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		json.Unmarshal(raw, &e)
		msg := v09AITruncate(e.Error.Message, 300)
		if msg == "" {
			msg = resp.Status
		}
		switch resp.StatusCode {
		case 400, 401, 403:
			return "", fmt.Errorf("Gemini từ chối (API key sai/hết quyền, model %q không đọc được ảnh, hoặc ảnh không hợp lệ): %s", model, msg)
		case 429:
			return "", fmt.Errorf("Gemini hết hạn mức miễn phí tạm thời (429): %s — chờ một lúc rồi thử lại", msg)
		default:
			return "", fmt.Errorf("Gemini lỗi %d: %s", resp.StatusCode, msg)
		}
	}
	var out struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.Unmarshal(raw, &out); err != nil || len(out.Candidates) == 0 {
		return "", errors.New("Gemini trả về dữ liệu không đọc được, thử lại sau")
	}
	text := ""
	for _, p := range out.Candidates[0].Content.Parts {
		text += p.Text
	}
	if strings.TrimSpace(text) == "" {
		return "", errors.New("Gemini trả về nội dung trống (ảnh có thể quá mờ) — chụp rõ nét hơn rồi thử lại")
	}
	return text, nil
}

func (a *App) v09AIHandleHandwriting(w http.ResponseWriter, r *http.Request) {
	if !v09AIMethod(w, r, http.MethodPost) {
		return
	}
	// Đọc body với trần riêng: ảnh 6 MiB -> base64 ~8 MiB + JSON.
	var in struct {
		Subject     string  `json:"subject"` // toan | van
		Prompt      string  `json:"prompt"`
		Question    string  `json:"question"` // bí danh của prompt
		ImageBase64 string  `json:"image_base64"`
		MimeType    string  `json:"mime_type"`
		MaxScore    float64 `json:"max_score"`
		Mode        string  `json:"mode"` // auto (mặc định) | offline
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 11<<20))
	if err := dec.Decode(&in); err != nil {
		writeErr(w, 400, "Dữ liệu gửi lên không đọc được (ảnh có thể quá lớn — tối đa 6 MB)")
		return
	}
	subject := strings.ToLower(strings.TrimSpace(in.Subject))
	if subject != "toan" && subject != "van" {
		writeErr(w, 400, "subject phải là \"toan\" hoặc \"van\" (chấm ảnh viết tay hiện hỗ trợ Toán/Văn)")
		return
	}
	prompt := strings.TrimSpace(in.Prompt)
	if prompt == "" {
		prompt = strings.TrimSpace(in.Question)
	}
	if prompt == "" {
		writeErr(w, 400, "Nhập đề bài (prompt) để AI đối chiếu khi chấm ảnh")
		return
	}
	if len([]rune(prompt)) > 4000 {
		writeErr(w, 400, "Đề bài quá dài (tối đa 4.000 ký tự)")
		return
	}
	maxScore := in.MaxScore
	if maxScore <= 0 {
		maxScore = 10
	}
	if maxScore > 100 {
		writeErr(w, 400, "max_score tối đa 100")
		return
	}
	image, mime, err := v09AIDecodeImage(in.ImageBase64, in.MimeType)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	// Từ đây ảnh chỉ nằm trong biến image (bộ nhớ), không ghi đi đâu.
	client := a.v09AIClient()
	offline := v09AIHandwritingOffline(subject, prompt, mime, len(image), maxScore)
	switch {
	case in.Mode == "offline":
		writeJSON(w, offline)
	case client.Mode == "proxy":
		offline.Source = "offline-fallback"
		offline.FallbackReason = "Máy chủ QuangDev (proxy) hiện chỉ hỗ trợ văn bản, chưa gửi được ảnh viết tay. " +
			"Muốn AI chấm ảnh: chuyển sang key Gemini riêng ở mục Trợ lý AI. Đang trả rubric tự chấm offline."
		writeJSON(w, offline)
	case strings.TrimSpace(client.APIKey) == "":
		offline.FallbackReason = client.notReadyMsg() + " Đang trả hướng dẫn chụp + rubric tự chấm offline."
		writeJSON(w, offline)
	default:
		text, err := v09AIVisionCall(client, v09AIHandwritingPrompt(subject, prompt, maxScore), mime, image)
		if err != nil {
			offline.Source = "offline-fallback"
			offline.FallbackReason = "Không chấm được bằng AI (" + err.Error() + ") — đang trả rubric tự chấm offline."
			writeJSON(w, offline)
			return
		}
		res, err := v09AIParseHandwriting(text, subject, prompt, mime, len(image), maxScore)
		if err != nil {
			offline.Source = "offline-fallback"
			offline.FallbackReason = err.Error() + " — đang trả rubric tự chấm offline, thử chấm lại sau."
			writeJSON(w, offline)
			return
		}
		writeJSON(w, res)
	}
}

// ================= 7) Nghe/nói Anh nâng cao =================

var v09AIListeningSpeeds = []float64{0.6, 0.8, 1.0, 1.25}

func v09AIValidSpeed(s float64) bool {
	for _, v := range v09AIListeningSpeeds {
		if math.Abs(s-v) < 0.001 {
			return true
		}
	}
	return false
}

func (a *App) v09AIHandleListening(w http.ResponseWriter, r *http.Request) {
	if !v09AIMethod(w, r, http.MethodGet) {
		return
	}
	level := strings.TrimSpace(r.URL.Query().Get("level"))
	a.mu.Lock()
	defer a.mu.Unlock()
	items := []map[string]any{}
	for _, it := range a.study.Listening {
		if level != "" && !strings.EqualFold(it.Level, level) {
			continue
		}
		words := len(normalizeWords(it.Text))
		est := map[string]int{}
		for _, sp := range v09AIListeningSpeeds {
			// Ước lượng thời gian đọc TTS ~150 từ/phút ở tốc độ 1.0.
			est[strconv.FormatFloat(sp, 'f', -1, 64)] = int(math.Round(float64(words) / (150 * sp) * 60))
		}
		// Không gửi text/answer trước khi chấm (như listeningList v0.3).
		items = append(items, map[string]any{
			"id": it.ID, "title": it.Title, "level": it.Level, "cloze": it.Cloze,
			"word_count": words, "estimated_seconds": est,
		})
	}
	writeJSON(w, map[string]any{
		"items": items, "speeds": v09AIListeningSpeeds, "default_speed": 1.0,
		"note": "Bài nghe đọc bằng TTS của máy/trình duyệt: đặt utterance.rate bằng tốc độ đã chọn " +
			"(0.6 rất chậm, 0.8 chậm, 1.0 bình thường, 1.25 nhanh). Lấy văn bản đọc ở /api/v09/listening/text?id=...&speed=...",
	})
}

func (a *App) v09AIHandleListeningText(w http.ResponseWriter, r *http.Request) {
	if !v09AIMethod(w, r, http.MethodGet) {
		return
	}
	speed := 1.0
	if s := r.URL.Query().Get("speed"); s != "" {
		v, err := strconv.ParseFloat(s, 64)
		if err != nil || !v09AIValidSpeed(v) {
			writeErr(w, 400, "speed phải là một trong 0.6, 0.8, 1.0, 1.25")
			return
		}
		speed = v
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, it := range a.study.Listening {
		if it.ID == r.URL.Query().Get("id") {
			writeJSON(w, map[string]any{"id": it.ID, "text": it.Text, "speed": speed,
				"word_count": len(normalizeWords(it.Text))})
			return
		}
	}
	writeErr(w, 404, "Không tìm thấy bài nghe")
}

// ---- Chấm phát âm từng từ ----

type v09AISoundTip struct {
	Pattern string   `json:"pattern"`
	Tip     string   `json:"tip"`
	Words   []string `json:"words,omitempty"`
}

type v09AIWordScore struct {
	Word      string          `json:"word"`
	Correct   bool            `json:"correct"`
	Score     int             `json:"score"` // 0..100
	HeardAs   string          `json:"heard_as,omitempty"`
	SoundTips []v09AISoundTip `json:"sound_tips,omitempty"`
}

type v09AISpeakingDetail struct {
	SpeakingResult
	WordsDetail    []v09AIWordScore `json:"words_detail"`
	PracticeSounds []v09AISoundTip  `json:"practice_sounds"`
	Note           string           `json:"note"`
}

// v09AISoundTipsForWord gợi ý âm cần luyện theo mẫu chữ của từ (heuristic
// chữ viết, không phải phiên âm chuẩn — ghi rõ trong note khi trả về).
func v09AISoundTipsForWord(word string) []v09AISoundTip {
	w := strings.ToLower(word)
	var out []v09AISoundTip
	add := func(pattern, tip string) { out = append(out, v09AISoundTip{Pattern: pattern, Tip: tip}) }
	switch {
	case strings.Contains(w, "th"):
		add("th", "Âm th: đặt đầu lưỡi giữa hai hàm răng, thổi hơi — /θ/ (think) hoặc rung /ð/ (this), đừng đọc thành t/d/s.")
	}
	if strings.Contains(w, "sh") {
		add("sh", "Âm sh /ʃ/: chu môi, đẩy hơi như suỵt (she, school không có sh).")
	}
	if strings.Contains(w, "ch") {
		add("ch", "Âm ch thường /tʃ/ (teacher, chair); một số từ đọc /k/ (school, chemistry) — nghe mẫu để phân biệt.")
	}
	if strings.Contains(w, "ph") {
		add("ph", "ph đọc /f/ (phone, photo).")
	}
	if strings.Contains(w, "gh") {
		add("gh", "gh thường câm (night, high) hoặc /f/ (enough, laugh) — học theo từng từ.")
	}
	if strings.HasSuffix(w, "ed") && len(w) > 3 {
		add("-ed", "Đuôi -ed đọc /t/, /d/ hoặc /ɪd/ tuỳ âm cuối của động từ — đừng bỏ đuôi, cũng đừng đọc thành 'ét' mọi lúc.")
	}
	if (strings.HasSuffix(w, "s") || strings.HasSuffix(w, "es")) && len(w) > 3 {
		add("-s/-es", "Đuôi -s/-es đọc /s/, /z/ hoặc /ɪz/ — nhớ bật đuôi, học sinh Việt hay nuốt âm cuối này.")
	}
	if strings.Contains(w, "tion") || strings.Contains(w, "sion") {
		add("-tion/-sion", "-tion đọc /ʃən/ (information), trọng âm rơi vào âm tiết ngay trước nó.")
	}
	if strings.Contains(w, "ng") {
		add("ng", "Âm ng /ŋ/ ở cuối từ: rung ở cuống họng, không thêm g (morning, learning).")
	}
	if strings.Contains(w, "r") {
		add("r", "Âm r: cong lưỡi không chạm vòm miệng (read, friend); r cuối từ trong giọng Anh-Anh thường nhẹ/câm.")
	}
	if strings.Contains(w, "v") {
		add("v", "Âm v: răng trên chạm môi dưới, rung — phân biệt với b (very ≠ berry) và f.")
	}
	if strings.Contains(w, "w") {
		add("w", "Âm w: chu tròn môi rồi mở ra (we, walk) — phân biệt với v.")
	}
	if strings.Contains(w, "ea") || strings.Contains(w, "ee") {
		add("ea/ee", "ea/ee thường đọc /iː/ dài (teacher, green); ea đôi khi /e/ ngắn (bread, head).")
	}
	if strings.Contains(w, "oo") {
		add("oo", "oo đọc /uː/ dài (school, food) hoặc /ʊ/ ngắn (book, good).")
	}
	if strings.Contains(w, "ai") || strings.Contains(w, "ay") {
		add("ai/ay", "ai/ay đọc /eɪ/ (rain, day) — đọc thành âm đôi, đừng đọc 'ai' tiếng Việt.")
	}
	if strings.Contains(w, "ou") || strings.Contains(w, "ow") {
		add("ou/ow", "ou/ow đọc /aʊ/ (house, now) hoặc /əʊ/ (know, show) tuỳ từ.")
	}
	if len(w) >= 3 && w[len(w)-1] == 'e' && !strings.ContainsRune("aeiou", rune(w[len(w)-2])) {
		add("e câm cuối", "e cuối thường câm và kéo dài nguyên âm trước nó (cake /eɪ/, bike /aɪ/).")
	}
	if len(out) > 3 {
		out = out[:3]
	}
	return out
}

func v09AILevenshtein(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur := make([]int, len(rb)+1)
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			cur[j] = min3(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(rb)]
}

func min3(a, b, c int) int {
	if b < a {
		a = b
	}
	if c < a {
		a = c
	}
	return a
}

// v09AIScoreSpeakingDetail mở rộng scorePronunciation: điểm từng từ
// (đúng 100; sai thì theo độ giống với từ máy nghe được gần nhất, tối đa
// 80) + âm cần luyện gom theo mẫu chữ.
func v09AIScoreSpeakingDetail(target, heard string) v09AISpeakingDetail {
	base := scorePronunciation(target, heard)
	out := v09AISpeakingDetail{SpeakingResult: base,
		WordsDetail: []v09AIWordScore{}, PracticeSounds: []v09AISoundTip{},
		Note: "Chấm từ văn bản nhận dạng giọng nói (transcript), không nghe trực tiếp âm thanh; " +
			"gợi ý âm theo mẫu chữ viết nên chỉ tham khảo — nghe TTS mẫu và đọc theo."}
	soundWords := map[string]*v09AISoundTip{}
	var soundOrder []string
	for _, w := range base.Words {
		ws := v09AIWordScore{Word: w.Word, Correct: w.Correct}
		if w.Correct {
			ws.Score = 100
		} else {
			best, bestSim := "", 0.0
			for _, extra := range base.ExtraWords {
				d := v09AILevenshtein(w.Word, extra)
				maxLen := len([]rune(w.Word))
				if n := len([]rune(extra)); n > maxLen {
					maxLen = n
				}
				if maxLen == 0 {
					continue
				}
				if sim := 1 - float64(d)/float64(maxLen); sim > bestSim {
					best, bestSim = extra, sim
				}
			}
			if bestSim >= 0.4 {
				ws.HeardAs = best
				ws.Score = int(math.Round(bestSim * 80))
			}
			ws.SoundTips = v09AISoundTipsForWord(w.Word)
			for _, tip := range ws.SoundTips {
				if _, ok := soundWords[tip.Pattern]; !ok {
					cp := tip
					soundWords[tip.Pattern] = &cp
					soundOrder = append(soundOrder, tip.Pattern)
				}
				soundWords[tip.Pattern].Words = append(soundWords[tip.Pattern].Words, w.Word)
			}
		}
		out.WordsDetail = append(out.WordsDetail, ws)
	}
	for _, p := range soundOrder {
		out.PracticeSounds = append(out.PracticeSounds, *soundWords[p])
	}
	return out
}

func (a *App) v09AIHandleSpeakingScore(w http.ResponseWriter, r *http.Request) {
	if !v09AIMethod(w, r, http.MethodPost) {
		return
	}
	var in struct {
		ItemID     string `json:"item_id"`
		Target     string `json:"target"`
		Heard      string `json:"heard"`
		Transcript string `json:"transcript"` // bí danh của heard
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, "Dữ liệu gửi lên không đọc được")
		return
	}
	target, topic := strings.TrimSpace(in.Target), ""
	if it, ok := speakingItemByID(in.ItemID); ok {
		target, topic = it.Text, it.Topic
	}
	heard := strings.TrimSpace(in.Heard)
	if heard == "" {
		heard = strings.TrimSpace(in.Transcript)
	}
	if target == "" {
		writeErr(w, 400, "Chọn câu mẫu (item_id) hoặc tự nhập câu tiếng Anh (target) để luyện nói")
		return
	}
	if len([]rune(target)) > 1000 || len([]rune(heard)) > 2000 {
		writeErr(w, 400, "Câu mẫu/transcript quá dài")
		return
	}
	if heard == "" {
		writeErr(w, 400, "Chưa có transcript giọng nói — bấm Ghi âm, đọc to rõ rồi thử lại (kiểm tra quyền micro và mạng cho dịch vụ nhận dạng).")
		return
	}
	res := v09AIScoreSpeakingDetail(target, heard)
	writeJSON(w, map[string]any{"result": res, "target": target, "topic": topic})
}

// ---- Hội thoại AI theo chủ đề ----

type v09AIConversationStep struct {
	Question         string   `json:"question"`
	HintVI           string   `json:"hint_vi"`
	SuggestedAnswers []string `json:"suggested_answers"`
}

type v09AIConversationTopic struct {
	ID      string                  `json:"id"`
	Title   string                  `json:"title"`    // tiếng Anh
	TitleVI string                  `json:"title_vi"` // tiếng Việt
	Steps   []v09AIConversationStep `json:"-"`
}

// Kịch bản offline tự biên soạn theo chủ đề lớp 9 (dùng khi chưa có AI
// hoặc AI lỗi): câu hỏi nối tiếp + gợi ý trả lời mẫu.
var v09AIConversationTopics = []v09AIConversationTopic{
	{ID: "school", Title: "School life", TitleVI: "Trường học", Steps: []v09AIConversationStep{
		{"What is your favourite subject at school, and why?", "Môn em thích nhất là gì, vì sao?", []string{"My favourite subject is English because it helps me talk to people from other countries.", "I like Maths because I enjoy solving difficult problems."}},
		{"How do you usually go to school every day?", "Em thường đến trường bằng gì?", []string{"I usually walk to school with my friends.", "My father takes me to school by motorbike."}},
		{"What do you often do after school?", "Sau giờ học em thường làm gì?", []string{"After school, I often play football with my classmates.", "I usually do my homework and then help my mother cook dinner."}},
		{"How are you preparing for the entrance exam?", "Em đang ôn thi vào lớp 10 thế nào?", []string{"I study a little every day and review old lessons at the weekend.", "I practise Maths, Literature and English every evening."}},
	}},
	{ID: "family", Title: "My family", TitleVI: "Gia đình", Steps: []v09AIConversationStep{
		{"How many people are there in your family?", "Gia đình em có mấy người?", []string{"There are four people in my family: my parents, my younger sister and me."}},
		{"What does your family often do at the weekend?", "Cuối tuần gia đình em thường làm gì?", []string{"At the weekend, we often cook together and watch a film in the evening."}},
		{"How do you help your parents at home?", "Em giúp bố mẹ việc nhà thế nào?", []string{"I help my mother wash the dishes and clean the house every day."}},
		{"Who are you closest to in your family? Why?", "Em thân với ai nhất trong nhà? Vì sao?", []string{"I am closest to my mother because she always listens to me."}},
	}},
	{ID: "hobbies", Title: "Hobbies", TitleVI: "Sở thích", Steps: []v09AIConversationStep{
		{"What do you like doing in your free time?", "Thời gian rảnh em thích làm gì?", []string{"I love reading books because every story teaches me something new.", "In my free time, I like listening to music and playing sports."}},
		{"How often do you do that hobby?", "Em làm việc đó thường xuyên thế nào?", []string{"I do it almost every day after finishing my homework."}},
		{"Why do you enjoy it so much?", "Vì sao em thích đến vậy?", []string{"It helps me relax after a long day at school."}},
		{"Would you like to learn a new hobby in the future?", "Tương lai em muốn học sở thích mới nào không?", []string{"Yes, I would like to learn to play the guitar."}},
	}},
	{ID: "environment", Title: "Protecting the environment", TitleVI: "Môi trường", Steps: []v09AIConversationStep{
		{"What environmental problems can you see around you?", "Quanh em có vấn đề môi trường nào?", []string{"I can see plastic bags and rubbish on the streets near my school."}},
		{"What should students do to protect the environment?", "Học sinh nên làm gì để bảo vệ môi trường?", []string{"We should plant more trees, save water and use fewer plastic bags."}},
		{"Do you recycle anything at home?", "Ở nhà em có tái chế gì không?", []string{"Yes, my family collects old paper and plastic bottles for recycling."}},
		{"Why are trees important for our town?", "Vì sao cây xanh quan trọng?", []string{"Trees give us clean air and shade on hot summer days."}},
	}},
	{ID: "technology", Title: "Technology", TitleVI: "Công nghệ", Steps: []v09AIConversationStep{
		{"How does the Internet help you study?", "Internet giúp em học thế nào?", []string{"The Internet helps me find information and review difficult topics at home."}},
		{"How much time do you spend on your phone every day?", "Mỗi ngày em dùng điện thoại bao lâu?", []string{"I spend about one hour on my phone every day."}},
		{"What are the bad sides of smartphones for students?", "Điện thoại có mặt hại nào với học sinh?", []string{"Smartphones can waste our time and hurt our eyes if we use them too much."}},
		{"Do you prefer online lessons or lessons at school? Why?", "Em thích học online hay ở trường hơn? Vì sao?", []string{"I prefer lessons at school because I can ask my teachers questions directly."}},
	}},
	{ID: "hometown", Title: "My hometown", TitleVI: "Quê hương", Steps: []v09AIConversationStep{
		{"Where is your hometown, and what is it like?", "Quê em ở đâu, trông thế nào?", []string{"My hometown is a small town with green fields and friendly people."}},
		{"What do people in your hometown do for a living?", "Người quê em làm nghề gì?", []string{"Most people are farmers, and some work in small factories."}},
		{"What is your favourite place in your hometown?", "Nơi em thích nhất ở quê là đâu?", []string{"My favourite place is the river near my house because it is quiet and beautiful."}},
		{"What do families do during Tet in your hometown?", "Tết ở quê em các gia đình làm gì?", []string{"During Tet, families gather together, cook special food and visit relatives."}},
	}},
	{ID: "dream-job", Title: "My dream job", TitleVI: "Ước mơ nghề nghiệp", Steps: []v09AIConversationStep{
		{"What job do you want to do in the future?", "Tương lai em muốn làm nghề gì?", []string{"In the future, I want to become a teacher and help children love learning."}},
		{"Why do you want that job?", "Vì sao em muốn nghề đó?", []string{"Because I love English and I want to help other students speak it well."}},
		{"What subjects are important for that job?", "Môn học nào quan trọng cho nghề đó?", []string{"English and Literature are the most important subjects for my dream job."}},
		{"What are you doing now to reach your dream?", "Em đang làm gì để đạt ước mơ?", []string{"I study hard every day and practise speaking English with my friends."}},
	}},
	{ID: "health", Title: "Healthy habits", TitleVI: "Sức khỏe", Steps: []v09AIConversationStep{
		{"What do you do to stay healthy?", "Em làm gì để khỏe mạnh?", []string{"I eat vegetables, drink enough water and sleep early."}},
		{"Do you do exercise every morning?", "Em có tập thể dục mỗi sáng không?", []string{"Yes, I get up early and do exercise in the park every morning."}},
		{"What food should students eat less?", "Học sinh nên ăn ít món gì?", []string{"Students should eat less fast food and drink fewer soft drinks."}},
		{"How many hours do you sleep every night?", "Mỗi đêm em ngủ mấy tiếng?", []string{"I sleep about eight hours every night."}},
	}},
	{ID: "travel", Title: "Travelling", TitleVI: "Du lịch", Steps: []v09AIConversationStep{
		{"Where did you go last summer?", "Mùa hè trước em đi đâu?", []string{"Last summer, my family travelled to the beach and swam in the clear blue sea."}},
		{"Who did you go with?", "Em đi cùng ai?", []string{"I went there with my parents and my younger sister."}},
		{"What was the most interesting thing on that trip?", "Điều thú vị nhất của chuyến đi là gì?", []string{"The most interesting thing was watching the sunrise on the beach."}},
		{"Where would you like to travel in the future?", "Tương lai em muốn đi đâu?", []string{"I would like to visit Da Lat because the weather there is cool."}},
	}},
}

func v09AIConversationTopicByID(id string) (v09AIConversationTopic, bool) {
	for _, t := range v09AIConversationTopics {
		if t.ID == id {
			return t, true
		}
	}
	return v09AIConversationTopic{}, false
}

func (a *App) v09AIHandleConversationTopics(w http.ResponseWriter, r *http.Request) {
	if !v09AIMethod(w, r, http.MethodGet) {
		return
	}
	client := a.v09AIClient()
	topics := []map[string]any{}
	for _, t := range v09AIConversationTopics {
		topics = append(topics, map[string]any{
			"id": t.ID, "title": t.Title, "title_vi": t.TitleVI,
			"opening_question": t.Steps[0].Question, "steps": len(t.Steps),
		})
	}
	writeJSON(w, map[string]any{"topics": topics, "ai_ready": client.ready(), "ai_mode": client.Mode,
		"note": "Có AI thì hội thoại tự do theo chủ đề; chưa có AI thì dùng kịch bản câu hỏi–đáp mẫu offline. Lịch sử ngắn lưu ở v09-ai.json (chỉ chữ, không lưu audio)."})
}

// ---- Lưu lịch sử hội thoại: file riêng v09-ai.json ----

type v09AIConversationTurn struct {
	Role string    `json:"role"` // student | ai
	Text string    `json:"text"`
	At   time.Time `json:"at"`
}

type v09AIConversationSession struct {
	ID        string                  `json:"id"`
	StudentID string                  `json:"student_id"`
	TopicID   string                  `json:"topic_id"`
	Topic     string                  `json:"topic"`
	Turns     []v09AIConversationTurn `json:"turns"`
	UpdatedAt time.Time               `json:"updated_at"`
}

type v09AIHistoryFile struct {
	Version       int                        `json:"version"`
	Conversations []v09AIConversationSession `json:"conversations"`
}

// v09AIHistoryMu bảo vệ file v09-ai.json (App không có field riêng cho
// tính năng này; không giữ a.mu khi gọi AI).
var v09AIHistoryMu sync.Mutex

func (a *App) v09AIHistoryPath() string { return filepath.Join(a.dataDir, "v09-ai.json") }

// v09AILoadHistoryLocked: gọi khi đang giữ v09AIHistoryMu. File hỏng thì
// giữ bản .hong-* như loadApp rồi bắt đầu trống.
func (a *App) v09AILoadHistoryLocked() v09AIHistoryFile {
	h := v09AIHistoryFile{Version: 1, Conversations: []v09AIConversationSession{}}
	raw, err := os.ReadFile(a.v09AIHistoryPath())
	if err != nil || len(raw) == 0 {
		return h
	}
	if err := json.Unmarshal(raw, &h); err != nil {
		os.Rename(a.v09AIHistoryPath(), a.v09AIHistoryPath()+".hong-"+time.Now().Format("20060102-150405"))
		return v09AIHistoryFile{Version: 1, Conversations: []v09AIConversationSession{}}
	}
	if h.Conversations == nil {
		h.Conversations = []v09AIConversationSession{}
	}
	return h
}

func (a *App) v09AISaveHistoryLocked(h v09AIHistoryFile) error {
	if len(h.Conversations) > 200 { // giữ 200 phiên gần nhất
		h.Conversations = h.Conversations[len(h.Conversations)-200:]
	}
	raw, err := json.MarshalIndent(h, "", "  ")
	if err != nil {
		return err
	}
	tmp := a.v09AIHistoryPath() + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, a.v09AIHistoryPath())
}

// v09AIAppendConversation ghi một lượt (câu học sinh nếu có + câu trả lời)
// vào phiên của học sinh+chủ đề, cắt còn tối đa 40 lượt gần nhất.
func (a *App) v09AIAppendConversation(studentID string, topic v09AIConversationTopic, studentMsg, reply string) (v09AIConversationSession, error) {
	v09AIHistoryMu.Lock()
	defer v09AIHistoryMu.Unlock()
	h := a.v09AILoadHistoryLocked()
	idx := -1
	for i := range h.Conversations {
		if h.Conversations[i].StudentID == studentID && h.Conversations[i].TopicID == topic.ID {
			idx = i
			break
		}
	}
	if idx < 0 {
		h.Conversations = append(h.Conversations, v09AIConversationSession{
			ID: randID("conv-"), StudentID: studentID, TopicID: topic.ID, Topic: topic.Title})
		idx = len(h.Conversations) - 1
	}
	now := time.Now()
	s := &h.Conversations[idx]
	if strings.TrimSpace(studentMsg) != "" {
		s.Turns = append(s.Turns, v09AIConversationTurn{"student", v09AITruncate(studentMsg, 1000), now})
	}
	s.Turns = append(s.Turns, v09AIConversationTurn{"ai", v09AITruncate(reply, 1000), now})
	if len(s.Turns) > 40 {
		s.Turns = s.Turns[len(s.Turns)-40:]
	}
	s.UpdatedAt = now
	saved := *s
	return saved, a.v09AISaveHistoryLocked(h)
}

func (a *App) v09AIConversationSession(studentID, topicID string) (v09AIConversationSession, bool) {
	v09AIHistoryMu.Lock()
	defer v09AIHistoryMu.Unlock()
	for _, s := range a.v09AILoadHistoryLocked().Conversations {
		if s.StudentID == studentID && s.TopicID == topicID {
			return s, true
		}
	}
	return v09AIConversationSession{}, false
}

// v09AIConversationFeedbackOffline: nhận xét nhanh theo dấu hiệu bề mặt của
// câu học sinh (không cần AI).
func v09AIConversationFeedbackOffline(msg string) string {
	msg = strings.TrimSpace(msg)
	if msg == "" {
		return ""
	}
	var notes []string
	words := strings.Fields(msg)
	if len(words) < 4 {
		notes = append(notes, "Câu hơi ngắn — thử trả lời đầy đủ một câu và thêm lý do bằng “because …”.")
	}
	if r := []rune(msg); len(r) > 0 && r[0] >= 'a' && r[0] <= 'z' {
		notes = append(notes, "Nhớ viết hoa chữ đầu câu.")
	}
	if !strings.ContainsAny(msg[len(msg)-1:], ".!?") {
		notes = append(notes, "Nhớ kết thúc câu bằng dấu chấm hoặc dấu hỏi.")
	}
	lower := " " + strings.ToLower(msg) + " "
	for wrong, right := range map[string]string{
		" i am go ": "I go / I am going", " he don't ": "he doesn't", " she don't ": "she doesn't",
		" i is ": "I am", " they is ": "they are", " more better ": "better",
		" yesterday i go ": "yesterday I went", " i very like ": "I really like / I like … very much",
	} {
		if strings.Contains(lower, wrong) {
			notes = append(notes, fmt.Sprintf("Chú ý: không nói “%s”, hãy nói “%s”.", strings.TrimSpace(wrong), right))
		}
	}
	if len(notes) == 0 {
		return "Câu trả lời ổn! Tiếp tục trả lời câu hỏi tiếp theo nhé."
	}
	return strings.Join(notes, " ")
}

type v09AIConversationReply struct {
	TopicID          string   `json:"topic_id"`
	Topic            string   `json:"topic"`
	TopicVI          string   `json:"topic_vi"`
	Source           string   `json:"source"` // ai | offline | offline-fallback
	Reply            string   `json:"reply"`  // câu hỏi/phản hồi tiếng Anh tiếp theo
	ReplyVI          string   `json:"reply_vi,omitempty"`
	Feedback         string   `json:"feedback,omitempty"`
	SuggestedAnswers []string `json:"suggested_answers"`
	HintVI           string   `json:"hint_vi,omitempty"`
	TurnIndex        int      `json:"turn_index"`
	Finished         bool     `json:"finished"`
	ConversationID   string   `json:"conversation_id,omitempty"`
	HistorySaved     bool     `json:"history_saved"`
	FallbackReason   string   `json:"fallback_reason,omitempty"`
	Note             string   `json:"note"`
}

// v09AIConversationOffline: bước kịch bản dựa trên số câu AI đã hỏi trong
// phiên (đếm từ lịch sử đã lưu hoặc history client gửi kèm).
func v09AIConversationOffline(topic v09AIConversationTopic, msg string, aiTurnsSoFar int) v09AIConversationReply {
	out := v09AIConversationReply{TopicID: topic.ID, Topic: topic.Title, TopicVI: topic.TitleVI,
		Source: "offline", SuggestedAnswers: []string{},
		Note: "Hội thoại offline theo kịch bản mẫu. " + v09AINote}
	if strings.TrimSpace(msg) != "" {
		out.Feedback = v09AIConversationFeedbackOffline(msg)
	}
	step := aiTurnsSoFar
	if strings.TrimSpace(msg) != "" {
		step = aiTurnsSoFar // đã trả lời câu hiện tại -> hỏi câu kế tiếp
	}
	if step >= len(topic.Steps) {
		out.Finished = true
		out.TurnIndex = len(topic.Steps)
		out.Reply = "Great job! You have finished this topic. Choose another topic or clear the history to practise again."
		out.ReplyVI = "Giỏi lắm! Em đã xong chủ đề này. Chọn chủ đề khác hoặc xoá lịch sử để luyện lại."
		return out
	}
	s := topic.Steps[step]
	out.TurnIndex = step
	out.Reply = s.Question
	out.HintVI = s.HintVI
	out.SuggestedAnswers = append([]string{}, s.SuggestedAnswers...)
	return out
}

func (a *App) v09AIHandleConversationTurn(w http.ResponseWriter, r *http.Request) {
	if !v09AIMethod(w, r, http.MethodPost) {
		return
	}
	var in struct {
		StudentID string `json:"student_id"`
		TopicID   string `json:"topic_id"`
		Topic     string `json:"topic"` // bí danh của topic_id
		Message   string `json:"message"`
		Mode      string `json:"mode"` // auto (mặc định) | offline
		History   []struct {
			Role string `json:"role"`
			Text string `json:"text"`
		} `json:"history"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, "Dữ liệu gửi lên không đọc được")
		return
	}
	topicID := strings.TrimSpace(in.TopicID)
	if topicID == "" {
		topicID = strings.TrimSpace(in.Topic)
	}
	topic, ok := v09AIConversationTopicByID(topicID)
	if !ok {
		writeErr(w, 400, "topic_id không hợp lệ — lấy danh sách ở /api/v09/conversation/topics")
		return
	}
	msg := strings.TrimSpace(in.Message)
	if len([]rune(msg)) > 1000 {
		writeErr(w, 400, "Câu trả lời quá dài (tối đa 1.000 ký tự)")
		return
	}
	studentID := strings.TrimSpace(in.StudentID)
	if studentID == "" {
		studentID = "guest"
	}
	if len(studentID) > 64 {
		writeErr(w, 400, "student_id không hợp lệ")
		return
	}
	// Đếm lượt AI đã hỏi: ưu tiên lịch sử đã lưu; client gửi kèm thì dùng
	// số lớn hơn (tránh hỏi lại câu cũ khi đổi máy).
	aiTurns := 0
	var savedTurns []v09AIConversationTurn
	if s, ok := a.v09AIConversationSession(studentID, topic.ID); ok {
		savedTurns = s.Turns
		for _, t := range s.Turns {
			if t.Role == "ai" {
				aiTurns++
			}
		}
	}
	clientTurns := 0
	for _, t := range in.History {
		if t.Role == "ai" {
			clientTurns++
		}
	}
	if clientTurns > aiTurns {
		aiTurns = clientTurns
	}
	// Lượt đầu (chưa có lịch sử, chưa nói gì) = câu mở đầu; có message mà
	// chưa từng hỏi thì vẫn tính là trả lời câu mở đầu.
	stepForOffline := aiTurns
	if msg != "" && aiTurns == 0 {
		stepForOffline = 1
	}

	client := a.v09AIClient()
	var out v09AIConversationReply
	switch {
	case in.Mode == "offline" || !client.ready():
		out = v09AIConversationOffline(topic, msg, stepForOffline)
		if in.Mode != "offline" && !client.ready() {
			out.FallbackReason = client.notReadyMsg() + " Đang dùng kịch bản hội thoại offline."
		}
	default:
		var hist strings.Builder
		turns := savedTurns
		if len(turns) > 8 {
			turns = turns[len(turns)-8:]
		}
		for _, t := range turns {
			fmt.Fprintf(&hist, "%s: %s\n", t.Role, v09AITruncate(t.Text, 300))
		}
		prompt := fmt.Sprintf(`Bạn là giáo viên tiếng Anh lớp 9 tại Việt Nam, đang luyện hội thoại với một học sinh theo chủ đề "%s" (%s).
Lịch sử hội thoại gần nhất (student = học sinh, ai = giáo viên):
%s
Câu học sinh vừa nói: %s
Hãy: (1) nhận xét ngắn gọn lỗi ngữ pháp/từ vựng nếu có (tiếng Việt, khích lệ), (2) trả lời tự nhiên rồi hỏi MỘT câu hỏi tiếp theo bằng tiếng Anh đơn giản đúng chủ đề, (3) gợi ý 2 câu trả lời mẫu cho câu hỏi đó.
Nếu học sinh chưa nói gì, hãy chào và hỏi câu mở đầu của chủ đề.
Chỉ trả về JSON thuần (không markdown): {"reply":"phản hồi + câu hỏi tiếp theo (tiếng Anh)","reply_vi":"dịch nghĩa câu hỏi","feedback":"nhận xét tiếng Việt","suggested_answers":["câu mẫu 1","câu mẫu 2"],"hint_vi":"gợi ý trả lời bằng tiếng Việt"}`,
			topic.Title, topic.TitleVI, hist.String(), v09AITruncate(msg, 1000))
		text, err := v09AITextCall(client, prompt)
		var ai struct {
			Reply            string   `json:"reply"`
			ReplyVI          string   `json:"reply_vi"`
			Feedback         string   `json:"feedback"`
			SuggestedAnswers []string `json:"suggested_answers"`
			HintVI           string   `json:"hint_vi"`
		}
		if err != nil || json.Unmarshal([]byte(v09AIExtractJSON(text)), &ai) != nil || strings.TrimSpace(ai.Reply) == "" {
			out = v09AIConversationOffline(topic, msg, stepForOffline)
			out.Source = "offline-fallback"
			if err != nil {
				out.FallbackReason = "Không gọi được AI (" + err.Error() + ") — đang dùng kịch bản hội thoại offline."
			} else {
				out.FallbackReason = "AI trả về không đúng định dạng hội thoại — đang dùng kịch bản offline."
			}
			break
		}
		out = v09AIConversationReply{
			TopicID: topic.ID, Topic: topic.Title, TopicVI: topic.TitleVI, Source: "ai",
			Reply: v09AITruncate(ai.Reply, 1000), ReplyVI: v09AITruncate(ai.ReplyVI, 500),
			Feedback:         v09AITruncate(ai.Feedback, 800),
			SuggestedAnswers: v09AICapList(ai.SuggestedAnswers, 3, 400),
			HintVI:           v09AITruncate(ai.HintVI, 400), TurnIndex: aiTurns,
			Note: "Hội thoại AI theo chủ đề. " + v09AINote,
		}
	}
	// Lưu lịch sử ngắn (chỉ chữ) vào v09-ai.json.
	if sess, err := a.v09AIAppendConversation(studentID, topic, msg, out.Reply); err == nil {
		out.ConversationID = sess.ID
		out.HistorySaved = true
	}
	writeJSON(w, out)
}

func (a *App) v09AIHandleConversationHistory(w http.ResponseWriter, r *http.Request) {
	if !v09AIMethod(w, r, http.MethodGet) {
		return
	}
	studentID := strings.TrimSpace(r.URL.Query().Get("student_id"))
	if studentID == "" {
		studentID = "guest"
	}
	topicID := strings.TrimSpace(r.URL.Query().Get("topic_id"))
	v09AIHistoryMu.Lock()
	h := a.v09AILoadHistoryLocked()
	v09AIHistoryMu.Unlock()
	sessions := []v09AIConversationSession{}
	for _, s := range h.Conversations {
		if s.StudentID != studentID {
			continue
		}
		if topicID != "" && s.TopicID != topicID {
			continue
		}
		sessions = append(sessions, s)
	}
	writeJSON(w, map[string]any{"student_id": studentID, "sessions": sessions,
		"note": "Lịch sử hội thoại ngắn lưu ở v09-ai.json (chỉ chữ, không audio/ảnh/secret)."})
}

func (a *App) v09AIHandleConversationClear(w http.ResponseWriter, r *http.Request) {
	if !v09AIMethod(w, r, http.MethodPost) {
		return
	}
	var in struct {
		StudentID string `json:"student_id"`
		TopicID   string `json:"topic_id"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, "Dữ liệu gửi lên không đọc được")
		return
	}
	studentID := strings.TrimSpace(in.StudentID)
	if studentID == "" {
		studentID = "guest"
	}
	v09AIHistoryMu.Lock()
	defer v09AIHistoryMu.Unlock()
	h := a.v09AILoadHistoryLocked()
	kept := []v09AIConversationSession{}
	removed := 0
	for _, s := range h.Conversations {
		if s.StudentID == studentID && (in.TopicID == "" || s.TopicID == in.TopicID) {
			removed++
			continue
		}
		kept = append(kept, s)
	}
	h.Conversations = kept
	if err := a.v09AISaveHistoryLocked(h); err != nil {
		writeErr(w, 500, "Không xoá được lịch sử hội thoại")
		return
	}
	writeJSON(w, map[string]any{"ok": true, "removed": removed})
}

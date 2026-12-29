package main

// Test backend AI v0.9.0 (gia sư / chấm ảnh viết tay / nghe-nói-hội thoại).
// Không gọi mạng thật: v09AITextCall/v09AIVisionCall được thay bằng giả
// lập; riêng định dạng request vision kiểm tra qua httptest server local.

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func newV09AITestApp(t *testing.T) *App {
	t.Helper()
	return &App{
		dataDir: t.TempDir(),
		tokens:  map[string]time.Time{},
		topics: []Topic{
			{ID: "can-thuc", Subject: "toan", Name: "Căn thức", Theory: "√(a²)=|a|.",
				Formulas: []string{"√(a²)=|a|"}, Errors: []string{"Quên trị tuyệt đối khi khai căn"},
				Tips: []string{"Luôn xét dấu của biểu thức trong căn", "Bình phương hai vế phải kèm điều kiện"}},
			{ID: "ham-so", Subject: "toan", Name: "Hàm số", Theory: "y=ax+b.",
				Errors: []string{"Nhầm hệ số góc"}, Tips: []string{"Vẽ bảng giá trị"}},
		},
		questions: []Question{
			{ID: "q1", Subject: "toan", Topic: "can-thuc", Level: "nhan-biet", Type: "trac-nghiem",
				Question: "Giá trị của √(12²) bằng bao nhiêu?", Options: []string{"144", "-12", "24", "12"},
				Answer: "D", Explanation: "√(12²)=|12|=12 vì 12>0."},
			{ID: "q2", Subject: "toan", Topic: "can-thuc", Level: "nhan-biet", Type: "trac-nghiem",
				Question: "Giá trị của √25 bằng bao nhiêu?", Options: []string{"5", "-5", "25", "10"},
				Answer: "A", Explanation: "√25=5."},
			{ID: "q3", Subject: "toan", Topic: "can-thuc", Level: "van-dung", Type: "dien-dap-an",
				Question: "Giải phương trình √(x)=3.", Answer: "x = 9", Explanation: "Bình phương hai vế: x=9."},
			{ID: "q4", Subject: "toan", Topic: "ham-so", Level: "nhan-biet", Type: "trac-nghiem",
				Question: "Hàm số y=2x+1 có hệ số góc là?", Options: []string{"1", "2", "3", "0"},
				Answer: "B", Explanation: "Hệ số góc a=2."},
		},
		study: StudyData{Listening: []ListeningItem{
			{ID: "lis-01", Title: "At school", Level: "Cơ bản",
				Text:  "My school is near my house, so I walk there every morning.",
				Cloze: "My school is near my house, so I _____ there every morning.", Answer: "walk"},
			{ID: "lis-02", Title: "My family", Level: "Trung bình",
				Text: "There are four people in my family.", Cloze: "There are _____ people in my family.", Answer: "four"},
		}},
	}
}

func v09AIDo(t *testing.T, a *App, method, path string, body any) (int, map[string]any, string) {
	t.Helper()
	mux := http.NewServeMux()
	a.registerV09AI(mux)
	var rd io.Reader
	if body != nil {
		raw, _ := json.Marshal(body)
		rd = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, rd)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	raw := rec.Body.String()
	var out map[string]any
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		t.Fatalf("%s %s: phản hồi không phải JSON (%v): %s", method, path, err, raw)
	}
	return rec.Code, out, raw
}

func v09AISetKey(t *testing.T, a *App) {
	t.Helper()
	enc, err := encryptSecret("test-key-khong-phai-key-that")
	if err != nil {
		t.Fatal(err)
	}
	a.store.GeminiKeyEnc = enc
}

func TestV09AITutorOfflineLevels(t *testing.T) {
	a := newV09AITestApp(t)
	for _, level := range []int{1, 2} {
		code, out, raw := v09AIDo(t, a, "POST", "/api/v09/tutor/hint", map[string]any{
			"question_id": "q1", "student_answer": "A", "hint_level": level})
		if code != 200 {
			t.Fatalf("mức %d: code=%d raw=%s", level, code, raw)
		}
		if out["source"] != "offline" || out["reveals_answer"] != false {
			t.Errorf("mức %d: source/reveals sai: %v", level, out)
		}
		if _, leaked := out["answer"]; leaked {
			t.Errorf("mức %d lộ trường answer: %s", level, raw)
		}
		if _, leaked := out["explanation"]; leaked {
			t.Errorf("mức %d lộ trường explanation: %s", level, raw)
		}
		if out["correct"] != false || out["why_wrong"] == "" || out["hint"] == "" {
			t.Errorf("mức %d thiếu correct/why_wrong/hint: %v", level, out)
		}
		if out["next_hint_level"] != float64(level+1) {
			t.Errorf("mức %d: next_hint_level=%v", level, out["next_hint_level"])
		}
	}
	// Mức 2 có theory/formulas, mức 1 không.
	_, l1, _ := v09AIDo(t, a, "POST", "/api/v09/tutor/hint", map[string]any{
		"question_id": "q1", "hint_level": 1})
	if _, ok := l1["theory"]; ok {
		t.Errorf("mức 1 không nên kèm theory: %v", l1)
	}
	_, l2, _ := v09AIDo(t, a, "POST", "/api/v09/tutor/hint", map[string]any{
		"question_id": "q1", "hint_level": 2})
	if l2["theory"] == "" || l2["formulas"] == nil {
		t.Errorf("mức 2 thiếu theory/formulas: %v", l2)
	}
	// Mức 3 lộ đáp án + lời giải.
	code, l3, raw := v09AIDo(t, a, "POST", "/api/v09/tutor/hint", map[string]any{
		"question_id": "q1", "student_answer": "D", "hint_level": 3})
	if code != 200 || l3["reveals_answer"] != true || l3["correct"] != true {
		t.Fatalf("mức 3 sai: code=%d raw=%s", code, raw)
	}
	if ans, _ := l3["answer"].(string); !strings.HasPrefix(ans, "D") {
		t.Errorf("mức 3 answer=%q, muốn bắt đầu bằng D", ans)
	}
	if l3["explanation"] == "" || l3["next_hint_level"] != float64(0) {
		t.Errorf("mức 3 thiếu explanation/next=0: %v", l3)
	}
	// Validation.
	if code, _, _ := v09AIDo(t, a, "POST", "/api/v09/tutor/hint", map[string]any{
		"question_id": "q1", "hint_level": 4}); code != 400 {
		t.Errorf("hint_level=4 phải 400, được %d", code)
	}
	if code, _, _ := v09AIDo(t, a, "POST", "/api/v09/tutor/hint", map[string]any{
		"question_id": "khong-co", "hint_level": 1}); code != 404 {
		t.Errorf("question_id lạ phải 404, được %d", code)
	}
}

func TestV09AITutorAIAndLeakGuard(t *testing.T) {
	a := newV09AITestApp(t)
	v09AISetKey(t, a)
	orig := v09AITextCall
	t.Cleanup(func() { v09AITextCall = orig })

	// AI lỗi -> offline-fallback kèm lý do.
	v09AITextCall = func(c aiClient, prompt string) (string, error) {
		return "", errors.New("mất mạng giả lập")
	}
	_, out, _ := v09AIDo(t, a, "POST", "/api/v09/tutor/hint", map[string]any{
		"question_id": "q1", "student_answer": "A", "hint_level": 1})
	if out["source"] != "offline-fallback" || !strings.Contains(out["fallback_reason"].(string), "mất mạng") {
		t.Errorf("AI lỗi phải fallback: %v", out)
	}
	// AI lộ đáp án ở mức 1 -> bỏ, dùng offline.
	v09AITextCall = func(c aiClient, prompt string) (string, error) {
		return `{"hint":"Đáp án đúng là D nhé em.","steps":["Chọn D"],"why_wrong":"Em chọn sai."}`, nil
	}
	_, out, raw := v09AIDo(t, a, "POST", "/api/v09/tutor/hint", map[string]any{
		"question_id": "q1", "student_answer": "A", "hint_level": 1})
	if out["source"] != "offline-fallback" || strings.Contains(raw, "Đáp án đúng là D") {
		t.Errorf("lộ đáp án phải bị chặn: %s", raw)
	}
	// AI gợi ý sạch -> source=ai, vẫn không có answer ở mức 2.
	v09AITextCall = func(c aiClient, prompt string) (string, error) {
		if !strings.Contains(prompt, "TUYỆT ĐỐI KHÔNG nêu đáp án") {
			t.Errorf("prompt mức<3 thiếu quy tắc không lộ đáp án")
		}
		return `{"hint":"Nhớ lại định nghĩa căn bậc hai số học.","steps":["Xét dấu số trong căn","Áp công thức trị tuyệt đối"],"why_wrong":"Em quên trị tuyệt đối."}`, nil
	}
	_, out, _ = v09AIDo(t, a, "POST", "/api/v09/tutor/hint", map[string]any{
		"question_id": "q1", "student_answer": "A", "hint_level": 2})
	if out["source"] != "ai" || out["hint"] == "" {
		t.Errorf("AI sạch phải dùng source=ai: %v", out)
	}
	if _, leaked := out["answer"]; leaked {
		t.Errorf("mức 2 (AI) lộ answer: %v", out)
	}
}

func TestV09AITutorSimilar(t *testing.T) {
	a := newV09AITestApp(t)
	code, out, raw := v09AIDo(t, a, "GET", "/api/v09/tutor/similar?question_id=q1&count=5", nil)
	if code != 200 {
		t.Fatalf("code=%d raw=%s", code, raw)
	}
	items, _ := out["items"].([]any)
	if len(items) != 3 {
		t.Fatalf("muốn 3 bài tương tự, được %d: %s", len(items), raw)
	}
	first, _ := items[0].(map[string]any)
	if first["id"] != "q2" || first["same_topic"] != true || first["same_type"] != true || first["same_level"] != true {
		t.Errorf("bài đầu phải là q2 cùng chuyên đề/dạng/mức: %v", first)
	}
	for _, it := range items {
		m, _ := it.(map[string]any)
		if m["id"] == "q1" {
			t.Errorf("bài tương tự không được chứa chính câu gốc")
		}
		if _, leaked := m["answer"]; leaked {
			t.Errorf("bài tương tự lộ answer: %v", m)
		}
		if _, leaked := m["explanation"]; leaked {
			t.Errorf("bài tương tự lộ explanation: %v", m)
		}
	}
	if code, _, _ := v09AIDo(t, a, "GET", "/api/v09/tutor/similar?question_id=la", nil); code != 404 {
		t.Errorf("question_id lạ phải 404, được %d", code)
	}
}

var v09AITestPNG = append([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1A, '\n'}, []byte("noi-dung-anh-gia")...)
var v09AITestJPEG = append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, []byte("jpeg-gia")...)
var v09AITestWebP = append([]byte("RIFF\x10\x00\x00\x00WEBP"), []byte("webp-gia")...)

func TestV09AIHandwritingValidation(t *testing.T) {
	a := newV09AITestApp(t)
	b64 := func(b []byte) string { return base64.StdEncoding.EncodeToString(b) }
	// Magic bytes nhận diện đúng 3 định dạng, từ chối file không phải ảnh.
	for name, img := range map[string][]byte{"png": v09AITestPNG, "jpeg": v09AITestJPEG, "webp": v09AITestWebP} {
		if mime := v09AIDetectImageMime(img); !strings.HasSuffix(mime, name) && !(name == "jpeg" && mime == "image/jpeg") {
			t.Errorf("%s: mime=%q", name, mime)
		}
	}
	if mime := v09AIDetectImageMime([]byte("khong phai anh")); mime != "" {
		t.Errorf("file lạ phải mime rỗng, được %q", mime)
	}
	// Không phải ảnh -> 400.
	if code, _, raw := v09AIDo(t, a, "POST", "/api/v09/handwriting/grade", map[string]any{
		"subject": "toan", "prompt": "Giải phương trình", "image_base64": b64([]byte("chu khong phai anh"))}); code != 400 {
		t.Errorf("ảnh giả phải 400, được %d: %s", code, raw)
	}
	// Mime khai báo không khớp magic bytes -> 400.
	if code, _, _ := v09AIDo(t, a, "POST", "/api/v09/handwriting/grade", map[string]any{
		"subject": "toan", "prompt": "Giải phương trình",
		"image_base64": b64(v09AITestPNG), "mime_type": "image/jpeg"}); code != 400 {
		t.Errorf("mime lệch phải 400, được %d", code)
	}
	// Ảnh quá lớn -> 400.
	big := append(append([]byte{}, v09AITestJPEG...), make([]byte, v09AIMaxImageBytes)...)
	if code, _, _ := v09AIDo(t, a, "POST", "/api/v09/handwriting/grade", map[string]any{
		"subject": "toan", "prompt": "Giải phương trình", "image_base64": b64(big)}); code != 400 {
		t.Errorf("ảnh quá lớn phải 400, được %d", code)
	}
	// Môn không hỗ trợ / thiếu đề -> 400.
	if code, _, _ := v09AIDo(t, a, "POST", "/api/v09/handwriting/grade", map[string]any{
		"subject": "anh", "prompt": "Write", "image_base64": b64(v09AITestPNG)}); code != 400 {
		t.Errorf("subject=anh phải 400, được %d", code)
	}
	if code, _, _ := v09AIDo(t, a, "POST", "/api/v09/handwriting/grade", map[string]any{
		"subject": "van", "image_base64": b64(v09AITestPNG)}); code != 400 {
		t.Errorf("thiếu prompt phải 400, được %d", code)
	}
	// Data URL + không key -> offline rubric tự chấm, score null, không lưu ảnh.
	code, out, raw := v09AIDo(t, a, "POST", "/api/v09/handwriting/grade", map[string]any{
		"subject": "van", "prompt": "Nghị luận về tình bạn",
		"image_base64": "data:image/png;base64," + b64(v09AITestPNG)})
	if code != 200 || out["source"] != "offline" {
		t.Fatalf("offline chấm ảnh sai: code=%d raw=%s", code, raw)
	}
	if out["score"] != nil {
		t.Errorf("offline score phải null: %v", out["score"])
	}
	if rubric, _ := out["rubric"].([]any); len(rubric) != len(essayCriteria) {
		t.Errorf("rubric Văn phải %d tiêu chí: %v", len(essayCriteria), out["rubric"])
	}
	if tips, _ := out["photo_tips"].([]any); len(tips) == 0 {
		t.Errorf("thiếu photo_tips")
	}
	if cl, _ := out["presentation_checklist"].([]any); len(cl) == 0 {
		t.Errorf("thiếu presentation_checklist")
	}
	img, _ := out["image"].(map[string]any)
	if img["stored"] != false || img["mime_type"] != "image/png" {
		t.Errorf("image meta sai: %v", img)
	}
	if strings.Contains(raw, b64(v09AITestPNG)) {
		t.Errorf("phản hồi không được chứa dữ liệu ảnh")
	}
	// Không file nào được ghi xuống dataDir vì chấm ảnh.
	entries, _ := os.ReadDir(a.dataDir)
	if len(entries) != 0 {
		t.Errorf("chấm ảnh không được lưu file, dataDir có: %v", entries)
	}
}

func TestV09AIHandwritingProxyAndVision(t *testing.T) {
	b64 := base64.StdEncoding.EncodeToString(v09AITestJPEG)
	orig := v09AIVisionCall
	t.Cleanup(func() { v09AIVisionCall = orig })
	visionCalled := false
	v09AIVisionCall = func(c aiClient, prompt, mime string, image []byte) (string, error) {
		visionCalled = true
		if mime != "image/jpeg" || len(image) != len(v09AITestJPEG) {
			t.Errorf("vision nhận sai mime/size: %s %d", mime, len(image))
		}
		return `{"score":12,"comment":"Bài làm khá tốt.","strengths":["Hướng giải đúng"],
			"improvements":["Trình bày gọn hơn"],
			"step_errors":[{"step":"Dòng 2","error":"Sai dấu","suggestion":"Đổi dấu khi chuyển vế"}],
			"rubric":[{"name":"Đọc đề & hướng giải","score":9,"checklist":["Đúng hướng"]}]}`, nil
	}
	// Proxy text-only: báo rõ fallback, không gọi vision.
	a := newV09AITestApp(t)
	enc, _ := encryptSecret("ma-lop-gia")
	a.store.AIMode, a.store.ProxyURL, a.store.ProxyCodeEnc = "proxy", "http://127.0.0.1:9", enc
	code, out, raw := v09AIDo(t, a, "POST", "/api/v09/handwriting/grade", map[string]any{
		"subject": "toan", "prompt": "Giải phương trình x+1=2", "image_base64": b64})
	if code != 200 || out["source"] != "offline-fallback" {
		t.Fatalf("proxy phải fallback: code=%d raw=%s", code, raw)
	}
	if !strings.Contains(out["fallback_reason"].(string), "chỉ hỗ trợ văn bản") {
		t.Errorf("fallback_reason phải nói rõ proxy text-only: %v", out["fallback_reason"])
	}
	if visionCalled {
		t.Errorf("proxy không được gọi vision")
	}
	// Key riêng: gọi vision, điểm kẹp theo max_score, lỗi từng bước có cấu trúc.
	b := newV09AITestApp(t)
	v09AISetKey(t, b)
	code, out, raw = v09AIDo(t, b, "POST", "/api/v09/handwriting/grade", map[string]any{
		"subject": "toan", "prompt": "Giải phương trình x+1=2", "image_base64": b64, "max_score": 10})
	if code != 200 || out["source"] != "gemini-vision" {
		t.Fatalf("vision sai: code=%d raw=%s", code, raw)
	}
	if !visionCalled {
		t.Errorf("key riêng phải gọi vision")
	}
	if out["score"] != float64(10) {
		t.Errorf("score 12 phải kẹp còn 10: %v", out["score"])
	}
	if se, _ := out["step_errors"].([]any); len(se) != 1 {
		t.Errorf("step_errors phải 1 mục: %v", out["step_errors"])
	}
	if !strings.Contains(out["note"].(string), "tham khảo") {
		t.Errorf("note phải ghi AI tham khảo: %v", out["note"])
	}
	// Vision lỗi -> offline-fallback.
	v09AIVisionCall = func(c aiClient, prompt, mime string, image []byte) (string, error) {
		return "", errors.New("Gemini 429 giả lập")
	}
	_, out, _ = v09AIDo(t, b, "POST", "/api/v09/handwriting/grade", map[string]any{
		"subject": "toan", "prompt": "Giải phương trình", "image_base64": b64})
	if out["source"] != "offline-fallback" || out["score"] != nil {
		t.Errorf("vision lỗi phải fallback offline: %v", out)
	}
}

func TestV09AIGeminiVisionRequestShape(t *testing.T) {
	var gotBody map[string]any
	var gotKey string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotKey = r.Header.Get("x-goog-api-key")
		json.NewDecoder(r.Body).Decode(&gotBody)
		io.WriteString(w, `{"candidates":[{"content":{"parts":[{"text":"{\"score\":8}"}]}}]}`)
	}))
	defer srv.Close()
	orig := geminiBaseURL
	geminiBaseURL = srv.URL
	t.Cleanup(func() { geminiBaseURL = orig })

	text, err := v09AIGeminiVision("key-gia-lap", "", "chấm bài", "image/png", v09AITestPNG)
	if err != nil || text != `{"score":8}` {
		t.Fatalf("vision parse sai: text=%q err=%v", text, err)
	}
	if gotKey != "key-gia-lap" {
		t.Errorf("thiếu header x-goog-api-key")
	}
	raw, _ := json.Marshal(gotBody)
	if !strings.Contains(string(raw), `"inline_data"`) ||
		!strings.Contains(string(raw), `"mime_type":"image/png"`) ||
		!strings.Contains(string(raw), base64.StdEncoding.EncodeToString(v09AITestPNG)) {
		t.Errorf("body vision thiếu inline_data ảnh: %s", raw)
	}
	if _, err := v09AIGeminiVision("", "", "p", "image/png", v09AITestPNG); err == nil {
		t.Errorf("không key phải lỗi")
	}
}

func TestV09AIListeningSpeeds(t *testing.T) {
	a := newV09AITestApp(t)
	code, out, raw := v09AIDo(t, a, "GET", "/api/v09/listening", nil)
	if code != 200 {
		t.Fatalf("code=%d raw=%s", code, raw)
	}
	speeds, _ := out["speeds"].([]any)
	if len(speeds) != 4 || speeds[0] != 0.6 || speeds[1] != 0.8 || speeds[2] != 1.0 || speeds[3] != 1.25 {
		t.Errorf("speeds sai: %v", speeds)
	}
	items, _ := out["items"].([]any)
	if len(items) != 2 {
		t.Fatalf("muốn 2 bài nghe: %s", raw)
	}
	if strings.Contains(raw, "walk there every morning") {
		t.Errorf("danh sách bài nghe không được lộ text trước khi chấm")
	}
	// Lọc theo level + lấy text với tốc độ hợp lệ/không hợp lệ.
	_, out, _ = v09AIDo(t, a, "GET", "/api/v09/listening?level=C%C6%A1%20b%E1%BA%A3n", nil)
	if items, _ := out["items"].([]any); len(items) != 1 {
		t.Errorf("lọc level sai: %v", out["items"])
	}
	code, out, _ = v09AIDo(t, a, "GET", "/api/v09/listening/text?id=lis-01&speed=0.8", nil)
	if code != 200 || out["speed"] != 0.8 || !strings.Contains(out["text"].(string), "walk") {
		t.Errorf("listening/text sai: code=%d out=%v", code, out)
	}
	if code, _, _ := v09AIDo(t, a, "GET", "/api/v09/listening/text?id=lis-01&speed=2", nil); code != 400 {
		t.Errorf("speed=2 phải 400, được %d", code)
	}
	if code, _, _ := v09AIDo(t, a, "GET", "/api/v09/listening/text?id=la", nil); code != 404 {
		t.Errorf("id lạ phải 404, được %d", code)
	}
}

func TestV09AISpeakingWordDetail(t *testing.T) {
	a := newV09AITestApp(t)
	code, out, raw := v09AIDo(t, a, "POST", "/api/v09/speaking/score", map[string]any{
		"target": "I think English is very important",
		"heard":  "I sink English is very important"})
	if code != 200 {
		t.Fatalf("code=%d raw=%s", code, raw)
	}
	res, _ := out["result"].(map[string]any)
	detail, _ := res["words_detail"].([]any)
	if len(detail) != 6 {
		t.Fatalf("words_detail phải 6 từ: %s", raw)
	}
	think, _ := detail[1].(map[string]any)
	if think["word"] != "think" || think["correct"] != false || think["heard_as"] != "sink" {
		t.Errorf("từ think sai chi tiết: %v", think)
	}
	if score, _ := think["score"].(float64); score <= 0 || score >= 100 {
		t.Errorf("điểm từ sai nhưng gần phải 0<score<100: %v", score)
	}
	sounds, _ := res["practice_sounds"].([]any)
	foundTH := false
	for _, s := range sounds {
		if m, _ := s.(map[string]any); m["pattern"] == "th" {
			foundTH = true
		}
	}
	if !foundTH {
		t.Errorf("practice_sounds phải có mẫu th: %v", sounds)
	}
	// Đọc đúng hết -> 100%, không âm cần luyện.
	_, out, _ = v09AIDo(t, a, "POST", "/api/v09/speaking/score", map[string]any{
		"item_id": "spk-01", "transcript": "My school is not far from my house so I usually walk there with my friends"})
	res, _ = out["result"].(map[string]any)
	if res["percent"] != float64(100) {
		t.Errorf("đọc đúng phải 100%%: %v", res["percent"])
	}
	if sounds, _ := res["practice_sounds"].([]any); len(sounds) != 0 {
		t.Errorf("đúng hết không nên có practice_sounds: %v", sounds)
	}
	if code, _, _ := v09AIDo(t, a, "POST", "/api/v09/speaking/score", map[string]any{
		"target": "Hello"}); code != 400 {
		t.Errorf("thiếu transcript phải 400, được %d", code)
	}
}

func TestV09AIConversationOfflineHistory(t *testing.T) {
	a := newV09AITestApp(t)
	code, out, raw := v09AIDo(t, a, "GET", "/api/v09/conversation/topics", nil)
	if code != 200 {
		t.Fatalf("code=%d raw=%s", code, raw)
	}
	if topics, _ := out["topics"].([]any); len(topics) != len(v09AIConversationTopics) {
		t.Errorf("topics thiếu: %v", out["topics"])
	}
	// Lượt mở đầu (chưa nói gì) -> câu hỏi 1 + gợi ý trả lời.
	code, out, raw = v09AIDo(t, a, "POST", "/api/v09/conversation/turn", map[string]any{
		"student_id": "hs1", "topic_id": "school", "message": ""})
	if code != 200 || out["source"] != "offline" || out["history_saved"] != true {
		t.Fatalf("mở đầu hội thoại sai: code=%d raw=%s", code, raw)
	}
	topic, _ := v09AIConversationTopicByID("school")
	if out["reply"] != topic.Steps[0].Question {
		t.Errorf("câu mở đầu sai: %v", out["reply"])
	}
	if sug, _ := out["suggested_answers"].([]any); len(sug) == 0 {
		t.Errorf("thiếu suggested_answers")
	}
	// Trả lời -> câu hỏi 2 + feedback.
	_, out, _ = v09AIDo(t, a, "POST", "/api/v09/conversation/turn", map[string]any{
		"student_id": "hs1", "topic_id": "school",
		"message": "My favourite subject is English because it helps me talk to people."})
	if out["reply"] != topic.Steps[1].Question || out["feedback"] == "" {
		t.Errorf("lượt 2 sai: %v", out)
	}
	// Lịch sử lưu file riêng v09-ai.json, chỉ chữ.
	rawFile, err := os.ReadFile(filepath.Join(a.dataDir, "v09-ai.json"))
	if err != nil {
		t.Fatalf("chưa có v09-ai.json: %v", err)
	}
	if strings.Contains(string(rawFile), "image") || strings.Contains(string(rawFile), "api_key") {
		t.Errorf("v09-ai.json không được chứa ảnh/secret: %s", rawFile)
	}
	_, out, _ = v09AIDo(t, a, "GET", "/api/v09/conversation/history?student_id=hs1&topic_id=school", nil)
	sessions, _ := out["sessions"].([]any)
	if len(sessions) != 1 {
		t.Fatalf("muốn 1 phiên lịch sử: %v", out)
	}
	if turns, _ := sessions[0].(map[string]any)["turns"].([]any); len(turns) != 3 {
		t.Errorf("phiên phải 3 lượt (ai, student, ai): %v", turns)
	}
	// Chủ đề lạ -> 400; xoá lịch sử -> hết phiên.
	if code, _, _ := v09AIDo(t, a, "POST", "/api/v09/conversation/turn", map[string]any{
		"topic_id": "khong-co", "message": "hi"}); code != 400 {
		t.Errorf("topic lạ phải 400, được %d", code)
	}
	_, out, _ = v09AIDo(t, a, "POST", "/api/v09/conversation/clear", map[string]any{
		"student_id": "hs1", "topic_id": "school"})
	if out["removed"] != float64(1) {
		t.Errorf("clear phải removed=1: %v", out)
	}
	_, out, _ = v09AIDo(t, a, "GET", "/api/v09/conversation/history?student_id=hs1", nil)
	if sessions, _ := out["sessions"].([]any); len(sessions) != 0 {
		t.Errorf("sau clear không còn phiên: %v", sessions)
	}
}

func TestV09AIConversationAIAndFallback(t *testing.T) {
	a := newV09AITestApp(t)
	v09AISetKey(t, a)
	orig := v09AITextCall
	t.Cleanup(func() { v09AITextCall = orig })
	v09AITextCall = func(c aiClient, prompt string) (string, error) {
		return `{"reply":"Nice! How do you go to school?","reply_vi":"Em đến trường bằng gì?",
			"feedback":"Câu tốt.","suggested_answers":["I walk to school."],"hint_vi":"Nói phương tiện đi học"}`, nil
	}
	_, out, _ := v09AIDo(t, a, "POST", "/api/v09/conversation/turn", map[string]any{
		"student_id": "hs2", "topic_id": "school", "message": "I like English."})
	if out["source"] != "ai" || !strings.Contains(out["reply"].(string), "How do you go") {
		t.Errorf("hội thoại AI sai: %v", out)
	}
	v09AITextCall = func(c aiClient, prompt string) (string, error) {
		return "", errors.New("proxy sập giả lập")
	}
	_, out, _ = v09AIDo(t, a, "POST", "/api/v09/conversation/turn", map[string]any{
		"student_id": "hs3", "topic_id": "family", "message": ""})
	if out["source"] != "offline-fallback" || out["reply"] == "" {
		t.Errorf("AI lỗi phải fallback kịch bản: %v", out)
	}
	// Status phản ánh vision chỉ khi key riêng.
	_, out, _ = v09AIDo(t, a, "GET", "/api/v09/status", nil)
	if out["ai_ready"] != true || out["vision_ready"] != true || out["proxy_text_only"] != false {
		t.Errorf("status sai với key riêng: %v", out)
	}
}

package main

// Trợ lý AI: giải thích offline từ explanation + lý thuyết chuyên đề;
// Gemini tuỳ chọn (người dùng tự nhập API key, lưu mã hoá AES-256-GCM
// bằng khóa suy ra từ mã máy, không hiện lại, không ghi log) để sinh
// câu hỏi mới — xem trước, duyệt rồi mới lưu vào ngân hàng cá nhân.

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// v0.6.1: model mặc định gemini-3.8-flash theo yêu cầu của Phùng
// (2026-12-27). App KHÔNG nhúng sẵn API key nào — người dùng tự nhập
// key của mình trong app, lưu mã hoá local như trước.
const defaultGeminiModel = "gemini-3.8-flash"

// geminiModelSuggestions: danh sách model gợi ý trong giao diện,
// mặc định đứng đầu; người dùng vẫn gõ tay model khác được.
var geminiModelSuggestions = []string{
	"gemini-3.8-flash",
	"gemini-3-flash-preview",
	"gemini-2.5-flash",
	"gemini-2.5-flash-lite",
	"gemini-2.0-flash",
}

// geminiGenerationConfig: model Gemini 3.x bỏ qua/không khuyến nghị
// tham số sampling (temperature...) — gửi kèm có thể bị từ chối hoặc
// làm giảm chất lượng, nên chỉ giữ responseMimeType cho 3.x trở lên.
func geminiGenerationConfig(model string, temperature float64) map[string]any {
	cfg := map[string]any{"responseMimeType": "application/json"}
	if !strings.HasPrefix(model, "gemini-3") {
		cfg["temperature"] = temperature
	}
	return cfg
}

// geminiBaseURL đổi được khi kiểm thử.
var geminiBaseURL = "https://generativelanguage.googleapis.com"

func geminiEncKey() []byte {
	sum := sha256.Sum256([]byte("quangdev-on-thi-10-gemini|" + machineID()))
	return sum[:]
}

func encryptSecret(plain string) (string, error) {
	block, err := aes.NewCipher(geminiEncKey())
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	ct := gcm.Seal(nil, nonce, []byte(plain), nil)
	return base64.StdEncoding.EncodeToString(append(nonce, ct...)), nil
}

func decryptSecret(enc string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(enc)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(geminiEncKey())
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(raw) < gcm.NonceSize() {
		return "", errors.New("dữ liệu mã hoá hỏng")
	}
	pt, err := gcm.Open(nil, raw[:gcm.NonceSize()], raw[gcm.NonceSize():], nil)
	if err != nil {
		return "", errors.New("không giải mã được API key (khác máy?) — nhập lại key")
	}
	return string(pt), nil
}

// offlineExplain: lời giải thích không cần mạng.
func (a *App) offlineExplain(q Question) map[string]any {
	out := map[string]any{
		"question_id": q.ID, "question": q.Question, "answer": q.Answer,
		"explanation": q.Explanation, "source": "offline",
	}
	if t, ok := a.topicByID(q.Topic); ok {
		out["topic_name"] = t.Name
		out["theory"] = t.Theory
		out["formulas"] = t.Formulas
		out["errors"] = t.Errors
		out["tips"] = t.Tips
	}
	if strings.TrimSpace(q.Explanation) == "" {
		out["explanation"] = "Câu này chưa có lời giải chi tiết. Hãy xem lại lý thuyết và công thức của chuyên đề bên dưới, rồi thử làm lại."
	}
	return out
}

// geminiCallText gọi Gemini một lượt prompt, trả văn bản thuần.
// Lỗi key/mạng/hạn mức báo rõ tiếng Việt, không lộ key. Dùng chung cho
// sinh câu hỏi (v0.1) và chấm bài văn (v0.6).
func geminiCallText(apiKey, model, prompt string, temperature float64) (string, error) {
	if strings.TrimSpace(apiKey) == "" {
		return "", errors.New("chưa nhập API key Gemini (mục Trợ lý AI → nhập key của bạn)")
	}
	if model == "" {
		model = defaultGeminiModel
	}
	body, _ := json.Marshal(map[string]any{
		"contents":         []any{map[string]any{"parts": []any{map[string]any{"text": prompt}}}},
		"generationConfig": geminiGenerationConfig(model, temperature),
	})
	url := geminiBaseURL + "/v1beta/models/" + model + ":generateContent"
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", apiKey)
	client := &http.Client{Timeout: 90 * time.Second}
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
				Status  string `json:"status"`
			} `json:"error"`
		}
		json.Unmarshal(raw, &e)
		msg := e.Error.Message
		if msg == "" {
			msg = resp.Status
		}
		switch resp.StatusCode {
		case 400, 401, 403:
			return "", fmt.Errorf("Gemini từ chối (API key sai/hết quyền hoặc model %q không dùng được): %s", model, msg)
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
		return "", errors.New("Gemini trả về nội dung trống, thử lại sau")
	}
	return text, nil
}

// geminiGenerate gọi Gemini sinh câu hỏi theo chuyên đề/mức độ.
// Trả về danh sách câu CHƯA lưu (xem trước). Lỗi báo rõ, không lộ key.
func geminiGenerate(apiKey, model string, topic Topic, level string, count int) ([]Question, error) {
	return generateWithAI(aiClient{Mode: "own", APIKey: apiKey, Model: model}, topic, level, count)
}

func generateWithAI(c aiClient, topic Topic, level string, count int) ([]Question, error) {
	if count <= 0 || count > 20 {
		count = 5
	}
	prompt := fmt.Sprintf(`Bạn là giáo viên ôn thi vào lớp 10 tại Việt Nam. Hãy tạo %d câu hỏi trắc nghiệm 4 lựa chọn môn %s, chuyên đề "%s", mức độ %s, bám chương trình lớp 9.
Chỉ trả về JSON thuần (không markdown), dạng mảng, mỗi phần tử: {"question":"...","options":["A. ...","B. ...","C. ...","D. ..."],"answer":"A","explanation":"lời giải ngắn gọn tiếng Việt"}.
answer là một chữ cái A/B/C/D. Không trùng câu, đáp án đúng phân bố đều.`,
		count, subjectNames[topic.Subject], topic.Name, levelNames[level])
	text, err := c.call("generate", prompt, 0.7)
	if err != nil {
		return nil, err
	}
	text = strings.TrimSpace(strings.Trim(strings.TrimSpace(text), "`"))
	text = strings.TrimPrefix(text, "json")
	var gen []struct {
		Question    string   `json:"question"`
		Options     []string `json:"options"`
		Answer      string   `json:"answer"`
		Explanation string   `json:"explanation"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(text)), &gen); err != nil {
		return nil, errors.New("Gemini trả về không đúng định dạng câu hỏi, thử sinh lại")
	}
	var qs []Question
	for _, g := range gen {
		ans := strings.ToUpper(strings.TrimSpace(g.Answer))
		if g.Question == "" || len(g.Options) != 4 || len(ans) != 1 || ans[0] < 'A' || ans[0] > 'D' {
			continue
		}
		qs = append(qs, Question{
			ID: randID("ai-"), Subject: topic.Subject, Topic: topic.ID,
			Level: level, Type: "trac-nghiem", Question: g.Question,
			Options: g.Options, Answer: ans, Explanation: g.Explanation,
			Personal: true,
		})
	}
	if len(qs) == 0 {
		return nil, errors.New("Gemini không sinh được câu hợp lệ nào, thử lại với số câu ít hơn")
	}
	return qs, nil
}

// ---- v0.7: hai chế độ AI — key riêng hoặc máy chủ QuangDev (proxy) ----

// aiClient là cấu hình gọi AI đã giải mã trong bộ nhớ (không lưu rõ).
type aiClient struct {
	Mode      string // "own" (key riêng) | "proxy" (máy chủ QuangDev)
	APIKey    string
	Model     string
	ProxyURL  string
	ProxyCode string
	DeviceID  string
}

func (c aiClient) ready() bool {
	if c.Mode == "proxy" {
		return strings.TrimSpace(c.ProxyURL) != "" && strings.TrimSpace(c.ProxyCode) != ""
	}
	return strings.TrimSpace(c.APIKey) != ""
}

func (c aiClient) notReadyMsg() string {
	if c.Mode == "proxy" {
		return "Chưa nhập địa chỉ máy chủ QuangDev + mã truy cập lớp ở mục Trợ lý AI"
	}
	return "Chưa nhập API key Gemini. Nhập key của bạn ở mục Trợ lý AI (key lưu mã hoá trên máy này, không hiện lại), hoặc chuyển sang chế độ máy chủ QuangDev nhập mã lớp."
}

// call gửi một prompt qua chế độ đã chọn, trả văn bản thuần.
func (c aiClient) call(kind, prompt string, temperature float64) (string, error) {
	if c.Mode == "proxy" {
		return proxyCall(c, kind, prompt)
	}
	return geminiCallText(c.APIKey, c.Model, prompt, temperature)
}

// proxyCall gọi máy chủ AI trung gian; học sinh chỉ dùng mã lớp,
// API key nằm trên máy chủ, không lộ về app.
func proxyCall(c aiClient, kind, prompt string) (string, error) {
	base := strings.TrimRight(strings.TrimSpace(c.ProxyURL), "/")
	if base == "" || strings.TrimSpace(c.ProxyCode) == "" {
		return "", errors.New(c.notReadyMsg())
	}
	body, _ := json.Marshal(map[string]any{
		"code": strings.TrimSpace(c.ProxyCode), "device_id": c.DeviceID,
		"kind": kind, "prompt": prompt,
	})
	req, err := http.NewRequest(http.MethodPost, base+"/api/ai", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("địa chỉ máy chủ AI không hợp lệ: %s", base)
	}
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 100 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("không kết nối được máy chủ AI %s (kiểm tra địa chỉ, mạng, máy chủ đã bật chưa)", base)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	var out struct {
		OK    bool   `json:"ok"`
		Text  string `json:"text"`
		Error string `json:"error"`
		Label string `json:"label"`
		Model string `json:"model"`
		Note  string `json:"note"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return "", fmt.Errorf("máy chủ AI trả về dữ liệu không đọc được (địa chỉ %s có đúng máy chủ QuangDev không?)", base)
	}
	if resp.StatusCode != http.StatusOK || out.Error != "" {
		msg := out.Error
		if msg == "" {
			msg = resp.Status
		}
		return "", errors.New(msg)
	}
	if kind == "ping" {
		return out.Note + " (" + out.Label + ", model " + out.Model + ")", nil
	}
	if strings.TrimSpace(out.Text) == "" {
		return "", errors.New("máy chủ AI trả về nội dung trống, thử lại sau")
	}
	return out.Text, nil
}

// aiClientOf dựng cấu hình AI từ store (giải mã key/mã lớp trong RAM).
func aiClientOf(s Store) aiClient {
	c := aiClient{Mode: s.AIMode, Model: geminiModelOf(s),
		ProxyURL: s.ProxyURL, DeviceID: machineID()}
	if c.Mode != "proxy" {
		c.Mode = "own"
	}
	if s.GeminiKeyEnc != "" {
		if k, err := decryptSecret(s.GeminiKeyEnc); err == nil {
			c.APIKey = k
		}
	}
	if s.ProxyCodeEnc != "" {
		if k, err := decryptSecret(s.ProxyCodeEnc); err == nil {
			c.ProxyCode = k
		}
	}
	return c
}

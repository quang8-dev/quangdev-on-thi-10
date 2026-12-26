// QuangDev AI Proxy — máy chủ AI trung gian cho QuangDev Ôn Thi 10.
//
// Phùng (chủ máy chủ) tự nhập Gemini API key trên trang quản trị của
// máy chủ này; key lưu mã hoá AES-256-GCM bằng khóa suy ra từ mật khẩu
// quản trị + muối ngẫu nhiên, không hiện lại, KHÔNG nằm trong mã nguồn
// hay gói phát hành. Học sinh/app gọi qua proxy bằng mã truy cập theo
// lớp/khách hàng + mã thiết bị, có giới hạn lượt/token theo ngày,
// thu hồi được. Nhật ký sử dụng chỉ ghi lượt/token, không lưu nội
// dung bài làm.
//
// Chạy:  QuangDevAIProxy.exe [-addr 127.0.0.1:8899] [-data thu-muc]
// Mặc định chỉ nghe localhost (an toàn khi chạy laptop ở nhà + Tailscale).
// Muốn mở LAN/VPS: -addr 0.0.0.0:8899 và đặt sau HTTPS (reverse proxy)
// khi có tên miền — xem README.md.
package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const version = "0.7.0"

// Mật khẩu quản trị mặc định theo quy ước QuangDev (bản DEV) — bắt buộc
// đổi ngay lần đầu đăng nhập quản trị, nhất là khi mở ra mạng.
const defaultAdminPassword = "QuangDev-Dev-2026"

const defaultModel = "gemini-3.8-flash"

var modelSuggestions = []string{
	"gemini-3.8-flash", "gemini-3-flash-preview",
	"gemini-2.5-flash", "gemini-2.5-flash-lite", "gemini-2.0-flash",
}

var geminiBaseURL = "https://generativelanguage.googleapis.com"

// ---------- Dữ liệu lưu bền (config.json cạnh chương trình) ----------

type AccessCode struct {
	ID          string   `json:"id"`
	Label       string   `json:"label"` // lớp/khách hàng
	CodeHash    string   `json:"code_hash"`
	CreatedAt   string   `json:"created_at"`
	ExpiresAt   string   `json:"expires_at,omitempty"` // rỗng = không hết hạn
	Revoked     bool     `json:"revoked"`
	DailyLimit  int      `json:"daily_limit"`       // lượt/ngày, 0 = mặc định máy chủ
	DailyTokens int      `json:"daily_tokens"`      // token ước tính/ngày, 0 = mặc định
	MaxDevices  int      `json:"max_devices"`       // 0 = mặc định
	Devices     []string `json:"devices,omitempty"` // hash mã thiết bị đã đăng ký
}

type UsageEntry struct {
	At        string `json:"at"`
	CodeID    string `json:"code_id"`
	Label     string `json:"label"`
	Device    string `json:"device"` // 8 ký tự đầu hash thiết bị
	Kind      string `json:"kind"`
	TokensEst int    `json:"tokens_est"`
	OK        bool   `json:"ok"`
	Note      string `json:"note,omitempty"`
}

type Config struct {
	AdminHash    string       `json:"admin_hash"`
	Salt         string       `json:"salt"`                     // base64, muối suy khóa mã hoá key
	GeminiKeyEnc string       `json:"gemini_key_enc,omitempty"` // AES-GCM, không hiện lại
	Model        string       `json:"model"`
	DailyLimit   int          `json:"daily_limit"`  // mặc định lượt/ngày/mã
	DailyTokens  int          `json:"daily_tokens"` // mặc định token/ngày/mã
	MaxDevices   int          `json:"max_devices"`  // mặc định thiết bị/mã
	PricePer1M   float64      `json:"price_per_1m"` // giá ước tính /1M token (tự nhập, 0 = chưa đặt)
	Codes        []AccessCode `json:"codes,omitempty"`
	Usage        []UsageEntry `json:"usage,omitempty"` // không chứa nội dung bài làm
}

type Server struct {
	mu       sync.Mutex
	dataDir  string
	cfg      Config
	sessions map[string]time.Time
	minute   map[string][]time.Time // chống lạm dụng: lượt/phút theo mã
	sem      chan struct{}          // giới hạn gọi Gemini đồng thời
}

func hashSecret(s string) string {
	sum := sha256.Sum256([]byte("quangdev-ai-proxy|" + s))
	return hex.EncodeToString(sum[:])
}

func randHex(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// Khóa mã hoá API key suy ra từ mật khẩu quản trị + muối. Đổi mật khẩu
// quản trị sẽ mã hoá lại key bằng khóa mới.
func encKey(password, saltB64 string) []byte {
	salt, _ := base64.StdEncoding.DecodeString(saltB64)
	h := sha256.New()
	h.Write([]byte("quangdev-ai-proxy-key|"))
	h.Write(salt)
	h.Write([]byte("|" + password))
	return h.Sum(nil)
}

func encryptWith(password, salt, plain string) (string, error) {
	block, err := aes.NewCipher(encKey(password, salt))
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	rand.Read(nonce)
	return base64.StdEncoding.EncodeToString(append(nonce, gcm.Seal(nil, nonce, []byte(plain), nil)...)), nil
}

func decryptWith(password, salt, enc string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(enc)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(encKey(password, salt))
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
		return "", errors.New("không giải mã được (sai mật khẩu quản trị?)")
	}
	return string(pt), nil
}

func (s *Server) cfgPath() string { return filepath.Join(s.dataDir, "config.json") }

func (s *Server) saveLocked() error {
	raw, _ := json.MarshalIndent(s.cfg, "", " ")
	tmp := s.cfgPath() + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.cfgPath())
}

func newServer(dataDir string) (*Server, error) {
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return nil, err
	}
	s := &Server{dataDir: dataDir, sessions: map[string]time.Time{},
		minute: map[string][]time.Time{}, sem: make(chan struct{}, 8)}
	raw, err := os.ReadFile(s.cfgPath())
	if err == nil {
		if err := json.Unmarshal(raw, &s.cfg); err != nil {
			return nil, fmt.Errorf("config.json hỏng: %w", err)
		}
	}
	if s.cfg.AdminHash == "" {
		salt := make([]byte, 16)
		rand.Read(salt)
		s.cfg = Config{
			AdminHash:  hashSecret(defaultAdminPassword),
			Salt:       base64.StdEncoding.EncodeToString(salt),
			Model:      defaultModel,
			DailyLimit: 200, DailyTokens: 500000, MaxDevices: 60,
		}
		if err := s.saveLocked(); err != nil {
			return nil, err
		}
	}
	if s.cfg.Model == "" {
		s.cfg.Model = defaultModel
	}
	return s, nil
}

// ---------- Tiện ích HTTP ----------

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]any{"error": msg})
}

func readJSON(r *http.Request, v any) {
	body, _ := io.ReadAll(io.LimitReader(r.Body, 2<<20))
	json.Unmarshal(body, v)
}

func (s *Server) requireAdmin(w http.ResponseWriter, r *http.Request) bool {
	tok := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	s.mu.Lock()
	exp, ok := s.sessions[tok]
	s.mu.Unlock()
	if !ok || time.Now().After(exp) {
		writeErr(w, 401, "Cần đăng nhập quản trị máy chủ AI")
		return false
	}
	return true
}

func today() string { return time.Now().Format("2006-01-02") }

// ---------- Gọi Gemini (key chỉ ở máy chủ) ----------

func geminiCall(apiKey, model, prompt string) (string, int, error) {
	cfg := map[string]any{"responseMimeType": "application/json"}
	if !strings.HasPrefix(model, "gemini-3") {
		cfg["temperature"] = 0.4
	}
	body, _ := json.Marshal(map[string]any{
		"contents":         []any{map[string]any{"parts": []any{map[string]any{"text": prompt}}}},
		"generationConfig": cfg,
	})
	url := geminiBaseURL + "/v1beta/models/" + model + ":generateContent"
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", apiKey)
	client := &http.Client{Timeout: 90 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", 0, fmt.Errorf("máy chủ AI không gọi được Gemini (kiểm tra mạng máy chủ)")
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
		msg := e.Error.Message
		if msg == "" {
			msg = resp.Status
		}
		if resp.StatusCode == 429 {
			return "", 0, fmt.Errorf("Gemini hết hạn mức tạm thời (429) — chờ một lúc rồi thử lại")
		}
		return "", 0, fmt.Errorf("Gemini từ chối (key trên máy chủ sai/hết quyền hoặc model %q không dùng được): %s", model, msg)
	}
	var out struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
		UsageMetadata struct {
			TotalTokenCount int `json:"totalTokenCount"`
		} `json:"usageMetadata"`
	}
	if err := json.Unmarshal(raw, &out); err != nil || len(out.Candidates) == 0 {
		return "", 0, errors.New("Gemini trả về dữ liệu không đọc được, thử lại sau")
	}
	text := ""
	for _, p := range out.Candidates[0].Content.Parts {
		text += p.Text
	}
	if strings.TrimSpace(text) == "" {
		return "", 0, errors.New("Gemini trả về nội dung trống, thử lại sau")
	}
	tokens := out.UsageMetadata.TotalTokenCount
	if tokens <= 0 {
		tokens = (len([]rune(prompt)) + len([]rune(text))) / 4
	}
	return text, tokens, nil
}

// ---------- API cho app học sinh ----------

type aiRequest struct {
	Code     string `json:"code"`
	DeviceID string `json:"device_id"`
	Kind     string `json:"kind"` // grade-essay | generate | explain | ping
	Prompt   string `json:"prompt"`
}

// checkAccessLocked kiểm tra mã truy cập + thiết bị + giới hạn ngày.
// Trả về mã truy cập và lỗi tiếng Việt (kèm mã HTTP).
func (s *Server) checkAccessLocked(in aiRequest) (*AccessCode, int, string) {
	if strings.TrimSpace(in.Code) == "" {
		return nil, 401, "Chưa nhập mã truy cập lớp (mục Trợ lý AI → máy chủ QuangDev)"
	}
	h := hashSecret(strings.TrimSpace(in.Code))
	var found *AccessCode
	for i := range s.cfg.Codes {
		if subtle.ConstantTimeCompare([]byte(s.cfg.Codes[i].CodeHash), []byte(h)) == 1 {
			found = &s.cfg.Codes[i]
			break
		}
	}
	if found == nil {
		return nil, 401, "Mã truy cập lớp không đúng — kiểm tra lại mã giáo viên cấp"
	}
	if found.Revoked {
		return nil, 403, "Mã truy cập lớp đã bị thu hồi — liên hệ giáo viên"
	}
	if found.ExpiresAt != "" && today() > found.ExpiresAt {
		return nil, 403, "Mã truy cập lớp đã hết hạn (" + found.ExpiresAt + ") — liên hệ giáo viên"
	}
	// Thiết bị: đăng ký hash mã thiết bị, giới hạn số thiết bị/mã.
	dev := strings.TrimSpace(in.DeviceID)
	if dev == "" {
		dev = "unknown"
	}
	devHash := hashSecret(dev)
	known := false
	for _, d := range found.Devices {
		if d == devHash {
			known = true
			break
		}
	}
	if !known {
		maxDev := found.MaxDevices
		if maxDev <= 0 {
			maxDev = s.cfg.MaxDevices
		}
		if maxDev > 0 && len(found.Devices) >= maxDev {
			return nil, 403, "Mã lớp đã đủ số thiết bị cho phép — liên hệ giáo viên để tăng giới hạn"
		}
		found.Devices = append(found.Devices, devHash)
		s.saveLocked()
	}
	// Chống lạm dụng: tối đa 20 lượt/phút/mã.
	now := time.Now()
	recent := s.minute[found.ID][:0]
	for _, t := range s.minute[found.ID] {
		if now.Sub(t) < time.Minute {
			recent = append(recent, t)
		}
	}
	if len(recent) >= 20 {
		s.minute[found.ID] = recent
		return nil, 429, "Gọi AI quá nhanh — chờ một phút rồi thử lại"
	}
	s.minute[found.ID] = append(recent, now)
	// Giới hạn lượt + token trong ngày (ping kiểm tra kết nối không tính).
	if in.Kind == "ping" {
		return found, 0, ""
	}
	limit := found.DailyLimit
	if limit <= 0 {
		limit = s.cfg.DailyLimit
	}
	tokenLimit := found.DailyTokens
	if tokenLimit <= 0 {
		tokenLimit = s.cfg.DailyTokens
	}
	used, usedTokens := 0, 0
	for _, u := range s.cfg.Usage {
		if u.CodeID == found.ID && strings.HasPrefix(u.At, today()) && u.OK {
			used++
			usedTokens += u.TokensEst
		}
	}
	if limit > 0 && used >= limit {
		return nil, 429, fmt.Sprintf("Mã lớp đã hết lượt AI hôm nay (%d/%d) — mai dùng tiếp hoặc liên hệ giáo viên", used, limit)
	}
	if tokenLimit > 0 && usedTokens >= tokenLimit {
		return nil, 429, "Mã lớp đã hết hạn mức token AI hôm nay — mai dùng tiếp hoặc liên hệ giáo viên"
	}
	return found, 0, ""
}

func (s *Server) logUsageLocked(code *AccessCode, deviceID, kind string, tokens int, ok bool, note string) {
	devHash := hashSecret(strings.TrimSpace(deviceID))
	s.cfg.Usage = append(s.cfg.Usage, UsageEntry{
		At: time.Now().Format("2006-01-02 15:04:05"), CodeID: code.ID,
		Label: code.Label, Device: devHash[:8], Kind: kind,
		TokensEst: tokens, OK: ok, Note: note,
	})
	// Giữ tối đa 20000 dòng nhật ký gần nhất.
	if len(s.cfg.Usage) > 20000 {
		s.cfg.Usage = s.cfg.Usage[len(s.cfg.Usage)-20000:]
	}
	s.saveLocked()
}

func (s *Server) handleAI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, 405, "Chỉ nhận POST")
		return
	}
	var in aiRequest
	readJSON(r, &in)
	if len([]rune(in.Prompt)) > 60000 {
		writeErr(w, 400, "Nội dung gửi AI quá dài")
		return
	}
	s.mu.Lock()
	code, httpCode, msg := s.checkAccessLocked(in)
	if code == nil {
		s.mu.Unlock()
		writeErr(w, httpCode, msg)
		return
	}
	if in.Kind == "ping" {
		model, label := s.cfg.Model, code.Label
		s.mu.Unlock()
		writeJSON(w, map[string]any{"ok": true, "label": label, "model": model,
			"note": "Kết nối máy chủ AI thành công, mã lớp hợp lệ"})
		return
	}
	enc, model := s.cfg.GeminiKeyEnc, s.cfg.Model
	s.mu.Unlock()
	if enc == "" {
		writeErr(w, 503, "Máy chủ AI chưa được chủ máy chủ nhập Gemini API key — liên hệ giáo viên")
		return
	}
	unlockedMu.Lock()
	apiKey := unlockedKey
	unlockedMu.Unlock()
	if apiKey == "" {
		writeErr(w, 503, "Máy chủ AI vừa khởi động lại — chủ máy chủ cần đăng nhập trang quản trị một lần để mở khoá key")
		return
	}
	select {
	case s.sem <- struct{}{}:
		defer func() { <-s.sem }()
	default:
		writeErr(w, 429, "Máy chủ AI đang bận — thử lại sau ít phút")
		return
	}
	text, tokens, err := geminiCall(apiKey, model, in.Prompt)
	s.mu.Lock()
	if err != nil {
		s.logUsageLocked(code, in.DeviceID, in.Kind, 0, false, "lỗi Gemini")
		s.mu.Unlock()
		writeErr(w, 502, err.Error())
		return
	}
	s.logUsageLocked(code, in.DeviceID, in.Kind, tokens, true, "")
	s.mu.Unlock()
	writeJSON(w, map[string]any{"ok": true, "text": text, "model": model, "tokens_est": tokens})
}

// adminPasswordLocked: mật khẩu quản trị hiện tại chỉ giữ trong bộ nhớ
// phiên quản trị gần nhất? Không — key mã hoá bằng mật khẩu quản trị,
// nên máy chủ cần mật khẩu để giải mã khi gọi Gemini. Để không lưu mật
// khẩu dạng rõ trên đĩa, máy chủ giữ bản giải mã key trong bộ nhớ sau
// khi quản trị đăng nhập/nhập key; khởi động lại thì quản trị đăng nhập
// một lần để mở khoá. Xem unlockedKey bên dưới.

// ---------- Mở khoá key trong bộ nhớ ----------

var (
	unlockedMu  sync.Mutex
	unlockedKey string // Gemini key đã giải mã, chỉ trong RAM
	adminPwMem  string // mật khẩu quản trị, chỉ trong RAM để mã hoá lại khi cần
)

func (s *Server) adminPasswordLocked() string {
	unlockedMu.Lock()
	defer unlockedMu.Unlock()
	return adminPwMem
}

func setUnlocked(password, apiKey string) {
	unlockedMu.Lock()
	adminPwMem, unlockedKey = password, apiKey
	unlockedMu.Unlock()
}

// ---------- API quản trị ----------

func (s *Server) handleAdminLogin(w http.ResponseWriter, r *http.Request) {
	var in struct{ Password string }
	readJSON(r, &in)
	s.mu.Lock()
	defer s.mu.Unlock()
	if subtle.ConstantTimeCompare([]byte(hashSecret(in.Password)), []byte(s.cfg.AdminHash)) != 1 {
		writeErr(w, 401, "Sai mật khẩu quản trị máy chủ AI")
		return
	}
	// Mở khoá key trong RAM bằng mật khẩu vừa đăng nhập.
	apiKey := ""
	if s.cfg.GeminiKeyEnc != "" {
		k, err := decryptWith(in.Password, s.cfg.Salt, s.cfg.GeminiKeyEnc)
		if err != nil {
			writeErr(w, 500, "Không giải mã được API key đã lưu — nhập lại key ở trang quản trị")
			return
		}
		apiKey = k
	}
	setUnlocked(in.Password, apiKey)
	tok := randHex(24)
	s.sessions[tok] = time.Now().Add(12 * time.Hour)
	writeJSON(w, map[string]any{"token": tok,
		"is_default_password": s.cfg.AdminHash == hashSecret(defaultAdminPassword),
		"key_set":             s.cfg.GeminiKeyEnc != "", "model": s.cfg.Model})
}

func (s *Server) handleAdminStatus(w http.ResponseWriter, r *http.Request) {
	if !s.requireAdmin(w, r) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	type codeInfo struct {
		ID          string `json:"id"`
		Label       string `json:"label"`
		CreatedAt   string `json:"created_at"`
		ExpiresAt   string `json:"expires_at"`
		Revoked     bool   `json:"revoked"`
		DailyLimit  int    `json:"daily_limit"`
		DailyTokens int    `json:"daily_tokens"`
		MaxDevices  int    `json:"max_devices"`
		Devices     int    `json:"devices"`
		UsedToday   int    `json:"used_today"`
		TokensToday int    `json:"tokens_today"`
		UsedTotal   int    `json:"used_total"`
	}
	codes := []codeInfo{}
	for _, c := range s.cfg.Codes {
		ci := codeInfo{ID: c.ID, Label: c.Label, CreatedAt: c.CreatedAt,
			ExpiresAt: c.ExpiresAt, Revoked: c.Revoked, DailyLimit: c.DailyLimit,
			DailyTokens: c.DailyTokens, MaxDevices: c.MaxDevices, Devices: len(c.Devices)}
		for _, u := range s.cfg.Usage {
			if u.CodeID == c.ID && u.OK {
				ci.UsedTotal++
				if strings.HasPrefix(u.At, today()) {
					ci.UsedToday++
					ci.TokensToday += u.TokensEst
				}
			}
		}
		codes = append(codes, ci)
	}
	todayReq, todayTok, totalTok := 0, 0, 0
	for _, u := range s.cfg.Usage {
		if u.OK {
			totalTok += u.TokensEst
			if strings.HasPrefix(u.At, today()) {
				todayReq++
				todayTok += u.TokensEst
			}
		}
	}
	recent := s.cfg.Usage
	if len(recent) > 100 {
		recent = recent[len(recent)-100:]
	}
	writeJSON(w, map[string]any{
		"version": version, "model": s.cfg.Model, "models": modelSuggestions,
		"key_set":             s.cfg.GeminiKeyEnc != "",
		"is_default_password": s.cfg.AdminHash == hashSecret(defaultAdminPassword),
		"daily_limit":         s.cfg.DailyLimit, "daily_tokens": s.cfg.DailyTokens,
		"max_devices": s.cfg.MaxDevices, "price_per_1m": s.cfg.PricePer1M,
		"codes": codes, "usage_recent": recent,
		"today_requests": todayReq, "today_tokens": todayTok, "total_tokens": totalTok,
		"today_cost_est": float64(todayTok) / 1e6 * s.cfg.PricePer1M,
		"total_cost_est": float64(totalTok) / 1e6 * s.cfg.PricePer1M,
	})
}

func (s *Server) handleAdminConfig(w http.ResponseWriter, r *http.Request) {
	if !s.requireAdmin(w, r) {
		return
	}
	var in struct {
		GeminiKey   string  `json:"gemini_key"` // rỗng = giữ nguyên; "DELETE" = xoá
		Model       string  `json:"model"`
		DailyLimit  int     `json:"daily_limit"`
		DailyTokens int     `json:"daily_tokens"`
		MaxDevices  int     `json:"max_devices"`
		PricePer1M  float64 `json:"price_per_1m"`
		NewPassword string  `json:"new_password"`
	}
	readJSON(r, &in)
	s.mu.Lock()
	defer s.mu.Unlock()
	pw := s.adminPasswordLocked()
	if in.NewPassword != "" {
		if len(in.NewPassword) < 8 {
			writeErr(w, 400, "Mật khẩu quản trị mới cần ít nhất 8 ký tự")
			return
		}
		// Mã hoá lại key bằng mật khẩu mới.
		if s.cfg.GeminiKeyEnc != "" {
			plain, err := decryptWith(pw, s.cfg.Salt, s.cfg.GeminiKeyEnc)
			if err != nil {
				writeErr(w, 500, "Không giải mã được key cũ để mã hoá lại — nhập lại key sau khi đổi mật khẩu")
				return
			}
			enc, err := encryptWith(in.NewPassword, s.cfg.Salt, plain)
			if err != nil {
				writeErr(w, 500, err.Error())
				return
			}
			s.cfg.GeminiKeyEnc = enc
			setUnlocked(in.NewPassword, plain)
		} else {
			setUnlocked(in.NewPassword, "")
		}
		s.cfg.AdminHash = hashSecret(in.NewPassword)
		pw = in.NewPassword
	}
	if in.GeminiKey == "DELETE" {
		s.cfg.GeminiKeyEnc = ""
		setUnlocked(pw, "")
	} else if strings.TrimSpace(in.GeminiKey) != "" {
		enc, err := encryptWith(pw, s.cfg.Salt, strings.TrimSpace(in.GeminiKey))
		if err != nil {
			writeErr(w, 500, "Không mã hoá được API key")
			return
		}
		s.cfg.GeminiKeyEnc = enc
		setUnlocked(pw, strings.TrimSpace(in.GeminiKey))
	}
	if in.Model != "" {
		s.cfg.Model = strings.TrimSpace(in.Model)
	}
	if in.DailyLimit > 0 {
		s.cfg.DailyLimit = in.DailyLimit
	}
	if in.DailyTokens > 0 {
		s.cfg.DailyTokens = in.DailyTokens
	}
	if in.MaxDevices > 0 {
		s.cfg.MaxDevices = in.MaxDevices
	}
	s.cfg.PricePer1M = in.PricePer1M
	if err := s.saveLocked(); err != nil {
		writeErr(w, 500, "Không lưu được cấu hình: "+err.Error())
		return
	}
	writeJSON(w, map[string]any{"ok": true, "key_set": s.cfg.GeminiKeyEnc != "", "model": s.cfg.Model})
}

func (s *Server) handleAdminCodes(w http.ResponseWriter, r *http.Request) {
	if !s.requireAdmin(w, r) {
		return
	}
	var in struct {
		Action      string `json:"action"` // create | revoke | unrevoke | delete | reset-devices
		ID          string `json:"id"`
		Label       string `json:"label"`
		ExpiresAt   string `json:"expires_at"`
		DailyLimit  int    `json:"daily_limit"`
		DailyTokens int    `json:"daily_tokens"`
		MaxDevices  int    `json:"max_devices"`
	}
	readJSON(r, &in)
	s.mu.Lock()
	defer s.mu.Unlock()
	switch in.Action {
	case "create":
		if strings.TrimSpace(in.Label) == "" {
			writeErr(w, 400, "Nhập tên lớp/khách hàng cho mã truy cập")
			return
		}
		plain := "QD-" + strings.ToUpper(randHex(4)) + "-" + strings.ToUpper(randHex(4))
		c := AccessCode{ID: randHex(6), Label: strings.TrimSpace(in.Label),
			CodeHash: hashSecret(plain), CreatedAt: today(), ExpiresAt: in.ExpiresAt,
			DailyLimit: in.DailyLimit, DailyTokens: in.DailyTokens, MaxDevices: in.MaxDevices}
		s.cfg.Codes = append(s.cfg.Codes, c)
		s.saveLocked()
		// Mã rõ chỉ hiện MỘT lần này; máy chủ chỉ lưu hash.
		writeJSON(w, map[string]any{"ok": true, "id": c.ID, "label": c.Label, "code": plain,
			"note": "Chép mã này cấp cho lớp ngay — máy chủ không lưu mã rõ, không xem lại được"})
	case "revoke", "unrevoke", "delete", "reset-devices":
		for i := range s.cfg.Codes {
			if s.cfg.Codes[i].ID != in.ID {
				continue
			}
			switch in.Action {
			case "revoke":
				s.cfg.Codes[i].Revoked = true
			case "unrevoke":
				s.cfg.Codes[i].Revoked = false
			case "reset-devices":
				s.cfg.Codes[i].Devices = nil
			case "delete":
				s.cfg.Codes = append(s.cfg.Codes[:i], s.cfg.Codes[i+1:]...)
			}
			s.saveLocked()
			writeJSON(w, map[string]any{"ok": true})
			return
		}
		writeErr(w, 404, "Không tìm thấy mã truy cập")
	default:
		writeErr(w, 400, "Hành động không hợp lệ")
	}
}

// Sao lưu cấu hình mã hoá bằng mật khẩu quản trị (file .qdbak).
func (s *Server) handleAdminBackup(w http.ResponseWriter, r *http.Request) {
	if !s.requireAdmin(w, r) {
		return
	}
	s.mu.Lock()
	raw, _ := json.Marshal(s.cfg)
	pw, salt := s.adminPasswordLocked(), s.cfg.Salt
	s.mu.Unlock()
	enc, err := encryptWith(pw, salt, string(raw))
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, map[string]any{"app": "quangdev-ai-proxy", "version": version,
		"salt": salt, "data": enc,
		"note": "Sao lưu mã hoá bằng mật khẩu quản trị — giữ file + mật khẩu cẩn thận"})
}

func (s *Server) handleAdminRestore(w http.ResponseWriter, r *http.Request) {
	if !s.requireAdmin(w, r) {
		return
	}
	var in struct {
		Password string `json:"password"` // mật khẩu quản trị lúc sao lưu
		Salt     string `json:"salt"`
		Data     string `json:"data"`
	}
	readJSON(r, &in)
	plain, err := decryptWith(in.Password, in.Salt, in.Data)
	if err != nil {
		writeErr(w, 400, "Không giải mã được sao lưu — sai mật khẩu hoặc file hỏng")
		return
	}
	var cfg Config
	if err := json.Unmarshal([]byte(plain), &cfg); err != nil || cfg.AdminHash == "" {
		writeErr(w, 400, "File sao lưu không đúng định dạng máy chủ AI")
		return
	}
	s.mu.Lock()
	s.cfg = cfg
	s.sessions = map[string]time.Time{}
	err = s.saveLocked()
	s.mu.Unlock()
	setUnlocked("", "")
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, map[string]any{"ok": true, "note": "Đã khôi phục — đăng nhập lại bằng mật khẩu quản trị trong bản sao lưu"})
}

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		model, keySet := s.cfg.Model, s.cfg.GeminiKeyEnc != ""
		s.mu.Unlock()
		writeJSON(w, map[string]any{"app": "QuangDev AI Proxy", "version": version,
			"ok": true, "model": model, "key_set": keySet})
	})
	mux.HandleFunc("/api/ai", s.handleAI)
	mux.HandleFunc("/api/admin/login", s.handleAdminLogin)
	mux.HandleFunc("/api/admin/status", s.handleAdminStatus)
	mux.HandleFunc("/api/admin/config", s.handleAdminConfig)
	mux.HandleFunc("/api/admin/codes", s.handleAdminCodes)
	mux.HandleFunc("/api/admin/backup", s.handleAdminBackup)
	mux.HandleFunc("/api/admin/restore", s.handleAdminRestore)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, adminHTML)
	})
	return mux
}

func main() {
	addr := flag.String("addr", "127.0.0.1:8899", "địa chỉ nghe (127.0.0.1:8899 = chỉ máy này/Tailscale; 0.0.0.0:8899 = mở mạng)")
	data := flag.String("data", "", "thư mục dữ liệu (mặc định: cạnh chương trình)")
	flag.Parse()
	dir := *data
	if dir == "" {
		exe, err := os.Executable()
		if err == nil {
			dir = filepath.Join(filepath.Dir(exe), "ai-proxy-data")
		} else {
			dir = "ai-proxy-data"
		}
	}
	s, err := newServer(dir)
	if err != nil {
		fmt.Println("Lỗi khởi động:", err)
		os.Exit(1)
	}
	fmt.Printf("QuangDev AI Proxy v%s đang chạy tại http://%s/\n", version, *addr)
	fmt.Println("Trang quản trị: mở địa chỉ trên, đăng nhập mật khẩu quản trị (mặc định theo quy ước QuangDev — đổi ngay).")
	fmt.Println("Sau khi khởi động lại máy chủ, đăng nhập quản trị một lần để mở khoá API key trong bộ nhớ.")
	if strings.HasPrefix(*addr, "0.0.0.0") {
		fmt.Println("CẢNH BÁO: đang mở ra mạng — đổi mật khẩu quản trị ngay, đặt sau HTTPS khi có tên miền.")
	}
	srv := &http.Server{Addr: *addr, Handler: s.routes(),
		ReadHeaderTimeout: 10 * time.Second}
	if err := srv.ListenAndServe(); err != nil {
		fmt.Println("Lỗi máy chủ:", err)
		os.Exit(1)
	}
}

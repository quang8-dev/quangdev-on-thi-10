package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func mockGemini(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-goog-api-key") != "TESTKEY" {
			w.WriteHeader(403)
			io.WriteString(w, `{"error":{"message":"bad key"}}`)
			return
		}
		if !strings.Contains(r.URL.Path, "gemini-3.8-flash") {
			t.Errorf("model gọi Gemini sai: %s", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		if strings.Contains(string(body), "temperature") {
			t.Errorf("model 3.x không được gửi temperature: %s", body)
		}
		io.WriteString(w, `{"candidates":[{"content":{"parts":[{"text":"{\"ok\":true}"}]}}],"usageMetadata":{"totalTokenCount":123}}`)
	}))
	old := geminiBaseURL
	geminiBaseURL = srv.URL
	t.Cleanup(func() { geminiBaseURL = old; srv.Close() })
	return srv
}

func call(t *testing.T, base, path, token string, body any) (int, map[string]any) {
	t.Helper()
	raw, _ := json.Marshal(body)
	req, _ := http.NewRequest(http.MethodPost, base+path, strings.NewReader(string(raw)))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	out := map[string]any{}
	json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

func TestProxyFlow(t *testing.T) {
	mockGemini(t)
	dir := t.TempDir()
	s, err := newServer(dir)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(s.routes())
	defer srv.Close()

	// Đăng nhập sai / đúng mật khẩu mặc định.
	if code, _ := call(t, srv.URL, "/api/admin/login", "", map[string]any{"password": "sai"}); code != 401 {
		t.Fatalf("đăng nhập sai phải 401, được %d", code)
	}
	code, login := call(t, srv.URL, "/api/admin/login", "", map[string]any{"password": defaultAdminPassword})
	if code != 200 || login["is_default_password"] != true || login["model"] != "gemini-3.8-flash" {
		t.Fatalf("đăng nhập quản trị sai: %d %v", code, login)
	}
	tok := login["token"].(string)

	// Chưa nhập key: app gọi AI bị báo rõ; mã sai bị từ chối.
	_, created := call(t, srv.URL, "/api/admin/codes", tok, map[string]any{
		"action": "create", "label": "Lớp 9A", "daily_limit": 2, "max_devices": 1})
	plain, id := created["code"].(string), created["id"].(string)
	if code, _ := call(t, srv.URL, "/api/ai", "", map[string]any{
		"code": "QD-SAI", "device_id": "may1", "kind": "ping"}); code != 401 {
		t.Fatalf("mã sai phải 401, được %d", code)
	}
	if code, out := call(t, srv.URL, "/api/ai", "", map[string]any{
		"code": plain, "device_id": "may1", "kind": "ping"}); code != 200 || out["ok"] != true {
		t.Fatalf("ping mã đúng phải ok: %d %v", code, out)
	}
	if code, out := call(t, srv.URL, "/api/ai", "", map[string]any{
		"code": plain, "device_id": "may1", "kind": "grade-essay", "prompt": "chấm bài"}); code != 503 {
		t.Fatalf("chưa có key phải 503 rõ ràng: %d %v", code, out)
	}

	// Nhập key giả lập: file config không chứa key rõ.
	if code, _ := call(t, srv.URL, "/api/admin/config", tok, map[string]any{
		"gemini_key": "TESTKEY", "model": "gemini-3.8-flash"}); code != 200 {
		t.Fatalf("lưu key thất bại: %d", code)
	}
	rawCfg, _ := os.ReadFile(filepath.Join(dir, "config.json"))
	if strings.Contains(string(rawCfg), "TESTKEY") || strings.Contains(string(rawCfg), plain) {
		t.Fatal("config.json không được chứa API key/mã lớp dạng rõ")
	}

	// Gọi AI thành công 2 lượt (giới hạn ngày = 2), lượt 3 bị chặn.
	for i := 0; i < 2; i++ {
		code, out := call(t, srv.URL, "/api/ai", "", map[string]any{
			"code": plain, "device_id": "may1", "kind": "grade-essay", "prompt": "chấm bài văn này"})
		if code != 200 || out["tokens_est"].(float64) != 123 {
			t.Fatalf("gọi AI lượt %d sai: %d %v", i+1, code, out)
		}
	}
	if code, out := call(t, srv.URL, "/api/ai", "", map[string]any{
		"code": plain, "device_id": "may1", "kind": "grade-essay", "prompt": "nữa"}); code != 429 {
		t.Fatalf("vượt giới hạn ngày phải 429: %d %v", code, out)
	}
	// Thiết bị thứ hai vượt max_devices=1.
	if code, _ := call(t, srv.URL, "/api/ai", "", map[string]any{
		"code": plain, "device_id": "may2", "kind": "ping"}); code != 403 {
		t.Fatalf("thiết bị vượt giới hạn phải 403, được %d", code)
	}
	// Nhật ký không lưu nội dung bài làm.
	rawCfg, _ = os.ReadFile(filepath.Join(dir, "config.json"))
	if strings.Contains(string(rawCfg), "chấm bài văn này") {
		t.Fatal("nhật ký không được lưu nội dung bài làm")
	}

	// Thu hồi mã: gọi tiếp bị từ chối; mở lại thì ping được (thiết bị cũ).
	call(t, srv.URL, "/api/admin/codes", tok, map[string]any{"action": "revoke", "id": id})
	if code, _ := call(t, srv.URL, "/api/ai", "", map[string]any{
		"code": plain, "device_id": "may1", "kind": "ping"}); code != 403 {
		t.Fatalf("mã thu hồi phải 403, được %d", code)
	}
	call(t, srv.URL, "/api/admin/codes", tok, map[string]any{"action": "unrevoke", "id": id})

	// Sao lưu mã hoá + khôi phục sang máy chủ mới.
	_, bak := call(t, srv.URL, "/api/admin/backup", tok, map[string]any{})
	if strings.Contains(bak["data"].(string), "TESTKEY") {
		t.Fatal("sao lưu không được chứa key rõ")
	}
	s2, err := newServer(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	srv2 := httptest.NewServer(s2.routes())
	defer srv2.Close()
	_, login2 := call(t, srv2.URL, "/api/admin/login", "", map[string]any{"password": defaultAdminPassword})
	tok2 := login2["token"].(string)
	if code, out := call(t, srv2.URL, "/api/admin/restore", tok2, map[string]any{
		"password": defaultAdminPassword, "salt": bak["salt"], "data": bak["data"]}); code != 200 {
		t.Fatalf("khôi phục sao lưu sai: %d %v", code, out)
	}
	// Sau khôi phục, đăng nhập lại mở khoá key, mã lớp cũ dùng được.
	_, login3 := call(t, srv2.URL, "/api/admin/login", "", map[string]any{"password": defaultAdminPassword})
	if login3["key_set"] != true {
		t.Fatalf("sau khôi phục phải có key: %v", login3)
	}
	if code, _ := call(t, srv2.URL, "/api/ai", "", map[string]any{
		"code": plain, "device_id": "may1", "kind": "ping"}); code != 200 {
		t.Fatalf("mã lớp sau khôi phục phải dùng được, được %d", code)
	}
}

func TestProxyChangePasswordReencrypts(t *testing.T) {
	mockGemini(t)
	s, err := newServer(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(s.routes())
	defer srv.Close()
	_, login := call(t, srv.URL, "/api/admin/login", "", map[string]any{"password": defaultAdminPassword})
	tok := login["token"].(string)
	call(t, srv.URL, "/api/admin/config", tok, map[string]any{"gemini_key": "TESTKEY"})
	_, created := call(t, srv.URL, "/api/admin/codes", tok, map[string]any{"action": "create", "label": "Lớp 9B"})
	plain := created["code"].(string)
	if code, _ := call(t, srv.URL, "/api/admin/config", tok, map[string]any{
		"new_password": "MatKhauMoi-2026"}); code != 200 {
		t.Fatalf("đổi mật khẩu thất bại: %d", code)
	}
	if code, _ := call(t, srv.URL, "/api/admin/login", "", map[string]any{"password": defaultAdminPassword}); code != 401 {
		t.Fatal("mật khẩu cũ phải hết hiệu lực")
	}
	if code, out := call(t, srv.URL, "/api/ai", "", map[string]any{
		"code": plain, "device_id": "may1", "kind": "explain", "prompt": "giải thích"}); code != 200 {
		t.Fatalf("sau đổi mật khẩu AI vẫn phải chạy: %d %v", code, out)
	}
}

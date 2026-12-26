package main

// Test v0.6: chấm bài văn offline theo rubric (độ dài/cấu trúc/dẫn
// chứng/chính tả, trộn tự chấm), prompt + parse kết quả Gemini giả lập
// (kẹp điểm, thiếu tiêu chí, lỗi key), so khớp phát âm (đúng/thiếu/
// thừa/rút gọn), API lưu lịch sử bài văn + luyện nói vào tiến độ và
// sao lưu, dữ liệu cũ giữ nguyên.

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const goodEssay = `Trong cuộc sống, lòng biết ơn là một phẩm chất đẹp mà mỗi người cần rèn luyện từ khi còn ngồi trên ghế nhà trường. Biết ơn không chỉ là lời cảm ơn nói ra, mà còn là thái độ trân trọng những điều tốt đẹp người khác dành cho mình.

Trước hết, lòng biết ơn giúp con người sống tình nghĩa và gắn bó với nhau hơn. Ví dụ, khi học sinh biết cảm ơn thầy cô đã tận tình giảng dạy, các em sẽ học tập chăm chỉ hơn để không phụ lòng thầy cô. Chi tiết nhỏ như lời chào buổi sáng cũng thể hiện sự tôn trọng. Điều đó cho thấy biết ơn làm cho mối quan hệ giữa người với người trở nên ấm áp.

Bên cạnh đó, biết ơn còn là động lực để mỗi người cố gắng vươn lên. Chẳng hạn, nhiều tấm gương học sinh nghèo vượt khó luôn ghi nhớ công ơn cha mẹ, thầy cô và quyết tâm học giỏi để đền đáp. Theo em, người biết ơn sẽ không dễ dàng bỏ cuộc vì họ hiểu thành công của mình có sự đóng góp của nhiều người. Tuy nhiên, biết ơn phải đi kèm hành động cụ thể, không chỉ dừng ở lời nói.

Tóm lại, lòng biết ơn là nền tảng của nhân cách đẹp. Qua đó em nhận thức rằng bản thân cần biết cảm ơn, biết giúp đỡ người khác và sống có trách nhiệm hơn mỗi ngày.`

func TestEssayOfflineGoodVsWeak(t *testing.T) {
	good := gradeEssayOffline("nghi-luan-xa-hoi", "Ý nghĩa của lòng biết ơn", goodEssay, nil)
	if good.Source != "offline" || len(good.Criteria) != 5 {
		t.Fatalf("kết quả offline sai: %+v", good)
	}
	sum := 0.0
	for _, c := range good.Criteria {
		if c.Score < 0 || c.Score > c.Max || c.Comment == "" {
			t.Fatalf("tiêu chí %s điểm/nhận xét sai: %+v", c.ID, c)
		}
		sum += c.Score
	}
	if diff := good.Total10 - sum; diff > 0.02 || diff < -0.02 {
		t.Fatalf("tổng điểm không bằng tổng tiêu chí: %v vs %v", good.Total10, sum)
	}
	if good.Total10 < 6.5 {
		t.Fatalf("bài tốt phải đạt điểm offline khá, được %.2f (%+v)", good.Total10, good.Criteria)
	}
	if good.ParagraphCount != 4 || good.WordCount < 200 || len(good.ParagraphTips) != 4 {
		t.Fatalf("thống kê bài sai: đoạn=%d chữ=%d gợi ý=%d", good.ParagraphCount, good.WordCount, len(good.ParagraphTips))
	}
	if good.ImprovedEssay == "" || !strings.Contains(good.Note, "offline") {
		t.Fatal("thiếu khung bài mẫu cải thiện/ghi chú offline")
	}

	weak := gradeEssayOffline("nghi-luan-xa-hoi", "Ý nghĩa của lòng biết ơn",
		"Biết ơn là tốt. Em thấy biết ơn rất là là quan trọng. mọi người nên biết ơn", nil)
	if weak.Total10 >= good.Total10 {
		t.Fatalf("bài yếu phải thấp điểm hơn bài tốt: %.2f >= %.2f", weak.Total10, good.Total10)
	}
	joined := strings.Join(weak.Checks, " | ")
	if !strings.Contains(joined, "ngắn") || !strings.Contains(joined, "Lặp từ") {
		t.Fatalf("kiểm tra cơ bản phải chỉ ra bài ngắn + lặp từ: %s", joined)
	}

	// Rubric tự chấm trộn vào điểm: tick hết cao hơn không tick mục nào.
	allTick := map[string][]bool{}
	noneTick := map[string][]bool{}
	for _, c := range essayCriteria {
		allTick[c.ID] = []bool{true, true, true}
		noneTick[c.ID] = []bool{false, false, false}
	}
	hi := gradeEssayOffline("nghi-luan-xa-hoi", "đề", goodEssay, allTick)
	lo := gradeEssayOffline("nghi-luan-xa-hoi", "đề", goodEssay, noneTick)
	if hi.Total10 <= lo.Total10 {
		t.Fatalf("tự chấm rubric phải ảnh hưởng điểm: %.2f <= %.2f", hi.Total10, lo.Total10)
	}

	// Đoạn văn chia nhiều đoạn bị nhắc sai dạng.
	dv := gradeEssayOffline("doan-van", "Vai trò của sách", goodEssay, nil)
	if !strings.Contains(strings.Join(dv.Checks, " "), "MỘT đoạn") {
		t.Fatalf("đoạn văn nhiều đoạn phải bị nhắc: %v", dv.Checks)
	}
}

func TestEssayGeminiPromptAndParse(t *testing.T) {
	p := essayGeminiPrompt("nghi-luan-van-hoc", "Phân tích Đồng chí", goodEssay)
	for _, want := range []string{"noi-dung", "cau-truc", "dan-chung", "dien-dat", "chinh-ta",
		"Phân tích Đồng chí", "improved_essay", "paragraph_tips", "JSON"} {
		if !strings.Contains(p, want) {
			t.Fatalf("prompt Gemini thiếu %q", want)
		}
	}
	// Điểm vượt tối đa bị kẹp, tiêu chí thiếu = 0 + ghi chú.
	g, err := parseEssayGradeJSON("```json\n"+`{"criteria":[
		{"id":"noi-dung","score":9,"comment":"tốt"},
		{"id":"cau-truc","score":1.5,"comment":"ổn"}],
		"comment":"Bài khá","strengths":["ý rõ"],"improvements":["thêm dẫn chứng"],
		"paragraph_tips":[{"paragraph":1,"tip":"thêm dẫn dắt"}],
		"improved_essay":"Bài mẫu..."}`+"\n```", goodEssay)
	if err != nil {
		t.Fatal(err)
	}
	if g.Criteria[0].Score != 3 || g.Total10 != 4.5 || g.Source != "gemini" {
		t.Fatalf("kẹp điểm/tổng sai: %+v", g)
	}
	if !strings.Contains(g.Criteria[2].Comment, "không chấm") {
		t.Fatalf("tiêu chí thiếu phải có ghi chú: %+v", g.Criteria[2])
	}
	if _, err := parseEssayGradeJSON("không phải json", goodEssay); err == nil {
		t.Fatal("JSON hỏng phải báo lỗi")
	}
}

func TestGeminiGradeEssayMockServer(t *testing.T) {
	var gotKey, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotKey = r.Header.Get("x-goog-api-key")
		raw, _ := io.ReadAll(r.Body)
		gotBody = string(raw)
		if strings.Contains(gotBody, "TESTKEY") {
			t.Error("API key không được nằm trong body prompt")
		}
		inner := `{"criteria":[{"id":"noi-dung","score":2.5,"comment":"ý rõ"},` +
			`{"id":"cau-truc","score":1.5,"comment":"đủ 3 phần"},` +
			`{"id":"dan-chung","score":1,"comment":"còn ít"},` +
			`{"id":"dien-dat","score":1.5,"comment":"mạch lạc"},` +
			`{"id":"chinh-ta","score":1,"comment":"sạch lỗi"}],` +
			`"comment":"Bài tốt","improved_essay":"Bài cải thiện mẫu"}`
		resp, _ := json.Marshal(map[string]any{"candidates": []any{map[string]any{
			"content": map[string]any{"parts": []any{map[string]any{"text": inner}}}}}})
		w.Write(resp)
	}))
	defer srv.Close()
	old := geminiBaseURL
	geminiBaseURL = srv.URL
	defer func() { geminiBaseURL = old }()

	g, err := geminiGradeEssay("TESTKEY", "", "nghi-luan-xa-hoi", "Lòng biết ơn", goodEssay)
	if err != nil {
		t.Fatal(err)
	}
	if gotKey != "TESTKEY" || g.Total10 != 7.5 || g.ImprovedEssay == "" {
		t.Fatalf("chấm Gemini giả lập sai: key=%q tổng=%.2f", gotKey, g.Total10)
	}
	if !strings.Contains(gotBody, "Lòng biết ơn") {
		t.Fatal("prompt gửi Gemini phải chứa đề bài")
	}

	// Lỗi key (403) báo rõ, không lộ key trong thông báo.
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(403)
		w.Write([]byte(`{"error":{"message":"API key not valid","status":"PERMISSION_DENIED"}}`))
	}))
	defer bad.Close()
	geminiBaseURL = bad.URL
	_, err = geminiGradeEssay("TESTKEY", "", "nghi-luan-xa-hoi", "đề", goodEssay)
	if err == nil || !strings.Contains(err.Error(), "API key") || strings.Contains(err.Error(), "TESTKEY") {
		t.Fatalf("lỗi key phải báo rõ và không lộ key: %v", err)
	}
	// Chưa có key: lỗi rõ ràng.
	if _, err := geminiGradeEssay("", "", "nghi-luan-xa-hoi", "đề", goodEssay); err == nil ||
		!strings.Contains(err.Error(), "chưa nhập API key") {
		t.Fatalf("thiếu key phải báo rõ: %v", err)
	}
}

func TestScorePronunciation(t *testing.T) {
	target := "I don't spend too much time on my phone."
	full := scorePronunciation(target, "I do not spend too much time on my phone")
	if full.Percent != 100 || len(full.PracticeWords) != 0 {
		t.Fatalf("đọc đúng (dạng đầy đủ của don't) phải 100%%: %+v", full)
	}
	part := scorePronunciation("Trees give us clean air and shade.",
		"Trees give us clean hair and shade today")
	if part.Percent <= 0 || part.Percent >= 100 {
		t.Fatalf("đọc sai một từ phải trừ điểm: %+v", part)
	}
	found := false
	for _, w := range part.PracticeWords {
		if w == "air" {
			found = true
		}
	}
	if !found {
		t.Fatalf("từ cần luyện phải có 'air': %v", part.PracticeWords)
	}
	if len(part.ExtraWords) == 0 {
		t.Fatalf("từ thừa phải được liệt kê: %+v", part)
	}
	empty := scorePronunciation(target, "")
	if empty.Percent != 0 || len(empty.PracticeWords) != empty.TotalWords {
		t.Fatalf("không nghe được gì phải 0%%: %+v", empty)
	}
	if len(speakingItems) < 20 {
		t.Fatalf("câu mẫu luyện nói quá ít: %d", len(speakingItems))
	}
	topics := map[string]bool{}
	for _, it := range speakingItems {
		topics[it.Topic] = true
		if it.Text == "" || it.VI == "" {
			t.Fatalf("câu mẫu thiếu nội dung: %+v", it)
		}
	}
	if len(topics) < 5 {
		t.Fatalf("chủ đề luyện nói quá ít: %d", len(topics))
	}
}

func TestEssaySpeakingAPIAndBackup(t *testing.T) {
	a, err := loadApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(a.routes())
	defer srv.Close()
	tok := adminTok(t, srv)
	st := mustPost(t, srv.URL+"/api/student", "", map[string]any{"name": "Em Văn"})
	sid, _ := st["id"].(string)
	if sid == "" {
		// saveStudent có thể trả student lồng nhau; lấy từ bootstrap.
		_, raw := getTok(t, srv.URL+"/api/bootstrap", "")
		var boot struct {
			Students []struct {
				ID string `json:"id"`
			} `json:"students"`
		}
		json.Unmarshal(raw, &boot)
		if len(boot.Students) > 0 {
			sid = boot.Students[0].ID
		}
	}
	if sid == "" {
		t.Fatal("không tạo được học sinh")
	}

	// Chưa có key: mode gemini báo lỗi rõ; auto rơi về offline + lưu lịch sử.
	code, raw := postTok(t, srv.URL+"/api/essay/grade", "", map[string]any{
		"student_id": sid, "prompt_id": "de-xh-01", "essay": goodEssay, "mode": "gemini"})
	if code != 400 || !strings.Contains(string(raw), "API key") {
		t.Fatalf("chấm Gemini khi chưa có key phải lỗi 400 rõ ràng: %d %s", code, raw)
	}
	res := mustPost(t, srv.URL+"/api/essay/grade", "", map[string]any{
		"student_id": sid, "prompt_id": "de-xh-01", "essay": goodEssay, "mode": "auto",
		"self_rubric": map[string]any{"noi-dung": []bool{true, true, false}}})
	grade, _ := res["grade"].(map[string]any)
	if grade["source"] != "offline" || res["saved"] != true {
		t.Fatalf("auto không key phải chấm offline và lưu: %v", res)
	}
	// Bài quá ngắn bị chặn.
	if code, _ := postTok(t, srv.URL+"/api/essay/grade", "", map[string]any{
		"student_id": sid, "prompt": "đề", "essay": "ngắn quá"}); code != 400 {
		t.Fatalf("bài quá ngắn phải 400, được %d", code)
	}
	_, raw = getTok(t, srv.URL+"/api/essay/history?student_id="+sid, "")
	if !strings.Contains(string(raw), "lòng biết ơn") && !strings.Contains(string(raw), "Biết ơn") {
		t.Fatalf("lịch sử bài văn phải có bài vừa chấm: %s", raw[:min(300, len(raw))])
	}

	// Luyện nói: chấm + lưu; heard trống bị chặn.
	sp := mustPost(t, srv.URL+"/api/speaking/score", "", map[string]any{
		"student_id": sid, "item_id": "spk-01",
		"heard": "My school is not far from my house so I usually walk there with my friends"})
	result, _ := sp["result"].(map[string]any)
	if result["percent"].(float64) != 100 || sp["saved"] != true {
		t.Fatalf("luyện nói đúng phải 100%% và lưu: %v", sp)
	}
	if code, _ := postTok(t, srv.URL+"/api/speaking/score", "", map[string]any{
		"student_id": sid, "item_id": "spk-01", "heard": ""}); code != 400 {
		t.Fatalf("heard trống phải 400, được %d", code)
	}
	_, raw = getTok(t, srv.URL+"/api/speaking/items?student_id="+sid, "")
	if !strings.Contains(string(raw), "spk-01") || !strings.Contains(string(raw), "micro") {
		t.Fatal("danh sách luyện nói phải kèm ghi chú quyền micro")
	}
	// Tiến độ + sao lưu kèm bài văn/luyện nói, không kèm API key.
	_, raw = getTok(t, srv.URL+"/api/progress?student_id="+sid, "")
	if !strings.Contains(string(raw), `"essay_count":1`) || !strings.Contains(string(raw), `"speaking_count":1`) {
		t.Fatalf("tiến độ phải đếm bài văn/luyện nói: %s", raw[:min(400, len(raw))])
	}
	_, raw = getTok(t, srv.URL+"/api/backup/export?student_id="+sid, tok)
	if !strings.Contains(string(raw), `"essay_log"`) || !strings.Contains(string(raw), `"speaking_log"`) {
		t.Fatal("sao lưu phải kèm lịch sử bài văn + luyện nói")
	}
	if strings.Contains(string(raw), "gemini_key") {
		t.Fatal("sao lưu không được chứa API key Gemini")
	}
	// Health version 0.6 + số câu mẫu.
	_, raw = getTok(t, srv.URL+"/api/health", "")
	if !strings.Contains(string(raw), `"version":"0.7.0"`) || !strings.Contains(string(raw), `"speaking_items"`) {
		t.Fatalf("health v0.6 sai: %s", raw)
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// v0.6.1: model mặc định gemini-3.8-flash, gợi ý đứng đầu, dữ liệu cũ
// lưu mặc định cũ được chuyển sang mặc định mới, model tự chọn giữ
// nguyên, và generationConfig của model 3.x không kèm temperature.
func TestGeminiDefaultModelV061(t *testing.T) {
	if defaultGeminiModel != "gemini-3.8-flash" {
		t.Fatalf("model mặc định sai: %s", defaultGeminiModel)
	}
	if len(geminiModelSuggestions) == 0 || geminiModelSuggestions[0] != defaultGeminiModel {
		t.Fatalf("gợi ý model phải có mặc định đứng đầu: %v", geminiModelSuggestions)
	}
	if got := geminiModelOf(Store{}); got != "gemini-3.8-flash" {
		t.Fatalf("store trống phải dùng mặc định mới: %s", got)
	}
	if got := geminiModelOf(Store{GeminiModel: "gemini-2.0-flash"}); got != "gemini-3.8-flash" {
		t.Fatalf("mặc định cũ phải chuyển sang mặc định mới: %s", got)
	}
	if got := geminiModelOf(Store{GeminiModel: "gemini-2.5-flash"}); got != "gemini-2.5-flash" {
		t.Fatalf("model tự chọn phải giữ nguyên: %s", got)
	}
	cfg3 := geminiGenerationConfig("gemini-3.8-flash", 0.4)
	if _, ok := cfg3["temperature"]; ok {
		t.Fatal("model 3.x không được gửi temperature")
	}
	if cfg3["responseMimeType"] != "application/json" {
		t.Fatal("model 3.x vẫn phải giữ responseMimeType JSON")
	}
	cfg2 := geminiGenerationConfig("gemini-2.5-flash", 0.4)
	if cfg2["temperature"] != 0.4 {
		t.Fatal("model 2.x vẫn giữ temperature")
	}
}

// v0.7: chấm văn/sinh câu qua máy chủ QuangDev (proxy giả lập) — app
// chỉ gửi mã lớp + mã thiết bị, không gửi API key nào.
func TestAIProxyClientMock(t *testing.T) {
	var gotCode, gotDevice, gotKind string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Code     string `json:"code"`
			DeviceID string `json:"device_id"`
			Kind     string `json:"kind"`
			Prompt   string `json:"prompt"`
		}
		json.NewDecoder(r.Body).Decode(&in)
		gotCode, gotDevice, gotKind = in.Code, in.DeviceID, in.Kind
		if r.Header.Get("x-goog-api-key") != "" {
			t.Error("app không được gửi API key khi dùng máy chủ QuangDev")
		}
		if in.Code != "QD-TEST-1234" {
			w.WriteHeader(401)
			io.WriteString(w, `{"error":"Mã truy cập lớp không đúng"}`)
			return
		}
		if in.Kind == "ping" {
			io.WriteString(w, `{"ok":true,"label":"Lớp 9A","model":"gemini-3.8-flash","note":"Kết nối máy chủ AI thành công, mã lớp hợp lệ"}`)
			return
		}
		io.WriteString(w, `{"ok":true,"text":"{\"criteria\":[{\"id\":\"noi-dung\",\"score\":2.5,\"comment\":\"tốt\"},{\"id\":\"cau-truc\",\"score\":1.5,\"comment\":\"ổn\"},{\"id\":\"dan-chung\",\"score\":1,\"comment\":\"thêm\"},{\"id\":\"dien-dat\",\"score\":1.5,\"comment\":\"mượt\"},{\"id\":\"chinh-ta\",\"score\":1,\"comment\":\"sạch\"}],\"comment\":\"Khá\",\"strengths\":[],\"improvements\":[],\"paragraph_tips\":[],\"improved_essay\":\"\"}","model":"gemini-3.8-flash","tokens_est":100}`)
	}))
	defer srv.Close()
	c := aiClient{Mode: "proxy", ProxyURL: srv.URL, ProxyCode: "QD-TEST-1234", DeviceID: "may-test"}
	if !c.ready() {
		t.Fatal("client proxy đủ cấu hình phải ready")
	}
	note, err := proxyCall(c, "ping", "")
	if err != nil || !strings.Contains(note, "Lớp 9A") {
		t.Fatalf("ping proxy sai: %q %v", note, err)
	}
	g, err := gradeEssayAI(c, "nghi-luan-xa-hoi", "Lòng biết ơn", goodEssay)
	if err != nil || g.Total10 != 7.5 || g.Source != "gemini" {
		t.Fatalf("chấm văn qua proxy sai: %+v %v", g, err)
	}
	if gotCode != "QD-TEST-1234" || gotDevice != "may-test" || gotKind != "grade-essay" {
		t.Fatalf("proxy nhận sai mã/thiết bị/loại: %q %q %q", gotCode, gotDevice, gotKind)
	}
	bad := aiClient{Mode: "proxy", ProxyURL: srv.URL, ProxyCode: "QD-SAI", DeviceID: "may-test"}
	if _, err := proxyCall(bad, "ping", ""); err == nil || !strings.Contains(err.Error(), "không đúng") {
		t.Fatalf("mã lớp sai phải báo rõ: %v", err)
	}
	down := aiClient{Mode: "proxy", ProxyURL: "http://127.0.0.1:1", ProxyCode: "QD-TEST-1234", DeviceID: "may-test"}
	if _, err := proxyCall(down, "ping", ""); err == nil || !strings.Contains(err.Error(), "không kết nối được máy chủ AI") {
		t.Fatalf("máy chủ tắt phải báo rõ: %v", err)
	}
	// Store -> client: mã lớp giải mã từ bản mã hoá, chế độ proxy giữ nguyên.
	enc, _ := encryptSecret("QD-TEST-1234")
	fromStore := aiClientOf(Store{AIMode: "proxy", ProxyURL: srv.URL, ProxyCodeEnc: enc})
	if fromStore.Mode != "proxy" || fromStore.ProxyCode != "QD-TEST-1234" || !fromStore.ready() {
		t.Fatalf("aiClientOf proxy sai: %+v", fromStore)
	}
}

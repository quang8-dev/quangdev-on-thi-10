package main

// Test v0.5: phòng thi trực tuyến cùng mạng (tạo/vào/bắt đầu đồng loạt/
// đồng bộ giờ máy chủ/nộp một lần/xếp hạng/tự đóng/hết hạn/giới hạn
// người/không lộ đáp án), thi đấu 1-1 qua mã (điểm đúng + tốc độ, không
// lộ đáp án câu đang đấu), hot-seat cùng máy, điểm thưởng/huy hiệu/bảng
// xếp hạng lớp, nhật ký phòng, dữ liệu cũ giữ nguyên.

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func arenaServer(t *testing.T) (*App, *httptest.Server, string) {
	t.Helper()
	a, err := loadApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(a.routes())
	t.Cleanup(srv.Close)
	return a, srv, adminTok(t, srv)
}

// ownAnswer: đáp án học sinh gõ đúng (phương án đầu nếu đáp án có nhiều
// cách viết cách nhau bằng |).
func ownAnswer(q Question) string { return strings.Split(q.Answer, "|")[0] }

func mustPost(t *testing.T, url, token string, body any) map[string]any {
	t.Helper()
	code, raw := postTok(t, url, token, body)
	if code != 200 {
		t.Fatalf("POST %s = %d: %s", url, code, raw)
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestRoomFlowMultiStudents(t *testing.T) {
	a, srv, tok := arenaServer(t)

	// Tạo phòng cần quản trị.
	if code, _ := postTok(t, srv.URL+"/api/rooms/create", "", map[string]any{"subject": "toan"}); code != 401 {
		t.Fatalf("tạo phòng không quản trị phải 401, được %d", code)
	}
	created := mustPost(t, srv.URL+"/api/rooms/create", tok, map[string]any{
		"title": "Kiểm tra Toán", "subject": "toan", "count": 10, "minutes": 15, "max_people": 3})
	code := created["code"].(string)
	if len(code) != 6 {
		t.Fatalf("mã phòng phải 6 ký tự: %q", code)
	}
	hostToken := created["host_token"].(string)

	// 3 học sinh vào, em thứ 4 bị giới hạn, trùng tên bị chặn.
	type joined struct{ id, token string }
	students := map[string]joined{}
	for _, name := range []string{"An", "Bình", "Chi"} {
		r := mustPost(t, srv.URL+"/api/rooms/join", "", map[string]any{
			"code": code, "name": name, "class": "9A1"})
		students[name] = joined{r["participant_id"].(string), r["token"].(string)}
		room := r["room"].(map[string]any)
		if room["status"] != "cho" || room["questions"] != nil {
			t.Fatalf("phòng chờ không được gửi câu hỏi: %v", room["status"])
		}
	}
	if c, raw := postTok(t, srv.URL+"/api/rooms/join", "", map[string]any{"code": code, "name": "Dũng"}); c != 429 {
		t.Fatalf("vượt giới hạn người phải 429, được %d %s", c, raw)
	}
	if c, _ := postTok(t, srv.URL+"/api/rooms/join", "", map[string]any{"code": "ZZZZZZ", "name": "Dũng"}); c != 404 {
		t.Fatalf("mã sai phải 404, được %d", c)
	}

	// Chưa bắt đầu thì không nộp được.
	an := students["An"]
	if c, _ := postTok(t, srv.URL+"/api/rooms/submit", "", map[string]any{
		"code": code, "participant_id": an.id, "token": an.token, "answers": []any{}}); c != 409 {
		t.Fatalf("nộp khi chưa bắt đầu phải 409, được %d", c)
	}
	// Bắt đầu cần token chủ phòng.
	if c, _ := postTok(t, srv.URL+"/api/rooms/start", "", map[string]any{"code": code}); c != 401 {
		t.Fatalf("bắt đầu không token chủ phòng phải 401, được %d", c)
	}
	mustPost(t, srv.URL+"/api/rooms/start", "", map[string]any{"code": code, "host_token": hostToken})
	// Vào muộn bị chặn.
	if c, _ := postTok(t, srv.URL+"/api/rooms/join", "", map[string]any{"code": code, "name": "Dũng"}); c != 409 {
		t.Fatalf("vào khi đã thi phải 409, được %d", c)
	}

	// Trạng thái học sinh: có câu hỏi nhưng KHÔNG có đáp án/lời giải,
	// remaining_sec theo máy chủ ~15 phút.
	_, raw := getTok(t, srv.URL+"/api/rooms/state?code="+code+"&participant_id="+an.id+"&token="+an.token, "")
	if strings.Contains(string(raw), `"answer"`) || strings.Contains(string(raw), `"explanation"`) {
		t.Fatalf("lộ đáp án trước khi nộp/kết thúc: %s", raw)
	}
	var st struct {
		Room struct {
			RemainingSec int              `json:"remaining_sec"`
			Questions    []publicQuestion `json:"questions"`
		} `json:"room"`
	}
	json.Unmarshal(raw, &st)
	if st.Room.RemainingSec < 14*60 || st.Room.RemainingSec > 15*60 {
		t.Fatalf("remaining_sec đồng bộ máy chủ sai: %d", st.Room.RemainingSec)
	}
	if len(st.Room.Questions) != 10 {
		t.Fatalf("phải có 10 câu, được %d", len(st.Room.Questions))
	}

	// An trả lời đúng hết (lấy đáp án từ nội bộ để dựng bài), Bình sai hết,
	// Chi không nộp -> chủ phòng đóng.
	a.mu.Lock()
	rm := a.rooms[code]
	answers := []map[string]any{}
	for _, eq := range rm.Questions {
		answers = append(answers, map[string]any{"question_id": eq.Question.ID, "given": ownAnswer(eq.Question)})
	}
	a.mu.Unlock()
	sub := mustPost(t, srv.URL+"/api/rooms/submit", "", map[string]any{
		"code": code, "participant_id": an.id, "token": an.token, "answers": answers})
	me := sub["room"].(map[string]any)["me"].(map[string]any)
	// Đáp án gốc chấm đúng gần hết (câu tự luận nếu có cần tự chấm rubric).
	if me["score10"].(float64) < 8.5 || me["correct"].(float64) < 9 {
		t.Fatalf("đúng hết phải điểm cao: %v", me)
	}
	if me["review"] != nil {
		t.Fatal("chưa kết thúc phòng không được xem đáp án chi tiết")
	}
	// Chống nộp hai lần.
	if c, _ := postTok(t, srv.URL+"/api/rooms/submit", "", map[string]any{
		"code": code, "participant_id": an.id, "token": an.token, "answers": answers}); c != 409 {
		t.Fatalf("nộp lần hai phải 409, được %d", c)
	}
	binh := students["Bình"]
	mustPost(t, srv.URL+"/api/rooms/submit", "", map[string]any{
		"code": code, "participant_id": binh.id, "token": binh.token,
		"answers": []map[string]any{{"question_id": st.Room.Questions[0].ID, "given": "sai-han"}}})
	closed := mustPost(t, srv.URL+"/api/rooms/close", "", map[string]any{"code": code, "host_token": hostToken})
	room := closed["room"].(map[string]any)
	if room["status"] != "ket-thuc" {
		t.Fatalf("phòng phải kết thúc: %v", room["status"])
	}
	ranking := room["ranking"].([]any)
	first := ranking[0].(map[string]any)
	if first["name"] != "An" || first["reward"].(float64) != 30 {
		t.Fatalf("xếp hạng/thưởng top1 sai: %v", first)
	}
	// Sau kết thúc: An xem được review có đáp án + thưởng; bảng xếp hạng
	// điểm thưởng lớp 9A1 có An 30, Bình 20.
	_, raw = getTok(t, srv.URL+"/api/rooms/state?code="+code+"&participant_id="+an.id+"&token="+an.token, "")
	if !strings.Contains(string(raw), `"review"`) || !strings.Contains(string(raw), `"answer"`) {
		t.Fatal("kết thúc phòng phải xem được đáp án chi tiết")
	}
	_, raw = getTok(t, srv.URL+"/api/arena/leaderboard?class=9A1", "")
	var board struct {
		Leaderboard []struct {
			Name   string   `json:"name"`
			Points int      `json:"points"`
			Badges []string `json:"badges"`
		} `json:"leaderboard"`
	}
	json.Unmarshal(raw, &board)
	if len(board.Leaderboard) != 2 || board.Leaderboard[0].Name != "An" || board.Leaderboard[0].Points != 30 {
		t.Fatalf("bảng xếp hạng lớp sai: %+v", board.Leaderboard)
	}
	if len(board.Leaderboard[0].Badges) == 0 {
		t.Fatal("phải có huy hiệu")
	}
	// Nhật ký phòng có tạo/vào/bắt đầu/nộp/kết thúc.
	_, raw = getTok(t, srv.URL+"/api/rooms/list", tok)
	for _, ev := range []string{"tao-phong", "vao-phong", "bat-dau", "nop-bai", "ket-thuc"} {
		if !strings.Contains(string(raw), ev) {
			t.Fatalf("nhật ký thiếu sự kiện %s", ev)
		}
	}
	// Trang nhẹ /phong + QR.
	resp, err := http.Get(srv.URL + "/phong?code=" + code)
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("trang /phong lỗi: %v", err)
	}
	resp.Body.Close()
	resp, err = http.Get(srv.URL + "/api/rooms/qr?code=" + code)
	if err != nil || resp.StatusCode != 200 || resp.Header.Get("Content-Type") != "image/png" {
		t.Fatalf("QR phòng lỗi: %v", err)
	}
	resp.Body.Close()
}

func TestRoomAutoCloseAndExpiry(t *testing.T) {
	a, srv, tok := arenaServer(t)
	created := mustPost(t, srv.URL+"/api/rooms/create", tok, map[string]any{
		"subject": "anh", "count": 5, "minutes": 1})
	code := created["code"].(string)
	j := mustPost(t, srv.URL+"/api/rooms/join", "", map[string]any{"code": code, "name": "Em Một"})
	mustPost(t, srv.URL+"/api/rooms/start", "", map[string]any{"code": code, "host_token": created["host_token"]})
	// Giả lập hết giờ + quá ân hạn: state phải tự đóng phòng.
	a.mu.Lock()
	a.rooms[code].Deadline = time.Now().Add(-time.Minute)
	a.mu.Unlock()
	_, raw := getTok(t, srv.URL+"/api/rooms/state?code="+code+"&participant_id="+j["participant_id"].(string)+"&token="+j["token"].(string), "")
	if !strings.Contains(string(raw), `"status":"ket-thuc"`) {
		t.Fatalf("hết giờ phòng phải tự đóng: %s", raw)
	}
	// Phòng chờ quá 2 giờ: mã hết hạn.
	c2 := mustPost(t, srv.URL+"/api/rooms/create", tok, map[string]any{"subject": "anh", "count": 5, "minutes": 5})
	a.mu.Lock()
	a.rooms[c2["code"].(string)].CreatedAt = time.Now().Add(-3 * time.Hour)
	a.mu.Unlock()
	if c, _ := postTok(t, srv.URL+"/api/rooms/join", "", map[string]any{
		"code": c2["code"], "name": "Em Hai"}); c != 404 {
		t.Fatalf("mã hết hạn phải 404, được %d", c)
	}
	// Cấu trúc đề tham khảo: số câu/thời gian theo cấu trúc.
	c3 := mustPost(t, srv.URL+"/api/rooms/create", tok, map[string]any{
		"subject": "anh", "structure": "ha-noi"})
	room := c3["room"].(map[string]any)
	if room["question_count"].(float64) < 10 || room["minutes"].(float64) <= 0 {
		t.Fatalf("phòng cấu trúc tham khảo sai: %v", room)
	}
}

func TestDuelFlowSpeedScoring(t *testing.T) {
	a, srv, _ := arenaServer(t)
	created := mustPost(t, srv.URL+"/api/duels/create", "", map[string]any{
		"name": "An", "class": "9A1", "subject": "toan", "count": 5, "per_question_sec": 30})
	code := created["code"].(string)
	if len(code) != 6 {
		t.Fatalf("mã thách đấu phải 6 ký tự: %q", code)
	}
	p1 := map[string]string{"id": created["player_id"].(string), "token": created["token"].(string)}
	joined := mustPost(t, srv.URL+"/api/duels/join", "", map[string]any{
		"code": code, "name": "Bình", "class": "9A1"})
	p2 := map[string]string{"id": joined["player_id"].(string), "token": joined["token"].(string)}
	// Người thứ ba không vào được.
	if c, _ := postTok(t, srv.URL+"/api/duels/join", "", map[string]any{"code": code, "name": "Chi"}); c != 409 {
		t.Fatalf("trận đủ 2 người phải 409, được %d", c)
	}
	// Chơi hết 5 câu: An đúng hết trả lời ngay, Bình sai hết.
	for round := 0; round < 5; round++ {
		a.mu.Lock()
		d := a.duels[code]
		answer := ownAnswer(d.Questions[d.Round])
		a.mu.Unlock()
		// Không lộ đáp án câu đang đấu trong state (history chỉ câu đã xong).
		_, raw := getTok(t, fmt.Sprintf("%s/api/duels/state?code=%s&player_id=%s&token=%s",
			srv.URL, code, p1["id"], p1["token"]), "")
		var st struct {
			Duel struct {
				Question  publicQuestion `json:"question"`
				Remaining int            `json:"remaining_sec"`
				History   []any          `json:"history"`
			} `json:"duel"`
		}
		json.Unmarshal(raw, &st)
		if len(st.Duel.History) != round {
			t.Fatalf("history phải chỉ gồm câu đã xong: round %d history %d", round, len(st.Duel.History))
		}
		if st.Duel.Remaining <= 0 || st.Duel.Remaining > 30 {
			t.Fatalf("đồng hồ câu theo máy chủ sai: %d", st.Duel.Remaining)
		}
		r1 := mustPost(t, srv.URL+"/api/duels/answer", "", map[string]any{
			"code": code, "player_id": p1["id"], "token": p1["token"], "round": round, "given": answer})
		if r1["accepted"] != true {
			t.Fatal("phải nhận đáp án")
		}
		// Trả lời hai lần cùng câu bị chặn (nếu câu chưa chuyển).
		if c, _ := postTok(t, srv.URL+"/api/duels/answer", "", map[string]any{
			"code": code, "player_id": p1["id"], "token": p1["token"], "round": round, "given": answer}); c != 409 {
			t.Fatalf("trả lời hai lần phải 409, được %d", c)
		}
		mustPost(t, srv.URL+"/api/duels/answer", "", map[string]any{
			"code": code, "player_id": p2["id"], "token": p2["token"], "round": round, "given": ""})
	}
	_, raw := getTok(t, fmt.Sprintf("%s/api/duels/state?code=%s&player_id=%s&token=%s",
		srv.URL, code, p1["id"], p1["token"]), "")
	var fin struct {
		Duel struct {
			Status  string `json:"status"`
			Winner  string `json:"winner"`
			Players []struct {
				Name   string `json:"name"`
				Score  int    `json:"score"`
				Reward int    `json:"reward"`
			} `json:"players"`
			History []any `json:"history"`
		} `json:"duel"`
	}
	json.Unmarshal(raw, &fin)
	if fin.Duel.Status != "ket-thuc" || fin.Duel.Winner != "An" {
		t.Fatalf("kết quả trận sai: %+v", fin.Duel)
	}
	// Đúng nhanh: mỗi câu >100 điểm (100 + thưởng tốc độ), 5 câu >500.
	if fin.Duel.Players[0].Score <= 500 || fin.Duel.Players[0].Reward != 50 {
		t.Fatalf("điểm tốc độ/thưởng thắng sai: %+v", fin.Duel.Players[0])
	}
	if fin.Duel.Players[1].Score != 0 || fin.Duel.Players[1].Reward != 10 {
		t.Fatalf("điểm người thua sai: %+v", fin.Duel.Players[1])
	}
	if len(fin.Duel.History) != 5 {
		t.Fatalf("history cuối trận phải 5 câu: %d", len(fin.Duel.History))
	}
	// Điểm thưởng tích lũy vào bảng xếp hạng.
	_, raw = getTok(t, srv.URL+"/api/arena/leaderboard", "")
	if !strings.Contains(string(raw), `"name":"An"`) || !strings.Contains(string(raw), `"points":50`) {
		t.Fatalf("bảng xếp hạng thiếu điểm thưởng thi đấu: %s", raw)
	}
}

func TestDuelTimeoutAdvanceAndExpiry(t *testing.T) {
	a, srv, _ := arenaServer(t)
	created := mustPost(t, srv.URL+"/api/duels/create", "", map[string]any{
		"name": "An", "subject": "anh", "count": 5, "per_question_sec": 10})
	code := created["code"].(string)
	mustPost(t, srv.URL+"/api/duels/join", "", map[string]any{"code": code, "name": "Bình"})
	// Hết giờ câu 1 không ai trả lời -> tự sang câu 2.
	a.mu.Lock()
	a.duels[code].Deadline = time.Now().Add(-time.Second)
	a.mu.Unlock()
	_, raw := getTok(t, srv.URL+"/api/duels/state?code="+code, "")
	if !strings.Contains(string(raw), `"round":1`) {
		t.Fatalf("hết giờ câu phải tự chuyển câu: %s", raw)
	}
	// Trận chờ quá 30 phút hết hạn.
	c2 := mustPost(t, srv.URL+"/api/duels/create", "", map[string]any{
		"name": "Chi", "subject": "anh", "count": 5})
	a.mu.Lock()
	a.duels[c2["code"].(string)].CreatedAt = time.Now().Add(-time.Hour)
	a.mu.Unlock()
	if c, _ := postTok(t, srv.URL+"/api/duels/join", "", map[string]any{
		"code": c2["code"], "name": "Dũng"}); c != 404 {
		t.Fatalf("mã thách đấu hết hạn phải 404, được %d", c)
	}
	// Điểm tốc độ: trả lời ngay ~200, sát giờ ~100, sai 0.
	now := time.Now()
	if got := duelScorePoints(1, now, now.Add(30*time.Second), 30); got != 200 {
		t.Fatalf("đúng ngay phải 200, được %d", got)
	}
	if got := duelScorePoints(1, now, now, 30); got != 100 {
		t.Fatalf("đúng sát giờ phải 100, được %d", got)
	}
	if got := duelScorePoints(0, now, now.Add(30*time.Second), 30); got != 0 {
		t.Fatalf("sai phải 0, được %d", got)
	}
}

func TestHotSeatAndOldDataKept(t *testing.T) {
	a, srv, tok := arenaServer(t)
	// Hồ sơ + tiến độ cũ.
	mustPost(t, srv.URL+"/api/student", "", map[string]any{"name": "Học Sinh Cũ"})
	created := mustPost(t, srv.URL+"/api/duels/hotseat", "", map[string]any{
		"name1": "An", "name2": "Bình", "class": "9A2", "subject": "toan", "count": 5, "per_question_sec": 30})
	if len(created["questions"].([]any)) != 5 {
		t.Fatal("hot-seat phải có 5 câu")
	}
	rawQ, _ := json.Marshal(created)
	if strings.Contains(string(rawQ), `"answer"`) {
		t.Fatal("hot-seat không được gửi đáp án trước khi chấm")
	}
	a.mu.Lock()
	h := a.hotseats[created["id"].(string)]
	ans1 := []map[string]any{}
	ans2 := []map[string]any{}
	for _, q := range h.Questions {
		ans1 = append(ans1, map[string]any{"given": ownAnswer(q), "used_sec": 3})
		ans2 = append(ans2, map[string]any{"given": "", "used_sec": 3})
	}
	a.mu.Unlock()
	res := mustPost(t, srv.URL+"/api/duels/hotseat/submit", "", map[string]any{
		"id": created["id"], "token": created["token"],
		"answers": []any{ans1, ans2}})
	if res["winner"] != "An" {
		t.Fatalf("hot-seat người thắng sai: %v", res)
	}
	scores := res["scores"].([]any)
	if scores[0].(float64) <= 500 || scores[1].(float64) != 0 {
		t.Fatalf("điểm hot-seat sai: %v", scores)
	}
	// Chấm hai lần bị chặn.
	if c, _ := postTok(t, srv.URL+"/api/duels/hotseat/submit", "", map[string]any{
		"id": created["id"], "token": created["token"], "answers": []any{ans1, ans2}}); c != 409 {
		t.Fatalf("chấm hot-seat hai lần phải 409, được %d", c)
	}
	// Tiến độ cũ + điểm thưởng cùng tồn tại; sao lưu kèm điểm thưởng.
	_, raw := getTok(t, srv.URL+"/api/bootstrap", "")
	if !strings.Contains(string(raw), "Học Sinh Cũ") || !strings.Contains(string(raw), `"version":"0.7.0"`) {
		t.Fatal("tiến độ cũ/version sai sau nâng cấp")
	}
	_, raw = getTok(t, srv.URL+"/api/backup/export", tok)
	if !strings.Contains(string(raw), `"arena_scores"`) || !strings.Contains(string(raw), `"name":"An"`) {
		t.Fatal("sao lưu phải kèm điểm thưởng")
	}
	// Huy hiệu theo mốc.
	b := badgesForArena(ArenaScore{Points: 1000, Wins: 20, Games: 30})
	if len(b) < 5 {
		t.Fatalf("huy hiệu mốc cao thiếu: %v", b)
	}
}

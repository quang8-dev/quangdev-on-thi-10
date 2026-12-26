package main

// v0.5 — Phòng thi trực tuyến cùng mạng + Thi đấu 1-1 theo chuyên đề.
//
// Phòng thi: giáo viên (quản trị) tạo phòng mã 6 ký tự, chọn môn/chuyên
// đề/số câu/thời gian hoặc cấu trúc đề tham khảo; học sinh vào bằng mã +
// tên từ trình duyệt điện thoại/máy tính cùng Wi-Fi qua trang nhẹ /phong
// (không cần hồ sơ/mật khẩu), chủ phòng bấm bắt đầu đồng loạt, đồng hồ
// đếm ngược theo giờ máy chủ (client chỉ hiển thị remaining_sec máy chủ
// trả), nộp bài một lần, bảng xếp hạng cập nhật bằng polling 2 giây,
// hết giờ phòng tự đóng (ân hạn nộp 15 giây cho bài đang gửi dở).
//
// Thi đấu 1-1: tạo trận mã thách đấu 6 ký tự, hai người cùng bộ câu
// ngắn chấm tự động, từng câu bấm giờ đồng bộ máy chủ, điểm = đúng +
// thưởng tốc độ; hoặc chơi cùng máy hai lượt luân phiên (hot-seat, không
// cần mạng LAN — thời gian từng câu do trình duyệt đo, chỉ để vui).
// Điểm thưởng tích lũy + huy hiệu + bảng xếp hạng lớp/local lưu bền
// trong Store; phòng/trận đang chạy chỉ ở bộ nhớ (tắt app là đóng).
//
// An toàn: mã phòng/trận hết hạn (phòng chờ 2 giờ, kết quả giữ 2 giờ),
// giới hạn số người/phòng và số phòng/trận đồng thời, token riêng từng
// người tham gia + token chủ phòng, không gửi đáp án/lời giải cho client
// trước khi phòng kết thúc (thi đấu: chỉ lộ kết quả câu khi cả hai đã
// trả lời hoặc hết giờ câu), chống nộp hai lần, nhật ký phòng lưu bền.

import (
	"encoding/base64"
	"fmt"
	mathrand "math/rand"
	"net/http"
	"sort"
	"strings"
	"time"

	"quangdev-on-thi-10/internal/qrcode"
)

const (
	roomMaxParticipantsCap = 60
	roomMaxConcurrent      = 20
	duelMaxConcurrent      = 50
	roomWaitingTTL         = 2 * time.Hour
	roomResultTTL          = 2 * time.Hour
	roomSubmitGrace        = 15 * time.Second
	duelWaitingTTL         = 30 * time.Minute
	duelResultTTL          = 2 * time.Hour
	roomLogCap             = 500
)

// ---- Điểm thưởng / huy hiệu / nhật ký (lưu bền) ----

type ArenaScore struct {
	Name      string    `json:"name"`
	Class     string    `json:"class,omitempty"`
	Points    int       `json:"points"` // điểm thưởng tích lũy
	Wins      int       `json:"wins"`
	Games     int       `json:"games"`
	UpdatedAt time.Time `json:"updated_at"`
}

type RoomLogEntry struct {
	At     time.Time `json:"at"`
	Code   string    `json:"code"`
	Kind   string    `json:"kind"` // phong-thi | thi-dau | hot-seat
	Event  string    `json:"event"`
	Detail string    `json:"detail,omitempty"`
}

func badgesForArena(s ArenaScore) []string {
	var out []string
	if s.Games >= 1 {
		out = append(out, "🌱 Trận đầu tiên")
	}
	if s.Wins >= 1 {
		out = append(out, "🏆 Thắng đầu tiên")
	}
	if s.Wins >= 5 {
		out = append(out, "🔥 5 trận thắng")
	}
	if s.Wins >= 20 {
		out = append(out, "👑 20 trận thắng")
	}
	if s.Points >= 200 {
		out = append(out, "⭐ 200 điểm thưởng")
	}
	if s.Points >= 500 {
		out = append(out, "💎 500 điểm thưởng")
	}
	if s.Points >= 1000 {
		out = append(out, "🚀 1000 điểm thưởng")
	}
	if out == nil {
		out = []string{}
	}
	return out
}

// awardArenaLocked cộng điểm thưởng theo tên (+lớp nếu có). Gọi khi giữ mu.
func (a *App) awardArenaLocked(name, class string, points int, win bool, game bool) {
	name = strings.TrimSpace(name)
	if name == "" {
		return
	}
	class = strings.TrimSpace(class)
	for i := range a.store.ArenaScores {
		s := &a.store.ArenaScores[i]
		if strings.EqualFold(s.Name, name) && strings.EqualFold(s.Class, class) {
			s.Points += points
			if win {
				s.Wins++
			}
			if game {
				s.Games++
			}
			s.UpdatedAt = time.Now()
			return
		}
	}
	ns := ArenaScore{Name: name, Class: class, Points: points, UpdatedAt: time.Now()}
	if win {
		ns.Wins = 1
	}
	if game {
		ns.Games = 1
	}
	a.store.ArenaScores = append(a.store.ArenaScores, ns)
}

func (a *App) roomLogLocked(code, kind, event, detail string) {
	a.store.RoomLog = append(a.store.RoomLog, RoomLogEntry{
		At: time.Now(), Code: code, Kind: kind, Event: event, Detail: detail})
	if len(a.store.RoomLog) > roomLogCap {
		a.store.RoomLog = a.store.RoomLog[len(a.store.RoomLog)-roomLogCap:]
	}
}

func (a *App) arenaLeaderboard(w http.ResponseWriter, r *http.Request) {
	class := strings.TrimSpace(r.URL.Query().Get("class"))
	a.mu.Lock()
	defer a.mu.Unlock()
	rows := []map[string]any{}
	for _, s := range a.store.ArenaScores {
		if class != "" && !strings.EqualFold(s.Class, class) {
			continue
		}
		rows = append(rows, map[string]any{"name": s.Name, "class": s.Class,
			"points": s.Points, "wins": s.Wins, "games": s.Games, "badges": badgesForArena(s)})
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i]["points"] != rows[j]["points"] {
			return rows[i]["points"].(int) > rows[j]["points"].(int)
		}
		return rows[i]["wins"].(int) > rows[j]["wins"].(int)
	})
	classes := map[string]bool{}
	for _, s := range a.store.ArenaScores {
		if s.Class != "" {
			classes[s.Class] = true
		}
	}
	writeJSON(w, map[string]any{"leaderboard": rows, "classes": sortedKeys(classes)})
}

// ---- Phòng thi trực tuyến ----

type RoomParticipant struct {
	ID          string
	Name        string
	Class       string
	Token       string
	JoinedAt    time.Time
	Submitted   bool
	SubmittedAt time.Time
	DurationSec int
	Score10     float64
	Correct     int
	Total       int
	Answers     []AnswerRec // chỉ lộ cho chính em sau khi phòng kết thúc
	Reward      int
}

type ExamRoom struct {
	Code        string
	HostToken   string
	Title       string
	Subject     string
	Topic       string
	Structure   string
	Minutes     int
	MaxPeople   int
	Questions   []ExamQuestion
	Status      string // cho | dang-thi | ket-thuc
	CreatedAt   time.Time
	StartedAt   time.Time
	Deadline    time.Time
	FinishedAt  time.Time
	People      []*RoomParticipant
	RewardGiven bool
}

func (a *App) ensureArenaLocked() {
	if a.rooms == nil {
		a.rooms = map[string]*ExamRoom{}
	}
	if a.duels == nil {
		a.duels = map[string]*Duel{}
	}
	if a.hotseats == nil {
		a.hotseats = map[string]*HotSeat{}
	}
}

// purgeArenaLocked dọn phòng/trận hết hạn; phòng đang thi quá giờ thì tự
// đóng + trao thưởng. Gọi ở đầu mọi handler arena (lazy, không cần goroutine).
func (a *App) purgeArenaLocked(now time.Time) {
	a.ensureArenaLocked()
	for code, rm := range a.rooms {
		switch rm.Status {
		case "cho":
			if now.After(rm.CreatedAt.Add(roomWaitingTTL)) {
				a.roomLogLocked(code, "phong-thi", "het-han-cho", "Phòng chờ quá 2 giờ, mã hết hạn")
				delete(a.rooms, code)
			}
		case "dang-thi":
			if now.After(rm.Deadline.Add(roomSubmitGrace)) {
				a.finishRoomLocked(rm, now, "het-gio")
			}
		case "ket-thuc":
			if now.After(rm.FinishedAt.Add(roomResultTTL)) {
				delete(a.rooms, code)
			}
		}
	}
	for code, d := range a.duels {
		a.advanceDuelLocked(d, now)
		switch d.Status {
		case "cho":
			if now.After(d.CreatedAt.Add(duelWaitingTTL)) {
				a.roomLogLocked(code, "thi-dau", "het-han-cho", "Trận chờ quá 30 phút, mã thách đấu hết hạn")
				delete(a.duels, code)
			}
		case "ket-thuc":
			if now.After(d.FinishedAt.Add(duelResultTTL)) {
				delete(a.duels, code)
			}
		}
	}
	for id, h := range a.hotseats {
		if now.After(h.CreatedAt.Add(2 * time.Hour)) {
			delete(a.hotseats, id)
		}
	}
}

func (a *App) newArenaCodeLocked() string {
	for {
		code := genCode("")[0:6]
		if _, ok := a.rooms[code]; ok {
			continue
		}
		if _, ok := a.duels[code]; ok {
			continue
		}
		return code
	}
}

func clampInt(v, lo, hi, def int) int {
	if v == 0 {
		v = def
	}
	if v < lo {
		v = lo
	}
	if v > hi {
		v = hi
	}
	return v
}

func (a *App) roomCreate(w http.ResponseWriter, r *http.Request) {
	if !a.requireManage(w, r) {
		return
	}
	var in struct {
		Title     string `json:"title"`
		Subject   string `json:"subject"`
		Topic     string `json:"topic"`
		Level     string `json:"level"`
		Count     int    `json:"count"`
		Minutes   int    `json:"minutes"`
		Structure string `json:"structure"` // tuy-chon | chung | ha-noi | ...
		MaxPeople int    `json:"max_people"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, "Dữ liệu không hợp lệ")
		return
	}
	if subjectNames[in.Subject] == "" {
		writeErr(w, 400, "Chọn môn: Toán, Ngữ văn hoặc Tiếng Anh")
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now()
	a.purgeArenaLocked(now)
	if len(a.rooms) >= roomMaxConcurrent {
		writeErr(w, 429, fmt.Sprintf("Đang có %d phòng mở, đóng bớt phòng cũ rồi tạo tiếp", len(a.rooms)))
		return
	}
	rng := mathrand.New(mathrand.NewSource(now.UnixNano()))
	pool := a.allQuestions()
	var eqs []ExamQuestion
	minutes := clampInt(in.Minutes, 1, 180, 15)
	structure := in.Structure
	if structure == "" {
		structure = "tuy-chon"
	}
	if structure != "tuy-chon" {
		var spec examSpec
		eqs, spec = buildExamStructure(pool, in.Subject, structure, rng)
		if in.Minutes == 0 {
			minutes = spec.Minutes
		}
	} else {
		count := clampInt(in.Count, 5, 60, 20)
		// Phòng thi chấm tự động là chính: câu ngắn; Văn cho phép tự luận
		// tự chấm theo rubric như thi thử.
		types := shortTypeSet()
		if in.Subject == "van" {
			types = nil
		}
		qs := pickQuestions(filterQuestions(pool, in.Subject, in.Topic, in.Level, types), count, rng)
		for _, q := range qs {
			eqs = append(eqs, ExamQuestion{q, 10.0 / float64(len(qs))})
		}
		eqs = reorderGroups(eqs)
	}
	if len(eqs) == 0 {
		writeErr(w, 400, "Không có câu hỏi phù hợp lựa chọn (thử bỏ lọc chuyên đề/mức độ)")
		return
	}
	title := strings.TrimSpace(in.Title)
	if title == "" {
		title = "Phòng thi " + subjectNames[in.Subject]
	}
	rm := &ExamRoom{
		Code: a.newArenaCodeLocked(), HostToken: randID("host-"),
		Title: title, Subject: in.Subject, Topic: in.Topic, Structure: structure,
		Minutes: minutes, MaxPeople: clampInt(in.MaxPeople, 2, roomMaxParticipantsCap, 40),
		Questions: eqs, Status: "cho", CreatedAt: now,
	}
	a.rooms[rm.Code] = rm
	a.roomLogLocked(rm.Code, "phong-thi", "tao-phong",
		fmt.Sprintf("%s · %s · %d câu · %d phút · tối đa %d em", title, subjectNames[in.Subject], len(eqs), minutes, rm.MaxPeople))
	a.saveLocked()
	writeJSON(w, map[string]any{"ok": true, "code": rm.Code, "host_token": rm.HostToken,
		"join_path": "/phong?code=" + rm.Code, "room": a.roomStateLocked(rm, nil, true, now)})
}

func (rm *ExamRoom) participant(pid, token string) *RoomParticipant {
	for _, p := range rm.People {
		if p.ID == pid && token != "" && p.Token == token {
			return p
		}
	}
	return nil
}

// roomRanking: đã nộp xếp theo điểm giảm, thời gian làm tăng; chưa nộp ở cuối.
func roomRanking(rm *ExamRoom) []*RoomParticipant {
	out := append([]*RoomParticipant(nil), rm.People...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Submitted != out[j].Submitted {
			return out[i].Submitted
		}
		if out[i].Submitted && out[j].Submitted {
			if out[i].Score10 != out[j].Score10 {
				return out[i].Score10 > out[j].Score10
			}
			return out[i].DurationSec < out[j].DurationSec
		}
		return out[i].JoinedAt.Before(out[j].JoinedAt)
	})
	return out
}

// roomStateLocked: trạng thái phòng cho polling. Không chứa đáp án; câu
// hỏi chỉ gửi khi đang thi (hoặc đã kết thúc để xem lại đề), kết quả chi
// tiết từng câu chỉ cho chính học sinh sau khi phòng kết thúc.
func (a *App) roomStateLocked(rm *ExamRoom, me *RoomParticipant, isHost bool, now time.Time) map[string]any {
	remaining := 0
	if rm.Status == "dang-thi" {
		remaining = int(rm.Deadline.Sub(now).Seconds())
		if remaining < 0 {
			remaining = 0
		}
	}
	rank := []map[string]any{}
	submitted := 0
	for i, p := range roomRanking(rm) {
		row := map[string]any{"rank": i + 1, "name": p.Name, "class": p.Class,
			"submitted": p.Submitted}
		if p.Submitted {
			submitted++
			row["score10"] = p.Score10
			row["correct"] = p.Correct
			row["total"] = p.Total
			row["duration_sec"] = p.DurationSec
		}
		if rm.Status == "ket-thuc" {
			row["reward"] = p.Reward
		}
		rank = append(rank, row)
	}
	out := map[string]any{
		"code": rm.Code, "title": rm.Title, "subject": rm.Subject,
		"subject_name": subjectNames[rm.Subject], "topic": rm.Topic,
		"structure": rm.Structure, "minutes": rm.Minutes, "status": rm.Status,
		"question_count": len(rm.Questions), "max_people": rm.MaxPeople,
		"people": len(rm.People), "submitted_count": submitted,
		"server_now": now.Unix(), "remaining_sec": remaining,
		"ranking": rank,
	}
	if !rm.StartedAt.IsZero() {
		out["started_at"] = rm.StartedAt.Unix()
		out["deadline"] = rm.Deadline.Unix()
	}
	if rm.Status == "cho" {
		out["expires_at"] = rm.CreatedAt.Add(roomWaitingTTL).Unix()
	}
	if isHost {
		out["is_host"] = true
	}
	// Câu hỏi: chỉ người trong phòng/chủ phòng, khi đã bắt đầu.
	if (me != nil || isHost) && rm.Status != "cho" {
		qs := []publicQuestion{}
		for _, eq := range rm.Questions {
			qs = append(qs, a.publicQ(eq))
		}
		out["questions"] = qs
	}
	if me != nil {
		mine := map[string]any{"id": me.ID, "name": me.Name, "class": me.Class, "submitted": me.Submitted}
		if me.Submitted {
			mine["score10"] = me.Score10
			mine["correct"] = me.Correct
			mine["total"] = me.Total
			mine["duration_sec"] = me.DurationSec
		}
		if rm.Status == "ket-thuc" {
			mine["reward"] = me.Reward
			review := []map[string]any{}
			byID := map[string]AnswerRec{}
			for _, rec := range me.Answers {
				byID[rec.QuestionID] = rec
			}
			for _, eq := range rm.Questions {
				rec := byID[eq.Question.ID]
				review = append(review, map[string]any{
					"question": a.publicQ(eq), "given": rec.Given, "correct": rec.Correct,
					"points": rec.Points, "max_points": rec.MaxPoints,
					"answer": eq.Question.Answer, "explanation": eq.Question.Explanation})
			}
			mine["review"] = review
		}
		out["me"] = mine
	}
	return out
}

func (a *App) roomJoin(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Code  string `json:"code"`
		Name  string `json:"name"`
		Class string `json:"class"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, "Dữ liệu không hợp lệ")
		return
	}
	in.Name = strings.TrimSpace(in.Name)
	if len([]rune(in.Name)) < 2 || len([]rune(in.Name)) > 60 {
		writeErr(w, 400, "Nhập tên học sinh (2–60 ký tự)")
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now()
	a.purgeArenaLocked(now)
	rm := a.rooms[strings.ToUpper(strings.TrimSpace(in.Code))]
	if rm == nil {
		writeErr(w, 404, "Không thấy phòng với mã này (mã có thể đã hết hạn). Kiểm tra lại mã 6 ký tự.")
		return
	}
	if rm.Status != "cho" {
		writeErr(w, 409, "Phòng đã bắt đầu thi hoặc đã kết thúc, không vào thêm được")
		return
	}
	if len(rm.People) >= rm.MaxPeople {
		writeErr(w, 429, fmt.Sprintf("Phòng đã đủ %d em", rm.MaxPeople))
		return
	}
	for _, p := range rm.People {
		if strings.EqualFold(p.Name, in.Name) {
			writeErr(w, 409, "Tên này đã có trong phòng. Thêm số/lớp vào tên (ví dụ: "+in.Name+" 9A) hoặc dùng máy đã vào trước đó.")
			return
		}
	}
	p := &RoomParticipant{ID: randID("hs-"), Name: in.Name,
		Class: strings.TrimSpace(in.Class), Token: randID("tok-"), JoinedAt: now}
	rm.People = append(rm.People, p)
	a.roomLogLocked(rm.Code, "phong-thi", "vao-phong", p.Name)
	a.saveLocked()
	writeJSON(w, map[string]any{"ok": true, "participant_id": p.ID, "token": p.Token,
		"room": a.roomStateLocked(rm, p, false, now)})
}

func (a *App) roomState(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now()
	a.purgeArenaLocked(now)
	rm := a.rooms[strings.ToUpper(strings.TrimSpace(q.Get("code")))]
	if rm == nil {
		writeErr(w, 404, "Phòng không tồn tại hoặc mã đã hết hạn")
		return
	}
	isHost := q.Get("host_token") != "" && q.Get("host_token") == rm.HostToken
	me := rm.participant(q.Get("participant_id"), q.Get("token"))
	if me == nil && !isHost {
		// Khách chưa vào: chỉ xem thông tin cơ bản + số người (để trang
		// /phong hiện tên phòng trước khi nhập tên), không có câu hỏi.
		writeJSON(w, map[string]any{"room": a.roomStateLocked(rm, nil, false, now)})
		return
	}
	writeJSON(w, map[string]any{"room": a.roomStateLocked(rm, me, isHost, now)})
}

// roomHostAction dùng chung start/close: cần token chủ phòng hoặc quản trị.
func (a *App) roomHostAction(w http.ResponseWriter, r *http.Request, action string) {
	var in struct {
		Code      string `json:"code"`
		HostToken string `json:"host_token"`
	}
	readJSON(r, &in)
	admin := a.isAdmin(r)
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now()
	a.purgeArenaLocked(now)
	rm := a.rooms[strings.ToUpper(strings.TrimSpace(in.Code))]
	if rm == nil {
		writeErr(w, 404, "Phòng không tồn tại hoặc mã đã hết hạn")
		return
	}
	if !admin && (in.HostToken == "" || in.HostToken != rm.HostToken) {
		writeErr(w, 401, "Cần token chủ phòng hoặc đăng nhập quản trị")
		return
	}
	switch action {
	case "start":
		if rm.Status != "cho" {
			writeErr(w, 409, "Phòng đã bắt đầu hoặc đã kết thúc")
			return
		}
		if len(rm.People) == 0 {
			writeErr(w, 400, "Chưa có học sinh nào vào phòng")
			return
		}
		rm.Status = "dang-thi"
		rm.StartedAt = now
		rm.Deadline = now.Add(time.Duration(rm.Minutes) * time.Minute)
		a.roomLogLocked(rm.Code, "phong-thi", "bat-dau",
			fmt.Sprintf("%d em · %d phút", len(rm.People), rm.Minutes))
	case "close":
		if rm.Status == "ket-thuc" {
			writeErr(w, 409, "Phòng đã kết thúc")
			return
		}
		a.finishRoomLocked(rm, now, "chu-phong-dong")
	}
	a.saveLocked()
	writeJSON(w, map[string]any{"ok": true, "room": a.roomStateLocked(rm, nil, true, now)})
}

func (a *App) roomStart(w http.ResponseWriter, r *http.Request) { a.roomHostAction(w, r, "start") }
func (a *App) roomClose(w http.ResponseWriter, r *http.Request) { a.roomHostAction(w, r, "close") }

// finishRoomLocked đóng phòng + trao điểm thưởng một lần (top 1/2/3:
// 30/20/10, em đã nộp còn lại 5). Em chưa nộp tính 0, không thưởng.
func (a *App) finishRoomLocked(rm *ExamRoom, now time.Time, reason string) {
	if rm.Status == "ket-thuc" {
		return
	}
	rm.Status = "ket-thuc"
	rm.FinishedAt = now
	if !rm.RewardGiven {
		rm.RewardGiven = true
		rewards := []int{30, 20, 10}
		rank := 0
		for _, p := range roomRanking(rm) {
			if !p.Submitted {
				continue
			}
			rank++
			pts := 5
			if rank <= 3 {
				pts = rewards[rank-1]
			}
			p.Reward = pts
			a.awardArenaLocked(p.Name, p.Class, pts, rank == 1, true)
		}
	}
	a.roomLogLocked(rm.Code, "phong-thi", "ket-thuc",
		fmt.Sprintf("Lý do: %s · %d/%d em đã nộp", reason,
			func() int {
				n := 0
				for _, p := range rm.People {
					if p.Submitted {
						n++
					}
				}
				return n
			}(),
			len(rm.People)))
	a.saveLocked()
}

func (a *App) roomSubmit(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Code          string       `json:"code"`
		ParticipantID string       `json:"participant_id"`
		Token         string       `json:"token"`
		Answers       []Submission `json:"answers"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, "Dữ liệu không hợp lệ")
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now()
	a.purgeArenaLocked(now)
	rm := a.rooms[strings.ToUpper(strings.TrimSpace(in.Code))]
	if rm == nil {
		writeErr(w, 404, "Phòng không tồn tại hoặc mã đã hết hạn")
		return
	}
	me := rm.participant(in.ParticipantID, in.Token)
	if me == nil {
		writeErr(w, 401, "Phiên vào phòng không hợp lệ, vào lại bằng mã phòng")
		return
	}
	if me.Submitted {
		writeErr(w, 409, "Em đã nộp bài rồi, không nộp lần hai được")
		return
	}
	if rm.Status != "dang-thi" {
		writeErr(w, 409, "Phòng chưa bắt đầu hoặc đã đóng, không nộp được")
		return
	}
	// Chỉ chấm đúng bộ câu của phòng, điểm tối đa theo đề đã phát
	// (không tin điểm/câu client gửi thêm).
	points := map[string]float64{}
	for _, eq := range rm.Questions {
		points[eq.Question.ID] = eq.Points
	}
	subs := []Submission{}
	seen := map[string]bool{}
	for _, s := range in.Answers {
		if pts, ok := points[s.QuestionID]; ok && !seen[s.QuestionID] {
			seen[s.QuestionID] = true
			subs = append(subs, Submission{QuestionID: s.QuestionID, Given: s.Given,
				SelfScore: s.SelfScore, Points: pts})
		}
	}
	for _, eq := range rm.Questions {
		if !seen[eq.Question.ID] {
			subs = append(subs, Submission{QuestionID: eq.Question.ID, Points: eq.Points})
		}
	}
	recs, score, correct := a.gradeAttempt(subs)
	me.Submitted = true
	me.SubmittedAt = now
	me.DurationSec = int(now.Sub(rm.StartedAt).Seconds())
	if me.DurationSec < 0 {
		me.DurationSec = 0
	}
	me.Score10, me.Correct, me.Total, me.Answers = score, correct, len(recs), recs
	a.roomLogLocked(rm.Code, "phong-thi", "nop-bai",
		fmt.Sprintf("%s · %.2f điểm · đúng %d/%d", me.Name, score, correct, len(recs)))
	// Trùng tên hồ sơ học sinh sẵn có (duy nhất) thì ghi vào tiến độ.
	var match *Student
	for i := range a.store.Students {
		if strings.EqualFold(a.store.Students[i].Name, me.Name) {
			if match != nil {
				match = nil
				break
			}
			match = &a.store.Students[i]
		}
	}
	if match != nil {
		a.store.Attempts = append(a.store.Attempts, Attempt{
			ID: randID("bai-"), StudentID: match.ID, Kind: "phong-thi",
			Subject: rm.Subject, Topic: rm.Topic, StartedAt: rm.StartedAt,
			FinishedAt: now, DurationSec: me.DurationSec, Score10: score,
			Correct: correct, Total: len(recs), Answers: recs})
		a.updateWrongBookLocked(match.ID, recs, now)
	}
	// Cả phòng nộp xong thì đóng luôn, khỏi chờ hết giờ.
	all := len(rm.People) > 0
	for _, p := range rm.People {
		if !p.Submitted {
			all = false
		}
	}
	if all {
		a.finishRoomLocked(rm, now, "tat-ca-da-nop")
	}
	a.saveLocked()
	writeJSON(w, map[string]any{"ok": true, "room": a.roomStateLocked(rm, me, false, now)})
}

func (a *App) roomsList(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w, r) {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now()
	a.purgeArenaLocked(now)
	rooms := []map[string]any{}
	for _, rm := range a.rooms {
		rooms = append(rooms, a.roomStateLocked(rm, nil, true, now))
	}
	sort.Slice(rooms, func(i, j int) bool { return rooms[i]["code"].(string) < rooms[j]["code"].(string) })
	log := a.store.RoomLog
	if len(log) > 100 {
		log = log[len(log)-100:]
	}
	writeJSON(w, map[string]any{"rooms": rooms, "log": log})
}

// roomQR: ảnh QR đường vào phòng theo Host của request (IP LAN máy chủ),
// học sinh quét bằng camera điện thoại mở thẳng trang /phong?code=...
func (a *App) roomQR(w http.ResponseWriter, r *http.Request) {
	code := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("code")))
	a.mu.Lock()
	a.purgeArenaLocked(time.Now())
	_, ok := a.rooms[code]
	a.mu.Unlock()
	if !ok {
		writeErr(w, 404, "Phòng không tồn tại hoặc mã đã hết hạn")
		return
	}
	url := "http://" + r.Host + "/phong?code=" + code
	png, err := qrcode.Encode(url, qrcode.Medium, 320)
	if err != nil {
		writeErr(w, 500, "Không tạo được QR")
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Write(png)
}

// ---- Thi đấu 1-1 qua mã thách đấu ----

type DuelPlayer struct {
	ID      string
	Name    string
	Class   string
	Token   string
	Score   int // điểm trận (đúng + tốc độ)
	Correct int
	Reward  int
}

type DuelAnswer struct {
	Given   string
	At      time.Time
	Ratio   float64
	Points  int
	Correct bool
}

type Duel struct {
	Code        string
	Subject     string
	Topic       string
	PerQSec     int
	Questions   []Question
	Status      string // cho | dang-dau | ket-thuc
	CreatedAt   time.Time
	FinishedAt  time.Time
	Players     [2]*DuelPlayer
	Round       int // câu hiện tại 0-based
	RoundStart  time.Time
	Deadline    time.Time
	Answers     [][2]*DuelAnswer // theo câu, theo người chơi
	RewardGiven bool
	Winner      string // tên người thắng, "" = hòa/chưa xong
}

func duelPickQuestions(a *App, subject, topic string, count int, rng *mathrand.Rand) []Question {
	// Chỉ câu ngắn chấm tự động được ngay (không tự luận).
	return pickQuestions(filterQuestions(a.allQuestions(), subject, topic, "", shortTypeSet()), count, rng)
}

func (a *App) duelCreate(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name    string `json:"name"`
		Class   string `json:"class"`
		Subject string `json:"subject"`
		Topic   string `json:"topic"`
		Count   int    `json:"count"`
		PerQSec int    `json:"per_question_sec"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, "Dữ liệu không hợp lệ")
		return
	}
	in.Name = strings.TrimSpace(in.Name)
	if len([]rune(in.Name)) < 2 {
		writeErr(w, 400, "Nhập tên người thách đấu")
		return
	}
	if subjectNames[in.Subject] == "" {
		writeErr(w, 400, "Chọn môn thi đấu")
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now()
	a.purgeArenaLocked(now)
	if len(a.duels) >= duelMaxConcurrent {
		writeErr(w, 429, "Đang có quá nhiều trận mở, thử lại sau ít phút")
		return
	}
	rng := mathrand.New(mathrand.NewSource(now.UnixNano()))
	count := clampInt(in.Count, 5, 20, 10)
	qs := duelPickQuestions(a, in.Subject, in.Topic, count, rng)
	if len(qs) < 5 {
		writeErr(w, 400, "Chuyên đề này không đủ câu ngắn để thi đấu, chọn chuyên đề khác hoặc bỏ lọc")
		return
	}
	d := &Duel{Code: a.newArenaCodeLocked(), Subject: in.Subject, Topic: in.Topic,
		PerQSec: clampInt(in.PerQSec, 10, 120, 30), Questions: qs,
		Status: "cho", CreatedAt: now, Answers: make([][2]*DuelAnswer, len(qs))}
	d.Players[0] = &DuelPlayer{ID: randID("dv-"), Name: in.Name,
		Class: strings.TrimSpace(in.Class), Token: randID("tok-")}
	a.duels[d.Code] = d
	a.roomLogLocked(d.Code, "thi-dau", "tao-tran",
		fmt.Sprintf("%s thách đấu · %s · %d câu · %d giây/câu", in.Name, subjectNames[in.Subject], len(qs), d.PerQSec))
	a.saveLocked()
	writeJSON(w, map[string]any{"ok": true, "code": d.Code,
		"player_id": d.Players[0].ID, "token": d.Players[0].Token,
		"join_path": "/phong?duel=" + d.Code,
		"duel":      a.duelStateLocked(d, 0, now)})
}

func (d *Duel) playerIndex(pid, token string) int {
	for i, p := range d.Players {
		if p != nil && p.ID == pid && token != "" && p.Token == token {
			return i
		}
	}
	return -1
}

func (a *App) duelJoin(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Code  string `json:"code"`
		Name  string `json:"name"`
		Class string `json:"class"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, "Dữ liệu không hợp lệ")
		return
	}
	in.Name = strings.TrimSpace(in.Name)
	if len([]rune(in.Name)) < 2 {
		writeErr(w, 400, "Nhập tên người nhận thách đấu")
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now()
	a.purgeArenaLocked(now)
	d := a.duels[strings.ToUpper(strings.TrimSpace(in.Code))]
	if d == nil {
		writeErr(w, 404, "Không thấy trận với mã thách đấu này (mã có thể đã hết hạn)")
		return
	}
	if d.Status != "cho" || d.Players[1] != nil {
		writeErr(w, 409, "Trận đã đủ hai người hoặc đã kết thúc")
		return
	}
	if strings.EqualFold(d.Players[0].Name, in.Name) {
		writeErr(w, 409, "Tên trùng người thách đấu, thêm số/lớp vào tên")
		return
	}
	d.Players[1] = &DuelPlayer{ID: randID("dv-"), Name: in.Name,
		Class: strings.TrimSpace(in.Class), Token: randID("tok-")}
	d.Status = "dang-dau"
	d.Round = 0
	d.RoundStart = now
	d.Deadline = now.Add(time.Duration(d.PerQSec) * time.Second)
	a.roomLogLocked(d.Code, "thi-dau", "bat-dau",
		fmt.Sprintf("%s đấu %s", d.Players[0].Name, in.Name))
	a.saveLocked()
	writeJSON(w, map[string]any{"ok": true, "player_id": d.Players[1].ID,
		"token": d.Players[1].Token, "duel": a.duelStateLocked(d, 1, now)})
}

// duelScorePoints: đúng trọn = 100 + thưởng tốc độ tối đa 100 theo phần
// thời gian còn lại; đúng một phần tính theo tỉ lệ.
func duelScorePoints(ratio float64, answeredAt, deadline time.Time, perQSec int) int {
	if ratio <= 0 {
		return 0
	}
	remain := deadline.Sub(answeredAt).Seconds()
	if remain < 0 {
		remain = 0
	}
	if remain > float64(perQSec) {
		remain = float64(perQSec)
	}
	return int(ratio*100 + ratio*100*remain/float64(perQSec) + 0.5)
}

// advanceDuelLocked: hết giờ câu hiện tại hoặc cả hai đã trả lời thì sang
// câu tiếp; hết câu thì kết thúc + trao thưởng một lần.
func (a *App) advanceDuelLocked(d *Duel, now time.Time) {
	for d.Status == "dang-dau" {
		both := d.Answers[d.Round][0] != nil && d.Answers[d.Round][1] != nil
		if !both && now.Before(d.Deadline) {
			return
		}
		if d.Round >= len(d.Questions)-1 {
			a.finishDuelLocked(d, now)
			return
		}
		d.Round++
		// Câu mới tính giờ từ lúc chuyển câu (đồng bộ máy chủ); nếu cả
		// hai trả lời sớm thì câu sau bắt đầu ngay.
		d.RoundStart = now
		d.Deadline = now.Add(time.Duration(d.PerQSec) * time.Second)
	}
}

func (a *App) finishDuelLocked(d *Duel, now time.Time) {
	if d.Status == "ket-thuc" {
		return
	}
	d.Status = "ket-thuc"
	d.FinishedAt = now
	p0, p1 := d.Players[0], d.Players[1]
	if p0 == nil || p1 == nil {
		return
	}
	switch {
	case p0.Score > p1.Score:
		d.Winner = p0.Name
		p0.Reward, p1.Reward = 50, 10
	case p1.Score > p0.Score:
		d.Winner = p1.Name
		p1.Reward, p0.Reward = 50, 10
	default:
		d.Winner = ""
		p0.Reward, p1.Reward = 25, 25
	}
	if !d.RewardGiven {
		d.RewardGiven = true
		a.awardArenaLocked(p0.Name, p0.Class, p0.Reward, d.Winner == p0.Name && d.Winner != "", true)
		a.awardArenaLocked(p1.Name, p1.Class, p1.Reward, d.Winner == p1.Name && d.Winner != "", true)
	}
	a.roomLogLocked(d.Code, "thi-dau", "ket-thuc",
		fmt.Sprintf("%s %d — %d %s", p0.Name, p0.Score, p1.Score, p1.Name))
	a.saveLocked()
}

// duelStateLocked: không lộ đáp án câu đang đấu; kết quả từng câu đã xong
// (cả hai trả lời/hết giờ) mới hiện đáp án + điểm.
func (a *App) duelStateLocked(d *Duel, me int, now time.Time) map[string]any {
	players := []map[string]any{}
	for i, p := range d.Players {
		if p == nil {
			players = append(players, map[string]any{"name": "(đang chờ đối thủ)", "score": 0, "correct": 0})
			continue
		}
		row := map[string]any{"name": p.Name, "class": p.Class, "score": p.Score, "correct": p.Correct}
		if d.Status == "ket-thuc" {
			row["reward"] = p.Reward
		}
		if i == me {
			row["is_me"] = true
		}
		players = append(players, row)
	}
	out := map[string]any{
		"code": d.Code, "subject": d.Subject, "subject_name": subjectNames[d.Subject],
		"topic": d.Topic, "status": d.Status, "per_question_sec": d.PerQSec,
		"question_count": len(d.Questions), "players": players,
		"server_now": now.Unix(), "winner": d.Winner,
	}
	if d.Status == "cho" {
		out["expires_at"] = d.CreatedAt.Add(duelWaitingTTL).Unix()
	}
	if d.Status == "dang-dau" {
		remain := int(d.Deadline.Sub(now).Seconds())
		if remain < 0 {
			remain = 0
		}
		out["round"] = d.Round
		out["remaining_sec"] = remain
		out["deadline"] = d.Deadline.Unix()
		out["question"] = a.publicQ(ExamQuestion{d.Questions[d.Round], 1})
		out["answered"] = []bool{d.Answers[d.Round][0] != nil, d.Answers[d.Round][1] != nil}
		if me >= 0 {
			out["i_answered"] = d.Answers[d.Round][me] != nil
		}
	}
	// Lịch sử câu đã xong.
	history := []map[string]any{}
	last := d.Round
	if d.Status == "ket-thuc" {
		last = len(d.Questions)
	}
	for i := 0; i < last && i < len(d.Questions); i++ {
		row := map[string]any{"index": i, "question": a.publicQ(ExamQuestion{d.Questions[i], 1}),
			"answer": d.Questions[i].Answer, "explanation": d.Questions[i].Explanation}
		for pi := 0; pi < 2; pi++ {
			ans := d.Answers[i][pi]
			if ans == nil {
				row[fmt.Sprintf("p%d", pi)] = map[string]any{"given": "", "points": 0, "correct": false, "timeout": true}
			} else {
				row[fmt.Sprintf("p%d", pi)] = map[string]any{"given": ans.Given,
					"points": ans.Points, "correct": ans.Correct}
			}
		}
		history = append(history, row)
	}
	out["history"] = history
	return out
}

func (a *App) duelState(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now()
	a.purgeArenaLocked(now)
	d := a.duels[strings.ToUpper(strings.TrimSpace(q.Get("code")))]
	if d == nil {
		writeErr(w, 404, "Trận không tồn tại hoặc mã thách đấu đã hết hạn")
		return
	}
	me := d.playerIndex(q.Get("player_id"), q.Get("token"))
	writeJSON(w, map[string]any{"duel": a.duelStateLocked(d, me, now)})
}

func (a *App) duelAnswer(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Code     string `json:"code"`
		PlayerID string `json:"player_id"`
		Token    string `json:"token"`
		Round    int    `json:"round"`
		Given    string `json:"given"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, "Dữ liệu không hợp lệ")
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now()
	a.purgeArenaLocked(now)
	d := a.duels[strings.ToUpper(strings.TrimSpace(in.Code))]
	if d == nil {
		writeErr(w, 404, "Trận không tồn tại hoặc mã thách đấu đã hết hạn")
		return
	}
	me := d.playerIndex(in.PlayerID, in.Token)
	if me < 0 {
		writeErr(w, 401, "Phiên thi đấu không hợp lệ")
		return
	}
	if d.Status != "dang-dau" {
		writeErr(w, 409, "Trận chưa bắt đầu hoặc đã kết thúc")
		return
	}
	if in.Round != d.Round {
		writeErr(w, 409, "Câu này đã qua lượt (hết giờ hoặc cả hai đã trả lời)")
		return
	}
	if d.Answers[d.Round][me] != nil {
		writeErr(w, 409, "Em đã trả lời câu này rồi")
		return
	}
	q := d.Questions[d.Round]
	ratio, correct := gradeOne(q, in.Given, 0)
	pts := duelScorePoints(ratio, now, d.Deadline, d.PerQSec)
	d.Answers[d.Round][me] = &DuelAnswer{Given: in.Given, At: now, Ratio: ratio, Points: pts, Correct: correct}
	d.Players[me].Score += pts
	if correct {
		d.Players[me].Correct++
	}
	a.advanceDuelLocked(d, now)
	a.saveLocked()
	// Chỉ báo đã nhận; đúng/sai + đáp án hiện khi câu kết thúc (state).
	writeJSON(w, map[string]any{"ok": true, "accepted": true, "duel": a.duelStateLocked(d, me, now)})
}

// ---- Thi đấu cùng máy (hot-seat, không cần mạng) ----

type HotSeat struct {
	ID        string
	Token     string
	Subject   string
	Topic     string
	PerQSec   int
	Names     [2]string
	Classes   [2]string
	Questions []Question
	CreatedAt time.Time
	Done      bool
}

func (a *App) hotseatCreate(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name1   string `json:"name1"`
		Name2   string `json:"name2"`
		Class   string `json:"class"`
		Subject string `json:"subject"`
		Topic   string `json:"topic"`
		Count   int    `json:"count"`
		PerQSec int    `json:"per_question_sec"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, "Dữ liệu không hợp lệ")
		return
	}
	in.Name1, in.Name2 = strings.TrimSpace(in.Name1), strings.TrimSpace(in.Name2)
	if len([]rune(in.Name1)) < 2 || len([]rune(in.Name2)) < 2 || strings.EqualFold(in.Name1, in.Name2) {
		writeErr(w, 400, "Nhập tên hai người chơi khác nhau")
		return
	}
	if subjectNames[in.Subject] == "" {
		writeErr(w, 400, "Chọn môn thi đấu")
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now()
	a.purgeArenaLocked(now)
	rng := mathrand.New(mathrand.NewSource(now.UnixNano()))
	qs := duelPickQuestions(a, in.Subject, in.Topic, clampInt(in.Count, 5, 20, 10), rng)
	if len(qs) < 5 {
		writeErr(w, 400, "Chuyên đề này không đủ câu ngắn để thi đấu")
		return
	}
	h := &HotSeat{ID: randID("hsd-"), Token: randID("tok-"), Subject: in.Subject,
		Topic: in.Topic, PerQSec: clampInt(in.PerQSec, 10, 120, 30),
		Names:     [2]string{in.Name1, in.Name2},
		Classes:   [2]string{strings.TrimSpace(in.Class), strings.TrimSpace(in.Class)},
		Questions: qs, CreatedAt: now}
	a.hotseats[h.ID] = h
	pub := []publicQuestion{}
	for _, q := range qs {
		pub = append(pub, a.publicQ(ExamQuestion{q, 1}))
	}
	writeJSON(w, map[string]any{"ok": true, "id": h.ID, "token": h.Token,
		"per_question_sec": h.PerQSec, "questions": pub,
		"names": h.Names, "subject_name": subjectNames[h.Subject]})
}

func (a *App) hotseatSubmit(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ID      string `json:"id"`
		Token   string `json:"token"`
		Answers [2][]struct {
			Given   string `json:"given"`
			UsedSec int    `json:"used_sec"`
		} `json:"answers"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, "Dữ liệu không hợp lệ")
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now()
	a.purgeArenaLocked(now)
	h := a.hotseats[in.ID]
	if h == nil || in.Token == "" || h.Token != in.Token {
		writeErr(w, 404, "Trận cùng máy không tồn tại hoặc đã hết hạn, tạo trận mới")
		return
	}
	if h.Done {
		writeErr(w, 409, "Trận này đã chấm rồi")
		return
	}
	h.Done = true
	scores := [2]int{}
	corrects := [2]int{}
	detail := []map[string]any{}
	for i, q := range h.Questions {
		row := map[string]any{"index": i, "question": a.publicQ(ExamQuestion{q, 1}),
			"answer": q.Answer, "explanation": q.Explanation}
		for pi := 0; pi < 2; pi++ {
			given, used := "", h.PerQSec
			if i < len(in.Answers[pi]) {
				given = in.Answers[pi][i].Given
				used = clampInt(in.Answers[pi][i].UsedSec, 0, h.PerQSec, h.PerQSec)
			}
			ratio, correct := gradeOne(q, given, 0)
			pts := duelScorePoints(ratio, now, now.Add(time.Duration(h.PerQSec-used)*time.Second), h.PerQSec)
			scores[pi] += pts
			if correct {
				corrects[pi]++
			}
			row[fmt.Sprintf("p%d", pi)] = map[string]any{"given": given, "points": pts, "correct": correct}
		}
		detail = append(detail, row)
	}
	winner := ""
	rewards := [2]int{25, 25}
	if scores[0] > scores[1] {
		winner, rewards = h.Names[0], [2]int{50, 10}
	} else if scores[1] > scores[0] {
		winner, rewards = h.Names[1], [2]int{10, 50}
	}
	for pi := 0; pi < 2; pi++ {
		a.awardArenaLocked(h.Names[pi], h.Classes[pi], rewards[pi], winner == h.Names[pi] && winner != "", true)
	}
	a.roomLogLocked(h.ID, "hot-seat", "ket-thuc",
		fmt.Sprintf("%s %d — %d %s (cùng máy)", h.Names[0], scores[0], scores[1], h.Names[1]))
	a.saveLocked()
	writeJSON(w, map[string]any{"ok": true, "names": h.Names, "scores": scores,
		"corrects": corrects, "rewards": rewards, "winner": winner, "detail": detail})
}

// arenaQRData: QR dạng data URL cho giao diện chính (chủ phòng chiếu lên
// màn hình). URL dựng từ Host request nên đúng IP LAN học sinh dùng.
func arenaJoinURL(r *http.Request, code string, duel bool) string {
	kind := "code"
	if duel {
		kind = "duel"
	}
	return "http://" + r.Host + "/phong?" + kind + "=" + code
}

func arenaQRDataURL(url string) string {
	png, err := qrcode.Encode(url, qrcode.Medium, 320)
	if err != nil {
		return ""
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)
}

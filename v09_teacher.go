package main

// v0.9.0 (backend, tính năng 6/8/9) — Phòng thi chống gian lận cơ bản,
// báo cáo phụ huynh/giáo viên nâng cao, giáo viên nhập đề + trộn đề in.
//
// File này CHỈ đăng ký route qua registerV09Teacher; main.go/UI/Android do
// parent tích hợp. Trạng thái riêng lưu ở <dataDir>/v09-teacher.json
// (không sửa Store/arena.go): cấu hình giám sát phòng thi, nhật ký vi
// phạm, ngân hàng câu hỏi giáo viên nhập, đề đã trộn để in lại.
//
// GIỚI HẠN CHỐNG GIAN LẬN (nói rõ với giáo viên): đây là giám sát phía
// trình duyệt — client tự gửi sự kiện chuyển tab/mất focus/thoát toàn màn
// hình/copy/paste/chuột phải. Phần mềm KHÔNG khóa được hệ điều hành,
// KHÔNG chặn được thiết bị thứ hai (điện thoại khác), KHÔNG ngăn học sinh
// tắt JavaScript/sửa client để không gửi sự kiện. Nó chỉ ghi nhận + cảnh
// báo + tự nộp bài khi vượt ngưỡng để giáo viên có nhật ký đối chiếu;
// giám thị trực tiếp vẫn là biện pháp chính.
//
// Bảo mật: API giáo viên cần đăng nhập quản trị (X-Token, trang in nhận
// thêm ?token=). Sự kiện vi phạm cần đúng participant_id + token vào
// phòng. Báo cáo gửi email/Telegram dùng cấu hình ParentReport sẵn có
// (report.go); token/mật khẩu không bao giờ xuất hiện trong response/log
// (lỗi gửi được lọc bỏ bí mật). Zalo không có API gửi chính thức cho app
// này nên chỉ trả link + nội dung chia sẻ thủ công, không tự gửi.

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"compress/zlib"
	"encoding/base64"
	"encoding/csv"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	mathrand "math/rand"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf16"
)

const (
	v09TeacherFile       = "v09-teacher.json"
	v09MaxImportBytes    = 10 << 20 // 10MB/file nhập đề
	v09MaxImportText     = 2 << 20  // 2MB text trích xuất
	v09MaxImportQ        = 500      // câu tối đa một lần nhập
	v09MaxTeacherBank    = 5000
	v09MaxViolations     = 5000
	v09MaxGeneratedExams = 50
	v09DedupeWindow      = 1500 * time.Millisecond
)

const v09ProctorLimitation = "Giám sát cơ bản phía trình duyệt: ghi nhận sự kiện client gửi (chuyển tab/mất focus/thoát toàn màn hình/copy/paste/chuột phải), cảnh báo và tự nộp khi vượt ngưỡng. Không khóa được hệ điều hành, không chặn được điện thoại/thiết bị thứ hai, không ngăn được việc tắt JavaScript — giáo viên vẫn cần giám thị trực tiếp."

// ---- Trạng thái riêng v09-teacher.json ----

type v09ProctorConfig struct {
	RoomCode     string    `json:"room_code"`
	Enabled      bool      `json:"enabled"`
	WarnAt       int       `json:"warn_at"`        // từ lần vi phạm này: cảnh báo
	AutoSubmitAt int       `json:"auto_submit_at"` // 0 = không tự nộp, chỉ đánh dấu
	UpdatedAt    time.Time `json:"updated_at"`
}

type v09Violation struct {
	ID            string    `json:"id"`
	RoomCode      string    `json:"room_code"`
	ParticipantID string    `json:"participant_id"`
	Name          string    `json:"name"`
	Class         string    `json:"class,omitempty"`
	Type          string    `json:"type"` // tab-switch|blur|fullscreen-exit|copy|paste|context-menu
	Detail        string    `json:"detail,omitempty"`
	At            time.Time `json:"at"`
	CountAfter    int       `json:"count_after"`
	Action        string    `json:"action"` // ghi-nhan|canh-bao|tu-nop|danh-dau|sau-khi-nop
}

type v09ParticipantFlag struct {
	RoomCode       string         `json:"room_code"`
	ParticipantID  string         `json:"participant_id"`
	Name           string         `json:"name"`
	Class          string         `json:"class,omitempty"`
	Count          int            `json:"count"`
	ByType         map[string]int `json:"by_type"`
	Warned         bool           `json:"warned"`
	Flagged        bool           `json:"flagged"` // vượt ngưỡng tự nộp/đánh dấu
	AutoSubmitted  bool           `json:"auto_submitted"`
	LastAt         time.Time      `json:"last_at,omitempty"`
	LastGroup      string         `json:"last_group,omitempty"`
	LastGroupAt    time.Time      `json:"last_group_at,omitempty"`
	AutoSubmitNote string         `json:"auto_submit_note,omitempty"`
}

type v09TeacherQuestion struct {
	Question
	Source    string    `json:"source,omitempty"` // tên file/lần nhập
	ImportID  string    `json:"import_id,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type v09GeneratedExam struct {
	ID        string     `json:"id"`
	Title     string     `json:"title"`
	Subject   string     `json:"subject"`
	Topic     string     `json:"topic,omitempty"`
	Seed      int64      `json:"seed"`
	Minutes   int        `json:"minutes"`
	Source    string     `json:"source"` // teacher|builtin|all
	Questions []Question `json:"questions"`
	CreatedAt time.Time  `json:"created_at"`
}

type v09TeacherStore struct {
	ProctorConfigs map[string]v09ProctorConfig    `json:"proctor_configs"`
	Flags          map[string]*v09ParticipantFlag `json:"flags"` // code|participant_id
	Violations     []v09Violation                 `json:"violations"`
	Questions      []v09TeacherQuestion           `json:"questions"`
	Exams          []v09GeneratedExam             `json:"exams"`
}

func v09EmptyTeacherStore() *v09TeacherStore {
	return &v09TeacherStore{
		ProctorConfigs: map[string]v09ProctorConfig{},
		Flags:          map[string]*v09ParticipantFlag{},
		Violations:     []v09Violation{},
		Questions:      []v09TeacherQuestion{},
		Exams:          []v09GeneratedExam{},
	}
}

// v09LoadTeacherLocked đọc v09-teacher.json; gọi khi đang giữ a.mu.
// File hỏng trả lỗi (không tự xóa/ghi đè dữ liệu giáo viên).
func (a *App) v09LoadTeacherLocked() (*v09TeacherStore, error) {
	st := v09EmptyTeacherStore()
	raw, err := os.ReadFile(filepath.Join(a.dataDir, v09TeacherFile))
	if err != nil {
		if os.IsNotExist(err) {
			return st, nil
		}
		return nil, err
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return st, nil
	}
	if err := json.Unmarshal(raw, st); err != nil {
		return nil, fmt.Errorf("file %s hỏng (%v) — sao lưu/đổi tên file này rồi thử lại", v09TeacherFile, err)
	}
	if st.ProctorConfigs == nil {
		st.ProctorConfigs = map[string]v09ProctorConfig{}
	}
	if st.Flags == nil {
		st.Flags = map[string]*v09ParticipantFlag{}
	}
	if st.Violations == nil {
		st.Violations = []v09Violation{}
	}
	if st.Questions == nil {
		st.Questions = []v09TeacherQuestion{}
	}
	if st.Exams == nil {
		st.Exams = []v09GeneratedExam{}
	}
	return st, nil
}

// v09SaveTeacherLocked ghi nguyên tử; gọi khi đang giữ a.mu.
func (a *App) v09SaveTeacherLocked(st *v09TeacherStore) error {
	if len(st.Violations) > v09MaxViolations {
		st.Violations = st.Violations[len(st.Violations)-v09MaxViolations:]
	}
	if len(st.Exams) > v09MaxGeneratedExams {
		st.Exams = st.Exams[len(st.Exams)-v09MaxGeneratedExams:]
	}
	raw, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(a.dataDir, v09TeacherFile+".tmp")
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(a.dataDir, v09TeacherFile))
}

// v09AdminOK: token quản trị qua header X-Token hoặc ?token= (trang in
// mở bằng trình duyệt không gắn header được). Tự khóa a.mu.
func (a *App) v09AdminOK(r *http.Request) bool {
	tok := r.Header.Get("X-Token")
	if tok == "" {
		tok = r.URL.Query().Get("token")
	}
	if tok == "" {
		return false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	exp, ok := a.tokens[tok]
	return ok && time.Now().Before(exp)
}

func (a *App) v09RequireAdmin(w http.ResponseWriter, r *http.Request) bool {
	if !a.v09AdminOK(r) {
		writeErr(w, 401, "Cần đăng nhập quản trị")
		return false
	}
	return true
}

// v09HostOrAdminOK: chủ phòng (host_token) hoặc quản trị. Gọi khi giữ a.mu
// và đã có rm. Token quản trị đọc trực tiếp để tránh khóa lồng.
func (a *App) v09HostOrAdminOK(r *http.Request, rm *ExamRoom, hostToken string) bool {
	if hostToken != "" && rm != nil && hostToken == rm.HostToken {
		return true
	}
	if q := r.URL.Query().Get("host_token"); q != "" && rm != nil && q == rm.HostToken {
		return true
	}
	tok := r.Header.Get("X-Token")
	if tok == "" {
		tok = r.URL.Query().Get("token")
	}
	if tok == "" {
		return false
	}
	exp, ok := a.tokens[tok]
	return ok && time.Now().Before(exp)
}

// registerV09Teacher đăng ký toàn bộ route v0.9 tính năng 6/8/9.
// Parent gọi trong routes(): a.registerV09Teacher(mux).
func (a *App) registerV09Teacher(mux *http.ServeMux) {
	// 6) Phòng thi chống gian lận cơ bản.
	mux.HandleFunc("/api/v09/proctor/config", a.v09ProctorConfigAPI)
	mux.HandleFunc("/api/v09/proctor/event", a.v09ProctorEvent)
	mux.HandleFunc("/api/v09/proctor/status", a.v09ProctorStatus)
	mux.HandleFunc("/api/v09/proctor/log", a.v09ProctorLog)
	mux.HandleFunc("/api/v09/proctor/ranking", a.v09ProctorRanking)
	// 8) Báo cáo phụ huynh/giáo viên nâng cao.
	mux.HandleFunc("/api/v09/report/student", a.v09ReportStudent)
	mux.HandleFunc("/api/v09/report/class", a.v09ReportClass)
	mux.HandleFunc("/api/v09/report/send", a.v09ReportSend)
	// 9) Giáo viên nhập đề + trộn đề + in phiếu.
	mux.HandleFunc("/api/v09/teacher/import", a.v09TeacherImport)
	mux.HandleFunc("/api/v09/teacher/questions", a.v09TeacherQuestions)
	mux.HandleFunc("/api/v09/teacher/questions/delete", a.v09TeacherQuestionsDelete)
	mux.HandleFunc("/api/v09/teacher/mix", a.v09TeacherMix)
	mux.HandleFunc("/print/v09/teacher-exam", a.v09PrintTeacherExam)
}

// ============================================================
// 6) PHÒNG THI CHỐNG GIAN LẬN CƠ BẢN
// ============================================================

var v09ViolationTypes = map[string]string{
	"tab-switch": "Chuyển tab", "chuyen-tab": "Chuyển tab", "visibility-hidden": "Chuyển tab",
	"blur": "Mất focus cửa sổ", "mat-focus": "Mất focus cửa sổ", "window-blur": "Mất focus cửa sổ",
	"fullscreen-exit": "Thoát toàn màn hình", "thoat-toan-man-hinh": "Thoát toàn màn hình",
	"copy": "Sao chép (copy)", "paste": "Dán (paste)",
	"context-menu": "Chuột phải", "chuot-phai": "Chuột phải", "right-click": "Chuột phải",
}

// v09CanonicalViolationType chuẩn hóa tên sự kiện client gửi (EN/VN).
func v09CanonicalViolationType(t string) string {
	switch strings.ToLower(strings.TrimSpace(t)) {
	case "tab-switch", "chuyen-tab", "visibility-hidden", "visibilitychange", "hidden":
		return "tab-switch"
	case "blur", "mat-focus", "window-blur", "focus-loss", "focusout":
		return "blur"
	case "fullscreen-exit", "thoat-toan-man-hinh", "fullscreenchange", "exit-fullscreen":
		return "fullscreen-exit"
	case "copy":
		return "copy"
	case "paste":
		return "paste"
	case "context-menu", "chuot-phai", "right-click":
		return "context-menu"
	}
	return ""
}

// v09ViolationGroup: chuyển tab thường bắn cả visibility + blur gần như
// cùng lúc; gom nhóm focus để một hành động chỉ tính một lần vi phạm.
func v09ViolationGroup(t string) string {
	switch t {
	case "tab-switch", "blur", "fullscreen-exit":
		return "focus"
	}
	return t
}

func v09DefaultProctorConfig(code string) v09ProctorConfig {
	return v09ProctorConfig{RoomCode: code, Enabled: true, WarnAt: 3, AutoSubmitAt: 5}
}

func (a *App) v09ProctorConfigAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		code := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("code")))
		a.mu.Lock()
		defer a.mu.Unlock()
		a.purgeArenaLocked(time.Now())
		rm := a.rooms[code]
		if rm == nil {
			writeErr(w, 404, "Phòng không tồn tại hoặc mã đã hết hạn")
			return
		}
		if !a.v09HostOrAdminOK(r, rm, "") {
			writeErr(w, 401, "Cần token chủ phòng hoặc đăng nhập quản trị")
			return
		}
		st, err := a.v09LoadTeacherLocked()
		if err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		cfg, ok := st.ProctorConfigs[code]
		if !ok {
			cfg = v09DefaultProctorConfig(code)
		}
		writeJSON(w, map[string]any{"ok": true, "config": cfg,
			"event_types": v09ViolationTypes, "limitations": v09ProctorLimitation})
		return
	}
	if !a.requireManage(w, r) {
		return
	}
	var in struct {
		Code         string `json:"code"`
		Enabled      *bool  `json:"enabled"`
		WarnAt       int    `json:"warn_at"`
		AutoSubmitAt *int   `json:"auto_submit_at"` // 0 = chỉ đánh dấu, không tự nộp
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, "Dữ liệu không hợp lệ")
		return
	}
	code := strings.ToUpper(strings.TrimSpace(in.Code))
	a.mu.Lock()
	defer a.mu.Unlock()
	a.purgeArenaLocked(time.Now())
	if a.rooms[code] == nil {
		writeErr(w, 404, "Phòng không tồn tại hoặc mã đã hết hạn — tạo phòng trước rồi đặt ngưỡng giám sát")
		return
	}
	st, err := a.v09LoadTeacherLocked()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	cfg := v09DefaultProctorConfig(code)
	if old, ok := st.ProctorConfigs[code]; ok {
		cfg = old
	}
	if in.Enabled != nil {
		cfg.Enabled = *in.Enabled
	}
	if in.WarnAt != 0 {
		cfg.WarnAt = in.WarnAt
	}
	if in.AutoSubmitAt != nil {
		cfg.AutoSubmitAt = *in.AutoSubmitAt
	}
	if cfg.WarnAt < 1 || cfg.WarnAt > 50 {
		writeErr(w, 400, "Ngưỡng cảnh báo phải từ 1 đến 50 lần")
		return
	}
	if cfg.AutoSubmitAt < 0 || cfg.AutoSubmitAt > 100 ||
		(cfg.AutoSubmitAt > 0 && cfg.AutoSubmitAt <= cfg.WarnAt) {
		writeErr(w, 400, "Ngưỡng tự nộp phải lớn hơn ngưỡng cảnh báo (hoặc 0 = chỉ đánh dấu, không tự nộp)")
		return
	}
	cfg.RoomCode, cfg.UpdatedAt = code, time.Now()
	st.ProctorConfigs[code] = cfg
	if err := a.v09SaveTeacherLocked(st); err != nil {
		writeErr(w, 500, "Không lưu được cấu hình giám sát: "+err.Error())
		return
	}
	writeJSON(w, map[string]any{"ok": true, "config": cfg, "limitations": v09ProctorLimitation})
}

// v09SubmitParticipantLocked nộp bài thay học sinh (tự nộp do vi phạm):
// chấm đúng bộ câu của phòng như roomSubmit, ghi tiến độ nếu trùng duy
// nhất một hồ sơ, đóng phòng nếu cả phòng đã nộp. Gọi khi giữ a.mu.
func (a *App) v09SubmitParticipantLocked(rm *ExamRoom, me *RoomParticipant, answers []Submission, now time.Time, reason string) {
	points := map[string]float64{}
	for _, eq := range rm.Questions {
		points[eq.Question.ID] = eq.Points
	}
	subs := []Submission{}
	seen := map[string]bool{}
	for _, s := range answers {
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
	me.Submitted, me.SubmittedAt = true, now
	me.DurationSec = int(now.Sub(rm.StartedAt).Seconds())
	if me.DurationSec < 0 {
		me.DurationSec = 0
	}
	me.Score10, me.Correct, me.Total, me.Answers = score, correct, len(recs), recs
	a.roomLogLocked(rm.Code, "phong-thi", "tu-nop-vi-pham",
		fmt.Sprintf("%s · %s · %.2f điểm · đúng %d/%d", me.Name, reason, score, correct, len(recs)))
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
	all := len(rm.People) > 0
	for _, p := range rm.People {
		if !p.Submitted {
			all = false
		}
	}
	if all && rm.Status == "dang-thi" {
		a.finishRoomLocked(rm, now, "tat-ca-da-nop")
	}
	a.saveLocked()
}

// v09ProctorEvent: client gửi sự kiện vi phạm khi đang thi.
// Body: {code, participant_id, token, type, detail?, answers?}
// answers (tùy chọn) gửi kèm để khi tự nộp vẫn chấm phần đã làm; không
// gửi thì tự nộp bài trống. Sự kiện trùng nhóm focus trong 1,5 giây
// (visibility+blur cùng một lần chuyển tab) chỉ tính một lần.
func (a *App) v09ProctorEvent(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Code          string       `json:"code"`
		ParticipantID string       `json:"participant_id"`
		Token         string       `json:"token"`
		Type          string       `json:"type"`
		Detail        string       `json:"detail"`
		Answers       []Submission `json:"answers"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, "Dữ liệu không hợp lệ")
		return
	}
	typ := v09CanonicalViolationType(in.Type)
	if typ == "" {
		writeErr(w, 400, "Loại sự kiện không hỗ trợ; dùng: tab-switch, blur, fullscreen-exit, copy, paste, context-menu")
		return
	}
	code := strings.ToUpper(strings.TrimSpace(in.Code))
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now()
	a.purgeArenaLocked(now)
	rm := a.rooms[code]
	if rm == nil {
		writeErr(w, 404, "Phòng không tồn tại hoặc mã đã hết hạn")
		return
	}
	me := rm.participant(in.ParticipantID, in.Token)
	if me == nil {
		writeErr(w, 401, "Phiên vào phòng không hợp lệ, vào lại bằng mã phòng")
		return
	}
	st, err := a.v09LoadTeacherLocked()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	cfg, ok := st.ProctorConfigs[code]
	if !ok {
		cfg = v09DefaultProctorConfig(code)
	}
	key := code + "|" + me.ID
	flag := st.Flags[key]
	if flag == nil {
		flag = &v09ParticipantFlag{RoomCode: code, ParticipantID: me.ID,
			Name: me.Name, Class: me.Class, ByType: map[string]int{}}
		st.Flags[key] = flag
	}
	if flag.ByType == nil {
		flag.ByType = map[string]int{}
	}
	flag.Name, flag.Class = me.Name, me.Class
	resp := func(action, message string, deduped bool) {
		writeJSON(w, map[string]any{
			"ok": true, "type": typ, "type_name": v09ViolationTypes[typ],
			"count": flag.Count, "by_type": flag.ByType,
			"warn_at": cfg.WarnAt, "auto_submit_at": cfg.AutoSubmitAt,
			"enabled": cfg.Enabled, "warning": flag.Warned,
			"flagged": flag.Flagged, "auto_submitted": flag.AutoSubmitted,
			"submitted": me.Submitted, "action": action, "deduped": deduped,
			"message": message, "limitations": v09ProctorLimitation,
		})
	}
	if !cfg.Enabled {
		resp("tat-giam-sat", "Giám sát phòng này đang tắt, sự kiện không được ghi.", false)
		return
	}
	if rm.Status != "dang-thi" {
		resp("ngoai-gio-thi", "Phòng chưa bắt đầu hoặc đã kết thúc, sự kiện không tính vi phạm.", false)
		return
	}
	detail := strings.TrimSpace(in.Detail)
	if len([]rune(detail)) > 200 {
		detail = string([]rune(detail)[:200])
	}
	if me.Submitted {
		st.Violations = append(st.Violations, v09Violation{
			ID: randID("vp-"), RoomCode: code, ParticipantID: me.ID, Name: me.Name,
			Class: me.Class, Type: typ, Detail: detail, At: now,
			CountAfter: flag.Count, Action: "sau-khi-nop"})
		_ = a.v09SaveTeacherLocked(st)
		resp("sau-khi-nop", "Em đã nộp bài, sự kiện chỉ ghi nhật ký, không tính thêm vi phạm.", false)
		return
	}
	group := v09ViolationGroup(typ)
	if flag.LastGroup == group && now.Sub(flag.LastGroupAt) < v09DedupeWindow && flag.Count > 0 {
		resp("trung-su-kien", "Sự kiện trùng với lần vừa ghi (cùng một hành động), không tính thêm.", true)
		return
	}
	flag.Count++
	flag.ByType[typ]++
	flag.LastAt, flag.LastGroup, flag.LastGroupAt = now, group, now
	action, message := "ghi-nhan", fmt.Sprintf("Đã ghi nhận vi phạm lần %d: %s.", flag.Count, v09ViolationTypes[typ])
	if cfg.WarnAt > 0 && flag.Count >= cfg.WarnAt {
		flag.Warned = true
		action = "canh-bao"
		message = fmt.Sprintf("Cảnh báo: em đã vi phạm %d lần (%s).", flag.Count, v09ViolationTypes[typ])
		if cfg.AutoSubmitAt > 0 {
			message += fmt.Sprintf(" Đạt %d lần bài sẽ tự nộp và bị đánh dấu.", cfg.AutoSubmitAt)
		}
	}
	autoNow := cfg.AutoSubmitAt > 0 && flag.Count >= cfg.AutoSubmitAt
	if autoNow {
		flag.Flagged, flag.AutoSubmitted = true, true
		flag.AutoSubmitNote = fmt.Sprintf("Tự nộp lúc %s sau %d lần vi phạm (ngưỡng %d)",
			now.Format("15:04:05 02/01/2006"), flag.Count, cfg.AutoSubmitAt)
		action = "tu-nop"
		message = "Đã vượt ngưỡng vi phạm: bài được tự nộp và đánh dấu để giáo viên kiểm tra."
	} else if cfg.AutoSubmitAt == 0 && cfg.WarnAt > 0 && flag.Count >= cfg.WarnAt {
		flag.Flagged = true
		action = "danh-dau"
	}
	st.Violations = append(st.Violations, v09Violation{
		ID: randID("vp-"), RoomCode: code, ParticipantID: me.ID, Name: me.Name,
		Class: me.Class, Type: typ, Detail: detail, At: now,
		CountAfter: flag.Count, Action: action})
	if err := a.v09SaveTeacherLocked(st); err != nil {
		writeErr(w, 500, "Không lưu được nhật ký vi phạm: "+err.Error())
		return
	}
	if autoNow {
		a.v09SubmitParticipantLocked(rm, me, in.Answers, now,
			fmt.Sprintf("vượt ngưỡng %d lần vi phạm", cfg.AutoSubmitAt))
	}
	resp(action, message, false)
}

// v09ProctorStatus: học sinh tự xem số vi phạm/cảnh báo của mình (polling
// cùng nhịp room state để UI hiện cảnh báo/khóa màn hình khi tự nộp).
func (a *App) v09ProctorStatus(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	code := strings.ToUpper(strings.TrimSpace(q.Get("code")))
	a.mu.Lock()
	defer a.mu.Unlock()
	a.purgeArenaLocked(time.Now())
	rm := a.rooms[code]
	if rm == nil {
		writeErr(w, 404, "Phòng không tồn tại hoặc mã đã hết hạn")
		return
	}
	me := rm.participant(q.Get("participant_id"), q.Get("token"))
	if me == nil {
		writeErr(w, 401, "Phiên vào phòng không hợp lệ")
		return
	}
	st, err := a.v09LoadTeacherLocked()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	cfg, ok := st.ProctorConfigs[code]
	if !ok {
		cfg = v09DefaultProctorConfig(code)
	}
	flag := st.Flags[code+"|"+me.ID]
	out := map[string]any{"ok": true, "config": cfg, "submitted": me.Submitted,
		"count": 0, "by_type": map[string]int{}, "warning": false,
		"flagged": false, "auto_submitted": false, "limitations": v09ProctorLimitation}
	if flag != nil {
		out["count"], out["by_type"] = flag.Count, flag.ByType
		out["warning"], out["flagged"] = flag.Warned, flag.Flagged
		out["auto_submitted"], out["note"] = flag.AutoSubmitted, flag.AutoSubmitNote
	}
	writeJSON(w, out)
}

// v09ProctorLog: nhật ký vi phạm + tổng hợp từng thí sinh (giáo viên).
func (a *App) v09ProctorLog(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	code := strings.ToUpper(strings.TrimSpace(q.Get("code")))
	a.mu.Lock()
	defer a.mu.Unlock()
	a.purgeArenaLocked(time.Now())
	rm := a.rooms[code]
	if rm == nil {
		writeErr(w, 404, "Phòng không tồn tại hoặc mã đã hết hạn")
		return
	}
	if !a.v09HostOrAdminOK(r, rm, "") {
		writeErr(w, 401, "Cần token chủ phòng hoặc đăng nhập quản trị")
		return
	}
	st, err := a.v09LoadTeacherLocked()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	cfg, ok := st.ProctorConfigs[code]
	if !ok {
		cfg = v09DefaultProctorConfig(code)
	}
	logs := []v09Violation{}
	for _, v := range st.Violations {
		if v.RoomCode == code {
			logs = append(logs, v)
		}
	}
	summary := []map[string]any{}
	for _, p := range rm.People {
		row := map[string]any{"participant_id": p.ID, "name": p.Name, "class": p.Class,
			"submitted": p.Submitted, "count": 0, "by_type": map[string]int{},
			"warning": false, "flagged": false, "auto_submitted": false}
		if p.Submitted {
			row["score10"], row["correct"], row["total"] = p.Score10, p.Correct, p.Total
		}
		if f := st.Flags[code+"|"+p.ID]; f != nil {
			row["count"], row["by_type"] = f.Count, f.ByType
			row["warning"], row["flagged"] = f.Warned, f.Flagged
			row["auto_submitted"], row["note"] = f.AutoSubmitted, f.AutoSubmitNote
			row["last_at"] = f.LastAt
		}
		summary = append(summary, row)
	}
	sort.Slice(summary, func(i, j int) bool {
		return summary[i]["count"].(int) > summary[j]["count"].(int)
	})
	writeJSON(w, map[string]any{"ok": true, "code": code, "title": rm.Title,
		"status": rm.Status, "config": cfg, "summary": summary, "log": logs,
		"limitations": v09ProctorLimitation})
}

// v09ProctorRanking: xếp hạng sau thi (toàn phòng + theo lớp), kèm số vi
// phạm/đánh dấu từng em. Phòng chưa kết thúc trả provisional=true.
func (a *App) v09ProctorRanking(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	code := strings.ToUpper(strings.TrimSpace(q.Get("code")))
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now()
	a.purgeArenaLocked(now)
	rm := a.rooms[code]
	if rm == nil {
		writeErr(w, 404, "Phòng không tồn tại hoặc mã đã hết hạn")
		return
	}
	me := rm.participant(q.Get("participant_id"), q.Get("token"))
	if me == nil && !a.v09HostOrAdminOK(r, rm, "") {
		writeErr(w, 401, "Cần vào phòng, token chủ phòng hoặc đăng nhập quản trị")
		return
	}
	st, err := a.v09LoadTeacherLocked()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	ranking := []map[string]any{}
	byClass := map[string][]map[string]any{}
	for i, p := range roomRanking(rm) {
		row := map[string]any{"rank": i + 1, "participant_id": p.ID, "name": p.Name,
			"class": p.Class, "submitted": p.Submitted, "violations": 0,
			"flagged": false, "auto_submitted": false}
		if p.Submitted {
			row["score10"], row["correct"], row["total"] = p.Score10, p.Correct, p.Total
			row["duration_sec"] = p.DurationSec
		}
		if f := st.Flags[code+"|"+p.ID]; f != nil {
			row["violations"] = f.Count
			row["flagged"], row["auto_submitted"] = f.Flagged, f.AutoSubmitted
		}
		ranking = append(ranking, row)
		cls := p.Class
		if cls == "" {
			cls = "(chưa ghi lớp)"
		}
		byClass[cls] = append(byClass[cls], row)
	}
	// Xếp hạng riêng trong từng lớp (rank_in_class).
	for _, rows := range byClass {
		for i, row := range rows {
			row["rank_in_class"] = i + 1
		}
	}
	writeJSON(w, map[string]any{"ok": true, "code": code, "title": rm.Title,
		"subject": rm.Subject, "subject_name": subjectNames[rm.Subject],
		"status": rm.Status, "provisional": rm.Status != "ket-thuc",
		"ranking": ranking, "by_class": byClass,
		"limitations": v09ProctorLimitation})
}

// ============================================================
// 8) BÁO CÁO PHỤ HUYNH / GIÁO VIÊN NÂNG CAO
// ============================================================

type v09ReportWarning struct {
	Code    string `json:"code"`  // tut-phong-do|it-hoc|diem-yeu|mon-yeu|chua-hoc|nghi-lau
	Level   string `json:"level"` // cao|trung-binh|thap
	Message string `json:"message"`
}

type v09TrendPoint struct {
	From         string  `json:"from"`
	To           string  `json:"to"`
	Attempts     int     `json:"attempts"`
	AvgScore     float64 `json:"avg_score"`
	StudyMinutes int     `json:"study_minutes"`
}

type v09SubjectReport struct {
	Subject      string  `json:"subject"`
	Name         string  `json:"name"`
	Attempts     int     `json:"attempts"`
	AvgScore     float64 `json:"avg_score"` // điểm TB các bài của môn (-1 nếu chưa có bài)
	Percent      float64 `json:"percent"`   // % điểm đạt trên tổng câu đã làm
	Correct      int     `json:"correct"`
	Total        int     `json:"total"`
	StudyMinutes int     `json:"study_minutes"`
}

type v09StudentReport struct {
	StudentID    string             `json:"student_id"`
	StudentName  string             `json:"student_name"`
	ClassID      string             `json:"class_id,omitempty"`
	ClassName    string             `json:"class_name,omitempty"`
	PeriodDays   int                `json:"period_days"`
	GeneratedAt  time.Time          `json:"generated_at"`
	Attempts     int                `json:"attempts"`
	AvgScore     float64            `json:"avg_score"`
	BestScore    float64            `json:"best_score"`
	StudyMinutes int                `json:"study_minutes"`
	ActiveDays   int                `json:"active_days"`
	LastStudyAt  string             `json:"last_study_at,omitempty"`
	BySubject    []v09SubjectReport `json:"by_subject"`
	WeakTopics   []StatBucket       `json:"weak_topics"`
	StrongTopics []StatBucket       `json:"strong_topics"`
	Trend        []v09TrendPoint    `json:"trend"`
	RecentAvg    float64            `json:"recent_avg"`   // nửa sau kỳ (-1 nếu không có bài)
	PreviousAvg  float64            `json:"previous_avg"` // nửa đầu kỳ
	TrendDelta   float64            `json:"trend_delta"`
	TrendLabel   string             `json:"trend_label"` // tang|giam|on-dinh|chua-du-du-lieu
	Warnings     []v09ReportWarning `json:"warnings"`
	Text         string             `json:"text"`
}

func v09ClampDays(days int) int {
	if days <= 0 {
		return 30
	}
	if days < 7 {
		return 7
	}
	if days > 180 {
		return 180
	}
	return days
}

// v09BuildStudentReportLocked: báo cáo một học sinh trong `days` ngày.
// Gọi khi giữ a.mu (đọc store/topics).
func (a *App) v09BuildStudentReportLocked(st *Student, days int, now time.Time) v09StudentReport {
	days = v09ClampDays(days)
	since := now.AddDate(0, 0, -days)
	mid := now.AddDate(0, 0, -days/2)
	all := a.studentAttempts(st.ID) // mới nhất trước
	rep := v09StudentReport{StudentID: st.ID, StudentName: st.Name, PeriodDays: days,
		GeneratedAt: now, RecentAvg: -1, PreviousAvg: -1, TrendLabel: "chua-du-du-lieu",
		BySubject: []v09SubjectReport{}, WeakTopics: []StatBucket{},
		StrongTopics: []StatBucket{}, Trend: []v09TrendPoint{}, Warnings: []v09ReportWarning{}}
	if len(all) > 0 {
		rep.LastStudyAt = all[0].FinishedAt.Format("2006-01-02 15:04")
	}
	var inPeriod []Attempt
	for _, at := range all {
		if !at.FinishedAt.Before(since) {
			inPeriod = append(inPeriod, at)
		}
	}
	rep.Attempts = len(inPeriod)
	sum, best, studySec := 0.0, 0.0, 0
	active := map[string]bool{}
	var recs []AnswerRec
	recentSum, prevSum := 0.0, 0.0
	recentN, prevN := 0, 0
	type subjAgg struct {
		attempts, sec int
		scoreSum      float64
	}
	subj := map[string]*subjAgg{}
	for _, at := range inPeriod {
		sum += at.Score10
		if at.Score10 > best {
			best = at.Score10
		}
		studySec += at.DurationSec
		active[at.FinishedAt.Format("2006-01-02")] = true
		recs = append(recs, at.Answers...)
		if at.FinishedAt.Before(mid) {
			prevSum += at.Score10
			prevN++
		} else {
			recentSum += at.Score10
			recentN++
		}
		if subjectNames[at.Subject] != "" {
			s := subj[at.Subject]
			if s == nil {
				s = &subjAgg{}
				subj[at.Subject] = s
			}
			s.attempts++
			s.sec += at.DurationSec
			s.scoreSum += at.Score10
		}
	}
	if rep.Attempts > 0 {
		rep.AvgScore = round2(sum / float64(rep.Attempts))
	}
	rep.BestScore = round2(best)
	rep.StudyMinutes = studySec / 60
	rep.ActiveDays = len(active)
	if recentN > 0 {
		rep.RecentAvg = round2(recentSum / float64(recentN))
	}
	if prevN > 0 {
		rep.PreviousAvg = round2(prevSum / float64(prevN))
	}
	if recentN >= 2 && prevN >= 2 {
		rep.TrendDelta = round2(rep.RecentAvg - rep.PreviousAvg)
		switch {
		case rep.TrendDelta >= 0.5:
			rep.TrendLabel = "tang"
		case rep.TrendDelta <= -0.5:
			rep.TrendLabel = "giam"
		default:
			rep.TrendLabel = "on-dinh"
		}
	}
	// Theo môn: điểm TB bài + % câu đúng (bucketize trên AnswerRec).
	buckets := map[string]StatBucket{}
	for _, b := range bucketize(recs, func(r AnswerRec) (string, string) {
		return r.Subject, subjectNames[r.Subject]
	}) {
		buckets[b.Key] = b
	}
	for _, code := range []string{"toan", "van", "anh"} {
		sr := v09SubjectReport{Subject: code, Name: subjectNames[code], AvgScore: -1}
		if s := subj[code]; s != nil && s.attempts > 0 {
			sr.Attempts = s.attempts
			sr.AvgScore = round2(s.scoreSum / float64(s.attempts))
			sr.StudyMinutes = s.sec / 60
		}
		if b, ok := buckets[code]; ok {
			sr.Percent, sr.Correct, sr.Total = b.Percent, b.Correct, b.Total
		}
		rep.BySubject = append(rep.BySubject, sr)
	}
	// Chuyên đề yếu/mạnh (đủ >=3 câu mới kết luận).
	topicBuckets := bucketize(recs, func(r AnswerRec) (string, string) {
		name := r.Topic
		if t, ok := a.topicByID(r.Topic); ok {
			name = subjectNames[t.Subject] + " — " + t.Name
		}
		return r.Topic, name
	}) // bucketize đã xếp % tăng dần
	for _, b := range topicBuckets {
		if b.Total >= 3 && b.Percent < 60 && len(rep.WeakTopics) < 8 {
			rep.WeakTopics = append(rep.WeakTopics, b)
		}
	}
	for i := len(topicBuckets) - 1; i >= 0 && len(rep.StrongTopics) < 5; i-- {
		if topicBuckets[i].Total >= 3 && topicBuckets[i].Percent >= 80 {
			rep.StrongTopics = append(rep.StrongTopics, topicBuckets[i])
		}
	}
	// Xu hướng theo tuần trong kỳ.
	for start := since; start.Before(now); start = start.AddDate(0, 0, 7) {
		end := start.AddDate(0, 0, 7)
		if end.After(now) {
			end = now
		}
		p := v09TrendPoint{From: start.Format("02/01"), To: end.Format("02/01/2006")}
		s, sec := 0.0, 0
		for _, at := range inPeriod {
			if !at.FinishedAt.Before(start) && at.FinishedAt.Before(end.Add(time.Second)) {
				p.Attempts++
				s += at.Score10
				sec += at.DurationSec
			}
		}
		if p.Attempts > 0 {
			p.AvgScore = round2(s / float64(p.Attempts))
		}
		p.StudyMinutes = sec / 60
		rep.Trend = append(rep.Trend, p)
	}
	// Cảnh báo.
	add := func(code, level, msg string) {
		rep.Warnings = append(rep.Warnings, v09ReportWarning{code, level, msg})
	}
	if len(all) == 0 {
		add("chua-hoc", "cao", "Chưa có bài làm nào được ghi nhận — cần bắt đầu học và làm bài đầu tiên.")
	} else {
		gapDays := int(now.Sub(all[0].FinishedAt).Hours() / 24)
		if gapDays >= 7 {
			add("nghi-lau", "cao", fmt.Sprintf("Đã %d ngày chưa làm bài (lần gần nhất %s).", gapDays, rep.LastStudyAt))
		} else if gapDays >= 3 {
			add("it-hoc", "trung-binh", fmt.Sprintf("Đã %d ngày chưa làm bài mới.", gapDays))
		}
	}
	if rep.Attempts == 0 && len(all) > 0 {
		add("it-hoc", "cao", fmt.Sprintf("Trong %d ngày qua không có bài làm nào.", days))
	}
	goal := st.DailyGoalMin
	if goal <= 0 {
		goal = 60
	}
	if rep.Attempts > 0 && rep.StudyMinutes < goal*days/4 {
		add("it-hoc", "trung-binh", fmt.Sprintf("Thời gian học %d phút/%d ngày, thấp hơn nhiều so với mục tiêu %d phút/ngày.",
			rep.StudyMinutes, days, goal))
	}
	if rep.TrendLabel == "giam" && rep.TrendDelta <= -1.0 {
		add("tut-phong-do", "cao", fmt.Sprintf("Điểm TB tụt %.1f điểm (nửa đầu kỳ %.1f → nửa sau %.1f).",
			-rep.TrendDelta, rep.PreviousAvg, rep.RecentAvg))
	} else if rep.TrendLabel == "giam" {
		add("tut-phong-do", "trung-binh", fmt.Sprintf("Điểm TB đang giảm nhẹ (%.1f → %.1f).",
			rep.PreviousAvg, rep.RecentAvg))
	}
	for _, sr := range rep.BySubject {
		if sr.Total >= 10 && sr.Percent <= 50 {
			add("mon-yeu", "cao", fmt.Sprintf("Môn %s yếu: chỉ đạt %.0f%% điểm (%d/%d câu đúng).",
				sr.Name, sr.Percent, sr.Correct, sr.Total))
		}
	}
	for i, b := range rep.WeakTopics {
		if i >= 3 {
			break
		}
		add("diem-yeu", "trung-binh", fmt.Sprintf("Chuyên đề yếu: %s đạt %.0f%% (%d/%d câu đúng) — nên ôn trước.",
			b.Name, b.Percent, b.Correct, b.Total))
	}
	rep.Text = v09StudentReportText(rep)
	return rep
}

func v09TrendLabelVN(label string) string {
	switch label {
	case "tang":
		return "đang tăng"
	case "giam":
		return "đang giảm"
	case "on-dinh":
		return "ổn định"
	}
	return "chưa đủ dữ liệu"
}

func v09StudentReportText(rep v09StudentReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "📚 Báo cáo học tập — %s", rep.StudentName)
	if rep.ClassName != "" {
		fmt.Fprintf(&b, " (lớp %s)", rep.ClassName)
	}
	fmt.Fprintf(&b, "\nKỳ %d ngày đến %s: %d bài, điểm TB %.1f/10, cao nhất %.1f, học khoảng %d phút trong %d ngày có học.\n",
		rep.PeriodDays, rep.GeneratedAt.Format("02/01/2006"), rep.Attempts,
		rep.AvgScore, rep.BestScore, rep.StudyMinutes, rep.ActiveDays)
	if rep.LastStudyAt != "" {
		fmt.Fprintf(&b, "Bài gần nhất: %s.\n", rep.LastStudyAt)
	}
	for _, sr := range rep.BySubject {
		if sr.Attempts > 0 {
			fmt.Fprintf(&b, "• %s: %d bài, điểm TB %.1f/10, đúng %d/%d câu (%.0f%%), học %d phút.\n",
				sr.Name, sr.Attempts, sr.AvgScore, sr.Correct, sr.Total, sr.Percent, sr.StudyMinutes)
		} else {
			fmt.Fprintf(&b, "• %s: chưa có bài trong kỳ.\n", sr.Name)
		}
	}
	if rep.RecentAvg >= 0 && rep.PreviousAvg >= 0 {
		fmt.Fprintf(&b, "Xu hướng: %s (nửa đầu kỳ %.1f → nửa sau %.1f, chênh %+.1f).\n",
			v09TrendLabelVN(rep.TrendLabel), rep.PreviousAvg, rep.RecentAvg, rep.TrendDelta)
	}
	if len(rep.WeakTopics) > 0 {
		b.WriteString("Chuyên đề yếu cần ôn trước:\n")
		for _, t := range rep.WeakTopics {
			fmt.Fprintf(&b, "  - %s: %.0f%% (%d/%d câu đúng)\n", t.Name, t.Percent, t.Correct, t.Total)
		}
	}
	if len(rep.StrongTopics) > 0 {
		b.WriteString("Chuyên đề mạnh: ")
		names := []string{}
		for _, t := range rep.StrongTopics {
			names = append(names, fmt.Sprintf("%s (%.0f%%)", t.Name, t.Percent))
		}
		b.WriteString(strings.Join(names, "; ") + "\n")
	}
	if len(rep.Warnings) > 0 {
		b.WriteString("⚠️ Cảnh báo:\n")
		for _, wn := range rep.Warnings {
			fmt.Fprintf(&b, "  - [%s] %s\n", wn.Level, wn.Message)
		}
	} else {
		b.WriteString("Không có cảnh báo đáng chú ý trong kỳ.\n")
	}
	b.WriteString("— QuangDev Ôn Thi 10")
	return b.String()
}

func v09StudentReportHTML(rep v09StudentReport) string {
	var b strings.Builder
	b.WriteString("<h1>Báo cáo học tập — " + html.EscapeString(rep.StudentName) + "</h1>")
	if rep.ClassName != "" {
		b.WriteString("<p>Lớp: <b>" + html.EscapeString(rep.ClassName) + "</b></p>")
	}
	fmt.Fprintf(&b, "<p>Kỳ %d ngày đến %s: <b>%d bài</b>, điểm TB <b>%.1f/10</b>, cao nhất %.1f, học khoảng <b>%d phút</b> trong %d ngày có học.</p>",
		rep.PeriodDays, rep.GeneratedAt.Format("02/01/2006"), rep.Attempts,
		rep.AvgScore, rep.BestScore, rep.StudyMinutes, rep.ActiveDays)
	b.WriteString("<h2>Điểm theo môn</h2><table><tr><th>Môn</th><th>Số bài</th><th>Điểm TB</th><th>Câu đúng</th><th>% điểm</th><th>Phút học</th></tr>")
	for _, sr := range rep.BySubject {
		avg := "—"
		if sr.AvgScore >= 0 {
			avg = fmt.Sprintf("%.1f", sr.AvgScore)
		}
		fmt.Fprintf(&b, "<tr><td>%s</td><td>%d</td><td>%s</td><td>%d/%d</td><td>%.0f%%</td><td>%d</td></tr>",
			html.EscapeString(sr.Name), sr.Attempts, avg, sr.Correct, sr.Total, sr.Percent, sr.StudyMinutes)
	}
	b.WriteString("</table>")
	if len(rep.WeakTopics) > 0 {
		b.WriteString("<h2>Chuyên đề yếu</h2><table><tr><th>Chuyên đề</th><th>Câu đúng</th><th>% điểm</th></tr>")
		for _, t := range rep.WeakTopics {
			fmt.Fprintf(&b, "<tr><td>%s</td><td>%d/%d</td><td>%.0f%%</td></tr>",
				html.EscapeString(t.Name), t.Correct, t.Total, t.Percent)
		}
		b.WriteString("</table>")
	}
	b.WriteString("<h2>Xu hướng theo tuần</h2><table><tr><th>Tuần</th><th>Số bài</th><th>Điểm TB</th><th>Phút học</th></tr>")
	for _, p := range rep.Trend {
		fmt.Fprintf(&b, "<tr><td>%s – %s</td><td>%d</td><td>%.1f</td><td>%d</td></tr>",
			p.From, p.To, p.Attempts, p.AvgScore, p.StudyMinutes)
	}
	b.WriteString("</table>")
	fmt.Fprintf(&b, "<p>Xu hướng chung: <b>%s</b> (nửa đầu kỳ %.1f → nửa sau %.1f).</p>",
		html.EscapeString(v09TrendLabelVN(rep.TrendLabel)), rep.PreviousAvg, rep.RecentAvg)
	if len(rep.Warnings) > 0 {
		b.WriteString("<h2>⚠️ Cảnh báo</h2><ul>")
		for _, wn := range rep.Warnings {
			b.WriteString("<li>[" + html.EscapeString(wn.Level) + "] " + html.EscapeString(wn.Message) + "</li>")
		}
		b.WriteString("</ul>")
	}
	return v09ReportPageHTML("Báo cáo học tập — "+rep.StudentName, b.String())
}

func v09ReportPageHTML(title, body string) string {
	return `<!DOCTYPE html><html lang="vi"><head><meta charset="utf-8">` +
		`<meta name="viewport" content="width=device-width, initial-scale=1"><title>` +
		html.EscapeString(title) + ` — QuangDev Ôn Thi 10</title><style>
body{font-family:system-ui,"Segoe UI",Arial,sans-serif;max-width:860px;margin:24px auto;padding:0 20px;line-height:1.55;color:#14213d}
h1{font-size:22px}h2{font-size:17px;margin-top:26px}
table{border-collapse:collapse;width:100%;margin:8px 0}
th,td{border:1px solid #c9d4e8;padding:6px 10px;text-align:left}
th{background:#0b1f4b;color:#fff}
@media print{button{display:none}}
</style></head><body><button onclick="window.print()">🖨 In / Lưu PDF</button>` +
		body + `<p><i>QuangDev Ôn Thi 10 — báo cáo tạo từ dữ liệu học trên máy này.</i></p></body></html>`
}

type v09ClassReport struct {
	ClassID      string             `json:"class_id"`
	ClassName    string             `json:"class_name"`
	PeriodDays   int                `json:"period_days"`
	GeneratedAt  time.Time          `json:"generated_at"`
	Students     int                `json:"students"`
	Attempts     int                `json:"attempts"`
	AvgScore     float64            `json:"avg_score"`
	StudyMinutes int                `json:"study_minutes"`
	BySubject    []v09SubjectReport `json:"by_subject"`
	Ranking      []v09StudentReport `json:"ranking"` // điểm TB giảm dần (chưa có bài ở cuối)
	Warnings     []v09ReportWarning `json:"warnings"`
	Text         string             `json:"text"`
}

// v09BuildClassReportLocked gọi khi giữ a.mu.
func (a *App) v09BuildClassReportLocked(cl *Classroom, days int, now time.Time) v09ClassReport {
	days = v09ClampDays(days)
	rep := v09ClassReport{ClassID: cl.ID, ClassName: cl.Name, PeriodDays: days,
		GeneratedAt: now, Ranking: []v09StudentReport{}, Warnings: []v09ReportWarning{}}
	subjAttempts := map[string]int{}
	subjScore := map[string]float64{}
	subjCorrect := map[string]int{}
	subjTotal := map[string]int{}
	subjMinutes := map[string]int{}
	since := now.AddDate(0, 0, -days)
	totalScore := 0.0
	for _, m := range cl.Members {
		st := a.studentByID(m.StudentID)
		if st == nil {
			continue
		}
		sr := a.v09BuildStudentReportLocked(st, days, now)
		sr.ClassID, sr.ClassName = cl.ID, cl.Name
		sr.Text = v09StudentReportText(sr)
		rep.Ranking = append(rep.Ranking, sr)
		rep.Attempts += sr.Attempts
		rep.StudyMinutes += sr.StudyMinutes
		for _, wn := range sr.Warnings {
			if wn.Level == "cao" {
				rep.Warnings = append(rep.Warnings, v09ReportWarning{
					Code: wn.Code, Level: wn.Level,
					Message: sr.StudentName + ": " + wn.Message})
			}
		}
		for _, at := range a.studentAttempts(st.ID) {
			if at.FinishedAt.Before(since) {
				continue
			}
			totalScore += at.Score10
			if subjectNames[at.Subject] == "" {
				continue
			}
			subjAttempts[at.Subject]++
			subjScore[at.Subject] += at.Score10
			subjMinutes[at.Subject] += at.DurationSec / 60
			for _, r := range at.Answers {
				subjTotal[at.Subject]++
				if r.Correct {
					subjCorrect[at.Subject]++
				}
			}
		}
	}
	rep.Students = len(rep.Ranking)
	if rep.Attempts > 0 {
		rep.AvgScore = round2(totalScore / float64(rep.Attempts))
	}
	for _, code := range []string{"toan", "van", "anh"} {
		sr := v09SubjectReport{Subject: code, Name: subjectNames[code], AvgScore: -1,
			Attempts: subjAttempts[code], Correct: subjCorrect[code],
			Total: subjTotal[code], StudyMinutes: subjMinutes[code]}
		if sr.Attempts > 0 {
			sr.AvgScore = round2(subjScore[code] / float64(sr.Attempts))
		}
		if sr.Total > 0 {
			sr.Percent = round2(float64(sr.Correct) / float64(sr.Total) * 100)
		}
		rep.BySubject = append(rep.BySubject, sr)
	}
	sort.SliceStable(rep.Ranking, func(i, j int) bool {
		if (rep.Ranking[i].Attempts > 0) != (rep.Ranking[j].Attempts > 0) {
			return rep.Ranking[i].Attempts > 0
		}
		if rep.Ranking[i].AvgScore != rep.Ranking[j].AvgScore {
			return rep.Ranking[i].AvgScore > rep.Ranking[j].AvgScore
		}
		return rep.Ranking[i].StudyMinutes > rep.Ranking[j].StudyMinutes
	})
	rep.Text = v09ClassReportText(rep)
	return rep
}

func v09ClassReportText(rep v09ClassReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "📚 Báo cáo lớp %s — kỳ %d ngày đến %s\n", rep.ClassName, rep.PeriodDays,
		rep.GeneratedAt.Format("02/01/2006"))
	fmt.Fprintf(&b, "%d học sinh, %d bài, điểm TB lớp %.1f/10, tổng thời gian học %d phút.\n",
		rep.Students, rep.Attempts, rep.AvgScore, rep.StudyMinutes)
	for _, sr := range rep.BySubject {
		if sr.Attempts > 0 {
			fmt.Fprintf(&b, "• %s: %d bài, điểm TB %.1f/10, đúng %d/%d câu (%.0f%%).\n",
				sr.Name, sr.Attempts, sr.AvgScore, sr.Correct, sr.Total, sr.Percent)
		}
	}
	b.WriteString("Xếp hạng trong lớp (điểm TB kỳ):\n")
	for i, s := range rep.Ranking {
		fmt.Fprintf(&b, "  %d. %s — %.1f/10, %d bài, %d phút, xu hướng %s",
			i+1, s.StudentName, s.AvgScore, s.Attempts, s.StudyMinutes, v09TrendLabelVN(s.TrendLabel))
		if len(s.Warnings) > 0 {
			fmt.Fprintf(&b, ", %d cảnh báo", len(s.Warnings))
		}
		b.WriteString("\n")
	}
	if len(rep.Warnings) > 0 {
		b.WriteString("⚠️ Cảnh báo mức cao:\n")
		for _, wn := range rep.Warnings {
			b.WriteString("  - " + wn.Message + "\n")
		}
	}
	b.WriteString("— QuangDev Ôn Thi 10")
	return b.String()
}

func v09ClassReportHTML(rep v09ClassReport) string {
	var b strings.Builder
	b.WriteString("<h1>Báo cáo lớp " + html.EscapeString(rep.ClassName) + "</h1>")
	fmt.Fprintf(&b, "<p>Kỳ %d ngày đến %s: %d học sinh, %d bài, điểm TB lớp <b>%.1f/10</b>, tổng %d phút học.</p>",
		rep.PeriodDays, rep.GeneratedAt.Format("02/01/2006"), rep.Students,
		rep.Attempts, rep.AvgScore, rep.StudyMinutes)
	b.WriteString("<h2>Điểm theo môn</h2><table><tr><th>Môn</th><th>Số bài</th><th>Điểm TB</th><th>Câu đúng</th></tr>")
	for _, sr := range rep.BySubject {
		avg := "—"
		if sr.AvgScore >= 0 {
			avg = fmt.Sprintf("%.1f", sr.AvgScore)
		}
		fmt.Fprintf(&b, "<tr><td>%s</td><td>%d</td><td>%s</td><td>%d/%d</td></tr>",
			html.EscapeString(sr.Name), sr.Attempts, avg, sr.Correct, sr.Total)
	}
	b.WriteString("</table><h2>Xếp hạng học sinh</h2><table><tr><th>#</th><th>Học sinh</th><th>Điểm TB</th><th>Số bài</th><th>Phút học</th><th>Xu hướng</th><th>Cảnh báo</th></tr>")
	for i, s := range rep.Ranking {
		fmt.Fprintf(&b, "<tr><td>%d</td><td>%s</td><td>%.1f</td><td>%d</td><td>%d</td><td>%s</td><td>%d</td></tr>",
			i+1, html.EscapeString(s.StudentName), s.AvgScore, s.Attempts,
			s.StudyMinutes, html.EscapeString(v09TrendLabelVN(s.TrendLabel)), len(s.Warnings))
	}
	b.WriteString("</table>")
	if len(rep.Warnings) > 0 {
		b.WriteString("<h2>⚠️ Cảnh báo mức cao</h2><ul>")
		for _, wn := range rep.Warnings {
			b.WriteString("<li>" + html.EscapeString(wn.Message) + "</li>")
		}
		b.WriteString("</ul>")
	}
	return v09ReportPageHTML("Báo cáo lớp "+rep.ClassName, b.String())
}

func v09WriteReportFormat(w http.ResponseWriter, format, text, htmlBody string, jsonVal any) {
	switch strings.ToLower(format) {
	case "text", "txt":
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprint(w, text)
	case "html":
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, htmlBody)
	default:
		writeJSON(w, jsonVal)
	}
}

func (a *App) v09ReportStudent(w http.ResponseWriter, r *http.Request) {
	if !a.v09RequireAdmin(w, r) {
		return
	}
	q := r.URL.Query()
	days, _ := strconv.Atoi(q.Get("days"))
	a.mu.Lock()
	defer a.mu.Unlock()
	st := a.studentByID(q.Get("student_id"))
	if st == nil && q.Get("student_id") == "" {
		st = a.reportStudent()
	}
	if st == nil {
		writeErr(w, 404, "Không tìm thấy học sinh (truyền student_id)")
		return
	}
	rep := a.v09BuildStudentReportLocked(st, days, time.Now())
	// Gắn lớp đầu tiên học sinh thuộc về (nếu có) để báo cáo có ngữ cảnh.
	for i := range a.store.Classes {
		if a.studentInClass(st.ID, a.store.Classes[i].ID) {
			rep.ClassID, rep.ClassName = a.store.Classes[i].ID, a.store.Classes[i].Name
			rep.Text = v09StudentReportText(rep)
			break
		}
	}
	v09WriteReportFormat(w, q.Get("format"), rep.Text, v09StudentReportHTML(rep),
		map[string]any{"ok": true, "report": rep})
}

func (a *App) v09ReportClass(w http.ResponseWriter, r *http.Request) {
	if !a.v09RequireAdmin(w, r) {
		return
	}
	q := r.URL.Query()
	days, _ := strconv.Atoi(q.Get("days"))
	a.mu.Lock()
	defer a.mu.Unlock()
	cl := a.classByID(q.Get("class_id"))
	if cl == nil {
		writeErr(w, 404, "Không tìm thấy lớp (truyền class_id)")
		return
	}
	rep := a.v09BuildClassReportLocked(cl, days, time.Now())
	v09WriteReportFormat(w, q.Get("format"), rep.Text, v09ClassReportHTML(rep),
		map[string]any{"ok": true, "report": rep})
}

// v09SanitizeSecret loại bí mật khỏi thông điệp lỗi trước khi trả/ghi log
// (lỗi HTTP của Telegram có thể chứa URL kèm bot token).
func v09SanitizeSecret(msg string, secrets ...string) string {
	for _, s := range secrets {
		if s != "" {
			msg = strings.ReplaceAll(msg, s, "***")
		}
	}
	return msg
}

// v09ReportSend: gửi báo cáo học sinh/lớp qua email/Telegram theo cấu
// hình ParentReport hiện có; Zalo chỉ trả link + nội dung chia sẻ thủ
// công (không tự gửi khi không có API chính thức). Không lộ token/mật khẩu.
func (a *App) v09ReportSend(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w, r) {
		return
	}
	var in struct {
		StudentID string `json:"student_id"`
		ClassID   string `json:"class_id"`
		Channel   string `json:"channel"` // email|telegram|zalo|all (all = email+telegram đang bật + zalo thủ công)
		Days      int    `json:"days"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, "Dữ liệu không hợp lệ")
		return
	}
	channel := strings.ToLower(strings.TrimSpace(in.Channel))
	if channel == "" {
		channel = "all"
	}
	switch channel {
	case "email", "telegram", "zalo", "all":
	default:
		writeErr(w, 400, "Kênh gửi chỉ nhận email / telegram / zalo / all")
		return
	}
	a.mu.Lock()
	cfg := a.store.ParentReport
	var text, subject, studentID string
	if in.ClassID != "" {
		cl := a.classByID(in.ClassID)
		if cl == nil {
			a.mu.Unlock()
			writeErr(w, 404, "Không tìm thấy lớp")
			return
		}
		rep := a.v09BuildClassReportLocked(cl, in.Days, time.Now())
		text, subject = rep.Text, "Báo cáo học tập lớp "+cl.Name+" — QuangDev Ôn Thi 10"
	} else {
		st := a.studentByID(in.StudentID)
		if st == nil && in.StudentID == "" {
			st = a.reportStudent()
		}
		if st == nil {
			a.mu.Unlock()
			writeErr(w, 404, "Không tìm thấy học sinh (truyền student_id hoặc class_id)")
			return
		}
		rep := a.v09BuildStudentReportLocked(st, in.Days, time.Now())
		text, subject, studentID = rep.Text, "Báo cáo học tập — "+st.Name, st.ID
	}
	a.mu.Unlock()

	type result struct {
		Channel   string `json:"channel"`
		OK        bool   `json:"ok"`
		Sent      bool   `json:"sent"`
		Message   string `json:"message"`
		ShareURL  string `json:"share_url,omitempty"`
		ShareText string `json:"share_text,omitempty"`
	}
	results := []result{}
	logEntries := []ReportLogEntry{}
	sendOne := func(ch string, enabled bool, send func() (string, error)) {
		res := result{Channel: ch}
		if !enabled {
			res.Message = "Kênh " + ch + " chưa bật trong cấu hình báo cáo phụ huynh — bật và lưu cấu hình trước."
			results = append(results, res)
			return
		}
		secret, err := send()
		if err != nil {
			res.Message = v09SanitizeSecret(err.Error(), secret)
		} else {
			res.OK, res.Sent, res.Message = true, true, "Đã gửi thành công"
		}
		results = append(results, res)
		logEntries = append(logEntries, ReportLogEntry{
			ID: randID("log-"), At: time.Now(), Channel: ch, Kind: "v09-manual",
			StudentID: studentID, OK: res.OK, Message: res.Message})
	}
	if channel == "telegram" || channel == "all" {
		sendOne("telegram", cfg.TelegramEnabled, func() (string, error) {
			token, err := decryptSecret(cfg.TelegramTokenEnc)
			if cfg.TelegramTokenEnc == "" || err != nil {
				return "", fmt.Errorf("chưa nhập bot token Telegram (hoặc token lưu từ máy khác không giải mã được — nhập lại)")
			}
			return token, sendTelegram(token, cfg.TelegramChatID, text)
		})
	}
	if channel == "email" || channel == "all" {
		sendOne("email", cfg.EmailEnabled, func() (string, error) {
			pass := ""
			if cfg.SMTPPassEnc != "" {
				p, err := decryptSecret(cfg.SMTPPassEnc)
				if err != nil {
					return "", fmt.Errorf("mật khẩu SMTP lưu từ máy khác không giải mã được — nhập lại")
				}
				pass = p
			}
			return pass, sendSMTPEmail(cfg, pass, subject, text)
		})
	}
	if channel == "zalo" || channel == "all" {
		// Không có API Zalo chính thức cho việc tự gửi từ app này: trả
		// link chia sẻ + nội dung để giáo viên/phụ huynh tự dán gửi.
		results = append(results, result{
			Channel: "zalo", OK: true, Sent: false,
			Message:   "Zalo chưa có API gửi chính thức cho app này nên không tự gửi được — mở link, chọn người nhận rồi dán nội dung chia sẻ.",
			ShareURL:  "https://zalo.me/share?text=" + url.QueryEscape(text),
			ShareText: text,
		})
	}
	if len(logEntries) > 0 {
		a.mu.Lock()
		a.store.ReportLog = append(a.store.ReportLog, logEntries...)
		if len(a.store.ReportLog) > 100 {
			a.store.ReportLog = a.store.ReportLog[len(a.store.ReportLog)-100:]
		}
		a.saveLocked()
		a.mu.Unlock()
	}
	writeJSON(w, map[string]any{"ok": true, "results": results, "text": text,
		"config": publicReportConfig(cfg)})
}

// ============================================================
// 9) GIÁO VIÊN NHẬP ĐỀ + TRỘN ĐỀ + IN PHIẾU
// ============================================================

type v09ImportDefaults struct {
	Subject string
	Topic   string
	Level   string
	Type    string
	Source  string
}

type v09ParsedQuestion struct {
	Index       int      `json:"index"` // số thứ tự trong file (1-based)
	Subject     string   `json:"subject"`
	Topic       string   `json:"topic,omitempty"`
	Level       string   `json:"level,omitempty"`
	Type        string   `json:"type"`
	Question    string   `json:"question"`
	Options     []string `json:"options"`
	Answer      string   `json:"answer,omitempty"`
	Explanation string   `json:"explanation,omitempty"`
	Errors      []string `json:"errors"`
	Warnings    []string `json:"warnings"`
}

func (q *v09ParsedQuestion) valid() bool { return len(q.Errors) == 0 }

// v09NormalizeSubject: "Toán"/"math"/"toan" -> "toan" (trống nếu không rõ).
func v09NormalizeSubject(s string) string {
	switch normalizeAnswer(s) {
	case "toan", "math", "mathematics":
		return "toan"
	case "van", "ngu van", "literature", "tieng viet":
		return "van"
	case "anh", "tieng anh", "english":
		return "anh"
	}
	return ""
}

func v09NormalizeLevel(s string) string {
	switch normalizeAnswer(s) {
	case "nhan biet", "nhan-biet", "de", "1":
		return "nhan-biet"
	case "thong hieu", "thong-hieu", "2":
		return "thong-hieu"
	case "van dung", "van-dung", "3":
		return "van-dung"
	case "van dung cao", "van-dung-cao", "kho", "4":
		return "van-dung-cao"
	}
	return ""
}

// v09ValidateParsed chuẩn hóa + kiểm tra một câu, điền Errors/Warnings.
// Lựa chọn lưu dạng "A. ..." như ngân hàng gốc; đáp án trắc nghiệm là
// một chữ cái A-D (hoặc nội dung đáp án nếu giáo viên ghi dài).
func v09ValidateParsed(q *v09ParsedQuestion, def v09ImportDefaults) {
	q.Question = strings.TrimSpace(q.Question)
	q.Explanation = strings.TrimSpace(q.Explanation)
	if q.Subject == "" {
		q.Subject = def.Subject
	}
	q.Subject = v09NormalizeSubject(q.Subject)
	if q.Topic == "" {
		q.Topic = def.Topic
	}
	q.Topic = strings.TrimSpace(q.Topic)
	if q.Topic == "" {
		q.Topic = "giao-vien-nhap"
	}
	if q.Level == "" {
		q.Level = def.Level
	}
	q.Level = v09NormalizeLevel(q.Level)
	// Bỏ lựa chọn rỗng ở cuối, chuẩn hóa tiền tố A./B./C./D.
	opts := []string{}
	for _, o := range q.Options {
		opts = append(opts, strings.TrimSpace(stripOptionPrefix(o)))
	}
	for len(opts) > 0 && opts[len(opts)-1] == "" {
		opts = opts[:len(opts)-1]
	}
	q.Options = []string{}
	for i, o := range opts {
		q.Options = append(q.Options, string(rune('A'+i))+". "+o)
	}
	q.Answer = strings.TrimSpace(q.Answer)
	if q.Type == "" {
		q.Type = def.Type
	}
	if q.Type == "" {
		switch {
		case len(q.Options) >= 1:
			q.Type = "trac-nghiem"
		case q.Answer != "":
			q.Type = "dien-dap-an"
		default:
			q.Type = "tu-luan"
		}
	}
	if q.Errors == nil {
		q.Errors = []string{}
	}
	if q.Warnings == nil {
		q.Warnings = []string{}
	}
	if q.Question == "" {
		q.Errors = append(q.Errors, "thiếu nội dung câu hỏi")
	}
	if len([]rune(q.Question)) > 4000 {
		q.Errors = append(q.Errors, "nội dung câu hỏi quá dài (>4000 ký tự)")
	}
	if q.Subject == "" {
		q.Warnings = append(q.Warnings, "chưa rõ môn (chọn môn khi nhập để trộn đề theo môn)")
	}
	switch {
	case len(q.Options) == 1:
		q.Errors = append(q.Errors, "chỉ có 1 lựa chọn — cần ít nhất A/B hoặc bỏ lựa chọn để thành câu tự luận/điền đáp án")
	case len(q.Options) >= 2 && len(q.Options) < 4:
		q.Warnings = append(q.Warnings, fmt.Sprintf("chỉ có %d lựa chọn (thường là A-D)", len(q.Options)))
	case len(q.Options) > 6:
		q.Errors = append(q.Errors, "quá nhiều lựa chọn (>6)")
	}
	seenOpt := map[string]bool{}
	for i, o := range q.Options {
		body := stripOptionPrefix(o)
		if body == "" {
			q.Errors = append(q.Errors, fmt.Sprintf("lựa chọn %s trống", string(rune('A'+i))))
		}
		if seenOpt[normalizeAnswer(body)] && body != "" {
			q.Warnings = append(q.Warnings, "có lựa chọn trùng nội dung: "+body)
		}
		seenOpt[normalizeAnswer(body)] = true
	}
	// Đáp án một chữ cái: chuẩn hóa hoa + kiểm tra trong phạm vi lựa chọn.
	if len(q.Answer) == 1 && len(q.Options) >= 2 {
		c := q.Answer[0]
		if c >= 'a' && c <= 'z' {
			c = c - 'a' + 'A'
			q.Answer = string(c)
		}
		if c < 'A' || int(c-'A') >= len(q.Options) {
			q.Errors = append(q.Errors, fmt.Sprintf("đáp án %q nằm ngoài các lựa chọn A-%s",
				q.Answer, string(rune('A'+len(q.Options)-1))))
		}
	} else if len(q.Options) >= 2 && q.Answer != "" {
		// Đáp án ghi bằng nội dung: khớp một lựa chọn thì đổi thành chữ cái.
		matched := ""
		for i, o := range q.Options {
			if normalizeAnswer(stripOptionPrefix(o)) == normalizeAnswer(stripOptionPrefix(q.Answer)) {
				matched = string(rune('A' + i))
			}
		}
		if matched != "" {
			q.Answer = matched
		} else {
			q.Warnings = append(q.Warnings, "đáp án không khớp lựa chọn nào — kiểm tra lại (giữ nguyên nội dung đã ghi)")
		}
	}
	if q.Answer == "" {
		q.Warnings = append(q.Warnings, "chưa có đáp án (bổ sung sau hoặc để giáo viên chấm tay)")
	}
}

// ---- Parser văn bản thuần (dùng cho .txt, .docx, .pdf, ô text) ----

var (
	// Câu 1. / Câu 1: / 1) / 1. / Q1. ...
	v09ReQuestionStart = regexp.MustCompile(`(?i)^\s*(?:câu|cau|question|q)?\s*(\d{1,4})\s*[\.\)\:\-]\s*(.*)$`)
	// A. / B) / C: / D -
	v09ReOptionStart = regexp.MustCompile(`^\s*([A-Da-d])\s*[\.\)\:\-]\s*(.*)$`)
	// Đáp án: B / Dap an B / Answer: B / ĐA: B
	v09ReAnswerLine = regexp.MustCompile(`(?i)^\s*(?:đáp án|dap an|answer|đáp|đa|key)\s*[:\-]?\s*([A-Da-d])\b\.?\s*(.*)$`)
	// Giải thích: ... / Lời giải: ...
	v09ReExplainLine = regexp.MustCompile(`(?i)^\s*(?:giải thích|giai thich|lời giải|loi giai|explanation|hướng dẫn giải)\s*[:\-]\s*(.*)$`)
	// Môn: Toán / Chuyên đề: ... / Mức độ: Vận dụng
	v09ReMetaLine = regexp.MustCompile(`(?i)^\s*(môn|mon|subject|chuyên đề|chuyen de|topic|mức độ|muc do|level)\s*[:\-]\s*(.+)$`)
	// Bảng đáp án cuối đề: "1. B 2. C 3. A" (toàn dòng)
	v09ReAnswerKeyLine = regexp.MustCompile(`^\s*(?:\d{1,4}\s*[\.\)]\s*[A-Da-d]\b[\s,;|]*)+$`)
	v09ReAnswerKeyItem = regexp.MustCompile(`(\d{1,4})\s*[\.\)]\s*([A-Da-d])\b`)
	// Nhiều lựa chọn trên một dòng: "A. ... B. ... C. ... D. ..."
	v09ReInlineOption = regexp.MustCompile(`(?:^|\s)([A-D])\s*[\.\)]\s+`)
)

// v09SplitInlineOptions tách dòng chứa nhiều lựa chọn A-D trên một dòng.
// Chỉ tách khi thấy ít nhất 2 nhãn liên tiếp bắt đầu từ A hoặc nhãn đầu
// dòng (tránh tách nhầm chữ cái trong nội dung câu hỏi).
func v09SplitInlineOptions(line string) ([]string, bool) {
	locs := v09ReInlineOption.FindAllStringSubmatchIndex(line, -1)
	if len(locs) < 2 {
		return nil, false
	}
	// Nhãn đầu phải là A (hoặc ở đầu dòng) và các nhãn tăng dần.
	first := line[locs[0][2]:locs[0][3]]
	if first != "A" && strings.TrimSpace(line[:locs[0][0]]) != "" {
		return nil, false
	}
	for i := 1; i < len(locs); i++ {
		prev := line[locs[i-1][2]:locs[i-1][3]][0]
		cur := line[locs[i][2]:locs[i][3]][0]
		if cur != prev+1 {
			return nil, false
		}
	}
	var out []string
	for i, loc := range locs {
		end := len(line)
		if i+1 < len(locs) {
			end = locs[i+1][0]
		}
		out = append(out, strings.TrimSpace(line[loc[0]:end]))
	}
	return out, true
}

// v09ParseExamText tách câu hỏi từ văn bản đề thi đánh số.
// Mẫu nhận diện: "Câu 1."/"1)"/"1." mở câu, "A."-"D." lựa chọn (mỗi dòng
// hoặc cùng dòng), "Đáp án: B", "Giải thích: ...", bảng đáp án cuối đề
// "1. B 2. C", dòng "Môn:/Chuyên đề:/Mức độ:" đặt mặc định cho câu sau.
func v09ParseExamText(text string, def v09ImportDefaults) []v09ParsedQuestion {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	text = strings.TrimPrefix(text, "\ufeff")
	var out []v09ParsedQuestion
	var cur *v09ParsedQuestion
	field := "" // question|option|explanation — nơi nối dòng tiếp theo
	answerKeys := map[int]string{}
	curDef := def
	inAnswerKey := false // đang trong mục "ĐÁP ÁN" cuối đề
	flush := func() {
		if cur != nil {
			out = append(out, *cur)
			cur = nil
		}
	}
	startQuestion := func(num int, rest string) {
		flush()
		cur = &v09ParsedQuestion{Index: num, Subject: curDef.Subject,
			Topic: curDef.Topic, Level: curDef.Level, Type: curDef.Type,
			Question: strings.TrimSpace(rest), Options: []string{}}
		field = "question"
		// Câu hỏi và lựa chọn có thể cùng dòng: "... A. ... B. ..."
		if parts, ok := v09SplitInlineOptions(cur.Question); ok && len(parts) >= 2 {
			// Phần trước nhãn A đầu tiên là nội dung câu hỏi.
			loc := v09ReInlineOption.FindStringIndex(cur.Question)
			if loc != nil && strings.TrimSpace(cur.Question[:loc[0]]) != "" {
				cur.Question = strings.TrimSpace(cur.Question[:loc[0]])
				for _, p := range parts {
					if m := v09ReOptionStart.FindStringSubmatch(p); m != nil {
						cur.Options = append(cur.Options, m[2])
					}
				}
				field = "option"
			}
		}
	}
	addOption := func(letter, body string) {
		if cur == nil {
			return
		}
		idx := int(unicode.ToUpper(rune(letter[0])) - 'A')
		for len(cur.Options) <= idx {
			cur.Options = append(cur.Options, "")
		}
		cur.Options[idx] = strings.TrimSpace(body)
		field = "option"
	}
	for _, rawLine := range strings.Split(text, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		// Mục bảng đáp án cuối đề: tiêu đề "ĐÁP ÁN" đứng riêng một dòng,
		// các dòng sau là "1. B" / "1. B 2. C ..." (kể cả một mục/dòng).
		if n := normalizeAnswer(line); n == "dap an" || n == "bang dap an" ||
			n == "answer key" || n == "dap an va giai thich" {
			inAnswerKey = true
			continue
		}
		if inAnswerKey && v09ReAnswerKeyLine.MatchString(line) {
			for _, m := range v09ReAnswerKeyItem.FindAllStringSubmatch(line, -1) {
				n, _ := strconv.Atoi(m[1])
				answerKeys[n] = strings.ToUpper(m[2])
			}
			continue
		}
		// Bảng đáp án không có tiêu đề: dòng toàn "1. B 2. C ..." (>=2 mục).
		if v09ReAnswerKeyLine.MatchString(line) && strings.Count(line, ".")+strings.Count(line, ")") >= 2 {
			for _, m := range v09ReAnswerKeyItem.FindAllStringSubmatch(line, -1) {
				n, _ := strconv.Atoi(m[1])
				answerKeys[n] = strings.ToUpper(m[2])
			}
			continue
		}
		if m := v09ReMetaLine.FindStringSubmatch(line); m != nil &&
			(cur == nil || len(cur.Options) >= 2 || cur.Answer != "") {
			switch normalizeAnswer(m[1]) {
			case "mon", "subject":
				curDef.Subject = m[2]
			case "chuyen de", "topic":
				curDef.Topic = m[2]
			case "muc do", "level":
				curDef.Level = m[2]
			}
			continue
		}
		if m := v09ReAnswerLine.FindStringSubmatch(line); m != nil && cur != nil {
			cur.Answer = strings.ToUpper(m[1])
			if rest := strings.TrimSpace(m[2]); rest != "" {
				// "Đáp án: B. vì ..." — phần sau coi là giải thích nếu dài.
				rest = strings.TrimPrefix(rest, ".")
				rest = strings.TrimSpace(rest)
				if len([]rune(rest)) > 3 && cur.Explanation == "" {
					cur.Explanation = rest
				}
			}
			field = "explanation"
			continue
		}
		if m := v09ReExplainLine.FindStringSubmatch(line); m != nil && cur != nil {
			if cur.Explanation != "" {
				cur.Explanation += "\n"
			}
			cur.Explanation += strings.TrimSpace(m[1])
			field = "explanation"
			continue
		}
		// Câu mới phải nhận diện TRƯỚC lựa chọn cùng dòng: dòng
		// "Câu 2. ... A. ... B. ..." không được nuốt vào câu trước.
		if m := v09ReQuestionStart.FindStringSubmatch(line); m != nil {
			num, _ := strconv.Atoi(m[1])
			// Số thứ tự phải tăng dần hợp lý để tránh nhầm số trong nội dung
			// (ví dụ dòng "2024. ..." hoặc danh sách con).
			expected := 1
			if cur != nil {
				expected = cur.Index + 1
			} else if len(out) > 0 {
				expected = out[len(out)-1].Index + 1
			}
			if num == expected || (cur == nil && num >= 1 && num <= 500) ||
				(strings.HasPrefix(strings.ToLower(line), "câu") || strings.HasPrefix(strings.ToLower(line), "cau")) {
				startQuestion(num, m[2])
				continue
			}
		}
		// Dòng nhiều lựa chọn trên một dòng.
		if cur != nil && cur.Answer == "" {
			if parts, ok := v09SplitInlineOptions(line); ok {
				handled := true
				for _, p := range parts {
					m := v09ReOptionStart.FindStringSubmatch(p)
					if m == nil {
						handled = false
						break
					}
					addOption(m[1], m[2])
				}
				if handled {
					continue
				}
			}
		}
		if m := v09ReOptionStart.FindStringSubmatch(line); m != nil && cur != nil &&
			// Tránh nhầm dòng bắt đầu bằng chữ cái trong câu tự luận dài:
			// chỉ nhận khi câu chưa có đáp án và nhãn hợp thứ tự.
			cur.Answer == "" {
			idx := int(unicode.ToUpper(rune(m[1][0])) - 'A')
			if idx <= len(cur.Options) {
				addOption(m[1], m[2])
				continue
			}
		}
		// Dòng tiếp nối nội dung hiện tại.
		if cur == nil {
			// Văn bản trước câu 1 (tiêu đề đề thi...) bỏ qua; nếu cả file
			// không đánh số, gom thành một câu ở cuối xử lý.
			continue
		}
		switch field {
		case "option":
			if len(cur.Options) > 0 {
				last := len(cur.Options) - 1
				if cur.Options[last] != "" {
					cur.Options[last] += " "
				}
				cur.Options[last] += line
			}
		case "explanation":
			if cur.Explanation != "" {
				cur.Explanation += "\n"
			}
			cur.Explanation += line
		default:
			if cur.Question != "" {
				cur.Question += "\n"
			}
			cur.Question += line
		}
	}
	flush()
	// File không đánh số câu nào: coi toàn bộ là một câu (báo lỗi rõ khi
	// xem trước nếu thiếu lựa chọn/đáp án) thay vì trả rỗng khó hiểu.
	if len(out) == 0 && strings.TrimSpace(text) != "" {
		out = append(out, v09ParsedQuestion{Index: 1, Subject: def.Subject,
			Topic: def.Topic, Level: def.Level, Type: def.Type,
			Question: strings.TrimSpace(text), Options: []string{},
			Warnings: []string{"không nhận diện được mẫu đánh số Câu 1./1) — toàn bộ văn bản được coi là một câu"}})
	}
	for i := range out {
		if out[i].Answer == "" {
			if k, ok := answerKeys[out[i].Index]; ok {
				out[i].Answer = k
			}
		}
		v09ValidateParsed(&out[i], def)
	}
	return out
}

// ---- Parser bảng (CSV / Excel) ----

func v09HeaderField(h string) string {
	switch normalizeAnswer(h) {
	case "cau hoi", "question", "noi dung", "noi dung cau hoi", "de bai", "cau":
		return "question"
	case "a", "lua chon a", "dap an a", "option a", "phuong an a":
		return "optA"
	case "b", "lua chon b", "dap an b", "option b", "phuong an b":
		return "optB"
	case "c", "lua chon c", "dap an c", "option c", "phuong an c":
		return "optC"
	case "d", "lua chon d", "dap an d", "option d", "phuong an d":
		return "optD"
	case "dap an", "dap an dung", "answer", "key", "da":
		return "answer"
	case "giai thich", "loi giai", "explanation", "huong dan":
		return "explanation"
	case "mon", "subject":
		return "subject"
	case "chuyen de", "topic", "chu de":
		return "topic"
	case "muc do", "level", "do kho":
		return "level"
	case "loai", "type", "dang", "dang cau":
		return "type"
	case "stt", "so", "no", "id", "ma":
		return "ignore"
	}
	return ""
}

// v09QuestionsFromRows: mỗi hàng một câu. Có hàng tiêu đề (Câu hỏi|A|B|C|D|
// Đáp án|Giải thích|Môn|Chuyên đề|Mức độ) thì theo tiêu đề; không có thì
// theo thứ tự cột [câu hỏi, A, B, C, D, đáp án, giải thích]. Bảng một cột
// chứa đề đánh số thì chuyển sang parser văn bản.
func v09QuestionsFromRows(rows [][]string, def v09ImportDefaults) []v09ParsedQuestion {
	// Bỏ hàng trống hoàn toàn.
	clean := [][]string{}
	maxCols := 0
	for _, r := range rows {
		empty := true
		for _, c := range r {
			if strings.TrimSpace(c) != "" {
				empty = false
			}
		}
		if !empty {
			clean = append(clean, r)
			if len(r) > maxCols {
				maxCols = len(r)
			}
		}
	}
	if len(clean) == 0 {
		return []v09ParsedQuestion{}
	}
	if maxCols == 1 {
		lines := []string{}
		for _, r := range clean {
			lines = append(lines, r[0])
		}
		return v09ParseExamText(strings.Join(lines, "\n"), def)
	}
	fields := map[int]string{}
	start := 0
	for i, h := range clean[0] {
		if f := v09HeaderField(h); f != "" {
			fields[i] = f
		}
	}
	if _, hasQ := func() (string, bool) {
		for _, f := range fields {
			if f == "question" {
				return f, true
			}
		}
		return "", false
	}(); hasQ {
		start = 1
	} else {
		fields = map[int]string{0: "question", 1: "optA", 2: "optB", 3: "optC",
			4: "optD", 5: "answer", 6: "explanation"}
	}
	var out []v09ParsedQuestion
	for ri := start; ri < len(clean); ri++ {
		row := clean[ri]
		q := v09ParsedQuestion{Index: len(out) + 1, Options: []string{}}
		opts := map[string]string{}
		for ci, cell := range row {
			cell = strings.TrimSpace(cell)
			switch fields[ci] {
			case "question":
				q.Question = cell
			case "optA", "optB", "optC", "optD":
				opts[fields[ci]] = cell
			case "answer":
				q.Answer = cell
			case "explanation":
				q.Explanation = cell
			case "subject":
				q.Subject = cell
			case "topic":
				q.Topic = cell
			case "level":
				q.Level = cell
			case "type":
				q.Type = cell
			}
		}
		for _, k := range []string{"optA", "optB", "optC", "optD"} {
			if v, ok := opts[k]; ok {
				q.Options = append(q.Options, v)
			}
		}
		// Ô câu hỏi chứa sẵn lựa chọn A-D cùng ô (xuất từ Word/Excel gộp).
		if len(q.Options) == 0 && strings.Contains(q.Question, "\n") {
			if parsed := v09ParseExamText("Câu 1. "+q.Question, def); len(parsed) == 1 &&
				len(parsed[0].Options) >= 2 {
				q.Question, q.Options = parsed[0].Question, parsed[0].Options
				if q.Answer == "" {
					q.Answer = parsed[0].Answer
				}
			}
		}
		v09ValidateParsed(&q, def)
		out = append(out, q)
	}
	return out
}

// v09ParseCSVText: tự nhận dấu phân cách , ; hoặc tab từ dòng đầu.
func v09ParseCSVText(text string, def v09ImportDefaults) ([]v09ParsedQuestion, error) {
	text = strings.TrimPrefix(text, "\ufeff")
	first := text
	if i := strings.IndexByte(text, '\n'); i >= 0 {
		first = text[:i]
	}
	delim := ','
	best := strings.Count(first, ",")
	for _, d := range []rune{';', '\t'} {
		if n := strings.Count(first, string(d)); n > best {
			best, delim = n, d
		}
	}
	r := csv.NewReader(strings.NewReader(text))
	r.Comma = delim
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	r.TrimLeadingSpace = true
	rows, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("file CSV không đọc được: %v", err)
	}
	return v09QuestionsFromRows(rows, def), nil
}

// ---- DOCX / XLSX (zip + XML, chỉ thư viện chuẩn) ----

func v09ZipEntry(zr *zip.Reader, name string) ([]byte, error) {
	for _, f := range zr.File {
		if f.Name == name {
			if f.UncompressedSize64 > 20<<20 {
				return nil, fmt.Errorf("thành phần %s trong file quá lớn", name)
			}
			rc, err := f.Open()
			if err != nil {
				return nil, err
			}
			defer rc.Close()
			return io.ReadAll(io.LimitReader(rc, 20<<20))
		}
	}
	return nil, fmt.Errorf("không thấy %s trong file (file có thể không phải định dạng này)", name)
}

// v09DocxText: trích đoạn văn từ word/document.xml (w:p -> dòng,
// w:t -> chữ, w:tab/w:br -> khoảng trắng/xuống dòng). Bảng trong Word
// cũng thành các đoạn văn nối tiếp. Không đọc được công thức MathType/
// ảnh/hình vẽ — giới hạn ghi rõ khi trả kết quả nhập.
func v09DocxText(data []byte) (string, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", fmt.Errorf("file .docx không mở được (không phải zip hợp lệ): %v", err)
	}
	raw, err := v09ZipEntry(zr, "word/document.xml")
	if err != nil {
		return "", err
	}
	dec := xml.NewDecoder(bytes.NewReader(raw))
	var lines []string
	var cur strings.Builder
	inPara := false
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", fmt.Errorf("word/document.xml không đọc được: %v", err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "p":
				inPara = true
				cur.Reset()
			case "tab":
				if inPara {
					cur.WriteString("\t")
				}
			case "br", "cr":
				if inPara {
					cur.WriteString("\n")
				}
			}
		case xml.EndElement:
			if t.Name.Local == "p" && inPara {
				lines = append(lines, cur.String())
				inPara = false
			}
		case xml.CharData:
			if inPara {
				cur.Write([]byte(t))
			}
		}
	}
	text := strings.Join(lines, "\n")
	if len(text) > v09MaxImportText {
		text = text[:v09MaxImportText]
	}
	return text, nil
}

// v09XLSXRows: đọc mọi sheet của .xlsx (sharedStrings + inlineStr + số).
// Trả các hàng của sheet có nhiều dữ liệu nhất (đề thường nằm một sheet).
func v09XLSXRows(data []byte) ([][]string, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("file .xlsx không mở được (không phải zip hợp lệ): %v", err)
	}
	shared := []string{}
	if raw, err := v09ZipEntry(zr, "xl/sharedStrings.xml"); err == nil {
		dec := xml.NewDecoder(bytes.NewReader(raw))
		var cur strings.Builder
		inSI, inT := false, false
		for {
			tok, err := dec.Token()
			if err != nil {
				break
			}
			switch t := tok.(type) {
			case xml.StartElement:
				if t.Name.Local == "si" {
					inSI, cur = true, strings.Builder{}
				} else if t.Name.Local == "t" && inSI {
					inT = true
				}
			case xml.EndElement:
				if t.Name.Local == "t" {
					inT = false
				} else if t.Name.Local == "si" && inSI {
					shared = append(shared, cur.String())
					inSI = false
				}
			case xml.CharData:
				if inSI && inT {
					cur.Write([]byte(t))
				}
			}
		}
	}
	var sheetNames []string
	for _, f := range zr.File {
		if strings.HasPrefix(f.Name, "xl/worksheets/") && strings.HasSuffix(f.Name, ".xml") {
			sheetNames = append(sheetNames, f.Name)
		}
	}
	if len(sheetNames) == 0 {
		return nil, fmt.Errorf("file .xlsx không có sheet nào (xl/worksheets/*.xml)")
	}
	sort.Strings(sheetNames)
	var best [][]string
	bestCells := -1
	for _, name := range sheetNames {
		raw, err := v09ZipEntry(zr, name)
		if err != nil {
			continue
		}
		rows, cells := v09ParseSheetXML(raw, shared)
		if cells > bestCells {
			best, bestCells = rows, cells
		}
	}
	if best == nil {
		return nil, fmt.Errorf("không đọc được dữ liệu sheet trong file .xlsx")
	}
	return best, nil
}

func v09ColIndex(ref string) int {
	idx := 0
	for _, c := range ref {
		if c >= 'A' && c <= 'Z' {
			idx = idx*26 + int(c-'A'+1)
		} else if c >= 'a' && c <= 'z' {
			idx = idx*26 + int(c-'a'+1)
		} else {
			break
		}
	}
	return idx - 1
}

func v09ParseSheetXML(raw []byte, shared []string) ([][]string, int) {
	dec := xml.NewDecoder(bytes.NewReader(raw))
	var rows [][]string
	var row []string
	cells := 0
	inRow, inCell, inV, inT := false, false, false, false
	cellType, cellRef := "", ""
	var val strings.Builder
	flushCell := func() {
		if !inCell {
			return
		}
		text := val.String()
		if cellType == "s" {
			if n, err := strconv.Atoi(strings.TrimSpace(text)); err == nil &&
				n >= 0 && n < len(shared) {
				text = shared[n]
			} else {
				text = ""
			}
		}
		ci := v09ColIndex(cellRef)
		if ci < 0 {
			ci = len(row)
		}
		for len(row) <= ci {
			row = append(row, "")
		}
		row[ci] = text
		if strings.TrimSpace(text) != "" {
			cells++
		}
		inCell = false
	}
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "row":
				inRow, row = true, []string{}
			case "c":
				if inRow {
					inCell, cellType, cellRef = true, "", ""
					val.Reset()
					for _, at := range t.Attr {
						if at.Name.Local == "t" {
							cellType = at.Value
						} else if at.Name.Local == "r" {
							cellRef = at.Value
						}
					}
				}
			case "v":
				inV = true
			case "t":
				inT = true
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "v":
				inV = false
			case "t":
				inT = false
			case "c":
				flushCell()
			case "row":
				if inRow {
					rows = append(rows, row)
				}
				inRow = false
			}
		case xml.CharData:
			if inCell && (inV || inT) {
				val.Write([]byte(t))
			}
		}
	}
	return rows, cells
}

// ---- PDF (trích text cơ bản, chỉ thư viện chuẩn) ----
//
// Đọc các content stream không nén hoặc FlateDecode, lấy chuỗi trong toán
// tử Tj/TJ/'/" và xuống dòng theo Td/TD/T*/ET. GIỚI HẠN: PDF dùng font
// mã hóa riêng/ToUnicode phức tạp, PDF scan ảnh, chữ vẽ thành đường nét
// sẽ trích sai/thiếu — khi đó giáo viên nên xuất đề sang .docx/.txt.

func v09PDFDecodeString(s string) string {
	var b []byte
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			i++
			switch s[i] {
			case 'n':
				b = append(b, '\n')
			case 'r':
				b = append(b, '\r')
			case 't':
				b = append(b, '\t')
			case '(', ')', '\\':
				b = append(b, s[i])
			default:
				if s[i] >= '0' && s[i] <= '7' {
					v := int(s[i] - '0')
					for k := 0; k < 2 && i+1 < len(s) && s[i+1] >= '0' && s[i+1] <= '7'; k++ {
						i++
						v = v*8 + int(s[i]-'0')
					}
					b = append(b, byte(v))
				} else {
					b = append(b, s[i])
				}
			}
			continue
		}
		b = append(b, s[i])
	}
	return v09PDFBytesToText(b)
}

func v09PDFBytesToText(b []byte) string {
	// UTF-16BE có BOM (chuỗi hex của nhiều PDF tiếng Việt).
	if len(b) >= 2 && b[0] == 0xFE && b[1] == 0xFF {
		u := make([]uint16, 0, len(b)/2)
		for i := 2; i+1 < len(b); i += 2 {
			u = append(u, uint16(b[i])<<8|uint16(b[i+1]))
		}
		return string(utf16.Decode(u))
	}
	return string(b)
}

func v09PDFHexToText(hexStr string) string {
	hexStr = strings.Join(strings.Fields(hexStr), "")
	if len(hexStr)%2 == 1 {
		hexStr += "0"
	}
	b := make([]byte, 0, len(hexStr)/2)
	for i := 0; i+1 < len(hexStr); i += 2 {
		v, err := strconv.ParseUint(hexStr[i:i+2], 16, 8)
		if err != nil {
			return ""
		}
		b = append(b, byte(v))
	}
	return v09PDFBytesToText(b)
}

var (
	v09RePDFStringOp = regexp.MustCompile(`(?s)\((?:\\.|[^()\\])*\)\s*(?:Tj|'|")`)
	v09RePDFArrayOp  = regexp.MustCompile(`(?s)\[(.*?)\]\s*TJ`)
	v09RePDFInArray  = regexp.MustCompile(`\((?:\\.|[^()\\])*\)|<([0-9A-Fa-f\s]+)>|(-?\d+(?:\.\d+)?)`)
	v09RePDFHexOp    = regexp.MustCompile(`<([0-9A-Fa-f\s]{2,})>\s*(?:Tj|'|")`)
	v09RePDFNewline  = regexp.MustCompile(`(?:-?\d+(?:\.\d+)?\s+-?\d+(?:\.\d+)?\s+(?:Td|TD)|\bT\*|\bET\b)`)
)

// v09PDFStreamText trích text từ một content stream đã giải nén.
func v09PDFStreamText(content string) string {
	// Đánh dấu xuống dòng trước, rồi trích chuỗi theo thứ tự xuất hiện.
	content = v09RePDFNewline.ReplaceAllString(content, "\n\x00NL\x00\n")
	type piece struct {
		pos  int
		text string
	}
	var pieces []piece
	for _, m := range v09RePDFStringOp.FindAllStringIndex(content, -1) {
		raw := content[m[0]:m[1]]
		open := strings.Index(raw, "(")
		// Tìm dấu đóng ngoặc cân bằng cuối cùng trước toán tử.
		depth, end := 0, -1
		for i := open; i < len(raw); i++ {
			if raw[i] == '\\' {
				i++
				continue
			}
			if raw[i] == '(' {
				depth++
			} else if raw[i] == ')' {
				depth--
				if depth == 0 {
					end = i
					break
				}
			}
		}
		if end > open {
			pieces = append(pieces, piece{m[0], v09PDFDecodeString(raw[open+1 : end])})
		}
	}
	for _, m := range v09RePDFArrayOp.FindAllStringSubmatchIndex(content, -1) {
		inner := content[m[2]:m[3]]
		var sb strings.Builder
		for _, im := range v09RePDFInArray.FindAllStringSubmatch(inner, -1) {
			switch {
			case strings.HasPrefix(im[0], "("):
				sb.WriteString(v09PDFDecodeString(im[0][1 : len(im[0])-1]))
			case im[1] != "":
				sb.WriteString(v09PDFHexToText(im[1]))
			case im[2] != "":
				// Khoảng cách lớn trong TJ thường là dấu cách giữa từ.
				if v, err := strconv.ParseFloat(im[2], 64); err == nil && v < -120 {
					sb.WriteString(" ")
				}
			}
		}
		pieces = append(pieces, piece{m[0], sb.String()})
	}
	for _, m := range v09RePDFHexOp.FindAllStringSubmatchIndex(content, -1) {
		pieces = append(pieces, piece{m[0], v09PDFHexToText(content[m[2]:m[3]])})
	}
	for i := 0; ; {
		j := strings.Index(content[i:], "\x00NL\x00")
		if j < 0 {
			break
		}
		pieces = append(pieces, piece{i + j, "\n"})
		i += j + 4
	}
	sort.Slice(pieces, func(i, j int) bool { return pieces[i].pos < pieces[j].pos })
	var b strings.Builder
	for _, p := range pieces {
		b.WriteString(p.text)
		if p.text != "\n" && !strings.HasSuffix(p.text, " ") &&
			!strings.HasSuffix(p.text, "\n") {
			b.WriteString(" ")
		}
	}
	return b.String()
}

func v09PDFText(data []byte) (string, error) {
	if !bytes.HasPrefix(bytes.TrimSpace(data), []byte("%PDF")) {
		return "", fmt.Errorf("file không bắt đầu bằng %%PDF — không phải PDF hợp lệ")
	}
	var out strings.Builder
	rest := data
	streams := 0
	for {
		i := bytes.Index(rest, []byte("stream"))
		if i < 0 {
			break
		}
		start := i + len("stream")
		// Bỏ qua "endstream" khi tìm "stream".
		if i >= 3 && string(rest[i-3:i]) == "end" {
			rest = rest[start:]
			continue
		}
		if start < len(rest) && rest[start] == '\r' {
			start++
		}
		if start < len(rest) && rest[start] == '\n' {
			start++
		}
		j := bytes.Index(rest[start:], []byte("endstream"))
		if j < 0 {
			break
		}
		raw := bytes.TrimRight(rest[start:start+j], "\r\n")
		rest = rest[start+j+len("endstream"):]
		streams++
		// Thử FlateDecode (zlib), rồi raw flate, cuối cùng coi là text thô.
		var content []byte
		if zr, err := zlib.NewReader(bytes.NewReader(raw)); err == nil {
			content, _ = io.ReadAll(io.LimitReader(zr, v09MaxImportText))
			zr.Close()
		}
		if len(content) == 0 {
			fr := flate.NewReader(bytes.NewReader(raw))
			content, _ = io.ReadAll(io.LimitReader(fr, v09MaxImportText))
			fr.Close()
		}
		if len(content) == 0 {
			content = raw
		}
		if bytes.Contains(content, []byte("Tj")) || bytes.Contains(content, []byte("TJ")) {
			out.WriteString(v09PDFStreamText(string(content)))
			out.WriteString("\n")
		}
		if out.Len() > v09MaxImportText {
			break
		}
	}
	text := out.String()
	if len(text) > v09MaxImportText {
		text = text[:v09MaxImportText]
	}
	if strings.TrimSpace(text) == "" {
		return "", fmt.Errorf("không trích được chữ từ PDF (có thể là PDF scan ảnh hoặc font mã hóa riêng) — hãy xuất đề sang .docx/.txt rồi nhập lại")
	}
	_ = streams
	return text, nil
}

// ---- API nhập đề ----

func v09DetectImportFormat(format, filename string, data []byte) string {
	f := strings.ToLower(strings.TrimSpace(format))
	f = strings.TrimPrefix(f, ".")
	switch f {
	case "csv", "txt", "text", "docx", "xlsx", "pdf":
		if f == "text" {
			return "txt"
		}
		return f
	}
	name := strings.ToLower(filename)
	for _, ext := range []string{".docx", ".xlsx", ".pdf", ".csv", ".txt"} {
		if strings.HasSuffix(name, ext) {
			return ext[1:]
		}
	}
	if bytes.HasPrefix(bytes.TrimSpace(data), []byte("%PDF")) {
		return "pdf"
	}
	if len(data) >= 2 && data[0] == 'P' && data[1] == 'K' {
		// Zip: phân biệt docx/xlsx theo thành phần bên trong.
		if zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data))); err == nil {
			for _, file := range zr.File {
				if file.Name == "word/document.xml" {
					return "docx"
				}
				if strings.HasPrefix(file.Name, "xl/worksheets/") {
					return "xlsx"
				}
			}
		}
	}
	return "txt"
}

const v09ImportLimitation = "Parser thư viện chuẩn: .docx/.xlsx đọc zip+XML (không đọc công thức MathType/ảnh), .pdf chỉ trích text từ content stream không nén/FlateDecode (PDF scan/font mã hóa riêng có thể sai/thiếu — nên xuất sang .docx/.txt). Mẫu câu nhận diện: Câu 1./1) + A-D + Đáp án:/bảng đáp án cuối đề; câu lỗi được báo từng câu ở errors, câu thiếu đáp án/môn chỉ cảnh báo."

// v09ParseImportFile trả danh sách câu đã kiểm tra từng câu.
func v09ParseImportFile(format, filename string, data []byte, def v09ImportDefaults) ([]v09ParsedQuestion, string, error) {
	if len(data) == 0 {
		return nil, "", fmt.Errorf("file trống")
	}
	if len(data) > v09MaxImportBytes {
		return nil, "", fmt.Errorf("file quá lớn (tối đa %d MB)", v09MaxImportBytes>>20)
	}
	format = v09DetectImportFormat(format, filename, data)
	var qs []v09ParsedQuestion
	var err error
	switch format {
	case "csv":
		qs, err = v09ParseCSVText(string(data), def)
	case "txt":
		qs = v09ParseExamText(string(data), def)
	case "docx":
		var text string
		text, err = v09DocxText(data)
		if err == nil {
			qs = v09ParseExamText(text, def)
		}
	case "xlsx":
		var rows [][]string
		rows, err = v09XLSXRows(data)
		if err == nil {
			qs = v09QuestionsFromRows(rows, def)
		}
	case "pdf":
		var text string
		text, err = v09PDFText(data)
		if err == nil {
			qs = v09ParseExamText(text, def)
		}
	default:
		err = fmt.Errorf("định dạng không hỗ trợ: %s (nhận csv/txt/docx/xlsx/pdf)", format)
	}
	if err != nil {
		return nil, format, err
	}
	if len(qs) > v09MaxImportQ {
		qs = qs[:v09MaxImportQ]
	}
	return qs, format, nil
}

// v09TeacherImport: nhập đề giáo viên.
//   - multipart/form-data: file + subject/topic/level/type/save(true/false)
//   - hoặc JSON: {format, filename, content_text | content_base64,
//     subject, topic, level, type, save}
//
// Mặc định save=false = chỉ xem trước + báo lỗi từng câu; save=true lưu
// các câu hợp lệ vào ngân hàng giáo viên (v09-teacher.json), bỏ qua câu
// lỗi và câu trùng nội dung+môn đã có.
func (a *App) v09TeacherImport(w http.ResponseWriter, r *http.Request) {
	if !a.requireManage(w, r) {
		return
	}
	var data []byte
	var format, filename string
	def := v09ImportDefaults{}
	save := false
	ct := r.Header.Get("Content-Type")
	if strings.HasPrefix(ct, "multipart/form-data") {
		r.Body = http.MaxBytesReader(w, r.Body, v09MaxImportBytes+(1<<20))
		if err := r.ParseMultipartForm(v09MaxImportBytes); err != nil {
			writeErr(w, 400, "Không đọc được form tải file (file tối đa 10 MB): "+err.Error())
			return
		}
		file, header, err := r.FormFile("file")
		if err != nil {
			writeErr(w, 400, "Thiếu file đề (trường form 'file')")
			return
		}
		defer file.Close()
		data, err = io.ReadAll(io.LimitReader(file, v09MaxImportBytes+1))
		if err != nil {
			writeErr(w, 400, "Không đọc được file: "+err.Error())
			return
		}
		filename = header.Filename
		format = r.FormValue("format")
		def.Subject, def.Topic = r.FormValue("subject"), r.FormValue("topic")
		def.Level, def.Type = r.FormValue("level"), r.FormValue("type")
		save = r.FormValue("save") == "true" || r.FormValue("save") == "1"
	} else {
		var in struct {
			Format        string `json:"format"`
			Filename      string `json:"filename"`
			ContentText   string `json:"content_text"`
			ContentBase64 string `json:"content_base64"`
			Subject       string `json:"subject"`
			Topic         string `json:"topic"`
			Level         string `json:"level"`
			Type          string `json:"type"`
			Save          bool   `json:"save"`
		}
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 16<<20))
		if err != nil || json.Unmarshal(body, &in) != nil {
			writeErr(w, 400, "Dữ liệu nhập đề không hợp lệ (JSON hoặc multipart)")
			return
		}
		format, filename, save = in.Format, in.Filename, in.Save
		def.Subject, def.Topic, def.Level, def.Type = in.Subject, in.Topic, in.Level, in.Type
		if in.ContentBase64 != "" {
			data, err = base64.StdEncoding.DecodeString(in.ContentBase64)
			if err != nil {
				writeErr(w, 400, "content_base64 không giải mã được")
				return
			}
		} else {
			data = []byte(in.ContentText)
		}
	}
	if len(data) > v09MaxImportBytes {
		writeErr(w, 413, fmt.Sprintf("File quá lớn (tối đa %d MB)", v09MaxImportBytes>>20))
		return
	}
	def.Source = filename
	qs, detected, err := v09ParseImportFile(format, filename, data, def)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	valid, invalid := 0, 0
	for _, q := range qs {
		if q.valid() {
			valid++
		} else {
			invalid++
		}
	}
	resp := map[string]any{"ok": true, "format": detected, "filename": filename,
		"total": len(qs), "valid": valid, "invalid": invalid, "questions": qs,
		"saved": 0, "duplicates": 0, "limitations": v09ImportLimitation}
	if !save {
		resp["preview"] = true
		writeJSON(w, resp)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	st, err := a.v09LoadTeacherLocked()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if len(st.Questions)+valid > v09MaxTeacherBank {
		writeErr(w, 400, fmt.Sprintf("Ngân hàng giáo viên tối đa %d câu (hiện %d) — xóa bớt câu cũ trước",
			v09MaxTeacherBank, len(st.Questions)))
		return
	}
	existing := map[string]bool{}
	for _, q := range st.Questions {
		existing[q.Subject+"|"+normalizeAnswer(q.Question.Question)] = true
	}
	importID := randID("nhap-")
	saved, dup := 0, 0
	now := time.Now()
	for _, q := range qs {
		if !q.valid() {
			continue
		}
		key := q.Subject + "|" + normalizeAnswer(q.Question)
		if existing[key] {
			dup++
			continue
		}
		existing[key] = true
		st.Questions = append(st.Questions, v09TeacherQuestion{
			Question: Question{ID: randID("gv-"), Subject: q.Subject, Topic: q.Topic,
				Level: q.Level, Type: q.Type, Question: q.Question, Options: q.Options,
				Answer: q.Answer, Explanation: q.Explanation, Personal: true},
			Source: filename, ImportID: importID, CreatedAt: now})
		saved++
	}
	if err := a.v09SaveTeacherLocked(st); err != nil {
		writeErr(w, 500, "Không lưu được ngân hàng giáo viên: "+err.Error())
		return
	}
	resp["preview"] = false
	resp["saved"], resp["duplicates"] = saved, dup
	resp["import_id"] = importID
	resp["bank_total"] = len(st.Questions)
	writeJSON(w, resp)
}

func (a *App) v09TeacherQuestions(w http.ResponseWriter, r *http.Request) {
	if !a.v09RequireAdmin(w, r) {
		return
	}
	q := r.URL.Query()
	subject := v09NormalizeSubject(q.Get("subject"))
	topic, search := strings.TrimSpace(q.Get("topic")), normalizeAnswer(q.Get("q"))
	a.mu.Lock()
	defer a.mu.Unlock()
	st, err := a.v09LoadTeacherLocked()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	out := []v09TeacherQuestion{}
	bySubject := map[string]int{}
	for _, item := range st.Questions {
		bySubject[item.Subject]++
		if subject != "" && item.Subject != subject {
			continue
		}
		if topic != "" && item.Topic != topic {
			continue
		}
		if search != "" && !strings.Contains(normalizeAnswer(item.Question.Question), search) {
			continue
		}
		out = append(out, item)
	}
	writeJSON(w, map[string]any{"ok": true, "total": len(st.Questions),
		"by_subject": bySubject, "questions": out})
}

func (a *App) v09TeacherQuestionsDelete(w http.ResponseWriter, r *http.Request) {
	if !a.requireManage(w, r) {
		return
	}
	var in struct {
		IDs      []string `json:"ids"`
		ImportID string   `json:"import_id"`
	}
	if err := readJSON(r, &in); err != nil || (len(in.IDs) == 0 && in.ImportID == "") {
		writeErr(w, 400, "Truyền ids hoặc import_id cần xóa")
		return
	}
	ids := map[string]bool{}
	for _, id := range in.IDs {
		ids[id] = true
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	st, err := a.v09LoadTeacherLocked()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	kept := []v09TeacherQuestion{}
	deleted := 0
	for _, item := range st.Questions {
		if ids[item.ID] || (in.ImportID != "" && item.ImportID == in.ImportID) {
			deleted++
			continue
		}
		kept = append(kept, item)
	}
	st.Questions = kept
	if err := a.v09SaveTeacherLocked(st); err != nil {
		writeErr(w, 500, "Không lưu được sau khi xóa: "+err.Error())
		return
	}
	writeJSON(w, map[string]any{"ok": true, "deleted": deleted, "bank_total": len(kept)})
}

// ---- Trộn đề + in phiếu ----

// v09ShuffleOptions trộn thứ tự lựa chọn và remap đáp án chữ cái.
func v09ShuffleOptions(q Question, rng *mathrand.Rand) Question {
	if len(q.Options) < 2 {
		return q
	}
	ans := strings.TrimSpace(q.Answer)
	ansIdx := -1
	if len(ans) == 1 && ans[0] >= 'A' && ans[0] <= 'Z' {
		ansIdx = int(ans[0] - 'A')
	}
	order := rng.Perm(len(q.Options))
	opts := make([]string, len(q.Options))
	newAns := ans
	for newPos, oldPos := range order {
		opts[newPos] = string(rune('A'+newPos)) + ". " + stripOptionPrefix(q.Options[oldPos])
		if oldPos == ansIdx {
			newAns = string(rune('A' + newPos))
		}
	}
	q.Options, q.Answer = opts, newAns
	return q
}

// v09TeacherMix: trộn đề theo môn/chuyên đề/mức độ/số câu/seed. Cùng
// seed + cùng ngân hàng cho cùng một đề (in lại đúng phiếu cũ). Đề đã
// trộn được lưu snapshot để in phiếu/đáp án riêng.
func (a *App) v09TeacherMix(w http.ResponseWriter, r *http.Request) {
	if !a.requireManage(w, r) {
		return
	}
	var in struct {
		Title          string `json:"title"`
		Subject        string `json:"subject"`
		Topic          string `json:"topic"`
		Level          string `json:"level"`
		Count          int    `json:"count"`
		Seed           int64  `json:"seed"`
		Minutes        int    `json:"minutes"`
		Source         string `json:"source"` // teacher (mặc định) | builtin | all
		ShuffleOptions *bool  `json:"shuffle_options"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, "Dữ liệu không hợp lệ")
		return
	}
	subject := v09NormalizeSubject(in.Subject)
	if in.Subject != "" && subject == "" {
		writeErr(w, 400, "Môn chỉ nhận toan / van / anh")
		return
	}
	level := v09NormalizeLevel(in.Level)
	source := strings.ToLower(strings.TrimSpace(in.Source))
	if source == "" {
		source = "teacher"
	}
	if source != "teacher" && source != "builtin" && source != "all" {
		writeErr(w, 400, "Nguồn câu chỉ nhận teacher / builtin / all")
		return
	}
	count := in.Count
	if count <= 0 {
		count = 20
	}
	if count > 100 {
		count = 100
	}
	seed := in.Seed
	if seed == 0 {
		seed = time.Now().UnixNano() % 1_000_000_007
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	st, err := a.v09LoadTeacherLocked()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	var pool []Question
	if source == "teacher" || source == "all" {
		for _, item := range st.Questions {
			pool = append(pool, item.Question)
		}
	}
	if source == "builtin" || source == "all" {
		pool = append(pool, a.allQuestions()...)
	}
	filtered := []Question{}
	for _, q := range pool {
		if subject != "" && q.Subject != subject {
			continue
		}
		if in.Topic != "" && q.Topic != in.Topic {
			continue
		}
		if level != "" && q.Level != level {
			continue
		}
		filtered = append(filtered, q)
	}
	if len(filtered) == 0 {
		writeErr(w, 400, "Không có câu nào khớp lựa chọn — nhập đề vào ngân hàng giáo viên trước hoặc nới điều kiện lọc")
		return
	}
	// Sắp xếp ổn định trước khi trộn để cùng seed ra cùng đề.
	sort.Slice(filtered, func(i, j int) bool { return filtered[i].ID < filtered[j].ID })
	rng := mathrand.New(mathrand.NewSource(seed))
	rng.Shuffle(len(filtered), func(i, j int) { filtered[i], filtered[j] = filtered[j], filtered[i] })
	warning := ""
	if count > len(filtered) {
		warning = fmt.Sprintf("Ngân hàng chỉ có %d câu khớp, đề lấy toàn bộ %d câu", len(filtered), len(filtered))
		count = len(filtered)
	}
	shuffleOpts := in.ShuffleOptions == nil || *in.ShuffleOptions
	picked := make([]Question, 0, count)
	for _, q := range filtered[:count] {
		if shuffleOpts {
			q = v09ShuffleOptions(q, rng)
		}
		picked = append(picked, q)
	}
	title := strings.TrimSpace(in.Title)
	if title == "" {
		title = "Đề kiểm tra"
		if subject != "" {
			title += " " + subjectNames[subject]
		}
	}
	minutes := in.Minutes
	if minutes <= 0 {
		minutes = 45
	}
	exam := v09GeneratedExam{ID: randID("de-"), Title: title, Subject: subject,
		Topic: in.Topic, Seed: seed, Minutes: minutes, Source: source,
		Questions: picked, CreatedAt: time.Now()}
	st.Exams = append(st.Exams, exam)
	if err := a.v09SaveTeacherLocked(st); err != nil {
		writeErr(w, 500, "Không lưu được đề đã trộn: "+err.Error())
		return
	}
	// Trả câu hỏi không kèm đáp án + bảng đáp án riêng (giáo viên quản trị).
	qs := []map[string]any{}
	key := []map[string]any{}
	for i, q := range picked {
		qs = append(qs, map[string]any{"no": i + 1, "id": q.ID, "subject": q.Subject,
			"topic": q.Topic, "level": q.Level, "type": q.Type,
			"question": q.Question, "options": q.Options})
		key = append(key, map[string]any{"no": i + 1, "id": q.ID,
			"answer": q.Answer, "explanation": q.Explanation})
	}
	writeJSON(w, map[string]any{"ok": true, "exam_id": exam.ID, "title": title,
		"subject": subject, "seed": seed, "minutes": minutes, "count": len(picked),
		"warning": warning, "questions": qs, "answer_key": key,
		"print_exam_url":    "/print/v09/teacher-exam?id=" + exam.ID + "&mode=exam",
		"print_answers_url": "/print/v09/teacher-exam?id=" + exam.ID + "&mode=answers",
		"print_both_url":    "/print/v09/teacher-exam?id=" + exam.ID + "&mode=both"})
}

// v09PrintTeacherExam: in phiếu đề / đáp án riêng (HTML print).
// mode=exam (mặc định, không đáp án) | answers (chỉ đáp án+giải thích) |
// both (đề rồi đáp án trang riêng). Cần quản trị (header hoặc ?token=)
// vì đề/đáp án của giáo viên không công khai trên LAN.
func (a *App) v09PrintTeacherExam(w http.ResponseWriter, r *http.Request) {
	if !a.v09RequireAdmin(w, r) {
		return
	}
	q := r.URL.Query()
	mode := strings.ToLower(q.Get("mode"))
	if q.Get("answers") == "1" && mode == "" {
		mode = "both"
	}
	if mode != "answers" && mode != "both" {
		mode = "exam"
	}
	a.mu.Lock()
	st, err := a.v09LoadTeacherLocked()
	a.mu.Unlock()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	var exam *v09GeneratedExam
	for i := range st.Exams {
		if st.Exams[i].ID == q.Get("id") {
			exam = &st.Exams[i]
		}
	}
	if exam == nil {
		http.Error(w, "Không tìm thấy đề đã trộn (id không đúng hoặc đề cũ đã bị đẩy khỏi danh sách 50 đề gần nhất)", http.StatusNotFound)
		return
	}
	var b strings.Builder
	if mode == "exam" || mode == "both" {
		b.WriteString("<h1>" + html.EscapeString(exam.Title) + "</h1>")
		fmt.Fprintf(&b, "<p class=\"meta\">Môn: %s · %d câu · Thời gian: %d phút · Mã đề (seed): %d</p>",
			html.EscapeString(subjectNames[exam.Subject]), len(exam.Questions), exam.Minutes, exam.Seed)
		b.WriteString("<p>Họ và tên: ………………………………………… Lớp: ……… Ngày: …/…/……</p>")
		for i, qq := range exam.Questions {
			fmt.Fprintf(&b, "<div class=\"q\"><b>Câu %d.</b> %s", i+1, html.EscapeString(qq.Question))
			if len(qq.Options) > 0 {
				b.WriteString("<div class=\"opts\">")
				for _, o := range qq.Options {
					b.WriteString(html.EscapeString(o) + "<br>")
				}
				b.WriteString("</div>")
			} else {
				b.WriteString("<div class=\"lines\">………………………………………………………………………………<br>………………………………………………………………………………</div>")
			}
			b.WriteString("</div>")
		}
	}
	if mode == "answers" || mode == "both" {
		if mode == "both" {
			b.WriteString("<div class=\"pagebreak\"></div>")
		}
		b.WriteString("<h1>Đáp án — " + html.EscapeString(exam.Title) + "</h1>")
		fmt.Fprintf(&b, "<p class=\"meta\">Mã đề (seed): %d · In riêng, không phát kèm phiếu đề cho học sinh.</p>", exam.Seed)
		// Bảng đáp án nhanh trắc nghiệm.
		b.WriteString("<table><tr><th>Câu</th><th>Đáp án</th></tr>")
		for i, qq := range exam.Questions {
			fmt.Fprintf(&b, "<tr><td>%d</td><td>%s</td></tr>", i+1, html.EscapeString(qq.Answer))
		}
		b.WriteString("</table>")
		for i, qq := range exam.Questions {
			if qq.Explanation == "" && len(qq.Options) >= 2 {
				continue
			}
			fmt.Fprintf(&b, "<div class=\"q\"><b>Câu %d.</b> Đáp án: %s", i+1, html.EscapeString(qq.Answer))
			if qq.Explanation != "" {
				b.WriteString("<br>Giải thích: " + html.EscapeString(qq.Explanation))
			}
			b.WriteString("</div>")
		}
	}
	page := `<!DOCTYPE html><html lang="vi"><head><meta charset="utf-8">` +
		`<meta name="viewport" content="width=device-width, initial-scale=1"><title>` +
		html.EscapeString(exam.Title) + ` — QuangDev Ôn Thi 10</title><style>
body{font-family:"Times New Roman",serif;max-width:820px;margin:24px auto;padding:0 20px;line-height:1.55;color:#111}
h1{font-size:20px;text-align:center}.meta{text-align:center;color:#444}
.q{margin:14px 0;page-break-inside:avoid}.opts{margin:4px 0 0 22px}
.lines{margin:8px 0 0 22px;color:#888}
table{border-collapse:collapse;margin:10px auto}
th,td{border:1px solid #999;padding:4px 14px;text-align:center}
@media print{button{display:none}.pagebreak{page-break-before:always}}
</style></head><body><button onclick="window.print()">🖨 In / Lưu PDF</button>` +
		b.String() + "</body></html>"
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, page)
}

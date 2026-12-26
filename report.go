package main

// v0.4 — Báo cáo phụ huynh qua Telegram/email. Phụ huynh tự nhập bot
// token/chat id và SMTP; token/mật khẩu lưu mã hoá AES-GCM local (cùng cơ
// chế encryptSecret, khoá suy từ mã máy), không hiện lại, không xuất sao
// lưu, không ghi log. Chỉ gửi tới đúng kênh phụ huynh tự cấu hình; không
// gửi dữ liệu đi nơi khác. Gửi thử, gửi ngay, báo cáo tuần tự động theo
// lịch chọn (khi app đang chạy; nếu máy tắt lúc đến giờ, gửi bù khi mở
// lại trong 72 giờ), nhật ký gửi + lỗi hiện rõ.

import (
	"bytes"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/smtp"
	"strconv"
	"strings"
	"time"
)

type ParentReportConfig struct {
	StudentID        string    `json:"student_id,omitempty"` // học sinh được báo cáo (trống = học sinh đầu tiên)
	TelegramEnabled  bool      `json:"telegram_enabled"`
	TelegramChatID   string    `json:"telegram_chat_id,omitempty"`
	TelegramTokenEnc string    `json:"telegram_token_enc,omitempty"` // AES-GCM, không hiện lại
	EmailEnabled     bool      `json:"email_enabled"`
	SMTPHost         string    `json:"smtp_host,omitempty"`
	SMTPPort         int       `json:"smtp_port,omitempty"`
	SMTPUser         string    `json:"smtp_user,omitempty"`
	SMTPPassEnc      string    `json:"smtp_pass_enc,omitempty"` // AES-GCM, không hiện lại
	SMTPFrom         string    `json:"smtp_from,omitempty"`
	SMTPTo           string    `json:"smtp_to,omitempty"`       // nhiều địa chỉ cách nhau dấu phẩy
	SMTPSecurity     string    `json:"smtp_security,omitempty"` // starttls | tls | none
	ScheduleEnabled  bool      `json:"schedule_enabled"`
	Weekday          int       `json:"weekday"`             // 0=Chủ nhật .. 6=Thứ bảy
	SendTime         string    `json:"send_time,omitempty"` // HH:MM
	LastSentAt       time.Time `json:"last_sent_at,omitempty"`
	LastScheduleKey  string    `json:"last_schedule_key,omitempty"` // ngày của mốc lịch đã xử lý
}

type ReportLogEntry struct {
	ID        string    `json:"id"`
	At        time.Time `json:"at"`
	Channel   string    `json:"channel"` // telegram | email
	Kind      string    `json:"kind"`    // test | manual | scheduled
	StudentID string    `json:"student_id,omitempty"`
	OK        bool      `json:"ok"`
	Message   string    `json:"message"`
}

// telegramBaseURL đổi được khi kiểm thử (giả lập).
var telegramBaseURL = "https://api.telegram.org"

var reportHTTPClient = &http.Client{Timeout: 20 * time.Second}

// reportStudent: học sinh theo cấu hình, trống thì học sinh đầu tiên.
func (a *App) reportStudent() *Student {
	if id := a.store.ParentReport.StudentID; id != "" {
		if st := a.studentByID(id); st != nil {
			return st
		}
	}
	if len(a.store.Students) > 0 {
		return &a.store.Students[0]
	}
	return nil
}

type ReportSummary struct {
	StudentName  string       `json:"student_name"`
	PeriodDays   int          `json:"period_days"`
	Attempts     int          `json:"attempts"`
	AvgScore     float64      `json:"avg_score"`
	BestScore    float64      `json:"best_score"`
	StudyMinutes int          `json:"study_minutes"`
	BySubject    []StatBucket `json:"by_subject"`
	WeakTopics   []StatBucket `json:"weak_topics"`
	WrongDue     int          `json:"wrong_due"`
	WrongTotal   int          `json:"wrong_total"`
	FlashDue     int          `json:"flash_due"`
	FlashKnown   int          `json:"flash_known"`
	FlashTotal   int          `json:"flash_total"`
	DaysLeft     int          `json:"days_left"`
	Targets      []SubjectGap `json:"targets"`
	Text         string       `json:"text"`
}

// buildParentReport: tóm tắt 7 ngày gần nhất + trạng thái hiện tại.
// Gọi khi đang giữ a.mu (đọc store).
func (a *App) buildParentReport(st *Student, now time.Time) ReportSummary {
	rm := a.buildRoadmap(st, now)
	since := now.AddDate(0, 0, -7)
	attempts, studySec := 0, 0
	avg, best := 0.0, 0.0
	for _, at := range a.studentAttempts(st.ID) {
		if at.FinishedAt.Before(since) {
			continue
		}
		attempts++
		studySec += at.DurationSec
		avg += at.Score10
		if at.Score10 > best {
			best = at.Score10
		}
	}
	if attempts > 0 {
		avg = round2(avg / float64(attempts))
	}
	sum := ReportSummary{
		StudentName: st.Name, PeriodDays: 7, Attempts: attempts,
		AvgScore: avg, BestScore: round2(best), StudyMinutes: studySec / 60,
		BySubject: rm.BySubject, WeakTopics: rm.WeakTopics,
		WrongDue: rm.WrongDue, WrongTotal: rm.WrongTotal,
		FlashDue: rm.FlashDue, FlashKnown: rm.FlashKnown, FlashTotal: rm.FlashTotal,
		DaysLeft: rm.DaysLeft, Targets: rm.Targets,
	}
	var b strings.Builder
	fmt.Fprintf(&b, "📚 Báo cáo ôn thi lớp 10 — %s\n", st.Name)
	fmt.Fprintf(&b, "Tuần qua (%s đến %s): %d bài, điểm TB %.1f/10, cao nhất %.1f, học khoảng %d phút.\n",
		since.Format("02/01"), now.Format("02/01/2006"), attempts, avg, best, studySec/60)
	if attempts == 0 {
		b.WriteString("Tuần qua chưa có bài làm nào được ghi nhận — phụ huynh nhắc con học đều nhé.\n")
	}
	for _, g := range rm.Targets {
		if g.Current >= 0 {
			fmt.Fprintf(&b, "• %s: ước lượng %.1f/10, mục tiêu %.1f (còn thiếu %.1f), đúng %d/%d câu.\n",
				g.Name, g.Current, g.Target, maxFloat(0, g.Gap), g.Correct, g.Total)
		} else {
			fmt.Fprintf(&b, "• %s: chưa có dữ liệu, mục tiêu %.1f.\n", g.Name, g.Target)
		}
	}
	if len(rm.WeakTopics) > 0 {
		b.WriteString("Chuyên đề yếu cần ôn trước:\n")
		for i, w := range rm.WeakTopics {
			if i >= 5 {
				break
			}
			fmt.Fprintf(&b, "  - %s: %.0f%% (%d/%d câu đúng)\n", w.Name, w.Percent, w.Correct, w.Total)
		}
	}
	fmt.Fprintf(&b, "Sổ câu sai: %d câu, %d câu đến hạn ôn hôm nay. Flashcard: thuộc %d/%d thẻ, %d thẻ đến hạn.\n",
		rm.WrongTotal, rm.WrongDue, rm.FlashKnown, rm.FlashTotal, rm.FlashDue)
	if rm.DaysLeft >= 0 {
		fmt.Fprintf(&b, "Còn %d ngày đến ngày thi (%s) — giai đoạn %s.\n", rm.DaysLeft, st.ExamDate, rm.Phase)
	}
	if len(rm.WeekPlan) > 0 && len(rm.WeekPlan[0].Items) > 0 {
		b.WriteString("Kế hoạch hôm nay: ")
		titles := []string{}
		for _, it := range rm.WeekPlan[0].Items {
			titles = append(titles, it.Title)
		}
		b.WriteString(strings.Join(titles, "; ") + "\n")
	}
	b.WriteString("— QuangDev Ôn Thi 10 (báo cáo gửi tới kênh phụ huynh tự cấu hình)")
	sum.Text = b.String()
	return sum
}

func maxFloat(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

// sendTelegram gửi một tin nhắn; lỗi trả về không chứa token.
func sendTelegram(token, chatID, text string) error {
	if strings.TrimSpace(token) == "" {
		return fmt.Errorf("chưa nhập bot token Telegram")
	}
	if strings.TrimSpace(chatID) == "" {
		return fmt.Errorf("chưa nhập chat id Telegram")
	}
	// Telegram giới hạn 4096 ký tự/tin.
	if len([]rune(text)) > 4000 {
		text = string([]rune(text)[:4000]) + "\n…(đã rút gọn)"
	}
	payload, _ := json.Marshal(map[string]any{"chat_id": chatID, "text": text})
	url := strings.TrimRight(telegramBaseURL, "/") + "/bot" + token + "/sendMessage"
	resp, err := reportHTTPClient.Post(url, "application/json", bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("không kết nối được Telegram (kiểm tra mạng): %v", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var out struct {
		OK          bool   `json:"ok"`
		Description string `json:"description"`
	}
	_ = json.Unmarshal(raw, &out)
	if resp.StatusCode != 200 || !out.OK {
		desc := out.Description
		if desc == "" {
			desc = resp.Status
		}
		return fmt.Errorf("Telegram từ chối gửi: %s (kiểm tra bot token/chat id, và đã bấm Start với bot chưa)", desc)
	}
	return nil
}

// sendSMTPEmail gửi email text thuần qua SMTP phụ huynh tự cấu hình.
// security: "tls" = TLS ngay (thường cổng 465), "starttls" (587),
// "none" = không mã hoá (chỉ nên dùng máy chủ nội bộ/kiểm thử).
func sendSMTPEmail(cfg ParentReportConfig, password, subject, body string) error {
	host := strings.TrimSpace(cfg.SMTPHost)
	if host == "" {
		return fmt.Errorf("chưa nhập máy chủ SMTP")
	}
	port := cfg.SMTPPort
	if port <= 0 {
		port = 587
	}
	from := strings.TrimSpace(cfg.SMTPFrom)
	if from == "" {
		from = strings.TrimSpace(cfg.SMTPUser)
	}
	var tos []string
	for _, t := range strings.Split(cfg.SMTPTo, ",") {
		if t = strings.TrimSpace(t); t != "" {
			tos = append(tos, t)
		}
	}
	if from == "" || len(tos) == 0 {
		return fmt.Errorf("chưa nhập email gửi (from) hoặc email nhận (to)")
	}
	addr := net.JoinHostPort(host, strconv.Itoa(port))
	security := strings.ToLower(strings.TrimSpace(cfg.SMTPSecurity))
	if security == "" {
		security = "starttls"
	}
	var conn net.Conn
	var err error
	dialer := &net.Dialer{Timeout: 15 * time.Second}
	if security == "tls" {
		conn, err = tls.DialWithDialer(dialer, "tcp", addr, &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12})
	} else {
		conn, err = dialer.Dial("tcp", addr)
	}
	if err != nil {
		return fmt.Errorf("không kết nối được SMTP %s: %v", addr, err)
	}
	client, err := smtp.NewClient(conn, host)
	if err != nil {
		conn.Close()
		return fmt.Errorf("máy chủ SMTP không phản hồi đúng giao thức: %v", err)
	}
	defer client.Close()
	if security == "starttls" {
		if ok, _ := client.Extension("STARTTLS"); ok {
			if err := client.StartTLS(&tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}); err != nil {
				return fmt.Errorf("STARTTLS thất bại: %v", err)
			}
		} else {
			return fmt.Errorf("máy chủ SMTP không hỗ trợ STARTTLS — thử chọn bảo mật TLS (cổng 465) hoặc kiểm tra lại cổng")
		}
	}
	if strings.TrimSpace(cfg.SMTPUser) != "" {
		auth := smtp.PlainAuth("", cfg.SMTPUser, password, host)
		if err := client.Auth(auth); err != nil {
			return fmt.Errorf("đăng nhập SMTP thất bại (sai tài khoản/mật khẩu ứng dụng?): %v", err)
		}
	}
	if err := client.Mail(from); err != nil {
		return fmt.Errorf("SMTP từ chối người gửi %s: %v", from, err)
	}
	for _, to := range tos {
		if err := client.Rcpt(to); err != nil {
			return fmt.Errorf("SMTP từ chối người nhận %s: %v", to, err)
		}
	}
	wc, err := client.Data()
	if err != nil {
		return fmt.Errorf("SMTP không nhận nội dung thư: %v", err)
	}
	msg := buildEmailMessage(from, tos, subject, body)
	if _, err := wc.Write([]byte(msg)); err != nil {
		return fmt.Errorf("gửi nội dung thư thất bại: %v", err)
	}
	if err := wc.Close(); err != nil {
		return fmt.Errorf("máy chủ SMTP từ chối thư: %v", err)
	}
	_ = client.Quit()
	return nil
}

func buildEmailMessage(from string, tos []string, subject, body string) string {
	// Subject tiếng Việt: mã hoá RFC 2047 base64 để không vỡ dấu.
	encSubject := "=?UTF-8?B?" + base64.StdEncoding.EncodeToString([]byte(subject)) + "?="
	body = strings.ReplaceAll(body, "\r\n", "\n")
	body = strings.ReplaceAll(body, "\n", "\r\n")
	return "From: " + from + "\r\n" +
		"To: " + strings.Join(tos, ", ") + "\r\n" +
		"Subject: " + encSubject + "\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: text/plain; charset=UTF-8\r\n" +
		"Content-Transfer-Encoding: 8bit\r\n\r\n" + body + "\r\n"
}

// sendReportChannels gửi text tới các kênh đang bật (hoặc kênh chỉ định),
// ghi nhật ký từng kênh. Không giữ a.mu khi gửi mạng.
func (a *App) sendReportChannels(kind, onlyChannel, text, subject string) []ReportLogEntry {
	a.mu.Lock()
	cfg := a.store.ParentReport
	st := a.reportStudent()
	studentID := ""
	if st != nil {
		studentID = st.ID
	}
	a.mu.Unlock()

	type job struct {
		channel string
		send    func() error
	}
	var jobs []job
	if (onlyChannel == "" && cfg.TelegramEnabled) || onlyChannel == "telegram" {
		jobs = append(jobs, job{"telegram", func() error {
			token, err := decryptSecret(cfg.TelegramTokenEnc)
			if cfg.TelegramTokenEnc == "" || err != nil {
				return fmt.Errorf("chưa nhập bot token Telegram (hoặc token lưu từ máy khác không giải mã được — nhập lại)")
			}
			return sendTelegram(token, cfg.TelegramChatID, text)
		}})
	}
	if (onlyChannel == "" && cfg.EmailEnabled) || onlyChannel == "email" {
		jobs = append(jobs, job{"email", func() error {
			pass := ""
			if cfg.SMTPPassEnc != "" {
				p, err := decryptSecret(cfg.SMTPPassEnc)
				if err != nil {
					return fmt.Errorf("mật khẩu SMTP lưu từ máy khác không giải mã được — nhập lại")
				}
				pass = p
			}
			return sendSMTPEmail(cfg, pass, subject, text)
		}})
	}
	results := []ReportLogEntry{}
	for _, j := range jobs {
		err := j.send()
		entry := ReportLogEntry{ID: randID("log-"), At: time.Now(), Channel: j.channel,
			Kind: kind, StudentID: studentID, OK: err == nil,
			Message: "Đã gửi thành công"}
		if err != nil {
			entry.Message = err.Error()
		}
		results = append(results, entry)
	}
	a.mu.Lock()
	a.store.ReportLog = append(a.store.ReportLog, results...)
	if len(a.store.ReportLog) > 100 {
		a.store.ReportLog = a.store.ReportLog[len(a.store.ReportLog)-100:]
	}
	for _, r := range results {
		if r.OK {
			a.store.ParentReport.LastSentAt = r.At
		}
	}
	a.saveLocked()
	a.mu.Unlock()
	return results
}

// scheduledSlot: mốc lịch gần nhất <= now theo weekday+send_time.
func scheduledSlot(cfg ParentReportConfig, now time.Time) (time.Time, bool) {
	hh, mm := 19, 0
	if parts := strings.Split(cfg.SendTime, ":"); len(parts) == 2 {
		hh, _ = strconv.Atoi(parts[0])
		mm, _ = strconv.Atoi(parts[1])
	}
	if hh < 0 || hh > 23 || mm < 0 || mm > 59 {
		hh, mm = 19, 0
	}
	for back := 0; back < 8; back++ {
		day := now.AddDate(0, 0, -back)
		if int(day.Weekday()) != cfg.Weekday {
			continue
		}
		slot := time.Date(day.Year(), day.Month(), day.Day(), hh, mm, 0, 0, now.Location())
		if !slot.After(now) {
			return slot, true
		}
	}
	return time.Time{}, false
}

// checkScheduledReport gửi báo cáo tuần nếu tới mốc lịch chưa xử lý
// (gửi bù trong 72 giờ nếu app/máy tắt lúc đến giờ). Trả true nếu đã thử gửi.
func (a *App) checkScheduledReport(now time.Time) bool {
	a.mu.Lock()
	cfg := a.store.ParentReport
	st := a.reportStudent()
	if !cfg.ScheduleEnabled || st == nil || (!cfg.TelegramEnabled && !cfg.EmailEnabled) {
		a.mu.Unlock()
		return false
	}
	slot, ok := scheduledSlot(cfg, now)
	if !ok {
		a.mu.Unlock()
		return false
	}
	key := slot.Format("2006-01-02")
	if cfg.LastScheduleKey == key || now.Sub(slot) > 72*time.Hour {
		a.mu.Unlock()
		return false
	}
	// Đánh dấu đã xử lý trước khi gửi để lỗi mạng không gửi lặp mỗi phút;
	// lỗi vẫn ghi nhật ký rõ để phụ huynh gửi tay lại.
	a.store.ParentReport.LastScheduleKey = key
	a.saveLocked()
	text := a.buildParentReport(st, now).Text
	a.mu.Unlock()
	a.sendReportChannels("scheduled", "", text, "Báo cáo ôn thi lớp 10 tuần — "+st.Name)
	return true
}

func (a *App) startReportScheduler() {
	go func() {
		a.checkScheduledReport(time.Now())
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for now := range ticker.C {
			a.checkScheduledReport(now)
		}
	}()
}

// ---- API (quản trị) ----

func publicReportConfig(cfg ParentReportConfig) map[string]any {
	return map[string]any{
		"student_id":       cfg.StudentID,
		"telegram_enabled": cfg.TelegramEnabled, "telegram_chat_id": cfg.TelegramChatID,
		"telegram_token_set": cfg.TelegramTokenEnc != "",
		"email_enabled":      cfg.EmailEnabled, "smtp_host": cfg.SMTPHost, "smtp_port": cfg.SMTPPort,
		"smtp_user": cfg.SMTPUser, "smtp_pass_set": cfg.SMTPPassEnc != "",
		"smtp_from": cfg.SMTPFrom, "smtp_to": cfg.SMTPTo, "smtp_security": cfg.SMTPSecurity,
		"schedule_enabled": cfg.ScheduleEnabled, "weekday": cfg.Weekday,
		"send_time": cfg.SendTime, "last_sent_at": cfg.LastSentAt,
	}
}

func (a *App) reportConfig(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w, r) {
		return
	}
	if r.Method == http.MethodGet {
		a.mu.Lock()
		defer a.mu.Unlock()
		log := a.store.ReportLog
		if log == nil {
			log = []ReportLogEntry{}
		}
		writeJSON(w, map[string]any{"config": publicReportConfig(a.store.ParentReport), "log": log})
		return
	}
	var in struct {
		StudentID       string `json:"student_id"`
		TelegramEnabled bool   `json:"telegram_enabled"`
		TelegramChatID  string `json:"telegram_chat_id"`
		TelegramToken   string `json:"telegram_token"` // trống = giữ nguyên
		ClearToken      bool   `json:"clear_token"`
		EmailEnabled    bool   `json:"email_enabled"`
		SMTPHost        string `json:"smtp_host"`
		SMTPPort        int    `json:"smtp_port"`
		SMTPUser        string `json:"smtp_user"`
		SMTPPass        string `json:"smtp_pass"` // trống = giữ nguyên
		ClearPass       bool   `json:"clear_pass"`
		SMTPFrom        string `json:"smtp_from"`
		SMTPTo          string `json:"smtp_to"`
		SMTPSecurity    string `json:"smtp_security"`
		ScheduleEnabled bool   `json:"schedule_enabled"`
		Weekday         int    `json:"weekday"`
		SendTime        string `json:"send_time"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, "Cấu hình báo cáo không đọc được")
		return
	}
	if in.Weekday < 0 || in.Weekday > 6 {
		writeErr(w, 400, "Ngày gửi trong tuần không hợp lệ")
		return
	}
	switch in.SMTPSecurity {
	case "", "starttls", "tls", "none":
	default:
		writeErr(w, 400, "Bảo mật SMTP chỉ nhận starttls / tls / none")
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	cfg := a.store.ParentReport
	cfg.StudentID = in.StudentID
	cfg.TelegramEnabled, cfg.TelegramChatID = in.TelegramEnabled, strings.TrimSpace(in.TelegramChatID)
	cfg.EmailEnabled = in.EmailEnabled
	cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUser = strings.TrimSpace(in.SMTPHost), in.SMTPPort, strings.TrimSpace(in.SMTPUser)
	cfg.SMTPFrom, cfg.SMTPTo = strings.TrimSpace(in.SMTPFrom), strings.TrimSpace(in.SMTPTo)
	cfg.SMTPSecurity = in.SMTPSecurity
	cfg.ScheduleEnabled, cfg.Weekday, cfg.SendTime = in.ScheduleEnabled, in.Weekday, strings.TrimSpace(in.SendTime)
	if in.ClearToken {
		cfg.TelegramTokenEnc = ""
	} else if strings.TrimSpace(in.TelegramToken) != "" {
		enc, err := encryptSecret(strings.TrimSpace(in.TelegramToken))
		if err != nil {
			writeErr(w, 500, "Không mã hoá được bot token: "+err.Error())
			return
		}
		cfg.TelegramTokenEnc = enc
	}
	if in.ClearPass {
		cfg.SMTPPassEnc = ""
	} else if in.SMTPPass != "" {
		enc, err := encryptSecret(in.SMTPPass)
		if err != nil {
			writeErr(w, 500, "Không mã hoá được mật khẩu SMTP: "+err.Error())
			return
		}
		cfg.SMTPPassEnc = enc
	}
	a.store.ParentReport = cfg
	a.saveLocked()
	writeJSON(w, map[string]any{"ok": true, "config": publicReportConfig(cfg)})
}

func (a *App) reportPreview(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w, r) {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	st := a.reportStudent()
	if id := r.URL.Query().Get("student_id"); id != "" {
		st = a.studentByID(id)
	}
	if st == nil {
		writeErr(w, 404, "Chưa có hồ sơ học sinh để báo cáo")
		return
	}
	writeJSON(w, a.buildParentReport(st, time.Now()))
}

func (a *App) reportSend(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w, r) {
		return
	}
	var in struct {
		Kind    string `json:"kind"`    // test | manual
		Channel string `json:"channel"` // trống = mọi kênh đang bật
	}
	readJSON(r, &in)
	if in.Kind != "test" {
		in.Kind = "manual"
	}
	a.mu.Lock()
	cfg := a.store.ParentReport
	st := a.reportStudent()
	a.mu.Unlock()
	if st == nil {
		writeErr(w, 404, "Chưa có hồ sơ học sinh để báo cáo")
		return
	}
	if in.Channel == "" && !cfg.TelegramEnabled && !cfg.EmailEnabled {
		writeErr(w, 400, "Chưa bật kênh nào: bật Telegram và/hoặc Email, nhập thông tin rồi lưu cấu hình trước")
		return
	}
	text := ""
	if in.Kind == "test" {
		text = "✅ Tin nhắn thử từ QuangDev Ôn Thi 10: kênh báo cáo phụ huynh đã cấu hình đúng. Báo cáo tuần của " + st.Name + " sẽ gửi tới đây."
	} else {
		a.mu.Lock()
		text = a.buildParentReport(st, time.Now()).Text
		a.mu.Unlock()
	}
	results := a.sendReportChannels(in.Kind, in.Channel, text, "Báo cáo ôn thi lớp 10 — "+st.Name)
	if len(results) == 0 {
		writeErr(w, 400, "Không có kênh nào để gửi (kiểm tra cấu hình)")
		return
	}
	writeJSON(w, map[string]any{"results": results, "text": text})
}

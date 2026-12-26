package main

// v0.4 — Quản lý lớp học cho giáo viên (Windows là chính): tạo lớp, danh
// sách học sinh (nhập tay/CSV), giao bài theo chuyên đề/số câu/hạn nộp/mã
// bài, học sinh làm bằng hồ sơ + mã lớp (trên máy/LAN) hoặc mã bài điện
// thoại (chuỗi QDOT1.… chứa đúng danh sách câu, dán vào app Android làm
// offline rồi chia sẻ kết quả), giáo viên xem tiến độ/điểm từng em, xuất
// điểm CSV (UTF-8 BOM, mở Excel) và Excel .xlsx thật (OOXML tự tạo bằng
// archive/zip, không phụ thuộc ngoài).

import (
	"archive/zip"
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"html"
	mathrand "math/rand"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

type ClassMember struct {
	ID        string    `json:"id"`
	StudentID string    `json:"student_id"` // hồ sơ học sinh liên kết
	Name      string    `json:"name"`
	Code      string    `json:"code,omitempty"` // mã học sinh (từ CSV, tuỳ chọn)
	JoinedAt  time.Time `json:"joined_at"`
}

type Classroom struct {
	ID        string        `json:"id"`
	Name      string        `json:"name"`
	Code      string        `json:"code"` // mã lớp học sinh nhập để vào
	Teacher   string        `json:"teacher,omitempty"`
	Members   []ClassMember `json:"members"`
	CreatedAt time.Time     `json:"created_at"`
}

type Assignment struct {
	ID          string    `json:"id"`
	ClassID     string    `json:"class_id"`
	Title       string    `json:"title"`
	Subject     string    `json:"subject"`
	Topic       string    `json:"topic,omitempty"`
	Level       string    `json:"level,omitempty"`
	Count       int       `json:"count"`
	Minutes     int       `json:"minutes"`            // 0 = không bấm giờ
	DueDate     string    `json:"due_date,omitempty"` // YYYY-MM-DD
	Code        string    `json:"code"`               // mã bài ngắn (Windows/LAN)
	QuestionIDs []string  `json:"question_ids"`
	CreatedAt   time.Time `json:"created_at"`
}

const codeAlphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789" // bỏ ký tự dễ nhầm

func genCode(prefix string) string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	var sb strings.Builder
	sb.WriteString(prefix)
	for _, v := range b {
		sb.WriteByte(codeAlphabet[int(v)%len(codeAlphabet)])
	}
	return sb.String()
}

func (a *App) classByID(id string) *Classroom {
	for i := range a.store.Classes {
		if a.store.Classes[i].ID == id {
			return &a.store.Classes[i]
		}
	}
	return nil
}

func (a *App) classByCode(code string) *Classroom {
	code = strings.ToUpper(strings.TrimSpace(code))
	for i := range a.store.Classes {
		if a.store.Classes[i].Code == code {
			return &a.store.Classes[i]
		}
	}
	return nil
}

func (a *App) assignmentByID(id string) *Assignment {
	for i := range a.store.Assignments {
		if a.store.Assignments[i].ID == id {
			return &a.store.Assignments[i]
		}
	}
	return nil
}

func (a *App) assignmentByCode(code string) *Assignment {
	code = strings.ToUpper(strings.TrimSpace(code))
	for i := range a.store.Assignments {
		if a.store.Assignments[i].Code == code {
			return &a.store.Assignments[i]
		}
	}
	return nil
}

func (a *App) studentInClass(studentID, classID string) bool {
	cl := a.classByID(classID)
	if cl == nil {
		return false
	}
	for _, m := range cl.Members {
		if m.StudentID == studentID {
			return true
		}
	}
	return false
}

// assignmentAttempts: các lượt nộp của một bài (mới nhất trước).
func (a *App) assignmentAttempts(assignmentID, studentID string) []Attempt {
	var out []Attempt
	for _, at := range a.store.Attempts {
		if at.AssignmentID == assignmentID && (studentID == "" || at.StudentID == studentID) {
			out = append(out, at)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].FinishedAt.After(out[j].FinishedAt) })
	return out
}

func (a *App) assignmentDoneBy(assignmentID, studentID string) bool {
	return len(a.assignmentAttempts(assignmentID, studentID)) > 0
}

// addMemberLocked: thêm học sinh vào lớp, tạo/liên kết hồ sơ học sinh.
// Trả member + true nếu mới thêm.
func (a *App) addMemberLocked(cl *Classroom, name, code, studentID string) (ClassMember, bool) {
	name = strings.TrimSpace(name)
	var st *Student
	if studentID != "" {
		st = a.studentByID(studentID)
	}
	if st == nil && name != "" {
		// Liên kết hồ sơ trùng tên sẵn có để không nhân đôi tiến độ.
		for i := range a.store.Students {
			if strings.EqualFold(a.store.Students[i].Name, name) {
				st = &a.store.Students[i]
				break
			}
		}
	}
	if st == nil {
		if name == "" {
			return ClassMember{}, false
		}
		ns := Student{ID: randID("hs-"), Name: name, DailyGoalMin: 60,
			ReminderAt: "19:30", CreatedAt: time.Now()}
		a.store.Students = append(a.store.Students, ns)
		st = &a.store.Students[len(a.store.Students)-1]
	}
	for _, m := range cl.Members {
		if m.StudentID == st.ID {
			return m, false
		}
	}
	m := ClassMember{ID: randID("tv-"), StudentID: st.ID, Name: st.Name,
		Code: strings.TrimSpace(code), JoinedAt: time.Now()}
	cl.Members = append(cl.Members, m)
	return m, true
}

// phoneCode: mã bài cho điện thoại — chứa đúng danh sách câu để app
// Android làm offline không cần máy chủ. Định dạng QDOT1.<base64url JSON>.
type phoneAssignment struct {
	V           int      `json:"v"`
	Code        string   `json:"code"`
	Title       string   `json:"title"`
	Subject     string   `json:"subject"`
	Topic       string   `json:"topic,omitempty"`
	Minutes     int      `json:"minutes,omitempty"`
	DueDate     string   `json:"due_date,omitempty"`
	ClassName   string   `json:"class_name,omitempty"`
	QuestionIDs []string `json:"question_ids"`
}

func (a *App) phoneCode(as *Assignment) string {
	className := ""
	if cl := a.classByID(as.ClassID); cl != nil {
		className = cl.Name
	}
	raw, _ := json.Marshal(phoneAssignment{V: 1, Code: as.Code, Title: as.Title,
		Subject: as.Subject, Topic: as.Topic, Minutes: as.Minutes,
		DueDate: as.DueDate, ClassName: className, QuestionIDs: as.QuestionIDs})
	return "QDOT1." + base64.RawURLEncoding.EncodeToString(raw)
}

func decodePhoneCode(code string) (phoneAssignment, error) {
	code = strings.TrimSpace(code)
	if !strings.HasPrefix(code, "QDOT1.") {
		return phoneAssignment{}, fmt.Errorf("không phải mã bài điện thoại (cần chuỗi bắt đầu QDOT1.)")
	}
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(code, "QDOT1."))
	if err != nil {
		raw, err = base64.URLEncoding.DecodeString(strings.TrimPrefix(code, "QDOT1."))
		if err != nil {
			return phoneAssignment{}, fmt.Errorf("mã bài điện thoại bị cắt/hỏng — dán lại toàn bộ chuỗi")
		}
	}
	var pa phoneAssignment
	if err := json.Unmarshal(raw, &pa); err != nil || len(pa.QuestionIDs) == 0 {
		return phoneAssignment{}, fmt.Errorf("mã bài điện thoại không đọc được")
	}
	return pa, nil
}

func assignmentOut(a *App, as *Assignment) map[string]any {
	topicName := ""
	if t, ok := a.topicByID(as.Topic); ok {
		topicName = t.Name
	}
	submitted := map[string]bool{}
	for _, at := range a.assignmentAttempts(as.ID, "") {
		submitted[at.StudentID] = true
	}
	return map[string]any{
		"id": as.ID, "class_id": as.ClassID, "title": as.Title,
		"subject": as.Subject, "subject_name": subjectNames[as.Subject],
		"topic": as.Topic, "topic_name": topicName, "level": as.Level,
		"count": len(as.QuestionIDs), "minutes": as.Minutes,
		"due_date": as.DueDate, "code": as.Code,
		"phone_code": a.phoneCode(as), "created_at": as.CreatedAt,
		"submitted_count": len(submitted),
	}
}

// ---- API giáo viên ----

func (a *App) classesList(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		if !a.requireAdmin(w, r) {
			return
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		out := []map[string]any{}
		for i := range a.store.Classes {
			cl := &a.store.Classes[i]
			nAssign := 0
			for _, as := range a.store.Assignments {
				if as.ClassID == cl.ID {
					nAssign++
				}
			}
			out = append(out, map[string]any{"id": cl.ID, "name": cl.Name, "code": cl.Code,
				"teacher": cl.Teacher, "members": len(cl.Members), "assignments": nAssign,
				"created_at": cl.CreatedAt})
		}
		writeJSON(w, map[string]any{"classes": out})
		return
	}
	if !a.requireManage(w, r) {
		return
	}
	var in struct{ ID, Name, Teacher string }
	if err := readJSON(r, &in); err != nil || strings.TrimSpace(in.Name) == "" {
		writeErr(w, 400, "Nhập tên lớp")
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if in.ID != "" {
		if cl := a.classByID(in.ID); cl != nil {
			cl.Name, cl.Teacher = strings.TrimSpace(in.Name), strings.TrimSpace(in.Teacher)
			a.saveLocked()
			writeJSON(w, cl)
			return
		}
	}
	code := genCode("LOP-")
	for a.classByCode(code) != nil {
		code = genCode("LOP-")
	}
	cl := Classroom{ID: randID("lop-"), Name: strings.TrimSpace(in.Name), Code: code,
		Teacher: strings.TrimSpace(in.Teacher), Members: []ClassMember{}, CreatedAt: time.Now()}
	a.store.Classes = append(a.store.Classes, cl)
	a.saveLocked()
	writeJSON(w, cl)
}

func (a *App) classDelete(w http.ResponseWriter, r *http.Request) {
	if !a.requireManage(w, r) {
		return
	}
	var in struct{ ID string }
	readJSON(r, &in)
	a.mu.Lock()
	defer a.mu.Unlock()
	var kept []Classroom
	for _, cl := range a.store.Classes {
		if cl.ID != in.ID {
			kept = append(kept, cl)
		}
	}
	a.store.Classes = kept
	var keptA []Assignment
	for _, as := range a.store.Assignments {
		if as.ClassID != in.ID {
			keptA = append(keptA, as)
		}
	}
	a.store.Assignments = keptA
	a.saveLocked()
	writeJSON(w, map[string]any{"ok": true, "note": "Đã xoá lớp + bài giao của lớp; hồ sơ/tiến độ học sinh vẫn giữ"})
}

func (a *App) classMembers(w http.ResponseWriter, r *http.Request) {
	if !a.requireManage(w, r) {
		return
	}
	var in struct {
		ClassID   string `json:"class_id"`
		Name      string `json:"name"`
		Code      string `json:"code"`
		StudentID string `json:"student_id"`
		MemberID  string `json:"member_id"` // xoá thành viên
		Delete    bool   `json:"delete"`
	}
	readJSON(r, &in)
	a.mu.Lock()
	defer a.mu.Unlock()
	cl := a.classByID(in.ClassID)
	if cl == nil {
		writeErr(w, 404, "Không tìm thấy lớp")
		return
	}
	if in.Delete {
		var kept []ClassMember
		for _, m := range cl.Members {
			if m.ID != in.MemberID {
				kept = append(kept, m)
			}
		}
		cl.Members = kept
		a.saveLocked()
		writeJSON(w, map[string]any{"ok": true})
		return
	}
	m, added := a.addMemberLocked(cl, in.Name, in.Code, in.StudentID)
	if m.ID == "" {
		writeErr(w, 400, "Nhập tên học sinh")
		return
	}
	a.saveLocked()
	writeJSON(w, map[string]any{"member": m, "added": added,
		"note": map[bool]string{true: "Đã thêm vào lớp", false: "Học sinh đã có trong lớp"}[added]})
}

// parseMembersCSV: mỗi dòng "Tên[,Mã học sinh]"; bỏ dòng tiêu đề nếu có;
// nhận dấu phẩy hoặc chấm phẩy (Excel tiếng Việt), bỏ BOM.
func parseMembersCSV(text string) [][2]string {
	text = strings.TrimPrefix(text, "\ufeff")
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	comma := ','
	for _, ln := range lines {
		if strings.TrimSpace(ln) != "" {
			if strings.Contains(ln, ";") && !strings.Contains(ln, ",") {
				comma = ';'
			}
			break
		}
	}
	r := csv.NewReader(strings.NewReader(text))
	r.Comma = comma
	r.FieldsPerRecord = -1
	r.TrimLeadingSpace = true
	recs, _ := r.ReadAll()
	var out [][2]string
	for i, rec := range recs {
		if len(rec) == 0 {
			continue
		}
		name := strings.TrimSpace(rec[0])
		if name == "" {
			continue
		}
		lower := strings.ToLower(name)
		if i == 0 && (strings.Contains(lower, "tên") || strings.Contains(lower, "ten") ||
			strings.Contains(lower, "name") || strings.Contains(lower, "họ")) {
			continue // dòng tiêu đề
		}
		code := ""
		if len(rec) > 1 {
			code = strings.TrimSpace(rec[1])
		}
		out = append(out, [2]string{name, code})
	}
	return out
}

func (a *App) classImport(w http.ResponseWriter, r *http.Request) {
	if !a.requireManage(w, r) {
		return
	}
	var in struct {
		ClassID string `json:"class_id"`
		CSV     string `json:"csv"`
	}
	readJSON(r, &in)
	a.mu.Lock()
	defer a.mu.Unlock()
	cl := a.classByID(in.ClassID)
	if cl == nil {
		writeErr(w, 404, "Không tìm thấy lớp")
		return
	}
	rows := parseMembersCSV(in.CSV)
	if len(rows) == 0 {
		writeErr(w, 400, "CSV trống: mỗi dòng một học sinh, dạng Tên[,Mã học sinh]")
		return
	}
	added, skipped := 0, 0
	for _, row := range rows {
		if _, ok := a.addMemberLocked(cl, row[0], row[1], ""); ok {
			added++
		} else {
			skipped++
		}
	}
	a.saveLocked()
	writeJSON(w, map[string]any{"added": added, "skipped": skipped, "members": len(cl.Members)})
}

func (a *App) assignmentsCreate(w http.ResponseWriter, r *http.Request) {
	if !a.requireManage(w, r) {
		return
	}
	var in struct {
		ClassID string `json:"class_id"`
		Title   string `json:"title"`
		Subject string `json:"subject"`
		Topic   string `json:"topic"`
		Level   string `json:"level"`
		Count   int    `json:"count"`
		Minutes int    `json:"minutes"`
		DueDate string `json:"due_date"`
		Delete  bool   `json:"delete"`
		ID      string `json:"id"`
	}
	readJSON(r, &in)
	a.mu.Lock()
	defer a.mu.Unlock()
	if in.Delete {
		var kept []Assignment
		for _, as := range a.store.Assignments {
			if as.ID != in.ID {
				kept = append(kept, as)
			}
		}
		a.store.Assignments = kept
		a.saveLocked()
		writeJSON(w, map[string]any{"ok": true})
		return
	}
	cl := a.classByID(in.ClassID)
	if cl == nil {
		writeErr(w, 404, "Chọn lớp để giao bài")
		return
	}
	if subjectNames[in.Subject] == "" {
		writeErr(w, 400, "Chọn môn giao bài")
		return
	}
	if in.DueDate != "" {
		if _, err := time.Parse("2006-01-02", in.DueDate); err != nil {
			writeErr(w, 400, "Hạn nộp cần dạng YYYY-MM-DD")
			return
		}
	}
	if in.Count <= 0 {
		in.Count = 10
	}
	if in.Count > 50 {
		in.Count = 50
	}
	rng := mathrand.New(mathrand.NewSource(time.Now().UnixNano()))
	eqs := buildPractice(a.allQuestions(), in.Subject, in.Topic, in.Level, in.Count, rng, false)
	if len(eqs) == 0 {
		writeErr(w, 404, "Không có câu hỏi phù hợp môn/chuyên đề/mức độ đã chọn")
		return
	}
	ids := make([]string, 0, len(eqs))
	for _, eq := range eqs {
		ids = append(ids, eq.Question.ID)
	}
	title := strings.TrimSpace(in.Title)
	if title == "" {
		title = "Bài tập " + subjectNames[in.Subject]
		if t, ok := a.topicByID(in.Topic); ok {
			title += " — " + t.Name
		}
	}
	code := genCode("BAI-")
	for a.assignmentByCode(code) != nil {
		code = genCode("BAI-")
	}
	as := Assignment{ID: randID("giao-"), ClassID: cl.ID, Title: title,
		Subject: in.Subject, Topic: in.Topic, Level: in.Level,
		Count: len(ids), Minutes: in.Minutes, DueDate: in.DueDate,
		Code: code, QuestionIDs: ids, CreatedAt: time.Now()}
	a.store.Assignments = append(a.store.Assignments, as)
	a.saveLocked()
	writeJSON(w, assignmentOut(a, &a.store.Assignments[len(a.store.Assignments)-1]))
}

// classroomDetail: giáo viên xem thành viên + tiến độ + bài giao + điểm.
func (a *App) classroomDetail(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w, r) {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	cl := a.classByID(r.URL.Query().Get("class_id"))
	if cl == nil {
		writeErr(w, 404, "Không tìm thấy lớp")
		return
	}
	writeJSON(w, a.classDetailLocked(cl))
}

func (a *App) classDetailLocked(cl *Classroom) map[string]any {
	var classAssignments []*Assignment
	for i := range a.store.Assignments {
		if a.store.Assignments[i].ClassID == cl.ID {
			classAssignments = append(classAssignments, &a.store.Assignments[i])
		}
	}
	assignments := []map[string]any{}
	for _, as := range classAssignments {
		assignments = append(assignments, assignmentOut(a, as))
	}
	members := []map[string]any{}
	for _, m := range cl.Members {
		attempts := a.studentAttempts(m.StudentID)
		avg, last := 0.0, ""
		if len(attempts) > 0 {
			sum := 0.0
			for _, at := range attempts {
				sum += at.Score10
			}
			avg = round2(sum / float64(len(attempts)))
			last = attempts[0].FinishedAt.Format("2006-01-02 15:04")
		}
		scores := map[string]any{}
		done := 0
		for _, as := range classAssignments {
			subs := a.assignmentAttempts(as.ID, m.StudentID)
			if len(subs) == 0 {
				scores[as.ID] = map[string]any{"done": false}
				continue
			}
			done++
			best := subs[0]
			for _, s := range subs {
				if s.Score10 > best.Score10 {
					best = s
				}
			}
			late := as.DueDate != "" && subs[0].FinishedAt.Format("2006-01-02") > as.DueDate
			scores[as.ID] = map[string]any{"done": true, "score10": subs[0].Score10,
				"best10": best.Score10, "correct": subs[0].Correct, "total": subs[0].Total,
				"submitted_at": subs[0].FinishedAt, "tries": len(subs), "late": late}
		}
		members = append(members, map[string]any{
			"id": m.ID, "student_id": m.StudentID, "name": m.Name, "code": m.Code,
			"attempts": len(attempts), "avg_score": avg, "last_at": last,
			"assignments_done": done, "assignments_total": len(classAssignments),
			"scores": scores,
		})
	}
	return map[string]any{
		"class": map[string]any{"id": cl.ID, "name": cl.Name, "code": cl.Code,
			"teacher": cl.Teacher, "created_at": cl.CreatedAt},
		"members": members, "assignments": assignments,
	}
}

// ---- API học sinh ----

// classJoin: học sinh nhập mã lớp + tên (hoặc chọn hồ sơ) để vào lớp,
// nhận danh sách bài giao kèm trạng thái của mình.
func (a *App) classJoin(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ClassCode string `json:"class_code"`
		Name      string `json:"name"`
		StudentID string `json:"student_id"`
	}
	readJSON(r, &in)
	a.mu.Lock()
	defer a.mu.Unlock()
	cl := a.classByCode(in.ClassCode)
	if cl == nil {
		writeErr(w, 404, "Mã lớp không đúng — kiểm tra lại mã giáo viên cấp (dạng LOP-XXXXXX)")
		return
	}
	m, _ := a.addMemberLocked(cl, in.Name, "", in.StudentID)
	if m.ID == "" {
		writeErr(w, 400, "Nhập tên của em hoặc chọn hồ sơ học sinh")
		return
	}
	a.saveLocked()
	assignments := []map[string]any{}
	for i := range a.store.Assignments {
		as := &a.store.Assignments[i]
		if as.ClassID != cl.ID {
			continue
		}
		out := assignmentOut(a, as)
		delete(out, "phone_code") // học sinh trên máy này dùng mã ngắn
		subs := a.assignmentAttempts(as.ID, m.StudentID)
		out["done"] = len(subs) > 0
		if len(subs) > 0 {
			out["score10"] = subs[0].Score10
		}
		assignments = append(assignments, out)
	}
	st := a.studentByID(m.StudentID)
	writeJSON(w, map[string]any{
		"class":       map[string]any{"id": cl.ID, "name": cl.Name, "code": cl.Code},
		"member":      m,
		"student":     st,
		"assignments": assignments,
	})
}

// assignmentStart: bắt đầu làm bài giao bằng mã bài ngắn, mã điện thoại
// QDOT1.… hoặc assignment_id (sau khi vào lớp). Học sinh xác định bằng
// student_id, hoặc tên + mã lớp.
func (a *App) assignmentStart(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Code         string `json:"code"`
		AssignmentID string `json:"assignment_id"`
		StudentID    string `json:"student_id"`
		Name         string `json:"name"`
		ClassCode    string `json:"class_code"`
	}
	readJSON(r, &in)
	a.mu.Lock()
	defer a.mu.Unlock()
	var as *Assignment
	var phone *phoneAssignment
	code := strings.TrimSpace(in.Code)
	if strings.HasPrefix(code, "QDOT1.") {
		pa, err := decodePhoneCode(code)
		if err != nil {
			writeErr(w, 400, err.Error())
			return
		}
		phone = &pa
		as = a.assignmentByCode(pa.Code)
	} else if code != "" {
		as = a.assignmentByCode(code)
		if as == nil {
			writeErr(w, 404, "Mã bài không đúng — kiểm tra lại mã giáo viên cấp (dạng BAI-XXXXXX, hoặc mã điện thoại QDOT1.…)")
			return
		}
	} else if in.AssignmentID != "" {
		as = a.assignmentByID(in.AssignmentID)
		if as == nil {
			writeErr(w, 404, "Không tìm thấy bài giao")
			return
		}
	} else {
		writeErr(w, 400, "Nhập mã bài giáo viên cấp")
		return
	}
	// Xác định học sinh.
	var st *Student
	if in.StudentID != "" {
		st = a.studentByID(in.StudentID)
	}
	classID := ""
	if as != nil {
		classID = as.ClassID
	}
	if in.ClassCode != "" {
		if cl := a.classByCode(in.ClassCode); cl != nil {
			classID = cl.ID
		}
	}
	if st == nil && strings.TrimSpace(in.Name) != "" && classID != "" {
		if cl := a.classByID(classID); cl != nil {
			m, _ := a.addMemberLocked(cl, in.Name, "", "")
			st = a.studentByID(m.StudentID)
			a.saveLocked()
		}
	}
	if st == nil {
		writeErr(w, 400, "Chọn hồ sơ học sinh, hoặc nhập tên + mã lớp để làm bài")
		return
	}
	if classID != "" {
		if cl := a.classByID(classID); cl != nil {
			a.addMemberLocked(cl, st.Name, "", st.ID)
			a.saveLocked()
		}
	}
	// Danh sách câu: bài giao trên máy này, hoặc mã điện thoại (bài giao
	// từ máy giáo viên khác — vẫn làm/chấm/lưu được, gắn mã bài).
	var ids []string
	title, subject, topic, assignID, assignCode := "", "", "", "", ""
	minutes := 0
	if as != nil {
		ids, title, subject, topic = as.QuestionIDs, as.Title, as.Subject, as.Topic
		assignID, assignCode, minutes = as.ID, as.Code, as.Minutes
	} else {
		ids, title, subject, topic = phone.QuestionIDs, phone.Title, phone.Subject, phone.Topic
		assignCode, minutes = phone.Code, phone.Minutes
	}
	var eqs []ExamQuestion
	for _, id := range ids {
		if q, ok := a.questionByID(id); ok {
			eqs = append(eqs, ExamQuestion{q, 0})
		}
	}
	if len(eqs) == 0 {
		writeErr(w, 404, "Bài giao không có câu hỏi nào khớp ngân hàng trên máy này")
		return
	}
	for i := range eqs {
		eqs[i].Points = 10.0 / float64(len(eqs))
	}
	eqs = reorderGroups(eqs)
	qs := make([]publicQuestion, 0, len(eqs))
	for _, eq := range eqs {
		qs = append(qs, a.publicQ(eq))
	}
	writeJSON(w, map[string]any{
		"kind": "giao-bai", "subject": subject, "topic": topic,
		"title": title, "minutes": minutes, "questions": qs,
		"started_at": time.Now(), "student_id": st.ID, "student_name": st.Name,
		"assignment_id": assignID, "assignment_code": assignCode, "class_id": classID,
	})
}

// ---- Xuất điểm CSV / Excel ----

func (a *App) scoreRows(cl *Classroom) [][]string {
	rows := [][]string{{"Lớp", "Mã học sinh", "Học sinh", "Bài tập", "Mã bài", "Môn",
		"Chuyên đề", "Hạn nộp", "Ngày nộp", "Điểm (thang 10)", "Điểm cao nhất",
		"Số câu đúng", "Tổng số câu", "Số lần nộp", "Trạng thái"}}
	var classAssignments []*Assignment
	for i := range a.store.Assignments {
		if a.store.Assignments[i].ClassID == cl.ID {
			classAssignments = append(classAssignments, &a.store.Assignments[i])
		}
	}
	for _, m := range cl.Members {
		if len(classAssignments) == 0 {
			rows = append(rows, []string{cl.Name, m.Code, m.Name, "", "", "", "", "", "", "", "", "", "", "", "Chưa có bài giao"})
			continue
		}
		for _, as := range classAssignments {
			topicName := ""
			if t, ok := a.topicByID(as.Topic); ok {
				topicName = t.Name
			}
			subs := a.assignmentAttempts(as.ID, m.StudentID)
			base := []string{cl.Name, m.Code, m.Name, as.Title, as.Code,
				subjectNames[as.Subject], topicName, as.DueDate}
			if len(subs) == 0 {
				rows = append(rows, append(base, "", "", "", "", "", "0", "Chưa nộp"))
				continue
			}
			best := subs[0].Score10
			for _, s := range subs {
				if s.Score10 > best {
					best = s.Score10
				}
			}
			status := "Đã nộp"
			if as.DueDate != "" && subs[0].FinishedAt.Format("2006-01-02") > as.DueDate {
				status = "Nộp muộn"
			}
			rows = append(rows, append(base,
				subs[0].FinishedAt.Format("2006-01-02 15:04"),
				strconv.FormatFloat(subs[0].Score10, 'f', 2, 64),
				strconv.FormatFloat(best, 'f', 2, 64),
				strconv.Itoa(subs[0].Correct), strconv.Itoa(subs[0].Total),
				strconv.Itoa(len(subs)), status))
		}
	}
	return rows
}

func scoresCSV(rows [][]string) []byte {
	var buf bytes.Buffer
	buf.WriteString("\ufeff") // BOM để Excel đọc đúng tiếng Việt
	w := csv.NewWriter(&buf)
	_ = w.WriteAll(rows)
	w.Flush()
	return buf.Bytes()
}

func colName(i int) string {
	name := ""
	for i >= 0 {
		name = string(rune('A'+i%26)) + name
		i = i/26 - 1
	}
	return name
}

// scoresXLSX: file Excel .xlsx thật (OOXML) tự tạo — một sheet "Điểm",
// ô text inlineStr, ô số là số thật để giáo viên tính toán tiếp.
func scoresXLSX(rows [][]string) ([]byte, error) {
	var sheet strings.Builder
	sheet.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>`)
	for ri, row := range rows {
		fmt.Fprintf(&sheet, `<row r="%d">`, ri+1)
		for ci, cell := range row {
			ref := colName(ci) + strconv.Itoa(ri+1)
			// Cột điểm (9,10) và số câu (11,12,13) ghi số thật khi có giá trị.
			if ri > 0 && ci >= 9 && ci <= 13 && cell != "" {
				if _, err := strconv.ParseFloat(cell, 64); err == nil {
					fmt.Fprintf(&sheet, `<c r="%s"><v>%s</v></c>`, ref, cell)
					continue
				}
			}
			fmt.Fprintf(&sheet, `<c r="%s" t="inlineStr"><is><t xml:space="preserve">%s</t></is></c>`,
				ref, html.EscapeString(cell))
		}
		sheet.WriteString(`</row>`)
	}
	sheet.WriteString(`</sheetData></worksheet>`)
	files := []struct{ name, body string }{
		{"[Content_Types].xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
			`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
			`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
			`<Default Extension="xml" ContentType="application/xml"/>` +
			`<Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>` +
			`<Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/></Types>`},
		{"_rels/.rels", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
			`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
			`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`},
		{"xl/workbook.xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
			`<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" ` +
			`xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">` +
			`<sheets><sheet name="Điểm" sheetId="1" r:id="rId1"/></sheets></workbook>`},
		{"xl/_rels/workbook.xml.rels", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
			`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
			`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/></Relationships>`},
		{"xl/worksheets/sheet1.xml", sheet.String()},
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, f := range files {
		w, err := zw.Create(f.name)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write([]byte(f.body)); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (a *App) classExport(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w, r) {
		return
	}
	a.mu.Lock()
	cl := a.classByID(r.URL.Query().Get("class_id"))
	if cl == nil {
		a.mu.Unlock()
		writeErr(w, 404, "Không tìm thấy lớp")
		return
	}
	rows := a.scoreRows(cl)
	className := cl.Name
	a.mu.Unlock()
	format := strings.ToLower(r.URL.Query().Get("format"))
	stamp := time.Now().Format("20060102")
	if format == "xlsx" {
		data, err := scoresXLSX(rows)
		if err != nil {
			writeErr(w, 500, "Không tạo được file Excel: "+err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"QuangDevOnThi10-diem-%s.xlsx\"", stamp))
		w.Write(data)
		return
	}
	_ = className
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"QuangDevOnThi10-diem-%s.csv\"", stamp))
	w.Write(scoresCSV(rows))
}

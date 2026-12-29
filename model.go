package main

// QuangDev Ôn Thi 10 v0.6 — ôn thi vào lớp 10 (Toán / Ngữ văn / Tiếng Anh),
// một file .exe Windows offline, giao diện web tiếng Việt.
// Dữ liệu chuyên đề + câu hỏi nhúng bằng go:embed (data/topics.json,
// data/questions.json); tiến độ học sinh lưu JSON trong thư mục data
// cạnh exe, không ghi được thì chuyển sang AppData.

import (
	"crypto/rand"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

const version = "0.8.0"

// Mật khẩu quản trị mặc định bản DEV theo quy ước năm viết phần mềm.
// Trước khi bán phải đổi khóa chính thức bằng mật khẩu thật (xem RELEASE.md).
const defaultAdminPassword = "QuangDev-Dev-2026"

//go:embed data/topics.json
var embeddedTopics []byte

//go:embed data/questions.json
var embeddedQuestions []byte

//go:embed data/study.json
var embeddedStudy []byte

//go:embed assets/icon.png
var iconPNG []byte

// ---- Ngân hàng kiến thức (schema dùng chung với agent dữ liệu) ----

type TopicExample struct {
	Q string `json:"q"`
	A string `json:"a"`
}

type Topic struct {
	ID       string       `json:"id"`
	Subject  string       `json:"subject"` // toan | van | anh
	Name     string       `json:"name"`
	Theory   string       `json:"theory"`
	Formulas []string     `json:"formulas"`
	Example  TopicExample `json:"example"`
	Errors   []string     `json:"errors"`
	Tips     []string     `json:"tips"`
}

type Question struct {
	ID      string `json:"id"`
	Subject string `json:"subject"`
	Topic   string `json:"topic"`
	Level   string `json:"level"` // nhan-biet|thong-hieu|van-dung|van-dung-cao
	// Type: trac-nghiem|dien-dap-an|tu-luan (v0.1) và các dạng v0.2:
	// dung-sai|ghep-noi|dien-khuyet|doc-hieu|phat-am|trong-am|
	// thuc-te|viet-lai-cau|viet-doan|sap-xep.
	// Định dạng Answer theo dạng xem gradeOne trong exam.go.
	Type        string   `json:"type"`
	Question    string   `json:"question"`
	Options     []string `json:"options"`
	Answer      string   `json:"answer"`
	Explanation string   `json:"explanation"`
	Personal    bool     `json:"personal,omitempty"` // câu AI sinh, ngân hàng cá nhân
	// Fields tùy chọn v0.2 (dữ liệu cũ không có vẫn đọc được):
	Passage string   `json:"passage,omitempty"`  // đoạn văn/bài đọc đi kèm (doc-hieu…)
	GroupID string   `json:"group_id,omitempty"` // nhóm câu chung một passage
	Items   []string `json:"items,omitempty"`    // các ý: dung-sai/ghep-noi/sap-xep…
	Rubric  []string `json:"rubric,omitempty"`   // tiêu chí tự chấm: tu-luan/viet-doan
}

var subjectNames = map[string]string{"toan": "Toán", "van": "Ngữ văn", "anh": "Tiếng Anh"}
var levelNames = map[string]string{
	"nhan-biet": "Nhận biết", "thong-hieu": "Thông hiểu",
	"van-dung": "Vận dụng", "van-dung-cao": "Vận dụng cao",
}
var levelOrder = []string{"nhan-biet", "thong-hieu", "van-dung", "van-dung-cao"}

var typeNames = map[string]string{
	"trac-nghiem": "Trắc nghiệm", "dien-dap-an": "Điền đáp án", "tu-luan": "Tự luận",
	"dung-sai": "Đúng / Sai", "ghep-noi": "Ghép nối", "dien-khuyet": "Điền khuyết",
	"doc-hieu": "Đọc hiểu", "phat-am": "Phát âm", "trong-am": "Trọng âm",
	"thuc-te": "Toán thực tế", "viet-lai-cau": "Viết lại câu",
	"viet-doan": "Viết đoạn", "sap-xep": "Sắp xếp",
}

// ---- Dữ liệu người dùng ----

type Student struct {
	ID           string             `json:"id"`
	Name         string             `json:"name"`
	ExamDate     string             `json:"exam_date"`               // YYYY-MM-DD
	TargetScore  float64            `json:"target_score"`            // mục tiêu chung (dữ liệu cũ)
	TargetScores map[string]float64 `json:"target_scores,omitempty"` // v0.4: mục tiêu từng môn toan|van|anh
	DailyGoalMin int                `json:"daily_goal_min"`
	ReminderAt   string             `json:"reminder_at"` // HH:MM, nhắc trong app
	CreatedAt    time.Time          `json:"created_at"`
}

type AnswerRec struct {
	QuestionID string  `json:"question_id"`
	Subject    string  `json:"subject"`
	Topic      string  `json:"topic"`
	Level      string  `json:"level"`
	Type       string  `json:"type"`
	Given      string  `json:"given"`
	Correct    bool    `json:"correct"`
	Points     float64 `json:"points"`     // điểm đạt được
	MaxPoints  float64 `json:"max_points"` // điểm tối đa của câu
	SelfGraded bool    `json:"self_graded,omitempty"`
}

type Attempt struct {
	ID          string      `json:"id"`
	StudentID   string      `json:"student_id"`
	Kind        string      `json:"kind"` // luyen|test-nhanh|thi-thu|lam-lai
	Subject     string      `json:"subject"`
	Topic       string      `json:"topic,omitempty"`
	StartedAt   time.Time   `json:"started_at"`
	FinishedAt  time.Time   `json:"finished_at"`
	DurationSec int         `json:"duration_sec"`
	Score10     float64     `json:"score10"`
	Correct     int         `json:"correct"`
	Total       int         `json:"total"`
	Answers     []AnswerRec `json:"answers"`
	// v0.4: bài giáo viên giao (trống với bài tự luyện cũ).
	AssignmentID   string `json:"assignment_id,omitempty"`
	AssignmentCode string `json:"assignment_code,omitempty"`
	ClassID        string `json:"class_id,omitempty"`
}

type WrongEntry struct {
	QuestionID string    `json:"question_id"`
	Subject    string    `json:"subject"`
	Topic      string    `json:"topic"`
	Level      string    `json:"level"`
	WrongCount int       `json:"wrong_count"`
	LastWrong  time.Time `json:"last_wrong"`
	Note       string    `json:"note,omitempty"`
	// Ôn tập ngắt quãng v0.2: ReviewStage 0..3, hẹn ôn lại sau
	// 1/3/7/7 ngày; đúng ở stage cuối (3) thì ra khỏi sổ, sai reset
	// stage 0 hẹn ngày mai. Dữ liệu cũ không có hai field này
	// (NextReview zero) được coi như đến hạn ngay.
	NextReview  time.Time `json:"next_review,omitempty"`
	ReviewStage int       `json:"review_stage,omitempty"`
}

type Customer struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Phone     string `json:"phone,omitempty"`
	Plan      string `json:"plan"`
	AmountVND int64  `json:"amount_vnd"`
	MachineID string `json:"machine_id,omitempty"`
	LicenseID string `json:"license_id,omitempty"`
	Date      string `json:"date"` // YYYY-MM-DD
	Note      string `json:"note,omitempty"`
}

type Store struct {
	AdminHash          string                  `json:"admin_hash"`
	TrialStart         int64                   `json:"trial_start"`
	LicenseKey         string                  `json:"license_key,omitempty"`
	LicensePlans       []LicensePlan           `json:"license_plans,omitempty"`
	PurchaseInfo       map[string]string       `json:"purchase_info,omitempty"`
	RevokedIDs         []string                `json:"revoked_ids,omitempty"`
	RevocationIssuedAt int64                   `json:"revocation_issued_at,omitempty"`
	Students           []Student               `json:"students"`
	Attempts           []Attempt               `json:"attempts"`
	WrongBook          map[string][]WrongEntry `json:"wrong_book"` // studentID -> entries
	Marked             map[string][]string     `json:"marked"`     // studentID -> questionIDs khó
	PersonalQuestions  []Question              `json:"personal_questions,omitempty"`
	// v0.3: tiến độ flashcard + lịch sử nghe theo học sinh (dữ liệu cũ
	// không có hai field này vẫn đọc được, mặc định trống).
	FlashProgress map[string]map[string]FlashState `json:"flash_progress,omitempty"`
	ListeningLog  map[string][]ListeningRec        `json:"listening_log,omitempty"`
	Customers     []Customer                       `json:"customers,omitempty"`
	GeminiKeyEnc  string                           `json:"gemini_key_enc,omitempty"` // AES-GCM, không hiện lại
	GeminiModel   string                           `json:"gemini_model,omitempty"`
	// v0.7: chế độ AI qua máy chủ QuangDev (proxy) — mã lớp mã hoá
	// AES-GCM như key, không xuất trong sao lưu tiến độ.
	AIMode       string `json:"ai_mode,omitempty"` // own | proxy
	ProxyURL     string `json:"proxy_url,omitempty"`
	ProxyCodeEnc string `json:"proxy_code_enc,omitempty"`
	// v0.4: báo cáo phụ huynh (token/mật khẩu SMTP mã hoá AES-GCM,
	// không xuất trong sao lưu) + lớp học/bài giao của giáo viên.
	ParentReport ParentReportConfig `json:"parent_report,omitempty"`
	ReportLog    []ReportLogEntry   `json:"report_log,omitempty"`
	Classes      []Classroom        `json:"classes,omitempty"`
	Assignments  []Assignment       `json:"assignments,omitempty"`
	// v0.5: điểm thưởng thi đấu/phòng thi + nhật ký phòng (phòng/trận
	// đang chạy chỉ ở bộ nhớ, tắt app là đóng; điểm thưởng lưu bền).
	ArenaScores []ArenaScore   `json:"arena_scores,omitempty"`
	RoomLog     []RoomLogEntry `json:"room_log,omitempty"`
	// v0.6: lịch sử bài văn đã chấm (Gemini/offline) + luyện nói tiếng
	// Anh theo học sinh (dữ liệu cũ không có vẫn đọc được).
	EssayLog    map[string][]EssayRec    `json:"essay_log,omitempty"`
	SpeakingLog map[string][]SpeakingRec `json:"speaking_log,omitempty"`
	// v0.8: tiến độ chuyên mục Đề chuyên nâng cao theo học sinh.
	SpecialistLog map[string][]SpecialistRec `json:"specialist_log,omitempty"`
}

type App struct {
	mu        sync.Mutex
	dataDir   string
	store     Store
	topics    []Topic
	questions []Question // ngân hàng gốc nhúng
	study     StudyData  // từ vựng/dẫn chứng/bài nghe v0.3
	tokens    map[string]time.Time
	rooms     map[string]*ExamRoom // v0.5 phòng thi trực tuyến (bộ nhớ)
	duels     map[string]*Duel     // v0.5 thi đấu 1-1 qua mã (bộ nhớ)
	hotseats  map[string]*HotSeat  // v0.5 thi đấu cùng máy (bộ nhớ)
}

func hashSecret(s string) string {
	sum := sha256.Sum256([]byte("quangdev-on-thi-10|" + s))
	return hex.EncodeToString(sum[:])
}

func randID(prefix string) string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return prefix + hex.EncodeToString(b)
}

// dataDir: thư mục data cạnh exe nếu ghi được, không thì AppData
// (Windows: %APPDATA%\QuangDevOnThi10\data; máy khác ~/.config/...).
// QUANGDEV_ON_THI_10_DATA ghi đè (dùng khi kiểm thử).
func dataDir() string {
	if d := os.Getenv("QUANGDEV_ON_THI_10_DATA"); d != "" {
		os.MkdirAll(d, 0o755)
		return d
	}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Join(filepath.Dir(exe), "data")
		if os.MkdirAll(dir, 0o755) == nil {
			probe := filepath.Join(dir, ".probe")
			if os.WriteFile(probe, []byte("ok"), 0o644) == nil {
				os.Remove(probe)
				return dir
			}
		}
	}
	base, err := os.UserConfigDir()
	if err != nil || base == "" {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, ".config")
	}
	dir := filepath.Join(base, "QuangDevOnThi10", "data")
	os.MkdirAll(dir, 0o755)
	return dir
}

func loadApp(dir string) (*App, error) {
	a := &App{dataDir: dir, tokens: map[string]time.Time{}}
	if err := json.Unmarshal(embeddedTopics, &a.topics); err != nil {
		return nil, fmt.Errorf("data/topics.json không đọc được: %w", err)
	}
	if err := json.Unmarshal(embeddedQuestions, &a.questions); err != nil {
		return nil, fmt.Errorf("data/questions.json không đọc được: %w", err)
	}
	a.study = loadStudyData()
	path := filepath.Join(dir, "on-thi-10.json")
	raw, err := os.ReadFile(path)
	if err == nil && len(raw) > 0 {
		if err := json.Unmarshal(raw, &a.store); err != nil {
			// Giữ bản hỏng để khôi phục tay, bắt đầu dữ liệu mới.
			os.Rename(path, path+".hong-"+time.Now().Format("20060102-150405"))
			a.store = Store{}
		}
	}
	if a.store.AdminHash == "" {
		a.store.AdminHash = hashSecret(defaultAdminPassword)
	}
	if a.store.TrialStart == 0 {
		a.store.TrialStart = time.Now().Unix()
	}
	if a.store.WrongBook == nil {
		a.store.WrongBook = map[string][]WrongEntry{}
	}
	if a.store.Marked == nil {
		a.store.Marked = map[string][]string{}
	}
	if a.store.FlashProgress == nil {
		a.store.FlashProgress = map[string]map[string]FlashState{}
	}
	if a.store.ListeningLog == nil {
		a.store.ListeningLog = map[string][]ListeningRec{}
	}
	if a.store.EssayLog == nil {
		a.store.EssayLog = map[string][]EssayRec{}
	}
	if a.store.SpeakingLog == nil {
		a.store.SpeakingLog = map[string][]SpeakingRec{}
	}
	if a.store.Students == nil {
		a.store.Students = []Student{}
	}
	if a.store.Attempts == nil {
		a.store.Attempts = []Attempt{}
	}
	a.mu.Lock()
	a.saveLocked()
	a.mu.Unlock()
	return a, nil
}

// saveLocked ghi nguyên tử; gọi khi đang giữ a.mu.
func (a *App) saveLocked() {
	raw, err := json.MarshalIndent(a.store, "", "  ")
	if err != nil {
		return
	}
	tmp := filepath.Join(a.dataDir, "on-thi-10.json.tmp")
	if os.WriteFile(tmp, raw, 0o644) == nil {
		os.Rename(tmp, filepath.Join(a.dataDir, "on-thi-10.json"))
	}
}

// allQuestions = ngân hàng gốc + ngân hàng cá nhân (câu AI đã duyệt lưu).
func (a *App) allQuestions() []Question {
	out := make([]Question, 0, len(a.questions)+len(a.store.PersonalQuestions))
	out = append(out, a.questions...)
	out = append(out, a.store.PersonalQuestions...)
	return out
}

func (a *App) questionByID(id string) (Question, bool) {
	for _, q := range a.allQuestions() {
		if q.ID == id {
			return q, true
		}
	}
	return Question{}, false
}

func (a *App) topicByID(id string) (Topic, bool) {
	for _, t := range a.topics {
		if t.ID == id {
			return t, true
		}
	}
	return Topic{}, false
}

func (a *App) studentByID(id string) *Student {
	for i := range a.store.Students {
		if a.store.Students[i].ID == id {
			return &a.store.Students[i]
		}
	}
	return nil
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func stringsTrim(s string) string { return strings.TrimSpace(s) }

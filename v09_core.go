package main

// v0.9.0 backend lõi (tính năng 1, 4, 5, 10) — file mới, parent tích hợp
// routes/UI/Android bằng cách gọi registerV09Core(mux) trong routes().
//
//  1) Đề thi thử theo tỉnh/cấu trúc (mô phỏng tham khảo, KHÔNG chính thức)
//     + dự đoán điểm từ lịch sử attempts.
//  4) Lộ trình 30/60/90 ngày: nhiệm vụ từng ngày/tuần, kiểm tra định kỳ,
//     lịch nhắc học trả về cho UI/Android nối thông báo.
//  5) Ngân hàng câu sai nâng cao: gom dạng/chuyên đề, streak đúng liên
//     tiếp, đủ 3 lần liên tiếp thì tốt nghiệp khỏi hàng đợi.
// 10) Gói bản quyền học sinh/giáo viên/trung tâm (giá gợi ý chờ chốt),
//     kiểm tra quyền theo license/trial hiện tại, gói đề cập nhật hằng
//     tháng import bằng JSON có checksum SHA256.
//
// Trạng thái riêng của v0.9 (streak câu sai + gói đề đã nhập) lưu bền ở
// <dataDir>/v09-core.json với mutex riêng v09CoreMu, KHÔNG sửa Store và
// không lưu secret nào. License hiện có (license.go) không bị thay đổi:
// gói v0.9 chỉ là lớp phân quyền/giới hạn đọc từ LicenseStatus.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// ---------------------------------------------------------------------
// Trạng thái bền riêng v0.9 (v09-core.json)
// ---------------------------------------------------------------------

var v09CoreMu sync.Mutex

const v09CoreFile = "v09-core.json"

type v09WrongState struct {
	StudentID      string    `json:"student_id"`
	QuestionID     string    `json:"question_id"`
	Subject        string    `json:"subject,omitempty"`
	Topic          string    `json:"topic,omitempty"`
	Level          string    `json:"level,omitempty"`
	Type           string    `json:"type,omitempty"`
	Streak         int       `json:"streak"` // số lần đúng liên tiếp hiện tại
	TotalReviews   int       `json:"total_reviews"`
	CorrectReviews int       `json:"correct_reviews"`
	WrongReviews   int       `json:"wrong_reviews"`
	Graduated      bool      `json:"graduated"`
	GraduatedAt    time.Time `json:"graduated_at,omitempty"`
	FirstSeenAt    time.Time `json:"first_seen_at,omitempty"`
	LastReviewedAt time.Time `json:"last_reviewed_at,omitempty"`
	NextDueAt      time.Time `json:"next_due_at,omitempty"`
}

type v09QuestionPack struct {
	PackID         string         `json:"pack_id"`
	Name           string         `json:"name"`
	Version        string         `json:"version"`
	Month          string         `json:"month"` // YYYY-MM, gói cập nhật hằng tháng
	ReleasedAt     string         `json:"released_at,omitempty"`
	Description    string         `json:"description,omitempty"`
	ChecksumSHA256 string         `json:"checksum_sha256"`
	ImportedAt     time.Time      `json:"imported_at"`
	Questions      []Question     `json:"questions"`
	SubjectCounts  map[string]int `json:"subject_counts"`
}

type v09CoreState struct {
	Version   int                                 `json:"version"`
	Wrong     map[string]map[string]v09WrongState `json:"wrong"` // studentID -> questionID -> state
	Packs     []v09QuestionPack                   `json:"packs"`
	UpdatedAt time.Time                           `json:"updated_at"`
}

func v09EmptyState() v09CoreState {
	return v09CoreState{Version: 1, Wrong: map[string]map[string]v09WrongState{}, Packs: []v09QuestionPack{}}
}

// v09LoadStateLocked đọc file trạng thái; gọi khi đang giữ v09CoreMu.
// File hỏng: giữ bản hỏng để khôi phục tay (như loadApp) rồi bắt đầu mới.
func v09LoadStateLocked(dir string) v09CoreState {
	st := v09EmptyState()
	if dir == "" {
		return st
	}
	path := filepath.Join(dir, v09CoreFile)
	raw, err := os.ReadFile(path)
	if err != nil || len(raw) == 0 {
		return st
	}
	if err := json.Unmarshal(raw, &st); err != nil {
		os.Rename(path, path+".hong-"+time.Now().Format("20060102-150405"))
		return v09EmptyState()
	}
	if st.Wrong == nil {
		st.Wrong = map[string]map[string]v09WrongState{}
	}
	if st.Packs == nil {
		st.Packs = []v09QuestionPack{}
	}
	if st.Version == 0 {
		st.Version = 1
	}
	return st
}

// v09SaveStateLocked ghi nguyên tử (tmp + rename); gọi khi giữ v09CoreMu.
func v09SaveStateLocked(dir string, st v09CoreState) error {
	if dir == "" {
		return fmt.Errorf("chưa có thư mục dữ liệu")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	st.UpdatedAt = time.Now()
	raw, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(dir, v09CoreFile+".tmp")
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dir, v09CoreFile))
}

// v09ImportedQuestions: câu hỏi từ các gói đề đã nhập (dùng được ngay
// trong đề theo tỉnh + hàng đợi câu sai). Tự khóa v09CoreMu.
func (a *App) v09ImportedQuestions() []Question {
	v09CoreMu.Lock()
	defer v09CoreMu.Unlock()
	st := v09LoadStateLocked(a.dataDir)
	var out []Question
	for _, p := range st.Packs {
		out = append(out, p.Questions...)
	}
	return out
}

func v09MethodOK(w http.ResponseWriter, r *http.Request, methods ...string) bool {
	for _, m := range methods {
		if r.Method == m {
			return true
		}
	}
	writeErr(w, 405, "Phương thức không hỗ trợ cho API này")
	return false
}

// v09ReadJSONLimit như readJSON nhưng giới hạn lớn hơn cho gói đề JSON.
func v09ReadJSONLimit(r *http.Request, v any, limit int64) error {
	defer r.Body.Close()
	return json.NewDecoder(http.MaxBytesReader(nil, r.Body, limit)).Decode(v)
}

// ---------------------------------------------------------------------
// 1) Cấu trúc đề theo tỉnh/thành (mô phỏng tham khảo, không chính thức)
// ---------------------------------------------------------------------

const v09ProvinceDisclaimer = "Cấu trúc MÔ PHỎNG THAM KHẢO theo phong cách đề từng tỉnh/thành, KHÔNG phải cấu trúc chính thức của Sở GD&ĐT và có thể thay đổi theo năm. Đề được trộn từ ngân hàng câu hỏi của app theo đúng số câu/thời gian/thang điểm 10 của cấu trúc mô phỏng này."

type v09ProvinceSpec struct {
	Minutes     int                `json:"minutes"`
	ShortCount  int                `json:"short_count"`
	EssayCount  int                `json:"essay_count"`
	TotalCount  int                `json:"total_count"`
	ShortPoints float64            `json:"short_points"` // điểm phần câu ngắn (0 = chia đều thang 10)
	TotalPoints float64            `json:"total_points"` // luôn 10
	Ratios      map[string]float64 `json:"level_ratios"`
	Description string             `json:"description"`
}

type v09Province struct {
	ID         string                     `json:"id"`
	Name       string                     `json:"name"`
	Region     string                     `json:"region"`
	Note       string                     `json:"note"`
	Official   bool                       `json:"official"` // luôn false: mô phỏng
	Disclaimer string                     `json:"disclaimer"`
	Subjects   map[string]v09ProvinceSpec `json:"subjects"`
}

func v09Spec(minutes, short, essay int, shortPoints float64, ratios map[string]float64, desc string) v09ProvinceSpec {
	if len(ratios) == 0 {
		ratios = map[string]float64{"nhan-biet": 0.30, "thong-hieu": 0.30, "van-dung": 0.25, "van-dung-cao": 0.15}
	}
	return v09ProvinceSpec{Minutes: minutes, ShortCount: short, EssayCount: essay,
		TotalCount: short + essay, ShortPoints: shortPoints, TotalPoints: 10,
		Ratios: ratios, Description: desc}
}

var (
	v09RatiosChung   = map[string]float64{"nhan-biet": 0.30, "thong-hieu": 0.30, "van-dung": 0.25, "van-dung-cao": 0.15}
	v09RatiosCanBang = map[string]float64{"nhan-biet": 0.25, "thong-hieu": 0.35, "van-dung": 0.25, "van-dung-cao": 0.15}
	v09RatiosVanDung = map[string]float64{"nhan-biet": 0.20, "thong-hieu": 0.30, "van-dung": 0.30, "van-dung-cao": 0.20}
	v09RatiosNenTang = map[string]float64{"nhan-biet": 0.35, "thong-hieu": 0.30, "van-dung": 0.20, "van-dung-cao": 0.15}
)

// v09Provinces: 10 cấu trúc mô phỏng. Bốn cấu trúc đầu khớp exam.go
// (chung/ha-noi/tp-hcm/da-nang) để đề v0.9 nhất quán với thi thử cũ;
// các tỉnh còn lại là biến thể hợp lý về số câu/thời gian/tỉ lệ mức độ.
var v09Provinces = []v09Province{
	{ID: "chung", Name: "Cấu trúc chung", Region: "Toàn quốc", Official: false, Disclaimer: v09ProvinceDisclaimer,
		Note: "Cấu trúc mô phỏng chung khi chưa chọn tỉnh.",
		Subjects: map[string]v09ProvinceSpec{
			"toan": v09Spec(120, 40, 0, 0, v09RatiosChung, "Toán: 40 câu ngắn, 120 phút, trộn chuyên đề và mức độ"),
			"anh":  v09Spec(60, 50, 0, 0, v09RatiosChung, "Tiếng Anh: 50 câu ngắn, 60 phút, trộn chuyên đề và mức độ"),
			"van":  v09Spec(120, 8, 2, 4, v09RatiosChung, "Ngữ văn: 8 câu đọc hiểu/tiếng Việt (4 điểm) + 2 tự luận (6 điểm), 120 phút"),
		}},
	{ID: "ha-noi", Name: "Hà Nội", Region: "Miền Bắc", Official: false, Disclaimer: v09ProvinceDisclaimer,
		Note: "Mô phỏng theo phong cách đề Hà Nội: cân bằng thông hiểu, Toán có tự luận.",
		Subjects: map[string]v09ProvinceSpec{
			"toan": v09Spec(120, 32, 3, 6, v09RatiosCanBang, "Toán: 32 câu ngắn (6 điểm) + 3 tự luận (4 điểm), 120 phút"),
			"anh":  v09Spec(60, 40, 0, 0, v09RatiosCanBang, "Tiếng Anh: 40 câu ngắn, 60 phút"),
			"van":  v09Spec(120, 6, 2, 4, v09RatiosCanBang, "Ngữ văn: 6 câu đọc hiểu/tiếng Việt (4 điểm) + 2 tự luận (6 điểm), 120 phút"),
		}},
	{ID: "tp-hcm", Name: "TP. Hồ Chí Minh", Region: "Miền Nam", Official: false, Disclaimer: v09ProvinceDisclaimer,
		Note: "Mô phỏng theo phong cách đề TP. Hồ Chí Minh: nhiều vận dụng/thực tế, Anh dài hơn.",
		Subjects: map[string]v09ProvinceSpec{
			"toan": v09Spec(120, 28, 4, 6, v09RatiosVanDung, "Toán: 28 câu ngắn (6 điểm) + 4 tự luận (4 điểm), nhiều bài thực tế, 120 phút"),
			"anh":  v09Spec(90, 40, 0, 0, v09RatiosVanDung, "Tiếng Anh: 40 câu ngắn, 90 phút"),
			"van":  v09Spec(120, 8, 2, 4, v09RatiosVanDung, "Ngữ văn: 8 câu đọc hiểu/tiếng Việt (4 điểm) + 2 tự luận (6 điểm), 120 phút"),
		}},
	{ID: "da-nang", Name: "Đà Nẵng", Region: "Miền Trung", Official: false, Disclaimer: v09ProvinceDisclaimer,
		Note: "Mô phỏng theo phong cách đề Đà Nẵng: nền tảng chắc, nhận biết cao hơn.",
		Subjects: map[string]v09ProvinceSpec{
			"toan": v09Spec(120, 35, 2, 7, v09RatiosNenTang, "Toán: 35 câu ngắn (7 điểm) + 2 tự luận (3 điểm), 120 phút"),
			"anh":  v09Spec(60, 45, 0, 0, v09RatiosNenTang, "Tiếng Anh: 45 câu ngắn, 60 phút"),
			"van":  v09Spec(120, 6, 2, 4, v09RatiosNenTang, "Ngữ văn: 6 câu đọc hiểu/tiếng Việt (4 điểm) + 2 tự luận (6 điểm), 120 phút"),
		}},
	{ID: "can-tho", Name: "Cần Thơ", Region: "Đồng bằng sông Cửu Long", Official: false, Disclaimer: v09ProvinceDisclaimer,
		Note: "Mô phỏng Cần Thơ: Toán trắc nghiệm nhiều, Văn đọc hiểu dài hơn.",
		Subjects: map[string]v09ProvinceSpec{
			"toan": v09Spec(90, 40, 0, 0, v09RatiosNenTang, "Toán: 40 câu ngắn, 90 phút"),
			"anh":  v09Spec(60, 40, 0, 0, v09RatiosNenTang, "Tiếng Anh: 40 câu ngắn, 60 phút"),
			"van":  v09Spec(120, 10, 2, 4, v09RatiosNenTang, "Ngữ văn: 10 câu đọc hiểu/tiếng Việt (4 điểm) + 2 tự luận (6 điểm), 120 phút"),
		}},
	{ID: "hai-phong", Name: "Hải Phòng", Region: "Miền Bắc", Official: false, Disclaimer: v09ProvinceDisclaimer,
		Note: "Mô phỏng Hải Phòng: cân bằng, Toán kết hợp ngắn + tự luận.",
		Subjects: map[string]v09ProvinceSpec{
			"toan": v09Spec(120, 30, 3, 6, v09RatiosCanBang, "Toán: 30 câu ngắn (6 điểm) + 3 tự luận (4 điểm), 120 phút"),
			"anh":  v09Spec(60, 40, 0, 0, v09RatiosCanBang, "Tiếng Anh: 40 câu ngắn, 60 phút"),
			"van":  v09Spec(120, 8, 2, 4, v09RatiosCanBang, "Ngữ văn: 8 câu đọc hiểu/tiếng Việt (4 điểm) + 2 tự luận (6 điểm), 120 phút"),
		}},
	{ID: "nghe-an", Name: "Nghệ An", Region: "Miền Trung", Official: false, Disclaimer: v09ProvinceDisclaimer,
		Note: "Mô phỏng Nghệ An: thiên vận dụng, tự luận Toán nặng hơn.",
		Subjects: map[string]v09ProvinceSpec{
			"toan": v09Spec(120, 25, 4, 5, v09RatiosVanDung, "Toán: 25 câu ngắn (5 điểm) + 4 tự luận (5 điểm), 120 phút"),
			"anh":  v09Spec(60, 40, 0, 0, v09RatiosVanDung, "Tiếng Anh: 40 câu ngắn, 60 phút"),
			"van":  v09Spec(120, 6, 2, 4, v09RatiosVanDung, "Ngữ văn: 6 câu đọc hiểu/tiếng Việt (4 điểm) + 2 tự luận (6 điểm), 120 phút"),
		}},
	{ID: "thanh-hoa", Name: "Thanh Hóa", Region: "Miền Trung", Official: false, Disclaimer: v09ProvinceDisclaimer,
		Note: "Mô phỏng Thanh Hóa: nền tảng + thông hiểu, Anh 50 câu.",
		Subjects: map[string]v09ProvinceSpec{
			"toan": v09Spec(120, 35, 2, 7, v09RatiosCanBang, "Toán: 35 câu ngắn (7 điểm) + 2 tự luận (3 điểm), 120 phút"),
			"anh":  v09Spec(60, 50, 0, 0, v09RatiosCanBang, "Tiếng Anh: 50 câu ngắn, 60 phút"),
			"van":  v09Spec(120, 8, 2, 4, v09RatiosCanBang, "Ngữ văn: 8 câu đọc hiểu/tiếng Việt (4 điểm) + 2 tự luận (6 điểm), 120 phút"),
		}},
	{ID: "hue", Name: "Huế", Region: "Miền Trung", Official: false, Disclaimer: v09ProvinceDisclaimer,
		Note: "Mô phỏng Huế: Văn tự luận nặng, Toán cân bằng.",
		Subjects: map[string]v09ProvinceSpec{
			"toan": v09Spec(120, 30, 3, 6, v09RatiosChung, "Toán: 30 câu ngắn (6 điểm) + 3 tự luận (4 điểm), 120 phút"),
			"anh":  v09Spec(60, 40, 0, 0, v09RatiosChung, "Tiếng Anh: 40 câu ngắn, 60 phút"),
			"van":  v09Spec(120, 5, 2, 3, v09RatiosChung, "Ngữ văn: 5 câu đọc hiểu/tiếng Việt (3 điểm) + 2 tự luận (7 điểm), 120 phút"),
		}},
	{ID: "quang-ninh", Name: "Quảng Ninh", Region: "Miền Bắc", Official: false, Disclaimer: v09ProvinceDisclaimer,
		Note: "Mô phỏng Quảng Ninh: trắc nghiệm Toán/Anh, Văn chuẩn 4+6.",
		Subjects: map[string]v09ProvinceSpec{
			"toan": v09Spec(90, 40, 0, 0, v09RatiosChung, "Toán: 40 câu ngắn, 90 phút"),
			"anh":  v09Spec(60, 50, 0, 0, v09RatiosChung, "Tiếng Anh: 50 câu ngắn, 60 phút"),
			"van":  v09Spec(120, 8, 2, 4, v09RatiosChung, "Ngữ văn: 8 câu đọc hiểu/tiếng Việt (4 điểm) + 2 tự luận (6 điểm), 120 phút"),
		}},
}

func v09ProvinceByID(id string) (v09Province, bool) {
	id = strings.TrimSpace(strings.ToLower(id))
	if id == "" {
		id = "chung"
	}
	for _, p := range v09Provinces {
		if p.ID == id {
			return p, true
		}
	}
	return v09Province{}, false
}

// v09BuildProvinceExam trộn đề đúng số câu của cấu trúc; thiếu câu trong
// ngân hàng thì trả lỗi rõ (không lặng lẽ phát đề thiếu câu). Điểm tổng
// đúng thang 10; Văn 2 tự luận chia 1:2 như buildExamStructure.
func v09BuildProvinceExam(pool []Question, subject string, spec v09ProvinceSpec, rng *rand.Rand) ([]ExamQuestion, error) {
	shortPool := filterQuestions(pool, subject, "", "", shortTypeSet())
	essayPool := filterQuestions(pool, subject, "", "", essayTypeSet())
	if len(shortPool) < spec.ShortCount {
		return nil, fmt.Errorf("ngân hàng %s chỉ có %d câu ngắn, cấu trúc cần %d câu — nhập thêm gói đề hằng tháng hoặc chọn cấu trúc khác",
			subjectNames[subject], len(shortPool), spec.ShortCount)
	}
	if len(essayPool) < spec.EssayCount {
		return nil, fmt.Errorf("ngân hàng %s chỉ có %d câu tự luận, cấu trúc cần %d câu",
			subjectNames[subject], len(essayPool), spec.EssayCount)
	}
	short := pickQuestionsRatios(shortPool, spec.ShortCount, rng, spec.Ratios)
	essays := pickQuestionsRatios(essayPool, spec.EssayCount, rng, spec.Ratios)
	var out []ExamQuestion
	if len(essays) == 0 || len(short) == 0 || spec.ShortPoints <= 0 {
		all := append(append([]Question(nil), short...), essays...)
		for _, q := range all {
			out = append(out, ExamQuestion{q, 10.0 / float64(len(all))})
		}
		return reorderGroups(out), nil
	}
	for _, q := range short {
		out = append(out, ExamQuestion{q, spec.ShortPoints / float64(len(short))})
	}
	essayTotal := 10 - spec.ShortPoints
	weights := make([]float64, len(essays))
	for i := range weights {
		weights[i] = 1
	}
	if subject == "van" && len(essays) == 2 {
		weights = []float64{1, 2}
	}
	wSum := 0.0
	for _, wgt := range weights {
		wSum += wgt
	}
	for i, q := range essays {
		out = append(out, ExamQuestion{q, essayTotal * weights[i] / wSum})
	}
	return reorderGroups(out), nil
}

func v09ExamBreakdown(eqs []ExamQuestion) map[string]any {
	byLevel, byType, byTopic := map[string]int{}, map[string]int{}, map[string]int{}
	total := 0.0
	for _, eq := range eqs {
		byLevel[eq.Question.Level]++
		byType[eq.Question.Type]++
		byTopic[eq.Question.Topic]++
		total += eq.Points
	}
	return map[string]any{"by_level": byLevel, "by_type": byType, "by_topic": byTopic,
		"total_points": round2(total), "question_count": len(eqs)}
}

// ---------------------------------------------------------------------
// 1b) Dự đoán điểm: trung bình có trọng số gần đây + khoảng tin cậy
// ---------------------------------------------------------------------

type v09SubjectPrediction struct {
	Subject        string   `json:"subject"`
	Name           string   `json:"name"`
	Attempts       int      `json:"attempts"`
	Predicted      *float64 `json:"predicted"` // nil = chưa có dữ liệu
	Lower          *float64 `json:"lower"`
	Upper          *float64 `json:"upper"`
	Margin         float64  `json:"margin"`
	WeightedAvg    float64  `json:"weighted_avg"`
	SimpleAvg      float64  `json:"simple_avg"`
	StdDev         float64  `json:"std_dev"`
	TrendPer30Days float64  `json:"trend_per_30_days"`
	Trend          string   `json:"trend"`      // tang|giam|on-dinh|chua-du-du-lieu
	Confidence     string   `json:"confidence"` // thap|trung-binh|cao
	Target         float64  `json:"target"`
	GapToTarget    *float64 `json:"gap_to_target"`
	ChanceTarget   *float64 `json:"chance_target_pct"` // ước lượng % đạt mục tiêu
	LastScore      *float64 `json:"last_score"`
	BestScore      *float64 `json:"best_score"`
	Note           string   `json:"note"`
}

type v09PredictionReport struct {
	StudentID   string                 `json:"student_id"`
	GeneratedAt time.Time              `json:"generated_at"`
	Subjects    []v09SubjectPrediction `json:"subjects"`
	Overall     *float64               `json:"overall_predicted"`
	OverallLow  *float64               `json:"overall_lower"`
	OverallHigh *float64               `json:"overall_upper"`
	Method      string                 `json:"method"`
	Disclaimer  string                 `json:"disclaimer"`
}

// v09AttemptWeight: bài gần đây nặng hơn (bán rã 30 ngày), thi thử nặng
// hơn luyện tập/làm lại; bài nhiều câu đáng tin hơn bài ít câu.
func v09AttemptWeight(at Attempt, now time.Time) float64 {
	kindW := map[string]float64{
		"thi-thu": 1.0, "de-mau": 1.0, "de-tinh": 1.0, "hon-hop": 0.8,
		"giao-bai": 0.8, "test-nhanh": 0.6, "luyen": 0.4,
		"lam-lai": 0.3, "on-cau-sai": 0.3,
	}
	w, ok := kindW[at.Kind]
	if !ok {
		w = 0.7
	}
	ageDays := now.Sub(at.FinishedAt).Hours() / 24
	if ageDays < 0 {
		ageDays = 0
	}
	w *= math.Pow(0.5, ageDays/30)
	if at.Total > 0 {
		w *= 0.5 + 0.5*math.Min(1, float64(at.Total)/40)
	}
	return w
}

func v09ClampScore(f float64) float64 {
	if f < 0 {
		return 0
	}
	if f > 10 {
		return 10
	}
	return round2(f)
}

func v09PredictSubject(subject string, attempts []Attempt, target float64, now time.Time) v09SubjectPrediction {
	p := v09SubjectPrediction{Subject: subject, Name: subjectNames[subject],
		Target: target, Trend: "chua-du-du-lieu", Confidence: "thap"}
	var mine []Attempt
	for _, at := range attempts {
		if at.Subject == subject {
			mine = append(mine, at)
		}
	}
	sort.Slice(mine, func(i, j int) bool { return mine[i].FinishedAt.Before(mine[j].FinishedAt) })
	p.Attempts = len(mine)
	if len(mine) == 0 {
		p.Note = "Chưa có bài làm môn này — làm một đề thi thử để app dự đoán."
		return p
	}
	var sumW, sumWS, sumS float64
	weights := make([]float64, len(mine))
	for i, at := range mine {
		weights[i] = v09AttemptWeight(at, now)
		sumW += weights[i]
		sumWS += weights[i] * at.Score10
		sumS += at.Score10
	}
	mean := sumWS / sumW
	var varSum, sumW2 float64
	for i, at := range mine {
		d := at.Score10 - mean
		varSum += weights[i] * d * d
		sumW2 += weights[i] * weights[i]
	}
	sd := math.Sqrt(varSum / sumW)
	effN := sumW * sumW / sumW2 // số bài hiệu dụng sau trọng số
	margin := 1.5
	if len(mine) > 1 {
		margin = 1.96 * math.Max(sd, 0.4) / math.Sqrt(effN)
	}
	if margin < 0.3 {
		margin = 0.3
	}
	if margin > 2.5 {
		margin = 2.5
	}
	pred := v09ClampScore(mean)
	lower := v09ClampScore(mean - margin)
	upper := v09ClampScore(mean + margin)
	gap := round2(target - pred)
	last := mine[len(mine)-1].Score10
	best := mine[0].Score10
	for _, at := range mine {
		if at.Score10 > best {
			best = at.Score10
		}
	}
	p.Predicted, p.Lower, p.Upper = &pred, &lower, &upper
	p.Margin = round2(margin)
	p.WeightedAvg = pred
	p.SimpleAvg = round2(sumS / float64(len(mine)))
	p.StdDev = round2(sd)
	p.GapToTarget = &gap
	p.LastScore, p.BestScore = &last, &best
	// Xu hướng: hồi quy tuyến tính điểm theo ngày (có trọng số nhẹ).
	if len(mine) >= 3 {
		var sw, sx, sy, sxx, sxy float64
		t0 := mine[0].FinishedAt
		for i, at := range mine {
			x := at.FinishedAt.Sub(t0).Hours() / 24
			wgt := weights[i]
			sw += wgt
			sx += wgt * x
			sy += wgt * at.Score10
			sxx += wgt * x * x
			sxy += wgt * x * at.Score10
		}
		if den := sw*sxx - sx*sx; den > 0 {
			slope := (sw*sxy - sx*sy) / den // điểm/ngày
			p.TrendPer30Days = round2(slope * 30)
			switch {
			case p.TrendPer30Days >= 0.3:
				p.Trend = "tang"
			case p.TrendPer30Days <= -0.3:
				p.Trend = "giam"
			default:
				p.Trend = "on-dinh"
			}
		}
	}
	switch {
	case len(mine) >= 8 && effN >= 5:
		p.Confidence = "cao"
	case len(mine) >= 3:
		p.Confidence = "trung-binh"
	}
	// Xác suất đạt mục tiêu theo phân phối chuẩn quanh dự đoán.
	sigma := math.Max(sd, 0.6)
	chance := round2(100 * 0.5 * (1 + math.Erf((mean-target)/(sigma*math.Sqrt2))))
	p.ChanceTarget = &chance
	switch {
	case len(mine) < 3:
		p.Note = "Ít bài làm nên khoảng dự đoán rộng; làm thêm thi thử bấm giờ để dự đoán chắc hơn."
	case gap > 0:
		p.Note = fmt.Sprintf("Còn thiếu khoảng %.2f điểm so với mục tiêu %.1f — ưu tiên chuyên đề yếu và câu sai đến hạn.", gap, target)
	default:
		p.Note = "Đang ở mức mục tiêu; giữ nhịp thi thử để không tụt phong độ."
	}
	return p
}

func v09Predict(studentID string, attempts []Attempt, targets map[string]float64, now time.Time) v09PredictionReport {
	rep := v09PredictionReport{StudentID: studentID, GeneratedAt: now,
		Method:     "Trung bình có trọng số: bài gần đây nặng hơn (bán rã 30 ngày), thi thử/đề mẫu nặng hơn luyện tập/làm lại, bài nhiều câu nặng hơn; khoảng tin cậy ≈ dự đoán ± 1,96·độ lệch chuẩn/√số bài hiệu dụng (chặn 0,3–2,5 điểm).",
		Disclaimer: "Dự đoán tham khảo từ lịch sử làm bài trong app, không bảo đảm điểm thi thật."}
	var sum, sumLow, sumHigh float64
	n := 0
	for _, s := range []string{"toan", "van", "anh"} {
		target := targets[s]
		if target <= 0 {
			target = 8
		}
		p := v09PredictSubject(s, attempts, target, now)
		rep.Subjects = append(rep.Subjects, p)
		if p.Predicted != nil {
			sum += *p.Predicted
			sumLow += *p.Lower
			sumHigh += *p.Upper
			n++
		}
	}
	if n > 0 {
		overall := round2(sum / float64(n))
		low := round2(sumLow / float64(n))
		high := round2(sumHigh / float64(n))
		rep.Overall, rep.OverallLow, rep.OverallHigh = &overall, &low, &high
	}
	return rep
}

// ---------------------------------------------------------------------
// 4) Lộ trình 30/60/90 ngày
// ---------------------------------------------------------------------

type v09FocusTopic struct {
	Subject   string  `json:"subject"`
	TopicID   string  `json:"topic_id"`
	TopicName string  `json:"topic_name"`
	Percent   float64 `json:"percent"` // -1 chưa luyện
	Total     int     `json:"total"`
	Wrong     int     `json:"wrong_in_book"`
	Reason    string  `json:"reason"`
}

type v09Reminder struct {
	Date  string `json:"date"`
	Time  string `json:"time"` // HH:MM
	Kind  string `json:"kind"` // hoc-hang-ngay|kiem-tra-dinh-ky|thi-thu|ngay-thi
	Title string `json:"title"`
	Body  string `json:"body"`
}

type v09RoadmapDay struct {
	Date         string      `json:"date"`
	Weekday      string      `json:"weekday"`
	DayIndex     int         `json:"day_index"` // 1-based trong kế hoạch
	DaysToExam   int         `json:"days_to_exam"`
	Phase        string      `json:"phase"`
	Minutes      int         `json:"minutes"`
	Checkpoint   bool        `json:"checkpoint"`
	CheckpointOf string      `json:"checkpoint_of,omitempty"` // môn kiểm tra định kỳ
	Items        []PlanItem  `json:"items"`
	Reminder     v09Reminder `json:"reminder"`
}

type v09RoadmapWeek struct {
	Week          int      `json:"week"`
	From          string   `json:"from"`
	To            string   `json:"to"`
	Theme         string   `json:"theme"`
	Goals         []string `json:"goals"`
	Checkpoint    string   `json:"checkpoint"`
	TargetMinutes int      `json:"target_minutes"`
}

type v09RoadmapPlan struct {
	StudentID     string              `json:"student_id"`
	StudentName   string              `json:"student_name"`
	RequestedDays int                 `json:"requested_days"`
	PlanDays      int                 `json:"plan_days"`
	StartDate     string              `json:"start_date"`
	ExamDate      string              `json:"exam_date"`
	ExamAssumed   bool                `json:"exam_date_assumed"`
	DaysLeft      int                 `json:"days_left"` // đếm ngược tới ngày thi
	Phase         string              `json:"phase"`
	PhaseNote     string              `json:"phase_note"`
	DailyGoalMin  int                 `json:"daily_goal_min"`
	ReminderAt    string              `json:"reminder_at"`
	Targets       map[string]float64  `json:"targets"`
	Prediction    v09PredictionReport `json:"prediction"`
	FocusTopics   []v09FocusTopic     `json:"focus_topics"`
	WrongTotal    int                 `json:"wrong_total"`
	WrongDue      int                 `json:"wrong_due"`
	Weeks         []v09RoadmapWeek    `json:"weeks"`
	Days          []v09RoadmapDay     `json:"days"`
	Checkpoints   []v09RoadmapDay     `json:"checkpoints"`
	Reminders     []v09Reminder       `json:"reminders"`
	Note          string              `json:"note"`
	GeneratedAt   time.Time           `json:"generated_at"`
}

// v09FocusTopics xếp chuyên đề cần vá trước từ attempts + wrongbook:
// yếu (percent thấp, đủ dữ liệu) và nhiều câu sai trong sổ lên trước,
// chưa luyện xếp giữa. Hàm thuần trên dữ liệu đã snapshot.
func v09FocusTopics(topics []Topic, recs []AnswerRec, wrong []WrongEntry, limit int) []v09FocusTopic {
	stat := map[string]StatBucket{}
	for _, b := range bucketize(recs, func(r AnswerRec) (string, string) { return r.Topic, r.Topic }) {
		stat[b.Key] = b
	}
	wrongByTopic := map[string]int{}
	for _, e := range wrong {
		wrongByTopic[e.Topic]++
	}
	type scored struct {
		ft    v09FocusTopic
		score float64
	}
	var all []scored
	for _, t := range topics {
		ft := v09FocusTopic{Subject: t.Subject, TopicID: t.ID, TopicName: t.Name,
			Percent: -1, Wrong: wrongByTopic[t.ID]}
		score := 55.0 // chưa luyện: giữa
		if b, ok := stat[t.ID]; ok && b.Total > 0 {
			ft.Percent, ft.Total = b.Percent, b.Total
			score = b.Percent
			if b.Total < 5 {
				score = (score + 55) / 2
			}
		}
		score -= float64(ft.Wrong) * 3 // nhiều câu sai trong sổ: ưu tiên thêm
		switch {
		case ft.Percent >= 0 && ft.Percent < 60 && ft.Total >= 3:
			ft.Reason = fmt.Sprintf("Yếu: đạt %.0f%% (%d câu đã làm), %d câu trong sổ sai", ft.Percent, ft.Total, ft.Wrong)
		case ft.Percent < 0:
			ft.Reason = "Chưa luyện chuyên đề này"
		case ft.Wrong > 0:
			ft.Reason = fmt.Sprintf("Đạt %.0f%%, còn %d câu sai cần ôn tới khi tốt nghiệp (3 lần đúng liên tiếp)", ft.Percent, ft.Wrong)
		default:
			ft.Reason = fmt.Sprintf("Đạt %.0f%% — luyện giữ phong độ/mức khó hơn", ft.Percent)
		}
		all = append(all, scored{ft, score})
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].score < all[j].score })
	if limit <= 0 || limit > len(all) {
		limit = len(all)
	}
	out := make([]v09FocusTopic, 0, limit)
	for i := 0; i < limit; i++ {
		out = append(out, all[i].ft)
	}
	return out
}

func v09PlanPhase(dayIndex, planDays, daysToExam int) string {
	switch {
	case daysToExam == 0:
		return "Ngày thi"
	case daysToExam == 1:
		return "Ngày trước thi"
	case daysToExam >= 2 && daysToExam <= 7:
		return "Tuần cuối"
	}
	frac := 0.0
	if planDays > 0 {
		frac = float64(dayIndex) / float64(planDays)
	}
	switch {
	case planDays >= 60 && frac <= 0.4:
		return "Xây nền + vá yếu"
	case frac <= 0.45:
		return "Vá điểm yếu"
	case frac <= 0.8:
		return "Tăng tốc luyện đề"
	default:
		return "Nước rút"
	}
}

type v09RoadmapInput struct {
	Student      Student
	Topics       []Topic
	Attempts     []Attempt
	Wrong        []WrongEntry
	Days         int // 30|60|90
	ExamDate     string
	Targets      map[string]float64
	DailyGoalMin int
	ReminderAt   string
	Now          time.Time
}

// v09BuildRoadmapPlan sinh kế hoạch từng ngày/tuần. Nếu ngày thi gần hơn
// số ngày yêu cầu, kế hoạch rút còn tới ngày thi; xa hơn thì phủ đúng
// 30/60/90 ngày tới. Chưa có ngày thi: giả định thi ở cuối kế hoạch.
func v09BuildRoadmapPlan(in v09RoadmapInput) v09RoadmapPlan {
	now := in.Now
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	days := in.Days
	if days != 30 && days != 60 && days != 90 {
		days = 30
	}
	examStr := strings.TrimSpace(in.ExamDate)
	if examStr == "" {
		examStr = strings.TrimSpace(in.Student.ExamDate)
	}
	examAssumed := false
	exam, err := time.ParseInLocation("2006-01-02", examStr, now.Location())
	if err != nil {
		exam = today.AddDate(0, 0, days-1)
		examStr = exam.Format("2006-01-02")
		examAssumed = true
	}
	daysLeft := int(exam.Sub(today).Hours() / 24)
	planDays := days
	if daysLeft >= 0 && daysLeft+1 < planDays {
		planDays = daysLeft + 1
	}
	if planDays < 1 {
		planDays = 1
	}
	goal := in.DailyGoalMin
	if goal <= 0 {
		goal = in.Student.DailyGoalMin
	}
	if goal <= 0 {
		goal = 60
	}
	reminderAt := strings.TrimSpace(in.ReminderAt)
	if reminderAt == "" {
		reminderAt = strings.TrimSpace(in.Student.ReminderAt)
	}
	if reminderAt == "" {
		reminderAt = "19:30"
	}
	targets := map[string]float64{}
	for _, s := range []string{"toan", "van", "anh"} {
		if v, ok := in.Targets[s]; ok && v > 0 {
			targets[s] = v
		} else {
			targets[s] = targetFor(&in.Student, s)
		}
	}
	var recs []AnswerRec
	for _, at := range in.Attempts {
		recs = append(recs, at.Answers...)
	}
	focus := v09FocusTopics(in.Topics, recs, in.Wrong, 12)
	prediction := v09Predict(in.Student.ID, in.Attempts, targets, now)
	phase, phaseNote := phaseFor(daysLeft)
	if examAssumed {
		phaseNote = "Chưa đặt ngày thi thật: kế hoạch giả định thi ở cuối kỳ " +
			fmt.Sprintf("%d ngày. Đặt ngày thi để đếm ngược chính xác.", days)
	}
	wrongDue := 0
	for _, e := range in.Wrong {
		if e.dueOn(now) {
			wrongDue++
		}
	}
	plan := v09RoadmapPlan{
		StudentID: in.Student.ID, StudentName: in.Student.Name,
		RequestedDays: days, PlanDays: planDays,
		StartDate: today.Format("2006-01-02"), ExamDate: examStr,
		ExamAssumed: examAssumed, DaysLeft: daysLeft,
		Phase: phase, PhaseNote: phaseNote, DailyGoalMin: goal,
		ReminderAt: reminderAt, Targets: targets, Prediction: prediction,
		FocusTopics: focus, WrongTotal: len(in.Wrong), WrongDue: wrongDue,
		GeneratedAt: now,
		Note:        "Kế hoạch tính lại mỗi lần gọi từ attempts + sổ câu sai mới nhất. Lịch nhắc (reminders) để UI/Android đặt thông báo; backend không tự gửi thông báo.",
	}
	subjects := []string{"toan", "van", "anh"}
	topicIdx := 0
	for d := 0; d < planDays; d++ {
		date := today.AddDate(0, 0, d)
		toExam := daysLeft - d
		if examAssumed {
			toExam = planDays - 1 - d
		}
		day := v09RoadmapDay{
			Date: date.Format("2006-01-02"), Weekday: weekdayVN[int(date.Weekday())],
			DayIndex: d + 1, DaysToExam: toExam,
			Phase: v09PlanPhase(d+1, planDays, toExam),
		}
		// Kiểm tra định kỳ: mỗi 7 ngày (ngày 7, 14, …) xoay môn, và
		// một buổi tổng kiểm tra 3 môn ở tuần cuối (cách thi 3 ngày).
		isCheckpoint := (d+1)%7 == 0 && toExam > 1
		checkpointSubject := subjects[((d+1)/7-1+3)%3]
		if toExam == 3 && planDays >= 14 {
			isCheckpoint = true
			checkpointSubject = "tat-ca"
		}
		switch {
		case toExam == 0:
			day.Items = append(day.Items, PlanItem{Kind: "rest", Minutes: 15,
				Title: "Ngày thi: xem lại công thức/mẹo, chuẩn bị giấy tờ, ngủ sớm"})
		case toExam == 1:
			day.Items = append(day.Items,
				PlanItem{Kind: "flashcard", Title: "Ôn nhẹ flashcard chưa thuộc", Count: 20, Minutes: 15},
				PlanItem{Kind: "review-due", Title: "Xem lại sổ câu sai + lỗi hay mắc", Minutes: 20})
		default:
			// Câu sai: chia đều sổ sai theo ngày + ưu tiên đến hạn hôm nay.
			if len(in.Wrong) > 0 {
				n := wrongDue
				if d > 0 || n == 0 {
					n = maxInt(3, (len(in.Wrong)+planDays-1)/planDays)
				}
				if n > 20 {
					n = 20
				}
				day.Items = append(day.Items, PlanItem{Kind: "review-due", Count: n,
					Title:   fmt.Sprintf("Ôn %d câu sai (đúng 3 lần liên tiếp thì tốt nghiệp)", n),
					Minutes: minInt(30, 5+n*2),
					Reason:  fmt.Sprintf("Sổ sai còn %d câu, %d câu đến hạn hôm nay", len(in.Wrong), wrongDue)})
			}
			day.Items = append(day.Items, PlanItem{Kind: "flashcard", Count: 15, Minutes: 10,
				Title: "Flashcard: công thức Toán + từ vựng Anh + dẫn chứng Văn"})
			nTopics := 2
			if goal < 45 {
				nTopics = 1
			}
			for k := 0; k < nTopics && len(focus) > 0; k++ {
				ft := focus[topicIdx%len(focus)]
				topicIdx++
				kind := "weak-topic"
				if ft.Percent < 0 {
					kind = "new-topic"
				}
				day.Items = append(day.Items, PlanItem{Kind: kind, Subject: ft.Subject,
					TopicID: ft.TopicID, TopicName: ft.TopicName, Count: 10,
					Title:   subjectNames[ft.Subject] + " — " + ft.TopicName + ": lý thuyết + luyện 10 câu",
					Minutes: maxInt(15, goal/3), Reason: ft.Reason})
			}
			if isCheckpoint {
				day.Checkpoint = true
				day.CheckpointOf = checkpointSubject
				if checkpointSubject == "tat-ca" {
					day.Items = append(day.Items, PlanItem{Kind: "exam", Subject: "tat-ca", Minutes: 90,
						Title:  "Tổng kiểm tra định kỳ 3 môn (Toán + Văn + Anh) bấm giờ + xem lại câu sai",
						Reason: "Chốt phong độ trước tuần cuối, đối chiếu dự đoán điểm"})
				} else {
					day.Items = append(day.Items, PlanItem{Kind: "exam", Subject: checkpointSubject,
						Minutes: specFor(checkpointSubject).Minutes,
						Title:   "Kiểm tra định kỳ: thi thử " + subjectNames[checkpointSubject] + " theo cấu trúc tỉnh bấm giờ + xem lại câu sai",
						Reason:  fmt.Sprintf("Đo tiến độ so với mục tiêu %.1f, cập nhật dự đoán điểm", targets[checkpointSubject])})
				}
			} else if d%2 == 0 {
				weakSubj := subjects[0]
				worstGap := -1e9
				for _, p := range prediction.Subjects {
					gap := 0.0
					if p.GapToTarget != nil {
						gap = *p.GapToTarget
					}
					if gap > worstGap {
						worstGap, weakSubj = gap, p.Subject
					}
				}
				day.Items = append(day.Items, PlanItem{Kind: "mixed", Subject: weakSubj, Minutes: 15,
					Title:  "Test nhanh 15 phút môn " + subjectNames[weakSubj] + " (xa mục tiêu nhất)",
					Reason: "Giữ nhịp làm bài bấm giờ"})
			}
		}
		for _, it := range day.Items {
			day.Minutes += it.Minutes
		}
		remKind, remTitle := "hoc-hang-ngay", "Đến giờ học theo lộ trình"
		if day.Checkpoint {
			remKind, remTitle = "kiem-tra-dinh-ky", "Hôm nay có kiểm tra định kỳ"
		}
		if toExam == 0 {
			remKind, remTitle = "ngay-thi", "Ngày thi — chúc bạn làm bài tốt"
		}
		day.Reminder = v09Reminder{Date: day.Date, Time: reminderAt, Kind: remKind,
			Title: remTitle,
			Body: fmt.Sprintf("%s · còn %d ngày tới kỳ thi · mục tiêu hôm nay khoảng %d phút (%s)",
				day.Phase, maxInt(0, toExam), day.Minutes, day.Date)}
		plan.Days = append(plan.Days, day)
		plan.Reminders = append(plan.Reminders, day.Reminder)
		if day.Checkpoint {
			plan.Checkpoints = append(plan.Checkpoints, day)
		}
	}
	if plan.Checkpoints == nil {
		plan.Checkpoints = []v09RoadmapDay{}
	}
	// Tóm tắt từng tuần.
	for w := 0; w*7 < planDays; w++ {
		from := today.AddDate(0, 0, w*7)
		toIdx := minInt(planDays, (w+1)*7) - 1
		to := today.AddDate(0, 0, toIdx)
		week := v09RoadmapWeek{Week: w + 1, From: from.Format("2006-01-02"),
			To: to.Format("2006-01-02"), Theme: plan.Days[w*7].Phase}
		weekGoals := []string{}
		if len(focus) > 0 {
			a := focus[(w*2)%len(focus)]
			b := focus[(w*2+1)%len(focus)]
			weekGoals = append(weekGoals,
				"Vá chuyên đề: "+subjectNames[a.Subject]+" — "+a.TopicName,
				"Vá chuyên đề: "+subjectNames[b.Subject]+" — "+b.TopicName)
		}
		weekGoals = append(weekGoals, "Ôn câu sai mỗi ngày tới khi tốt nghiệp (3 lần đúng liên tiếp)")
		week.Goals = weekGoals
		week.Checkpoint = "Chưa tới kỳ kiểm tra trong tuần này"
		for d := w * 7; d <= toIdx; d++ {
			week.TargetMinutes += plan.Days[d].Minutes
			if plan.Days[d].Checkpoint {
				name := subjectNames[plan.Days[d].CheckpointOf]
				if plan.Days[d].CheckpointOf == "tat-ca" {
					name = "3 môn"
				}
				week.Checkpoint = fmt.Sprintf("%s: kiểm tra định kỳ %s bấm giờ", plan.Days[d].Date, name)
			}
		}
		plan.Weeks = append(plan.Weeks, week)
	}
	return plan
}

// ---------------------------------------------------------------------
// 5) Ngân hàng câu sai nâng cao (streak + tốt nghiệp sau 3 lần đúng)
// ---------------------------------------------------------------------

const v09GraduateStreak = 3

type v09WrongItem struct {
	Question     publicQuestion `json:"question"`
	Subject      string         `json:"subject"`
	Topic        string         `json:"topic"`
	TopicName    string         `json:"topic_name"`
	Level        string         `json:"level"`
	Type         string         `json:"type"`
	TypeName     string         `json:"type_name"`
	WrongCount   int            `json:"wrong_count"`
	Streak       int            `json:"streak"`
	StreakNeeded int            `json:"streak_needed"`
	TotalReviews int            `json:"total_reviews"`
	Due          bool           `json:"due"`
	OverdueDays  int            `json:"overdue_days"`
	NextDueAt    *time.Time     `json:"next_due_at,omitempty"`
	LastWrong    time.Time      `json:"last_wrong"`
	Priority     float64        `json:"priority_score"`
	Note         string         `json:"note,omitempty"`
}

type v09WrongGroup struct {
	Key        string  `json:"key"`
	Name       string  `json:"name"`
	Subject    string  `json:"subject,omitempty"`
	Count      int     `json:"count"`
	Due        int     `json:"due"`
	WrongTotal int     `json:"wrong_total"`
	AvgStreak  float64 `json:"avg_streak"`
}

// v09ApplyWrongReview cập nhật streak thuần: đúng +1 (đủ 3 liên tiếp
// thì tốt nghiệp), sai reset 0. Hẹn ôn tiếp: sai/ngày mai, đúng lần 1
// +1 ngày, lần 2 +3 ngày. Trả state mới.
func v09ApplyWrongReview(st v09WrongState, q Question, correct bool, now time.Time) v09WrongState {
	if st.FirstSeenAt.IsZero() {
		st.FirstSeenAt = now
	}
	st.QuestionID = q.ID
	st.Subject, st.Topic, st.Level, st.Type = q.Subject, q.Topic, q.Level, q.Type
	st.TotalReviews++
	st.LastReviewedAt = now
	if correct {
		st.CorrectReviews++
		st.Streak++
		if st.Streak >= v09GraduateStreak {
			st.Graduated = true
			st.GraduatedAt = now
			st.NextDueAt = time.Time{}
		} else if st.Streak == 1 {
			st.NextDueAt = now.AddDate(0, 0, 1)
		} else {
			st.NextDueAt = now.AddDate(0, 0, 3)
		}
	} else {
		st.WrongReviews++
		st.Streak = 0
		st.Graduated = false
		st.GraduatedAt = time.Time{}
		st.NextDueAt = now.AddDate(0, 0, 1)
	}
	return st
}

// v09WrongQueue dựng hàng đợi ưu tiên từ sổ sai + streak đã lưu.
// Ưu tiên: đến hạn/quá hạn trước, sai nhiều, streak thấp, sai lâu chưa ôn.
func (a *App) v09WrongQueue(entries []WrongEntry, states map[string]v09WrongState,
	questions map[string]Question, now time.Time, limit int) ([]v09WrongItem, map[string][]v09WrongGroup, int) {
	byID := map[string]WrongEntry{}
	for _, e := range entries {
		byID[e.QuestionID] = e
	}
	ids := map[string]bool{}
	for id := range byID {
		ids[id] = true
	}
	for id, st := range states {
		if !st.Graduated {
			ids[id] = true
		}
	}
	graduated := 0
	for _, st := range states {
		if st.Graduated {
			graduated++
		}
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	var items []v09WrongItem
	for id := range ids {
		st := states[id]
		if st.Graduated {
			continue
		}
		q, ok := questions[id]
		if !ok {
			continue // câu đã bị xóa khỏi ngân hàng/gói đề
		}
		e := byID[id] // có thể zero nếu chỉ có state v0.9
		dueAt := st.NextDueAt
		if dueAt.IsZero() {
			dueAt = e.NextReview
		}
		due := dueAt.IsZero() || !time.Date(dueAt.Year(), dueAt.Month(), dueAt.Day(), 0, 0, 0, 0, now.Location()).After(today)
		overdue := 0
		if due && !dueAt.IsZero() {
			overdue = int(today.Sub(time.Date(dueAt.Year(), dueAt.Month(), dueAt.Day(), 0, 0, 0, 0, now.Location())).Hours() / 24)
		}
		topicName := q.Topic
		if t, ok := a.topicByID(q.Topic); ok {
			topicName = t.Name
		}
		priority := float64(e.WrongCount)*10 - float64(st.Streak)*5
		if due {
			priority += 100 + float64(minInt(overdue, 30))*2
		}
		item := v09WrongItem{
			Question: a.publicQ(ExamQuestion{q, 0}), Subject: q.Subject,
			Topic: q.Topic, TopicName: topicName, Level: q.Level,
			Type: q.Type, TypeName: typeNames[q.Type],
			WrongCount: e.WrongCount, Streak: st.Streak,
			StreakNeeded: maxInt(0, v09GraduateStreak-st.Streak),
			TotalReviews: st.TotalReviews, Due: due, OverdueDays: overdue,
			LastWrong: e.LastWrong, Priority: round2(priority), Note: e.Note,
		}
		if !dueAt.IsZero() {
			d := dueAt
			item.NextDueAt = &d
		}
		items = append(items, item)
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Priority != items[j].Priority {
			return items[i].Priority > items[j].Priority
		}
		if items[i].WrongCount != items[j].WrongCount {
			return items[i].WrongCount > items[j].WrongCount
		}
		return items[i].Question.ID < items[j].Question.ID
	})
	groups := map[string][]v09WrongGroup{
		"by_topic": v09GroupWrong(items, func(it v09WrongItem) (string, string, string) {
			return it.Topic, subjectNames[it.Subject] + " — " + it.TopicName, it.Subject
		}),
		"by_type": v09GroupWrong(items, func(it v09WrongItem) (string, string, string) { return it.Type, it.TypeName, "" }),
		"by_subject": v09GroupWrong(items, func(it v09WrongItem) (string, string, string) {
			return it.Subject, subjectNames[it.Subject], it.Subject
		}),
		"by_level": v09GroupWrong(items, func(it v09WrongItem) (string, string, string) { return it.Level, levelNames[it.Level], "" }),
	}
	if limit > 0 && len(items) > limit {
		items = items[:limit]
	}
	if items == nil {
		items = []v09WrongItem{}
	}
	return items, groups, graduated
}

func v09GroupWrong(items []v09WrongItem, keyOf func(v09WrongItem) (string, string, string)) []v09WrongGroup {
	m := map[string]*v09WrongGroup{}
	streakSum := map[string]int{}
	for _, it := range items {
		k, name, subj := keyOf(it)
		g, ok := m[k]
		if !ok {
			g = &v09WrongGroup{Key: k, Name: name, Subject: subj}
			m[k] = g
		}
		g.Count++
		g.WrongTotal += it.WrongCount
		streakSum[k] += it.Streak
		if it.Due {
			g.Due++
		}
	}
	out := []v09WrongGroup{}
	for k, g := range m {
		if g.Count > 0 {
			g.AvgStreak = round2(float64(streakSum[k]) / float64(g.Count))
		}
		out = append(out, *g)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Due != out[j].Due {
			return out[i].Due > out[j].Due
		}
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Key < out[j].Key
	})
	return out
}

// ---------------------------------------------------------------------
// 10) Gói bản quyền học sinh / giáo viên / trung tâm + quyền tính năng
// ---------------------------------------------------------------------

const v09PriceNote = "Giá GỢI Ý, chờ chốt giá bán chính thức trước khi bán."

type v09Tier struct {
	ID           string   `json:"id"` // student|teacher|center
	Name         string   `json:"name"`
	Audience     string   `json:"audience"`
	PriceVND     int64    `json:"price_vnd"`
	PriceNote    string   `json:"price_note"`
	Months       int      `json:"months"`
	MaxStudents  int      `json:"max_students"` // -1 = không giới hạn
	MaxClasses   int      `json:"max_classes"`  // -1 = không giới hạn
	MaxTeachers  int      `json:"max_teachers"`
	Features     []string `json:"features"`
	MonthlyPacks bool     `json:"monthly_question_packs"`
	Description  string   `json:"description"`
}

var v09Tiers = []v09Tier{
	{ID: "student", Name: "Học sinh", Audience: "Một học sinh ôn thi vào lớp 10",
		PriceVND: 199000, PriceNote: v09PriceNote, Months: 12,
		MaxStudents: 1, MaxClasses: 0, MaxTeachers: 0, MonthlyPacks: true,
		Features: []string{"xem-kien-thuc", "luyen-co-ban", "de-tinh", "du-doan-diem",
			"lo-trinh-30-60-90", "cau-sai-nang-cao", "goi-de-hang-thang", "flashcard", "ai-giai-thich"},
		Description: "Đầy đủ tính năng học cá nhân: đề theo tỉnh, dự đoán điểm, lộ trình 30/60/90, câu sai nâng cao, gói đề hằng tháng."},
	{ID: "teacher", Name: "Giáo viên", Audience: "Giáo viên/lớp luyện thi nhỏ",
		PriceVND: 599000, PriceNote: v09PriceNote, Months: 12,
		MaxStudents: 60, MaxClasses: 5, MaxTeachers: 1, MonthlyPacks: true,
		Features: []string{"xem-kien-thuc", "luyen-co-ban", "de-tinh", "du-doan-diem",
			"lo-trinh-30-60-90", "cau-sai-nang-cao", "goi-de-hang-thang", "flashcard", "ai-giai-thich",
			"lop-hoc", "giao-bai", "bao-cao-phu-huynh", "phong-thi", "ai-cham-van"},
		Description: "Mọi tính năng Học sinh + tối đa 5 lớp/60 học sinh, giao bài, phòng thi, báo cáo phụ huynh, AI chấm văn."},
	{ID: "center", Name: "Trung tâm", Audience: "Trung tâm luyện thi nhiều lớp/giáo viên",
		PriceVND: 1990000, PriceNote: v09PriceNote, Months: 12,
		MaxStudents: 500, MaxClasses: 30, MaxTeachers: 10, MonthlyPacks: true,
		Features: []string{"xem-kien-thuc", "luyen-co-ban", "de-tinh", "du-doan-diem",
			"lo-trinh-30-60-90", "cau-sai-nang-cao", "goi-de-hang-thang", "flashcard", "ai-giai-thich",
			"lop-hoc", "giao-bai", "bao-cao-phu-huynh", "phong-thi", "ai-cham-van",
			"quan-ly-trung-tam", "nhieu-giao-vien", "bao-cao-tong-hop"},
		Description: "Mọi tính năng Giáo viên + tối đa 30 lớp/500 học sinh/10 giáo viên, quản lý trung tâm và báo cáo tổng hợp."},
}

// v09FeatureMinTier: hạng tối thiểu của từng tính năng
// (0 cơ bản khi hết hạn, 1 học sinh, 2 giáo viên, 3 trung tâm).
var v09FeatureMinTier = map[string]int{
	"xem-kien-thuc": 0, "luyen-co-ban": 0,
	"de-tinh": 1, "du-doan-diem": 1, "lo-trinh-30-60-90": 1,
	"cau-sai-nang-cao": 1, "goi-de-hang-thang": 1, "flashcard": 1, "ai-giai-thich": 1,
	"lop-hoc": 2, "giao-bai": 2, "bao-cao-phu-huynh": 2, "phong-thi": 2, "ai-cham-van": 2,
	"quan-ly-trung-tam": 3, "nhieu-giao-vien": 3, "bao-cao-tong-hop": 3,
}

func v09TierRank(id string) int {
	switch id {
	case "student":
		return 1
	case "teacher", "trial":
		return 2
	case "center":
		return 3
	}
	return 0
}

func v09TierByID(id string) (v09Tier, bool) {
	for _, t := range v09Tiers {
		if t.ID == id {
			return t, true
		}
	}
	return v09Tier{}, false
}

// v09CurrentTier suy gói hiện tại từ LicenseStatus, không đổi license.go:
// dùng thử = đầy đủ như Giáo viên; key theo thời hạn cũ (3m/6m/1y/
// lifetime) coi là gói Học sinh; key tương lai teacher-*/center-* (hoặc
// giao-vien-*/trung-tam-*) mở đúng gói. Hết hạn khóa quản lý = cơ bản.
func v09CurrentTier(st LicenseStatus) (tierID, note string) {
	if !st.CanManage {
		return "basic", "Bản quyền hết hạn/qua ân hạn hoặc key không dùng được: chỉ xem kiến thức và luyện cơ bản, tính năng nâng cao tạm khóa."
	}
	plan := strings.ToLower(st.Plan)
	switch {
	case plan == "trial" || st.State == stateTrial:
		return "trial", "Đang dùng thử 30 ngày đầy đủ tính năng (như gói Giáo viên); hết thử cần kích hoạt key theo gói."
	case strings.HasPrefix(plan, "teacher") || strings.HasPrefix(plan, "giao-vien"):
		return "teacher", "Key gói Giáo viên đang hoạt động."
	case strings.HasPrefix(plan, "center") || strings.HasPrefix(plan, "trung-tam"):
		return "center", "Key gói Trung tâm đang hoạt động."
	default:
		return "student", "Key theo thời hạn hiện tại được tính là gói Học sinh; bán gói Giáo viên/Trung tâm cần tạo key plan teacher-*/center-*."
	}
}

type v09Entitlement struct {
	Allowed       bool          `json:"allowed"`
	Feature       string        `json:"feature,omitempty"`
	FeatureKnown  bool          `json:"feature_known"`
	CurrentTier   string        `json:"current_tier"`
	TierNote      string        `json:"tier_note"`
	License       LicenseStatus `json:"license"`
	StudentCount  int           `json:"student_count"`
	ClassCount    int           `json:"class_count"`
	MaxStudents   int           `json:"max_students"`
	MaxClasses    int           `json:"max_classes"`
	WithinLimits  bool          `json:"within_limits"`
	UpgradeTo     string        `json:"upgrade_to,omitempty"`
	Reason        string        `json:"reason"`
	DevKeyWarning string        `json:"dev_key_warning,omitempty"`
	PriceNote     string        `json:"price_note"`
}

func v09CheckEntitlement(st LicenseStatus, feature string, studentCount, classCount int) v09Entitlement {
	tierID, note := v09CurrentTier(st)
	ent := v09Entitlement{Feature: feature, CurrentTier: tierID, TierNote: note,
		License: st, StudentCount: studentCount, ClassCount: classCount,
		PriceNote: v09PriceNote, WithinLimits: true}
	if keyLabel() == "DEV" {
		ent.DevKeyWarning = "Đang dùng khóa DEV: trước khi bán PHẢI tạo khóa chính thức (PRODUCTION) bằng mật khẩu thật và build lại; key DEV sẽ hết hiệu lực."
	}
	// Giới hạn số học sinh/lớp theo gói (trial như giáo viên, basic = học cơ bản 1 hồ sơ).
	limitTier := tierID
	if limitTier == "trial" {
		limitTier = "teacher"
	}
	if t, ok := v09TierByID(limitTier); ok {
		ent.MaxStudents, ent.MaxClasses = t.MaxStudents, t.MaxClasses
	} else {
		ent.MaxStudents, ent.MaxClasses = 1, 0
	}
	if ent.MaxStudents >= 0 && studentCount > ent.MaxStudents {
		ent.WithinLimits = false
	}
	if ent.MaxClasses >= 0 && classCount > ent.MaxClasses {
		ent.WithinLimits = false
	}
	rank := v09TierRank(tierID)
	need, known := v09FeatureMinTier[feature]
	ent.FeatureKnown = known || feature == ""
	if feature != "" && !known {
		ent.Allowed = false
		ent.Reason = "Tính năng không có trong danh mục gói v0.9: " + feature
		return ent
	}
	featureOK := feature == "" || rank >= need
	ent.Allowed = featureOK && ent.WithinLimits
	switch {
	case !featureOK:
		for _, t := range v09Tiers {
			if v09TierRank(t.ID) >= need {
				ent.UpgradeTo = t.ID
				break
			}
		}
		name := ent.UpgradeTo
		if t, ok := v09TierByID(ent.UpgradeTo); ok {
			name = t.Name
		}
		ent.Reason = fmt.Sprintf("Tính năng %s cần gói %s trở lên; gói hiện tại là %s.", feature, name, tierID)
	case !ent.WithinLimits:
		for _, t := range v09Tiers {
			if (t.MaxStudents < 0 || studentCount <= t.MaxStudents) &&
				(t.MaxClasses < 0 || classCount <= t.MaxClasses) && v09TierRank(t.ID) > rank {
				ent.UpgradeTo = t.ID
				break
			}
		}
		ent.Reason = fmt.Sprintf("Vượt giới hạn gói %s: %d học sinh (tối đa %d), %d lớp (tối đa %d).",
			tierID, studentCount, ent.MaxStudents, classCount, ent.MaxClasses)
	default:
		ent.Reason = "Được dùng tính năng này theo gói/bản quyền hiện tại."
	}
	return ent
}

// ---------------------------------------------------------------------
// 10b) Gói đề cập nhật hằng tháng: manifest + checksum SHA256 + import
// ---------------------------------------------------------------------

// v09PackInput là manifest gói đề JSON để kiểm tra/import. Checksum là
// SHA256 hex của JSON chuẩn của mảng questions (json.Marshal theo đúng
// thứ tự câu, field theo schema Question của app).
type v09PackInput struct {
	PackID         string     `json:"pack_id"`
	Name           string     `json:"name"`
	Version        string     `json:"version"`
	Month          string     `json:"month"`
	ReleasedAt     string     `json:"released_at,omitempty"`
	Description    string     `json:"description,omitempty"`
	ChecksumSHA256 string     `json:"checksum_sha256"`
	Questions      []Question `json:"questions"`
}

func v09PackChecksum(qs []Question) string {
	if qs == nil {
		qs = []Question{}
	}
	raw, _ := json.Marshal(qs)
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

var v09SlugRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{1,63}$`)

// v09ValidatePack kiểm tra schema + checksum + trùng id (trong gói và với
// ngân hàng/gói đã nhập qua existingIDs). Trả mọi lỗi + cảnh báo.
func v09ValidatePack(in v09PackInput, existingIDs map[string]bool) (errs, warns []string, computed string) {
	computed = v09PackChecksum(in.Questions)
	if !v09SlugRe.MatchString(strings.TrimSpace(in.PackID)) {
		errs = append(errs, "pack_id cần dạng slug chữ thường/số/gạch nối, 2-64 ký tự (vd goi-de-2026-07)")
	}
	if strings.TrimSpace(in.Name) == "" {
		errs = append(errs, "name (tên gói đề) không được trống")
	}
	if strings.TrimSpace(in.Version) == "" {
		errs = append(errs, "version không được trống (vd 2026.07.1)")
	}
	if _, err := time.Parse("2006-01", strings.TrimSpace(in.Month)); err != nil {
		errs = append(errs, "month cần dạng YYYY-MM (gói cập nhật hằng tháng)")
	}
	if len(in.Questions) == 0 {
		errs = append(errs, "questions trống: gói đề cần ít nhất 1 câu")
	}
	if len(in.Questions) > 2000 {
		errs = append(errs, fmt.Sprintf("questions có %d câu, tối đa 2000 câu/gói", len(in.Questions)))
	}
	chk := strings.ToLower(strings.TrimSpace(in.ChecksumSHA256))
	if chk == "" {
		errs = append(errs, "thiếu checksum_sha256 của mảng questions")
	} else if chk != computed {
		errs = append(errs, "checksum_sha256 không khớp nội dung questions (file có thể bị sửa/hỏng khi truyền)")
	}
	seen := map[string]bool{}
	noExplain := 0
	for i, q := range in.Questions {
		where := fmt.Sprintf("questions[%d] (%s)", i, q.ID)
		if strings.TrimSpace(q.ID) == "" {
			errs = append(errs, fmt.Sprintf("questions[%d]: thiếu id", i))
			continue
		}
		if seen[q.ID] {
			errs = append(errs, where+": trùng id trong gói")
		}
		seen[q.ID] = true
		if existingIDs[q.ID] {
			errs = append(errs, where+": id đã có trong ngân hàng/gói đã nhập")
		}
		if subjectNames[q.Subject] == "" {
			errs = append(errs, where+": subject cần toan|van|anh")
		}
		if strings.TrimSpace(q.Topic) == "" {
			errs = append(errs, where+": thiếu topic (chuyên đề)")
		}
		if levelNames[q.Level] == "" {
			errs = append(errs, where+": level cần nhan-biet|thong-hieu|van-dung|van-dung-cao")
		}
		if typeNames[q.Type] == "" {
			errs = append(errs, where+": type không thuộc các dạng câu của app")
		}
		if strings.TrimSpace(q.Question) == "" {
			errs = append(errs, where+": thiếu nội dung câu hỏi")
		}
		if strings.TrimSpace(q.Answer) == "" {
			errs = append(errs, where+": thiếu answer")
		}
		switch q.Type {
		case "trac-nghiem", "doc-hieu", "phat-am", "trong-am":
			if len(q.Options) < 2 {
				errs = append(errs, where+": dạng này cần ít nhất 2 options")
			}
		}
		if strings.TrimSpace(q.Explanation) == "" {
			noExplain++
		}
		if len(errs) > 50 {
			errs = append(errs, "… còn lỗi khác, hãy sửa các lỗi trên rồi kiểm tra lại")
			break
		}
	}
	if noExplain > 0 {
		warns = append(warns, fmt.Sprintf("%d câu chưa có explanation (giải thích sau khi nộp bài)", noExplain))
	}
	return errs, warns, computed
}

func v09PackSubjectCounts(qs []Question) map[string]int {
	out := map[string]int{"toan": 0, "van": 0, "anh": 0}
	for _, q := range qs {
		out[q.Subject]++
	}
	return out
}

// v09PackMeta: metadata gói đã nhập, không kèm câu hỏi/đáp án.
func v09PackMeta(p v09QuestionPack) map[string]any {
	return map[string]any{
		"pack_id": p.PackID, "name": p.Name, "version": p.Version,
		"month": p.Month, "released_at": p.ReleasedAt, "description": p.Description,
		"checksum_sha256": p.ChecksumSHA256, "imported_at": p.ImportedAt,
		"question_count": len(p.Questions), "subject_counts": p.SubjectCounts,
		"usable": true,
	}
}

// ---------------------------------------------------------------------
// Handlers + đăng ký routes
// ---------------------------------------------------------------------

// v09PoolSnapshot: ngân hàng gốc + cá nhân + gói đề đã nhập, khử trùng id.
func (a *App) v09PoolSnapshot() []Question {
	imported := a.v09ImportedQuestions()
	a.mu.Lock()
	pool := a.allQuestions()
	a.mu.Unlock()
	seen := map[string]bool{}
	out := make([]Question, 0, len(pool)+len(imported))
	for _, q := range append(pool, imported...) {
		if seen[q.ID] {
			continue
		}
		seen[q.ID] = true
		out = append(out, q)
	}
	return out
}

func (a *App) v09ProvincesList(w http.ResponseWriter, r *http.Request) {
	if !v09MethodOK(w, r, http.MethodGet) {
		return
	}
	writeJSON(w, map[string]any{
		"provinces": v09Provinces, "official": false,
		"disclaimer": v09ProvinceDisclaimer,
		"note":       "Chọn province_id + subject + seed ở POST /api/v09/province-exam; cùng seed cho cùng một đề.",
	})
}

func (a *App) v09ProvinceExam(w http.ResponseWriter, r *http.Request) {
	if !v09MethodOK(w, r, http.MethodPost) {
		return
	}
	var in struct {
		ProvinceID string `json:"province_id"`
		Structure  string `json:"structure"` // alias tương thích sessionStart cũ
		Subject    string `json:"subject"`
		Seed       *int64 `json:"seed"`
		StudentID  string `json:"student_id"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, "Dữ liệu tạo đề không đọc được")
		return
	}
	if subjectNames[in.Subject] == "" {
		writeErr(w, 400, "Chọn môn: toan (Toán), van (Ngữ văn) hoặc anh (Tiếng Anh)")
		return
	}
	provID := in.ProvinceID
	if provID == "" {
		provID = in.Structure
	}
	prov, ok := v09ProvinceByID(provID)
	if !ok {
		writeErr(w, 400, "Không có cấu trúc tỉnh/thành này; xem danh sách ở GET /api/v09/provinces")
		return
	}
	spec := prov.Subjects[in.Subject]
	seed := time.Now().UnixNano()
	if in.Seed != nil {
		seed = *in.Seed
	}
	rng := rand.New(rand.NewSource(seed))
	eqs, err := v09BuildProvinceExam(a.v09PoolSnapshot(), in.Subject, spec, rng)
	if err != nil {
		writeErr(w, 422, err.Error())
		return
	}
	qs := make([]publicQuestion, 0, len(eqs))
	for _, eq := range eqs {
		qs = append(qs, a.publicQ(eq)) // không chứa answer/explanation
	}
	writeJSON(w, map[string]any{
		"kind": "de-tinh", "province_id": prov.ID, "province_name": prov.Name,
		"official": false, "disclaimer": v09ProvinceDisclaimer,
		"subject": in.Subject, "subject_name": subjectNames[in.Subject],
		"student_id": in.StudentID, "seed": seed,
		"title":   "Thi thử " + subjectNames[in.Subject] + " — " + prov.Name + " (mô phỏng tham khảo)",
		"minutes": spec.Minutes, "spec": spec,
		"breakdown": v09ExamBreakdown(eqs), "questions": qs,
		"started_at":  time.Now(),
		"submit_note": "Nộp bài qua POST /api/session/submit như thi thử cũ (kind=de-tinh) để chấm và cập nhật sổ câu sai/dự đoán điểm.",
	})
}

func (a *App) v09ScorePrediction(w http.ResponseWriter, r *http.Request) {
	if !v09MethodOK(w, r, http.MethodGet) {
		return
	}
	studentID := r.URL.Query().Get("student_id")
	a.mu.Lock()
	st := a.studentByID(studentID)
	if st == nil {
		a.mu.Unlock()
		writeErr(w, 404, "Chưa chọn hồ sơ học sinh")
		return
	}
	student := *st
	attempts := a.studentAttempts(studentID)
	a.mu.Unlock()
	targets := map[string]float64{}
	for _, s := range []string{"toan", "van", "anh"} {
		targets[s] = targetFor(&student, s)
	}
	writeJSON(w, v09Predict(studentID, attempts, targets, time.Now()))
}

func (a *App) v09Roadmap(w http.ResponseWriter, r *http.Request) {
	if !v09MethodOK(w, r, http.MethodGet, http.MethodPost) {
		return
	}
	var in struct {
		StudentID    string             `json:"student_id"`
		Days         int                `json:"days"` // 30|60|90
		ExamDate     string             `json:"exam_date"`
		TargetScores map[string]float64 `json:"target_scores"`
		DailyGoalMin int                `json:"daily_goal_min"`
		ReminderAt   string             `json:"reminder_at"`
	}
	if r.Method == http.MethodPost {
		if err := readJSON(r, &in); err != nil {
			writeErr(w, 400, "Dữ liệu lộ trình không đọc được")
			return
		}
	} else {
		in.StudentID = r.URL.Query().Get("student_id")
		fmt.Sscan(r.URL.Query().Get("days"), &in.Days)
		in.ExamDate = r.URL.Query().Get("exam_date")
	}
	if in.Days != 0 && in.Days != 30 && in.Days != 60 && in.Days != 90 {
		writeErr(w, 400, "Lộ trình chỉ hỗ trợ 30, 60 hoặc 90 ngày")
		return
	}
	if in.ExamDate != "" {
		if _, err := time.Parse("2006-01-02", in.ExamDate); err != nil {
			writeErr(w, 400, "Ngày thi cần dạng YYYY-MM-DD")
			return
		}
	}
	for s, v := range in.TargetScores {
		if subjectNames[s] == "" || v < 0 || v > 10 {
			writeErr(w, 400, "Mục tiêu điểm từng môn cần môn toan|van|anh và điểm 0–10")
			return
		}
	}
	a.mu.Lock()
	st := a.studentByID(in.StudentID)
	if st == nil {
		a.mu.Unlock()
		writeErr(w, 404, "Chưa chọn hồ sơ học sinh")
		return
	}
	student := *st
	attempts := a.studentAttempts(in.StudentID)
	wrong := append([]WrongEntry(nil), a.store.WrongBook[in.StudentID]...)
	topics := append([]Topic(nil), a.topics...)
	a.mu.Unlock()
	days := in.Days
	if days == 0 {
		// Mặc định theo đếm ngược: chọn kỳ ngắn nhất còn phủ được.
		days = 30
		if exam, err := time.ParseInLocation("2006-01-02", student.ExamDate, time.Now().Location()); err == nil {
			left := int(time.Until(exam).Hours() / 24)
			switch {
			case left > 60:
				days = 90
			case left > 30:
				days = 60
			}
		}
	}
	writeJSON(w, v09BuildRoadmapPlan(v09RoadmapInput{
		Student: student, Topics: topics, Attempts: attempts, Wrong: wrong,
		Days: days, ExamDate: in.ExamDate, Targets: in.TargetScores,
		DailyGoalMin: in.DailyGoalMin, ReminderAt: in.ReminderAt, Now: time.Now(),
	}))
}

func (a *App) v09WrongAdvanced(w http.ResponseWriter, r *http.Request) {
	if !v09MethodOK(w, r, http.MethodGet) {
		return
	}
	studentID := r.URL.Query().Get("student_id")
	limit := 0
	fmt.Sscan(r.URL.Query().Get("limit"), &limit)
	a.mu.Lock()
	if a.studentByID(studentID) == nil {
		a.mu.Unlock()
		writeErr(w, 404, "Chưa chọn hồ sơ học sinh")
		return
	}
	entries := append([]WrongEntry(nil), a.store.WrongBook[studentID]...)
	a.mu.Unlock()
	questions := map[string]Question{}
	for _, q := range a.v09PoolSnapshot() {
		questions[q.ID] = q
	}
	v09CoreMu.Lock()
	state := v09LoadStateLocked(a.dataDir)
	v09CoreMu.Unlock()
	items, groups, graduated := a.v09WrongQueue(entries, state.Wrong[studentID], questions, time.Now(), limit)
	due := 0
	for _, it := range items {
		if it.Due {
			due++
		}
	}
	writeJSON(w, map[string]any{
		"student_id": studentID, "queue": items, "groups": groups,
		"total_in_queue": len(items), "due_now": due, "graduated_total": graduated,
		"graduate_streak": v09GraduateStreak,
		"note":            "Hàng đợi ưu tiên đến hạn/quá hạn + sai nhiều + streak thấp. Đúng 3 lần liên tiếp thì tốt nghiệp khỏi hàng đợi; sai một lần reset streak về 0. Ghi kết quả ôn ở POST /api/v09/wrong-advanced/review.",
	})
}

func (a *App) v09WrongReview(w http.ResponseWriter, r *http.Request) {
	if !v09MethodOK(w, r, http.MethodPost) {
		return
	}
	var in struct {
		StudentID  string  `json:"student_id"`
		QuestionID string  `json:"question_id"`
		Correct    *bool   `json:"correct"`
		Given      *string `json:"given"` // nếu có, server tự chấm bằng gradeOne
		SelfScore  float64 `json:"self_score"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, "Dữ liệu ôn câu sai không đọc được")
		return
	}
	a.mu.Lock()
	studentOK := a.studentByID(in.StudentID) != nil
	entries := append([]WrongEntry(nil), a.store.WrongBook[in.StudentID]...)
	a.mu.Unlock()
	if !studentOK {
		writeErr(w, 404, "Chưa chọn hồ sơ học sinh")
		return
	}
	questions := map[string]Question{}
	for _, q := range a.v09PoolSnapshot() {
		questions[q.ID] = q
	}
	q, ok := questions[in.QuestionID]
	if !ok {
		writeErr(w, 404, "Không tìm thấy câu hỏi trong ngân hàng/gói đề đã nhập")
		return
	}
	inQueue := false
	for _, e := range entries {
		if e.QuestionID == in.QuestionID {
			inQueue = true
		}
	}
	correct := false
	if in.Given != nil {
		_, correct = gradeOne(q, *in.Given, in.SelfScore)
	} else if in.Correct != nil {
		correct = *in.Correct
	} else {
		writeErr(w, 400, "Gửi correct (true/false) hoặc given để server tự chấm")
		return
	}
	now := time.Now()
	v09CoreMu.Lock()
	state := v09LoadStateLocked(a.dataDir)
	if state.Wrong[in.StudentID] == nil {
		state.Wrong[in.StudentID] = map[string]v09WrongState{}
	}
	prev, hadState := state.Wrong[in.StudentID][in.QuestionID]
	if !inQueue && (!hadState || prev.Graduated) {
		v09CoreMu.Unlock()
		writeErr(w, 404, "Câu này không còn trong hàng đợi câu sai (đã tốt nghiệp hoặc chưa từng sai)")
		return
	}
	next := v09ApplyWrongReview(prev, q, correct, now)
	next.StudentID = in.StudentID
	state.Wrong[in.StudentID][in.QuestionID] = next
	saveErr := v09SaveStateLocked(a.dataDir, state)
	states := state.Wrong[in.StudentID]
	v09CoreMu.Unlock()
	if saveErr != nil {
		writeErr(w, 500, "Không lưu được tiến độ ôn câu sai: "+saveErr.Error())
		return
	}
	// Đồng bộ sổ sai cũ: tốt nghiệp thì xóa khỏi WrongBook; chưa tốt
	// nghiệp thì cập nhật lịch hẹn/stage, sai thì tăng WrongCount.
	a.mu.Lock()
	kept := a.store.WrongBook[in.StudentID][:0]
	found := false
	for _, e := range a.store.WrongBook[in.StudentID] {
		if e.QuestionID != in.QuestionID {
			kept = append(kept, e)
			continue
		}
		found = true
		if next.Graduated {
			continue
		}
		if !correct {
			e.WrongCount++
			e.LastWrong = now
		}
		e.ReviewStage = minInt(next.Streak, maxReviewStage)
		e.NextReview = next.NextDueAt
		kept = append(kept, e)
	}
	if !found && !next.Graduated {
		wc := 0
		if !correct {
			wc = 1
		}
		kept = append(kept, WrongEntry{QuestionID: q.ID, Subject: q.Subject,
			Topic: q.Topic, Level: q.Level, WrongCount: wc, LastWrong: now,
			ReviewStage: minInt(next.Streak, maxReviewStage), NextReview: next.NextDueAt})
	}
	a.store.WrongBook[in.StudentID] = kept
	entriesAfter := append([]WrongEntry(nil), kept...)
	a.saveLocked()
	a.mu.Unlock()
	items, _, graduated := a.v09WrongQueue(entriesAfter, states, questions, now, 0)
	writeJSON(w, map[string]any{
		"ok": true, "question_id": q.ID, "correct": correct,
		"streak": next.Streak, "streak_needed": maxInt(0, v09GraduateStreak-next.Streak),
		"graduated": next.Graduated, "total_reviews": next.TotalReviews,
		"next_due_at": next.NextDueAt, "queue_left": len(items),
		"graduated_total": graduated,
		"answer":          q.Answer, "explanation": q.Explanation,
		"message": map[bool]string{
			true:  "Đã tốt nghiệp khỏi hàng đợi câu sai (đúng 3 lần liên tiếp).",
			false: "Đã ghi kết quả ôn; sai sẽ reset streak về 0.",
		}[next.Graduated],
	})
}

func (a *App) v09Plans(w http.ResponseWriter, r *http.Request) {
	if !v09MethodOK(w, r, http.MethodGet) {
		return
	}
	a.mu.Lock()
	status := a.licenseStatus(time.Now())
	durationPlans := a.store.licensePlans()
	a.mu.Unlock()
	tierID, note := v09CurrentTier(status)
	resp := map[string]any{
		"tiers": v09Tiers, "price_note": v09PriceNote,
		"current_tier": tierID, "tier_note": note, "license": status,
		"duration_plans_existing": durationPlans,
		"feature_min_tier":        v09FeatureMinTier,
		"note":                    "Gói theo đối tượng (học sinh/giáo viên/trung tâm) là lớp phân quyền v0.9 đọc từ license hiện tại; gói thời hạn cũ vẫn giữ nguyên. Giá là giá gợi ý chờ chốt.",
	}
	if keyLabel() == "DEV" {
		resp["dev_key_warning"] = "Đang dùng khóa DEV: trước khi bán PHẢI tạo khóa chính thức (PRODUCTION) bằng mật khẩu thật và build lại; key DEV sẽ hết hiệu lực."
	}
	writeJSON(w, resp)
}

func (a *App) v09EntitlementCheck(w http.ResponseWriter, r *http.Request) {
	if !v09MethodOK(w, r, http.MethodGet, http.MethodPost) {
		return
	}
	feature := r.URL.Query().Get("feature")
	var studentsIn, classesIn *int
	if r.Method == http.MethodPost {
		var in struct {
			Feature      string `json:"feature"`
			StudentCount *int   `json:"student_count"`
			ClassCount   *int   `json:"class_count"`
		}
		if err := readJSON(r, &in); err != nil {
			writeErr(w, 400, "Dữ liệu kiểm tra quyền không đọc được")
			return
		}
		feature, studentsIn, classesIn = in.Feature, in.StudentCount, in.ClassCount
	} else {
		if v := r.URL.Query().Get("student_count"); v != "" {
			n := 0
			fmt.Sscan(v, &n)
			studentsIn = &n
		}
		if v := r.URL.Query().Get("class_count"); v != "" {
			n := 0
			fmt.Sscan(v, &n)
			classesIn = &n
		}
	}
	a.mu.Lock()
	status := a.licenseStatus(time.Now())
	students, classes := len(a.store.Students), len(a.store.Classes)
	a.mu.Unlock()
	if studentsIn != nil {
		students = *studentsIn
	}
	if classesIn != nil {
		classes = *classesIn
	}
	writeJSON(w, v09CheckEntitlement(status, strings.TrimSpace(feature), students, classes))
}

func (a *App) v09QuestionPacks(w http.ResponseWriter, r *http.Request) {
	if !v09MethodOK(w, r, http.MethodGet) {
		return
	}
	v09CoreMu.Lock()
	state := v09LoadStateLocked(a.dataDir)
	v09CoreMu.Unlock()
	metas := []map[string]any{}
	latestMonth, totalQ := "", 0
	for _, p := range state.Packs {
		metas = append(metas, v09PackMeta(p))
		totalQ += len(p.Questions)
		if p.Month > latestMonth {
			latestMonth = p.Month
		}
	}
	now := time.Now()
	currentMonth := now.Format("2006-01")
	nextMonth := now.AddDate(0, 1, 0).Format("2006-01")
	resp := map[string]any{
		"packs": metas, "pack_count": len(metas), "imported_questions": totalQ,
		"latest_month": latestMonth, "current_month": currentMonth,
		"has_current_month_pack": latestMonth == currentMonth,
		"next_expected_month":    nextMonth,
		"update_note":            "Gói đề cập nhật hằng tháng: mỗi tháng import một file manifest JSON (POST /api/v09/question-packs/import, cần quản trị) có checksum SHA256; câu đã nhập dùng ngay trong đề theo tỉnh và hàng đợi câu sai. Chưa có máy chủ tải tự động.",
		"manifest_schema": map[string]any{
			"pack_id": "slug, vd goi-de-2026-07", "name": "tên gói", "version": "vd 2026.07.1",
			"month": "YYYY-MM", "released_at": "YYYY-MM-DD (tùy chọn)",
			"description":     "mô tả (tùy chọn)",
			"checksum_sha256": "SHA256 hex của JSON chuẩn (json.Marshal) của mảng questions theo schema Question của app",
			"questions":       "mảng Question: id, subject (toan|van|anh), topic, level, type, question, options, answer, explanation, passage/group_id/items/rubric tùy chọn",
		},
	}
	if keyLabel() == "DEV" {
		resp["dev_key_warning"] = "Đang dùng khóa DEV: trước khi bán PHẢI tạo khóa chính thức (PRODUCTION) bằng mật khẩu thật và build lại; key DEV sẽ hết hiệu lực."
	}
	writeJSON(w, resp)
}

func (a *App) v09PackCheck(w http.ResponseWriter, r *http.Request) {
	if !v09MethodOK(w, r, http.MethodPost) {
		return
	}
	var in v09PackInput
	if err := v09ReadJSONLimit(r, &in, 32<<20); err != nil {
		writeErr(w, 400, "Manifest gói đề không đọc được (JSON lỗi hoặc quá 32MB)")
		return
	}
	existing := map[string]bool{}
	for _, q := range a.v09PoolSnapshot() {
		existing[q.ID] = true
	}
	errs, warns, computed := v09ValidatePack(in, existing)
	if errs == nil {
		errs = []string{}
	}
	if warns == nil {
		warns = []string{}
	}
	writeJSON(w, map[string]any{
		"valid": len(errs) == 0, "errors": errs, "warnings": warns,
		"pack_id": in.PackID, "version": in.Version, "month": in.Month,
		"question_count": len(in.Questions), "subject_counts": v09PackSubjectCounts(in.Questions),
		"computed_checksum_sha256": computed,
		"note":                     "Kiểm tra không lưu gì; import bằng POST /api/v09/question-packs/import (cần đăng nhập quản trị + bản quyền còn quản lý).",
	})
}

func (a *App) v09PackImport(w http.ResponseWriter, r *http.Request) {
	if !v09MethodOK(w, r, http.MethodPost) {
		return
	}
	if !a.requireManage(w, r) {
		return
	}
	var in v09PackInput
	if err := v09ReadJSONLimit(r, &in, 32<<20); err != nil {
		writeErr(w, 400, "Manifest gói đề không đọc được (JSON lỗi hoặc quá 32MB)")
		return
	}
	existing := map[string]bool{}
	a.mu.Lock()
	for _, q := range a.allQuestions() {
		existing[q.ID] = true
	}
	a.mu.Unlock()
	v09CoreMu.Lock()
	defer v09CoreMu.Unlock()
	state := v09LoadStateLocked(a.dataDir)
	for _, p := range state.Packs {
		if p.PackID == in.PackID && p.Version == in.Version {
			writeErr(w, 409, "Gói đề "+in.PackID+" phiên bản "+in.Version+" đã được nhập trước đó; hãy tăng version cho gói mới")
			return
		}
		for _, q := range p.Questions {
			existing[q.ID] = true
		}
	}
	errs, warns, computed := v09ValidatePack(in, existing)
	if len(errs) > 0 {
		w.WriteHeader(400)
		writeJSON(w, map[string]any{"error": "Gói đề không hợp lệ, chưa nhập gì cả",
			"errors": errs, "warnings": warns, "computed_checksum_sha256": computed})
		return
	}
	pack := v09QuestionPack{
		PackID: strings.TrimSpace(in.PackID), Name: strings.TrimSpace(in.Name),
		Version: strings.TrimSpace(in.Version), Month: strings.TrimSpace(in.Month),
		ReleasedAt: in.ReleasedAt, Description: in.Description,
		ChecksumSHA256: computed, ImportedAt: time.Now(),
		Questions: in.Questions, SubjectCounts: v09PackSubjectCounts(in.Questions),
	}
	state.Packs = append(state.Packs, pack)
	if err := v09SaveStateLocked(a.dataDir, state); err != nil {
		writeErr(w, 500, "Không lưu được gói đề: "+err.Error())
		return
	}
	if warns == nil {
		warns = []string{}
	}
	writeJSON(w, map[string]any{"ok": true, "pack": v09PackMeta(pack), "warnings": warns,
		"message": fmt.Sprintf("Đã nhập %d câu của gói %s (%s); dùng ngay trong đề theo tỉnh và hàng đợi câu sai.",
			len(pack.Questions), pack.Name, pack.Month)})
}

// registerV09Core đăng ký toàn bộ API v0.9 lõi. Parent gọi trong routes()
// trước khi return mux; không sửa route cũ.
func (a *App) registerV09Core(mux *http.ServeMux) {
	mux.HandleFunc("/api/v09/provinces", a.v09ProvincesList)
	mux.HandleFunc("/api/v09/province-exam", a.v09ProvinceExam)
	mux.HandleFunc("/api/v09/score-prediction", a.v09ScorePrediction)
	mux.HandleFunc("/api/v09/roadmap", a.v09Roadmap)
	mux.HandleFunc("/api/v09/wrong-advanced", a.v09WrongAdvanced)
	mux.HandleFunc("/api/v09/wrong-advanced/review", a.v09WrongReview)
	mux.HandleFunc("/api/v09/plans", a.v09Plans)
	mux.HandleFunc("/api/v09/entitlement", a.v09EntitlementCheck)
	mux.HandleFunc("/api/v09/entitlement/check", a.v09EntitlementCheck)
	mux.HandleFunc("/api/v09/question-packs", a.v09QuestionPacks)
	mux.HandleFunc("/api/v09/question-packs/check", a.v09PackCheck)
	mux.HandleFunc("/api/v09/question-packs/import", a.v09PackImport)
}

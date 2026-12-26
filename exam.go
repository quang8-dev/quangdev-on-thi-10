package main

// Trộn đề, chấm điểm, tiến độ, kế hoạch ôn, huy hiệu.

import (
	"math"
	"math/rand"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// ---- Chuẩn hóa đáp án điền / so khớp ----

var vnFold = map[rune]rune{}

func init() {
	groups := map[rune]string{
		'a': "àáảãạăằắẳẵặâầấẩẫậä",
		'e': "èéẻẽẹêềếểễệë",
		'i': "ìíỉĩịï",
		'o': "òóỏõọôồốổỗộơờớởỡợö",
		'u': "ùúủũụưừứửữựü",
		'y': "ỳýỷỹỵ",
		'd': "đ",
	}
	for base, chars := range groups {
		for _, c := range chars {
			vnFold[c] = base
			vnFold[unicode.ToUpper(c)] = base
		}
	}
}

// normalizeAnswer: thường hóa, bỏ dấu tiếng Việt, gọn khoảng trắng,
// bỏ dấu câu cuối — để chấm "dien-dap-an" khoan dung với cách gõ.
func normalizeAnswer(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	lastSpace := false
	for _, r := range s {
		if f, ok := vnFold[r]; ok {
			r = f
		}
		if unicode.IsSpace(r) {
			if lastSpace {
				continue
			}
			lastSpace = true
			b.WriteRune(' ')
			continue
		}
		lastSpace = false
		b.WriteRune(r)
	}
	out := strings.TrimSpace(b.String())
	out = strings.Trim(out, " .;,")
	// Số thập phân: 1,5 == 1.5
	if strings.Count(out, ",") == 1 && !strings.Contains(out, " ") {
		if _, err := strconv.ParseFloat(strings.Replace(out, ",", ".", 1), 64); err == nil {
			out = strings.Replace(out, ",", ".", 1)
		}
	}
	return out
}

// stripOptionPrefix bỏ "A. " / "A) " đầu lựa chọn.
func stripOptionPrefix(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && s[0] >= 'A' && s[0] <= 'H' && (s[1] == '.' || s[1] == ')') {
		return strings.TrimSpace(s[2:])
	}
	return s
}

// ---- Phân loại dạng câu ----

// isEssayType: tự luận/viết đoạn — học sinh tự chấm theo đáp án mẫu + rubric.
func isEssayType(t string) bool { return t == "tu-luan" || t == "viet-doan" }

// isShortType: câu ngắn chấm tự động (đưa vào phần trắc nghiệm của đề).
func isShortType(t string) bool {
	switch t {
	case "trac-nghiem", "dien-dap-an", "dung-sai", "ghep-noi", "dien-khuyet",
		"doc-hieu", "phat-am", "trong-am", "thuc-te", "viet-lai-cau", "sap-xep":
		return true
	}
	return false
}

func shortTypeSet() map[string]bool {
	return map[string]bool{
		"trac-nghiem": true, "dien-dap-an": true, "dung-sai": true,
		"ghep-noi": true, "dien-khuyet": true, "doc-hieu": true,
		"phat-am": true, "trong-am": true, "thuc-te": true,
		"viet-lai-cau": true, "sap-xep": true,
	}
}

func essayTypeSet() map[string]bool {
	return map[string]bool{"tu-luan": true, "viet-doan": true}
}

// partial: điểm theo tỉ lệ; coi là "đúng" khi đạt gần trọn (>=0.99).
func partial(ratio float64) (float64, bool) {
	if ratio < 0 {
		ratio = 0
	}
	if ratio > 1 {
		ratio = 1
	}
	return ratio, ratio >= 0.99
}

// parseIndexList đọc "2,0,3,1" (ngăn bằng , ; hoặc khoảng trắng) thành
// danh sách chỉ số; phần tử không đọc được thành -1 (giữ vị trí).
func parseIndexList(s string) []int {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	parts := strings.FieldsFunc(s, func(r rune) bool {
		return r == ',' || r == ';' || r == ' ' || r == '\t'
	})
	out := make([]int, 0, len(parts))
	for _, p := range parts {
		if n, err := strconv.Atoi(strings.TrimSpace(p)); err == nil {
			out = append(out, n)
		} else {
			out = append(out, -1)
		}
	}
	return out
}

// parseDungSai đọc chuỗi đúng/sai "DSDS" thành []byte{'D','S',...};
// chấp nhận thường/Đ, bỏ qua dấu ngăn; '-'/'?' là chưa trả lời (giữ vị trí).
func parseDungSai(s string) []byte {
	var out []byte
	for _, r := range s {
		switch r {
		case 'D', 'd', 'Đ', 'đ':
			out = append(out, 'D')
		case 'S', 's':
			out = append(out, 'S')
		case '-', '?':
			out = append(out, '-')
		}
	}
	return out
}

// gradeFill chấm điền đáp án: alternatives ngăn bằng '|' (dạng cũ
// dien-dap-an còn chấp nhận ';' như v0.1).
func gradeFill(answer, given string, legacySemicolon bool) bool {
	g := normalizeAnswer(given)
	if g == "" {
		return false
	}
	var alts []string
	if legacySemicolon {
		alts = strings.FieldsFunc(answer, func(r rune) bool { return r == '|' || r == ';' })
	} else {
		alts = strings.Split(answer, "|")
	}
	for _, alt := range alts {
		if g == normalizeAnswer(alt) {
			return true
		}
	}
	return false
}

// gradeOne chấm một câu, trả tỉ lệ điểm 0..1 và correct (ratio>=0.99,
// trừ tự chấm). Định dạng given/answer theo dạng:
//   - trac-nghiem/doc-hieu/phat-am/trong-am: given chỉ số "0".."3" hoặc
//     chữ cái; answer chữ cái hoặc nội dung lựa chọn đúng.
//   - dien-dap-an/thuc-te/viet-lai-cau: text; answer các cách đúng ngăn '|'.
//   - dung-sai: items là các ý; answer/given chuỗi "DSDS" (D=đúng, S=sai),
//     điểm theo tỉ lệ ý đúng.
//   - ghep-noi: answer/given "2,0,3,1" = chỉ số options ghép cho từng item,
//     điểm theo tỉ lệ cặp đúng.
//   - dien-khuyet: answer các chỗ trống ngăn ";;", mỗi chỗ các cách đúng
//     ngăn "/"; given các chỗ ngăn ";;"; điểm theo tỉ lệ chỗ đúng.
//   - sap-xep: answer/given thứ tự chỉ số đúng; điểm theo tỉ lệ vị trí đúng.
//   - tu-luan/viet-doan: tự chấm selfScore 0..1 theo đáp án mẫu/rubric.
func gradeOne(q Question, given string, selfScore float64) (ratio float64, correct bool) {
	switch q.Type {
	case "trac-nghiem", "doc-hieu", "phat-am", "trong-am":
		idx := -1
		g := strings.TrimSpace(given)
		if len(g) == 1 && g[0] >= 'A' && g[0] <= 'Z' {
			idx = int(g[0] - 'A')
		} else if len(g) == 1 && g[0] >= 'a' && g[0] <= 'z' {
			idx = int(g[0] - 'a')
		} else if n, err := strconv.Atoi(g); err == nil {
			idx = n
		}
		if idx < 0 || idx >= len(q.Options) {
			return 0, false
		}
		ans := strings.TrimSpace(q.Answer)
		if len(ans) == 1 && ans[0] >= 'A' && ans[0] <= 'Z' && int(ans[0]-'A') < len(q.Options) {
			correct = idx == int(ans[0]-'A')
		} else if len(ans) == 1 && ans[0] >= 'a' && ans[0] <= 'z' && int(ans[0]-'a') < len(q.Options) {
			correct = idx == int(ans[0]-'a')
		} else {
			correct = normalizeAnswer(stripOptionPrefix(q.Options[idx])) == normalizeAnswer(stripOptionPrefix(ans))
		}
	case "dien-dap-an":
		correct = gradeFill(q.Answer, given, true)
	case "thuc-te", "viet-lai-cau":
		correct = gradeFill(q.Answer, given, false)
	case "dung-sai":
		ans := parseDungSai(q.Answer)
		got := parseDungSai(given)
		n := len(ans)
		if len(q.Items) > n {
			n = len(q.Items)
		}
		if n == 0 {
			return 0, false
		}
		hit := 0
		for i := 0; i < n && i < len(ans); i++ {
			if i < len(got) && got[i] == ans[i] {
				hit++
			}
		}
		return partial(float64(hit) / float64(n))
	case "ghep-noi", "sap-xep":
		ans := parseIndexList(q.Answer)
		got := parseIndexList(given)
		n := len(ans)
		if q.Type == "ghep-noi" && len(q.Items) > n {
			n = len(q.Items)
		}
		if n == 0 {
			return 0, false
		}
		hit := 0
		for i := 0; i < n && i < len(ans); i++ {
			if i < len(got) && got[i] == ans[i] && ans[i] >= 0 {
				hit++
			}
		}
		return partial(float64(hit) / float64(n))
	case "dien-khuyet":
		parts := strings.Split(q.Answer, ";;")
		got := strings.Split(given, ";;")
		if len(parts) == 0 {
			return 0, false
		}
		hit := 0
		for i, part := range parts {
			if i >= len(got) {
				break
			}
			g := normalizeAnswer(got[i])
			if g == "" {
				continue
			}
			for _, alt := range strings.Split(part, "/") {
				if g == normalizeAnswer(alt) {
					hit++
					break
				}
			}
		}
		return partial(float64(hit) / float64(len(parts)))
	case "tu-luan", "viet-doan":
		if selfScore < 0 {
			selfScore = 0
		}
		if selfScore > 1 {
			selfScore = 1
		}
		// Có bài viết nhưng chưa tự chấm: tính 0, giao diện nhắc tự chấm.
		return selfScore, selfScore >= 0.5
	default:
		return 0, false
	}
	if correct {
		return 1, true
	}
	return 0, false
}

// ---- Trộn đề ----

type ExamQuestion struct {
	Question Question `json:"question"`
	Points   float64  `json:"points"`
}

// levelQuota chia số câu theo tỉ lệ mức độ đề vào 10:
// nhận biết 30%, thông hiểu 30%, vận dụng 25%, vận dụng cao 15%.
func levelQuota(total int) map[string]int {
	return levelQuotaRatios(total, nil)
}

// levelQuotaRatios như levelQuota nhưng tỉ lệ tùy cấu trúc đề tỉnh/thành;
// ratios nil/rỗng dùng tỉ lệ chung.
func levelQuotaRatios(total int, ratios map[string]float64) map[string]int {
	if len(ratios) == 0 {
		ratios = map[string]float64{"nhan-biet": 0.30, "thong-hieu": 0.30, "van-dung": 0.25, "van-dung-cao": 0.15}
	}
	out := map[string]int{}
	assigned := 0
	for _, lv := range levelOrder {
		out[lv] = int(math.Round(float64(total) * ratios[lv]))
		assigned += out[lv]
	}
	for assigned > total {
		for i := len(levelOrder) - 1; i >= 0 && assigned > total; i-- {
			if out[levelOrder[i]] > 0 {
				out[levelOrder[i]]--
				assigned--
			}
		}
	}
	for assigned < total {
		for _, lv := range levelOrder {
			if assigned >= total {
				break
			}
			out[lv]++
			assigned++
		}
	}
	return out
}

// pickQuestions chọn n câu từ pool: ưu tiên đủ quota mức độ, xoay vòng
// chuyên đề để đề phủ rộng; thiếu mức nào thì bù bằng mức khác.
// rng truyền vào để test xác định được.
func pickQuestions(pool []Question, n int, rng *rand.Rand) []Question {
	return pickQuestionsRatios(pool, n, rng, nil)
}

func pickQuestionsRatios(pool []Question, n int, rng *rand.Rand, ratios map[string]float64) []Question {
	if n <= 0 || len(pool) == 0 {
		return nil
	}
	if n > len(pool) {
		n = len(pool)
	}
	shuffled := append([]Question(nil), pool...)
	rng.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })
	quota := levelQuotaRatios(n, ratios)
	used := map[string]bool{}
	topicCount := map[string]int{}
	var out []Question
	// Vòng 1: theo quota mức độ, ưu tiên chuyên đề ít câu nhất.
	for _, lv := range levelOrder {
		for quota[lv] > 0 {
			best := -1
			for i, q := range shuffled {
				if used[q.ID] || q.Level != lv {
					continue
				}
				if best < 0 || topicCount[q.Topic] < topicCount[shuffled[best].Topic] {
					best = i
				}
			}
			if best < 0 {
				break
			}
			q := shuffled[best]
			used[q.ID] = true
			topicCount[q.Topic]++
			out = append(out, q)
			quota[lv]--
		}
	}
	// Vòng 2: bù cho đủ n (ngân hàng thiếu mức độ nào đó).
	for _, q := range shuffled {
		if len(out) >= n {
			break
		}
		if !used[q.ID] {
			used[q.ID] = true
			out = append(out, q)
		}
	}
	// Xáo lại thứ tự trình bày để mức độ không xếp khối.
	rng.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	return out
}

func filterQuestions(pool []Question, subject, topic, level string, types map[string]bool) []Question {
	var out []Question
	for _, q := range pool {
		if subject != "" && q.Subject != subject {
			continue
		}
		if topic != "" && q.Topic != topic {
			continue
		}
		if level != "" && q.Level != level {
			continue
		}
		if types != nil && !types[q.Type] {
			continue
		}
		out = append(out, q)
	}
	return out
}

// examSpec: cấu trúc thi thử theo môn trong một bộ cấu trúc đề.
type examSpec struct {
	Minutes     int
	ShortCount  int     // câu ngắn chấm tự động (mọi dạng isShortType)
	EssayCount  int     // tự luận/viết đoạn tự chấm
	ShortPoints float64 // điểm phần câu ngắn khi có cả tự luận (0 = chia đều)
	Ratios      map[string]float64
	Description string
}

// Cấu trúc đề tỉnh/thành THAM KHẢO (có thể thay đổi theo năm — giao diện
// ghi rõ như vậy): số câu/thời gian/tỉ lệ mức độ khác nhau hợp lý theo
// phong cách đề từng nơi; Toán/Anh nhiều câu ngắn, Văn giữ tự luận.
type examStructure struct {
	ID    string
	Name  string
	Note  string
	Specs map[string]examSpec // subject -> spec
}

var examStructures = []examStructure{
	{
		ID: "chung", Name: "Cấu trúc chung",
		Note: "Cấu trúc tham khảo, có thể thay đổi theo năm.",
		Specs: map[string]examSpec{
			"toan": {Minutes: 120, ShortCount: 40, Description: "Toán: 40 câu ngắn, 120 phút, trộn chuyên đề và mức độ"},
			"anh":  {Minutes: 60, ShortCount: 50, Description: "Tiếng Anh: 50 câu ngắn, 60 phút, trộn chuyên đề và mức độ"},
			"van":  {Minutes: 120, ShortCount: 8, EssayCount: 2, ShortPoints: 4, Description: "Ngữ văn: 8 câu đọc hiểu/tiếng Việt (4 điểm) + 2 tự luận (6 điểm), 120 phút"},
		},
	},
	{
		ID: "ha-noi", Name: "Hà Nội (tham khảo)",
		Note: "Cấu trúc tham khảo theo phong cách đề Hà Nội, có thể thay đổi theo năm.",
		Specs: map[string]examSpec{
			"toan": {Minutes: 120, ShortCount: 32, EssayCount: 3, ShortPoints: 6,
				Ratios:      map[string]float64{"nhan-biet": 0.25, "thong-hieu": 0.35, "van-dung": 0.25, "van-dung-cao": 0.15},
				Description: "Toán: 32 câu ngắn (6 điểm) + 3 tự luận (4 điểm), 120 phút"},
			"anh": {Minutes: 60, ShortCount: 40,
				Ratios:      map[string]float64{"nhan-biet": 0.25, "thong-hieu": 0.35, "van-dung": 0.25, "van-dung-cao": 0.15},
				Description: "Tiếng Anh: 40 câu ngắn, 60 phút"},
			"van": {Minutes: 120, ShortCount: 6, EssayCount: 2, ShortPoints: 4,
				Ratios:      map[string]float64{"nhan-biet": 0.25, "thong-hieu": 0.35, "van-dung": 0.25, "van-dung-cao": 0.15},
				Description: "Ngữ văn: 6 câu đọc hiểu/tiếng Việt (4 điểm) + 2 tự luận (6 điểm), 120 phút"},
		},
	},
	{
		ID: "tp-hcm", Name: "TP. Hồ Chí Minh (tham khảo)",
		Note: "Cấu trúc tham khảo theo phong cách đề TP. Hồ Chí Minh (nhiều vận dụng/thực tế), có thể thay đổi theo năm.",
		Specs: map[string]examSpec{
			"toan": {Minutes: 120, ShortCount: 28, EssayCount: 4, ShortPoints: 6,
				Ratios:      map[string]float64{"nhan-biet": 0.20, "thong-hieu": 0.30, "van-dung": 0.30, "van-dung-cao": 0.20},
				Description: "Toán: 28 câu ngắn (6 điểm) + 4 tự luận (4 điểm), nhiều bài thực tế, 120 phút"},
			"anh": {Minutes: 90, ShortCount: 40,
				Ratios:      map[string]float64{"nhan-biet": 0.20, "thong-hieu": 0.30, "van-dung": 0.30, "van-dung-cao": 0.20},
				Description: "Tiếng Anh: 40 câu ngắn, 90 phút"},
			"van": {Minutes: 120, ShortCount: 8, EssayCount: 2, ShortPoints: 4,
				Ratios:      map[string]float64{"nhan-biet": 0.20, "thong-hieu": 0.30, "van-dung": 0.30, "van-dung-cao": 0.20},
				Description: "Ngữ văn: 8 câu đọc hiểu/tiếng Việt (4 điểm) + 2 tự luận (6 điểm), 120 phút"},
		},
	},
	{
		ID: "da-nang", Name: "Đà Nẵng (tham khảo)",
		Note: "Cấu trúc tham khảo theo phong cách đề Đà Nẵng, có thể thay đổi theo năm.",
		Specs: map[string]examSpec{
			"toan": {Minutes: 120, ShortCount: 35, EssayCount: 2, ShortPoints: 7,
				Ratios:      map[string]float64{"nhan-biet": 0.35, "thong-hieu": 0.30, "van-dung": 0.20, "van-dung-cao": 0.15},
				Description: "Toán: 35 câu ngắn (7 điểm) + 2 tự luận (3 điểm), 120 phút"},
			"anh": {Minutes: 60, ShortCount: 45,
				Ratios:      map[string]float64{"nhan-biet": 0.35, "thong-hieu": 0.30, "van-dung": 0.20, "van-dung-cao": 0.15},
				Description: "Tiếng Anh: 45 câu ngắn, 60 phút"},
			"van": {Minutes: 120, ShortCount: 6, EssayCount: 2, ShortPoints: 4,
				Ratios:      map[string]float64{"nhan-biet": 0.35, "thong-hieu": 0.30, "van-dung": 0.20, "van-dung-cao": 0.15},
				Description: "Ngữ văn: 6 câu đọc hiểu/tiếng Việt (4 điểm) + 2 tự luận (6 điểm), 120 phút"},
		},
	},
}

func structureByID(id string) examStructure {
	for _, s := range examStructures {
		if s.ID == id {
			return s
		}
	}
	return examStructures[0] // chung
}

func specFor(subject string) examSpec {
	return specForStructure("chung", subject)
}

func specForStructure(structureID, subject string) examSpec {
	if spec, ok := structureByID(structureID).Specs[subject]; ok {
		return spec
	}
	return examSpec{Minutes: 15, ShortCount: 10, Description: "Test nhanh"}
}

// examStructuresInfo: metadata cấu trúc đề cho giao diện (không lộ đáp án).
func examStructuresInfo() []map[string]any {
	out := []map[string]any{}
	for _, s := range examStructures {
		subjects := map[string]any{}
		for subj, spec := range s.Specs {
			subjects[subj] = map[string]any{
				"minutes": spec.Minutes, "short_count": spec.ShortCount,
				"essay_count": spec.EssayCount, "description": spec.Description,
			}
		}
		out = append(out, map[string]any{"id": s.ID, "name": s.Name, "note": s.Note, "subjects": subjects})
	}
	return out
}

// reorderGroups gom các câu chung GroupID (chung một passage đọc hiểu)
// đứng cạnh nhau, giữ thứ tự xuất hiện đầu tiên của mỗi nhóm/câu lẻ.
func reorderGroups(eqs []ExamQuestion) []ExamQuestion {
	seenGroup := map[string]bool{}
	used := make([]bool, len(eqs))
	out := make([]ExamQuestion, 0, len(eqs))
	for i, eq := range eqs {
		if used[i] {
			continue
		}
		g := eq.Question.GroupID
		if g == "" || seenGroup[g] {
			used[i] = true
			out = append(out, eq)
			continue
		}
		seenGroup[g] = true
		for j, other := range eqs {
			if !used[j] && other.Question.GroupID == g {
				used[j] = true
				out = append(out, other)
			}
		}
	}
	return out
}

// buildExam dựng đề thi thử cấu trúc chung (giữ hành vi v0.1).
func buildExam(pool []Question, subject string, rng *rand.Rand) []ExamQuestion {
	eqs, _ := buildExamStructure(pool, subject, "chung", rng)
	return eqs
}

// buildExamStructure dựng đề thi thử theo cấu trúc tỉnh/thành tham khảo:
// điểm tổng thang 10; có cả câu ngắn + tự luận thì câu ngắn chia
// ShortPoints, tự luận chia phần còn lại (Văn 2 bài theo tỉ lệ 1:2 như
// đoạn 2 điểm + bài 4 điểm); thiếu một phần thì phần còn lại chia đủ 10.
func buildExamStructure(pool []Question, subject, structureID string, rng *rand.Rand) ([]ExamQuestion, examSpec) {
	spec := specForStructure(structureID, subject)
	short := pickQuestionsRatios(filterQuestions(pool, subject, "", "", shortTypeSet()), spec.ShortCount, rng, spec.Ratios)
	var essays []Question
	if spec.EssayCount > 0 {
		essays = pickQuestionsRatios(filterQuestions(pool, subject, "", "", essayTypeSet()), spec.EssayCount, rng, spec.Ratios)
	}
	if len(short) == 0 && len(essays) == 0 {
		return nil, spec
	}
	var out []ExamQuestion
	if len(short) == 0 || len(essays) == 0 || spec.ShortPoints <= 0 {
		all := append(short, essays...)
		for _, q := range all {
			out = append(out, ExamQuestion{q, 10.0 / float64(len(all))})
		}
		return reorderGroups(out), spec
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
		weights = []float64{1, 2} // đoạn văn : bài nghị luận
	}
	wSum := 0.0
	for _, w := range weights {
		wSum += w
	}
	for i, q := range essays {
		out = append(out, ExamQuestion{q, essayTotal * weights[i] / wSum})
	}
	return reorderGroups(out), spec
}

// buildQuickTest: test nhanh 15 phút, 10 câu trộn chuyên đề/mức độ/dạng
// (tự luận nếu có tính điểm như câu thường để tự chấm nhanh).
func buildQuickTest(pool []Question, subject string, rng *rand.Rand) []ExamQuestion {
	qs := pickQuestions(filterQuestions(pool, subject, "", "", nil), 10, rng)
	var out []ExamQuestion
	for _, q := range qs {
		out = append(out, ExamQuestion{q, 10.0 / float64(len(qs))})
	}
	return reorderGroups(out)
}

// buildMixed: đề hỗn hợp liên chuyên đề của một môn — 20 câu trộn mọi
// chuyên đề/mức độ/dạng câu của môn, 30 phút.
func buildMixed(pool []Question, subject string, rng *rand.Rand) []ExamQuestion {
	qs := pickQuestions(filterQuestions(pool, subject, "", "", nil), 20, rng)
	var out []ExamQuestion
	for _, q := range qs {
		out = append(out, ExamQuestion{q, 10.0 / float64(len(qs))})
	}
	return reorderGroups(out)
}

// buildMixedAll: test tổng hợp 3 môn — 10 câu/môn (30 câu), 45 phút.
func buildMixedAll(pool []Question, rng *rand.Rand) []ExamQuestion {
	var qs []Question
	for _, subj := range []string{"toan", "van", "anh"} {
		qs = append(qs, pickQuestions(filterQuestions(pool, subj, "", "", nil), 10, rng)...)
	}
	if len(qs) == 0 {
		return nil
	}
	rng.Shuffle(len(qs), func(i, j int) { qs[i], qs[j] = qs[j], qs[i] })
	var out []ExamQuestion
	for _, q := range qs {
		out = append(out, ExamQuestion{q, 10.0 / float64(len(qs))})
	}
	return reorderGroups(out)
}

// buildPractice: luyện theo chuyên đề + mức độ (để trống = tất cả).
// progressive=true: sắp xếp câu tăng dần độ khó nhận biết → vận dụng cao
// (trong cùng mức giữ thứ tự trộn); mặc định giữ hành vi cũ (trộn).
func buildPractice(pool []Question, subject, topic, level string, count int, rng *rand.Rand, progressive bool) []ExamQuestion {
	if count <= 0 {
		count = 10
	}
	if count > 50 {
		count = 50
	}
	qs := pickQuestions(filterQuestions(pool, subject, topic, level, nil), count, rng)
	if progressive {
		rank := map[string]int{}
		for i, lv := range levelOrder {
			rank[lv] = i
		}
		sort.SliceStable(qs, func(i, j int) bool { return rank[qs[i].Level] < rank[qs[j].Level] })
	}
	var out []ExamQuestion
	for _, q := range qs {
		out = append(out, ExamQuestion{q, 10.0 / float64(len(qs))})
	}
	if progressive {
		return out // giữ nguyên thứ tự tăng dần, không gom nhóm lại
	}
	return reorderGroups(out)
}

// ---- Chấm bài nộp ----

type Submission struct {
	QuestionID string  `json:"question_id"`
	Given      string  `json:"given"`
	SelfScore  float64 `json:"self_score"` // 0..1 cho tự luận
	Points     float64 `json:"points"`     // điểm tối đa câu (theo đề đã phát)
}

// gradeAttempt chấm toàn bài, trả AnswerRec + điểm thang 10.
// Câu không thuộc ngân hàng bị bỏ qua; Points<=0 thì chia đều 10.
func (a *App) gradeAttempt(subs []Submission) (recs []AnswerRec, score10 float64, correct int) {
	totalMax := 0.0
	for _, s := range subs {
		if s.Points > 0 {
			totalMax += s.Points
		}
	}
	equal := 0.0
	if totalMax <= 0 && len(subs) > 0 {
		equal = 10.0 / float64(len(subs))
		totalMax = 10
	}
	got := 0.0
	for _, s := range subs {
		q, ok := a.questionByID(s.QuestionID)
		if !ok {
			continue
		}
		max := s.Points
		if max <= 0 {
			max = equal
		}
		ratio, isCorrect := gradeOne(q, s.Given, s.SelfScore)
		pts := ratio * max
		got += pts
		if isCorrect {
			correct++
		}
		recs = append(recs, AnswerRec{
			QuestionID: q.ID, Subject: q.Subject, Topic: q.Topic, Level: q.Level,
			Type: q.Type, Given: s.Given, Correct: isCorrect,
			Points: round2(pts), MaxPoints: round2(max), SelfGraded: isEssayType(q.Type),
		})
	}
	if totalMax > 0 {
		score10 = round2(got / totalMax * 10)
	}
	return recs, score10, correct
}

func round2(f float64) float64 { return math.Round(f*100) / 100 }

// ---- Ôn tập ngắt quãng câu sai (spaced repetition) ----

// reviewIntervals[stage] = số ngày hẹn ôn lại khi vào stage đó:
// stage 0 → 1 ngày, stage 1 → 3 ngày, stage 2 → 7 ngày, stage 3 → 7 ngày
// (lần kiểm tra cuối; đúng ở stage 3 thì ra khỏi sổ).
var reviewIntervals = []int{1, 3, 7, 7}

const maxReviewStage = 3

// dueOn: câu sai đến hạn ôn vào ngày của now chưa. NextReview zero
// (dữ liệu cũ v0.1) coi như đến hạn ngay.
func (e WrongEntry) dueOn(now time.Time) bool {
	if e.NextReview.IsZero() {
		return true
	}
	loc := now.Location()
	dueDay := time.Date(e.NextReview.Year(), e.NextReview.Month(), e.NextReview.Day(), 0, 0, 0, 0, loc)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	return !dueDay.After(today)
}

// dueWrongEntries: các câu sai đến hạn hôm nay, quá hạn lâu nhất trước.
func (a *App) dueWrongEntries(studentID string, now time.Time) []WrongEntry {
	var out []WrongEntry
	for _, e := range a.store.WrongBook[studentID] {
		if e.dueOn(now) {
			out = append(out, e)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if !out[i].NextReview.Equal(out[j].NextReview) {
			return out[i].NextReview.Before(out[j].NextReview)
		}
		return out[i].WrongCount > out[j].WrongCount
	})
	return out
}

// updateWrongBookLocked cập nhật sổ tay + lịch ôn ngắt quãng:
//   - Trả lời sai: vào sổ (hoặc tăng WrongCount), reset stage 0,
//     hẹn ôn ngày mai.
//   - Trả lời đúng một câu đang trong sổ VÀ đã đến hạn ôn: tăng stage,
//     hẹn lần sau theo reviewIntervals; đúng ở stage cuối (3) thì loại
//     khỏi sổ. Đúng khi chưa đến hạn thì giữ nguyên lịch (tránh làm lại
//     dồn dập trong ngày để "qua" sổ tay).
func (a *App) updateWrongBookLocked(studentID string, recs []AnswerRec, now time.Time) {
	entries := a.store.WrongBook[studentID]
	byID := map[string]int{}
	for i, e := range entries {
		byID[e.QuestionID] = i
	}
	removed := map[string]bool{}
	for _, r := range recs {
		idx, exists := byID[r.QuestionID]
		if r.Correct {
			if !exists || removed[r.QuestionID] {
				continue
			}
			e := &entries[idx]
			if !e.dueOn(now) {
				continue
			}
			if e.ReviewStage >= maxReviewStage {
				removed[r.QuestionID] = true
				continue
			}
			e.ReviewStage++
			e.NextReview = now.AddDate(0, 0, reviewIntervals[e.ReviewStage])
			continue
		}
		if exists {
			removed[r.QuestionID] = false
			e := &entries[idx]
			e.WrongCount++
			e.LastWrong = now
			e.ReviewStage = 0
			e.NextReview = now.AddDate(0, 0, reviewIntervals[0])
		} else {
			byID[r.QuestionID] = len(entries)
			entries = append(entries, WrongEntry{
				QuestionID: r.QuestionID, Subject: r.Subject, Topic: r.Topic,
				Level: r.Level, WrongCount: 1, LastWrong: now,
				ReviewStage: 0, NextReview: now.AddDate(0, 0, reviewIntervals[0]),
			})
		}
	}
	var kept []WrongEntry
	for _, e := range entries {
		if !removed[e.QuestionID] {
			kept = append(kept, e)
		}
	}
	a.store.WrongBook[studentID] = kept
}

// ---- Tiến độ ----

type StatBucket struct {
	Key     string  `json:"key"`
	Name    string  `json:"name"`
	Total   int     `json:"total"`
	Correct int     `json:"correct"`
	Percent float64 `json:"percent"` // % điểm đạt / điểm tối đa
	Points  float64 `json:"points"`
	Max     float64 `json:"max"`
}

func bucketize(recs []AnswerRec, keyOf func(AnswerRec) (string, string)) []StatBucket {
	m := map[string]*StatBucket{}
	for _, r := range recs {
		k, name := keyOf(r)
		b, ok := m[k]
		if !ok {
			b = &StatBucket{Key: k, Name: name}
			m[k] = b
		}
		b.Total++
		if r.Correct {
			b.Correct++
		}
		b.Points += r.Points
		b.Max += r.MaxPoints
	}
	var out []StatBucket
	for _, b := range m {
		if b.Max > 0 {
			b.Percent = round2(b.Points / b.Max * 100)
		}
		b.Points = round2(b.Points)
		b.Max = round2(b.Max)
		out = append(out, *b)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Percent < out[j].Percent })
	return out
}

func (a *App) studentAttempts(studentID string) []Attempt {
	var out []Attempt
	for _, at := range a.store.Attempts {
		if at.StudentID == studentID {
			out = append(out, at)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].FinishedAt.After(out[j].FinishedAt) })
	return out
}

type Badge struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Desc string `json:"desc"`
	Got  bool   `json:"got"`
}

func badgesFor(attempts []Attempt, wrongLeft int) []Badge {
	totalCorrect, best := 0, 0.0
	days := map[string]bool{}
	subjects := map[string]bool{}
	for _, at := range attempts {
		totalCorrect += at.Correct
		if at.Score10 > best {
			best = at.Score10
		}
		days[at.FinishedAt.Format("2006-01-02")] = true
		subjects[at.Subject] = true
	}
	return []Badge{
		{"first", "Khởi động", "Hoàn thành bài đầu tiên", len(attempts) >= 1},
		{"ten", "Chăm chỉ", "Hoàn thành 10 bài", len(attempts) >= 10},
		{"fifty", "Bền bỉ", "Hoàn thành 50 bài", len(attempts) >= 50},
		{"score8", "Điểm 8+", "Đạt từ 8.0 trong một bài", best >= 8},
		{"score95", "Xuất sắc", "Đạt từ 9.5 trong một bài", best >= 9.5},
		{"correct100", "100 câu đúng", "Trả lời đúng tổng cộng 100 câu", totalCorrect >= 100},
		{"all-subjects", "Đủ 3 môn", "Đã làm bài cả Toán, Văn và Anh", len(subjects) >= 3},
		{"streak7", "7 ngày học", "Học vào 7 ngày khác nhau", len(days) >= 7},
		{"clean-wrong", "Sổ tay sạch", "Làm đúng hết câu trong sổ tay câu sai (sau ít nhất 5 bài)", len(attempts) >= 5 && wrongLeft == 0},
	}
}

// ---- Kế hoạch ôn theo ngày ----

type PlanDay struct {
	Date     string   `json:"date"`
	Weekday  string   `json:"weekday"`
	Tasks    []string `json:"tasks"`
	TopicIDs []string `json:"topic_ids"`
}

var weekdayVN = []string{"Chủ nhật", "Thứ hai", "Thứ ba", "Thứ tư", "Thứ năm", "Thứ sáu", "Thứ bảy"}

// buildPlan: từ hôm nay đến ngày thi, mỗi ngày 2 chuyên đề (ưu tiên yếu
// nhất trước, xoay vòng 3 môn), kèm test nhanh/thi thử cuối tuần.
// Trả tối đa maxDays ngày đầu + tổng số ngày còn lại.
func (a *App) buildPlan(st *Student, now time.Time, maxDays int) (days []PlanDay, daysLeft int) {
	exam, err := time.ParseInLocation("2006-01-02", st.ExamDate, now.Location())
	if err != nil {
		return nil, -1
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	daysLeft = int(exam.Sub(today).Hours() / 24)
	if daysLeft < 0 {
		return nil, daysLeft
	}
	// Xếp chuyên đề: yếu nhất (theo % điểm) trước, chưa học xếp giữa.
	var recs []AnswerRec
	for _, at := range a.studentAttempts(st.ID) {
		recs = append(recs, at.Answers...)
	}
	topicStat := map[string]StatBucket{}
	for _, b := range bucketize(recs, func(r AnswerRec) (string, string) { return r.Topic, r.Topic }) {
		topicStat[b.Key] = b
	}
	topics := append([]Topic(nil), a.topics...)
	sort.SliceStable(topics, func(i, j int) bool {
		si, oki := topicStat[topics[i].ID]
		sj, okj := topicStat[topics[j].ID]
		pi, pj := 50.0, 50.0
		if oki {
			pi = si.Percent
		}
		if okj {
			pj = sj.Percent
		}
		return pi < pj
	})
	if len(topics) == 0 {
		return nil, daysLeft
	}
	goal := st.DailyGoalMin
	if goal <= 0 {
		goal = 60
	}
	total := daysLeft + 1
	if maxDays > 0 && total > maxDays {
		total = maxDays
	}
	for d := 0; d < total; d++ {
		date := today.AddDate(0, 0, d)
		day := PlanDay{Date: date.Format("2006-01-02"), Weekday: weekdayVN[int(date.Weekday())]}
		remain := daysLeft - d
		switch {
		case remain == 0:
			day.Tasks = []string{"Ngày thi! Chỉ xem lại công thức và mẹo, nghỉ ngơi, ngủ sớm."}
		case remain == 1:
			day.Tasks = []string{"Ôn nhẹ: xem sổ tay câu sai + công thức các chuyên đề", "Chuẩn bị giấy tờ, dụng cụ thi"}
		case date.Weekday() == time.Sunday:
			subj := []string{"toan", "van", "anh"}[(d/7)%3]
			day.Tasks = []string{
				"Thi thử " + subjectNames[subj] + " bấm giờ như thật (" + strconv.Itoa(specFor(subj).Minutes) + " phút)",
				"Xem lại đáp án, ghi câu sai vào sổ tay",
			}
		default:
			for k := 0; k < 2; k++ {
				t := topics[(d*2+k)%len(topics)]
				day.TopicIDs = append(day.TopicIDs, t.ID)
				day.Tasks = append(day.Tasks, subjectNames[t.Subject]+" — "+t.Name+": đọc lý thuyết + luyện 10 câu")
			}
			day.Tasks = append(day.Tasks, "Test nhanh 15 phút một môn bất kỳ")
		}
		day.Tasks = append(day.Tasks, "Mục tiêu hôm nay: khoảng "+strconv.Itoa(goal)+" phút")
		days = append(days, day)
	}
	return days, daysLeft
}

// reminderDue: đến giờ nhắc mà hôm nay chưa làm bài nào.
func reminderDue(st *Student, attempts []Attempt, now time.Time) bool {
	if st.ReminderAt == "" {
		return false
	}
	if now.Format("15:04") < st.ReminderAt {
		return false
	}
	today := now.Format("2006-01-02")
	for _, at := range attempts {
		if at.FinishedAt.Format("2006-01-02") == today {
			return false
		}
	}
	return true
}

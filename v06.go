package main

// QuangDev Ôn Thi 10 v0.6 — giai đoạn cuối lộ trình "làm hết":
//  1) Chấm bài văn theo tiêu chí: Gemini (API key người dùng tự nhập,
//     lưu mã hoá AES-GCM sẵn có ở ai.go, cần mạng) chấm điểm từng tiêu
//     chí + nhận xét + gợi ý sửa từng đoạn + bài mẫu cải thiện; không
//     có key thì chấm offline theo rubric tự chấm + kiểm tra độ dài /
//     cấu trúc / dấu hiệu dẫn chứng / lỗi trình bày cơ bản. Lịch sử bài
//     văn + điểm lưu vào tiến độ theo học sinh (kèm sao lưu JSON).
//  2) Luyện nói tiếng Anh: câu/đoạn mẫu theo chủ đề, nghe TTS, ghi âm
//     + nhận dạng giọng nói ở phía trình duyệt (Web Speech Recognition)
//     — máy chủ chỉ nhận VĂN BẢN đã nhận dạng để so khớp từ đúng/sai,
//     chấm % và chỉ ra từ cần luyện lại. App không lưu/không gửi bản
//     ghi đi đâu; bản ghi chỉ đi tới dịch vụ nhận dạng của trình duyệt
//     (thường cần mạng). Android dùng SpeechRecognizer tương tự.

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"
)

// ---- Tiêu chí chấm văn (tổng thang 10) ----

type EssayCriterion struct {
	ID     string   `json:"id"`
	Name   string   `json:"name"`
	Max    float64  `json:"max"`
	Desc   string   `json:"desc"`
	Rubric []string `json:"rubric"` // mục tự chấm offline (tick đạt/chưa)
}

var essayCriteria = []EssayCriterion{
	{"noi-dung", "Nội dung & luận điểm", 3,
		"Trả lời đúng yêu cầu đề, luận điểm rõ, lập luận chặt, không lạc đề",
		[]string{"Bài trả lời đúng trọng tâm đề, không lạc đề",
			"Có luận điểm/ý chính rõ ràng, các ý phụ bám luận điểm",
			"Có phân tích/bình luận, không chỉ kể lại hay liệt kê"}},
	{"cau-truc", "Cấu trúc bài", 2,
		"Mở bài dẫn dắt + nêu vấn đề, thân bài chia đoạn hợp lý, kết bài khép lại",
		[]string{"Mở bài giới thiệu được vấn đề/tác phẩm",
			"Thân bài chia đoạn theo ý, đoạn nào cũng có câu chủ đề",
			"Kết bài khẳng định lại ý chính, không cụt"}},
	{"dan-chung", "Dẫn chứng", 2,
		"Dẫn chứng cụ thể (chi tiết tác phẩm, ví dụ đời sống, số liệu) và có phân tích sau dẫn chứng",
		[]string{"Có dẫn chứng/ví dụ cụ thể, không nói chung chung",
			"Dẫn chứng đúng, tiêu biểu, gắn với luận điểm",
			"Sau dẫn chứng có câu phân tích ý nghĩa"}},
	{"dien-dat", "Diễn đạt & liên kết", 2,
		"Câu văn mạch lạc, từ nối hợp lý, không lặp từ/câu cụt, giọng văn phù hợp",
		[]string{"Câu văn rõ nghĩa, không cụt/lủng củng",
			"Có từ nối liên kết giữa các câu/đoạn (trước hết, bên cạnh đó, vì vậy…)",
			"Không lặp đi lặp lại một từ/một kiểu câu"}},
	{"chinh-ta", "Chính tả & trình bày", 1,
		"Ít lỗi chính tả, viết hoa/dấu câu đúng, trình bày đoạn rõ ràng",
		[]string{"Hầu như không sai chính tả",
			"Viết hoa đầu câu/tên riêng và dấu câu đúng",
			"Chia đoạn rõ, không viết một khối dài không ngắt"}},
}

func essayCriterionByID(id string) (EssayCriterion, bool) {
	for _, c := range essayCriteria {
		if c.ID == id {
			return c, true
		}
	}
	return EssayCriterion{}, false
}

// ---- Đề mẫu (tự biên soạn, học sinh cũng tự nhập đề khác được) ----

type EssayPrompt struct {
	ID    string `json:"id"`
	Kind  string `json:"kind"` // nghi-luan-xa-hoi | nghi-luan-van-hoc | doan-van
	Title string `json:"title"`
	Text  string `json:"text"`
	Words string `json:"words"` // độ dài gợi ý
}

var essayKindNames = map[string]string{
	"nghi-luan-xa-hoi":  "Nghị luận xã hội",
	"nghi-luan-van-hoc": "Nghị luận văn học",
	"doan-van":          "Đoạn văn (khoảng 200 chữ)",
}

var essayPrompts = []EssayPrompt{
	{"de-xh-01", "nghi-luan-xa-hoi", "Ý nghĩa của lòng biết ơn",
		"Viết bài văn nghị luận trình bày suy nghĩ của em về ý nghĩa của lòng biết ơn trong cuộc sống.", "400–600 chữ"},
	{"de-xh-02", "nghi-luan-xa-hoi", "Tác hại của việc nghiện điện thoại",
		"Viết bài văn nghị luận về tác hại của việc học sinh sử dụng điện thoại quá mức và cách khắc phục.", "400–600 chữ"},
	{"de-xh-03", "nghi-luan-xa-hoi", "Tinh thần vượt khó",
		"Viết bài văn nghị luận về vai trò của tinh thần vượt khó đối với học sinh trong học tập và cuộc sống.", "400–600 chữ"},
	{"de-xh-04", "nghi-luan-xa-hoi", "Bảo vệ môi trường sống quanh em",
		"Viết bài văn nghị luận trình bày suy nghĩ về trách nhiệm của học sinh trong việc bảo vệ môi trường.", "400–600 chữ"},
	{"de-vh-01", "nghi-luan-van-hoc", "Tình đồng chí trong bài thơ Đồng chí",
		"Phân tích tình đồng chí của người lính trong bài thơ \"Đồng chí\" của Chính Hữu.", "400–600 chữ"},
	{"de-vh-02", "nghi-luan-van-hoc", "Vẻ đẹp người lao động trong Đoàn thuyền đánh cá",
		"Cảm nhận của em về vẻ đẹp của người lao động và thiên nhiên trong bài thơ \"Đoàn thuyền đánh cá\" của Huy Cận.", "400–600 chữ"},
	{"de-vh-03", "nghi-luan-van-hoc", "Nhân vật ông Hai (Làng)",
		"Phân tích diễn biến tâm trạng của nhân vật ông Hai trong truyện ngắn \"Làng\" của Kim Lân.", "400–600 chữ"},
	{"de-dv-01", "doan-van", "Đoạn văn: vai trò của sách",
		"Viết đoạn văn (khoảng 200 chữ) trình bày suy nghĩ về vai trò của sách đối với học sinh.", "khoảng 200 chữ"},
	{"de-dv-02", "doan-van", "Đoạn văn: tình bạn đẹp",
		"Viết đoạn văn (khoảng 200 chữ) nêu suy nghĩ của em về một tình bạn đẹp.", "khoảng 200 chữ"},
	{"de-dv-03", "doan-van", "Đoạn văn: học từ thất bại",
		"Viết đoạn văn (khoảng 200 chữ) về bài học em rút ra từ một lần thất bại.", "khoảng 200 chữ"},
}

func essayPromptByID(id string) (EssayPrompt, bool) {
	for _, p := range essayPrompts {
		if p.ID == id {
			return p, true
		}
	}
	return EssayPrompt{}, false
}

// ---- Kết quả chấm + lịch sử lưu tiến độ ----

type CriterionScore struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Max     float64 `json:"max"`
	Score   float64 `json:"score"`
	Comment string  `json:"comment"`
}

type ParagraphTip struct {
	Paragraph int    `json:"paragraph"` // 1-based
	Tip       string `json:"tip"`
}

type EssayGrade struct {
	Source         string           `json:"source"` // gemini | offline
	Total10        float64          `json:"total10"`
	Criteria       []CriterionScore `json:"criteria"`
	Comment        string           `json:"comment"`
	Strengths      []string         `json:"strengths,omitempty"`
	Improvements   []string         `json:"improvements,omitempty"`
	ParagraphTips  []ParagraphTip   `json:"paragraph_tips,omitempty"`
	ImprovedEssay  string           `json:"improved_essay,omitempty"`
	Checks         []string         `json:"checks,omitempty"` // kiểm tra cơ bản offline
	WordCount      int              `json:"word_count"`
	SentenceCount  int              `json:"sentence_count"`
	ParagraphCount int              `json:"paragraph_count"`
	Note           string           `json:"note,omitempty"`
}

type EssayRec struct {
	ID        string     `json:"id"`
	Kind      string     `json:"kind"`
	Prompt    string     `json:"prompt"`
	Essay     string     `json:"essay"`
	Grade     EssayGrade `json:"grade"`
	CreatedAt time.Time  `json:"created_at"`
}

// ---- Phân tích cơ bản (offline) ----

var (
	reSentenceEnd = regexp.MustCompile(`[.!?…]+`)
	reMultiSpace  = regexp.MustCompile(`[ \t]{2,}`)
)

func splitParagraphs(essay string) []string {
	var out []string
	for _, p := range strings.Split(strings.ReplaceAll(essay, "\r\n", "\n"), "\n") {
		if strings.TrimSpace(p) != "" {
			out = append(out, strings.TrimSpace(p))
		}
	}
	if len(out) == 0 && strings.TrimSpace(essay) != "" {
		out = []string{strings.TrimSpace(essay)}
	}
	return out
}

func countSentences(essay string) int {
	n := 0
	for _, part := range reSentenceEnd.Split(essay, -1) {
		if len(strings.Fields(part)) >= 2 {
			n++
		}
	}
	return n
}

// countMarkers đếm số lần xuất hiện các cụm dấu hiệu (không phân biệt hoa/thường).
func countMarkers(lower string, markers []string) int {
	n := 0
	for _, m := range markers {
		n += strings.Count(lower, m)
	}
	return n
}

var (
	connectors = []string{"trước hết", "đầu tiên", "thứ nhất", "thứ hai", "bên cạnh đó",
		"ngoài ra", "hơn nữa", "tuy nhiên", "mặt khác", "vì vậy", "do đó", "bởi vậy",
		"thế nhưng", "đặc biệt", "tóm lại", "như vậy", "có thể nói", "thật vậy"}
	evidenceMarkers = []string{"ví dụ", "chẳng hạn", "dẫn chứng", "tiêu biểu", "cụ thể là",
		"theo ", "số liệu", "thống kê", "trong tác phẩm", "chi tiết", "hình ảnh",
		"câu thơ", "nhân vật", "minh chứng"}
	analysisMarkers = []string{"điều đó cho thấy", "qua đó", "ý nghĩa", "thể hiện",
		"khẳng định", "bài học", "nhận thức", "giúp em hiểu", "là minh chứng"}
	introMarkers = []string{"trong cuộc sống", "từ lâu", "ai cũng", "mỗi người",
		"đề cập", "vấn đề", "tác phẩm", "bài thơ", "truyện ngắn"}
	conclusionMarkers = []string{"tóm lại", "như vậy", "kết lại", "có thể khẳng định",
		"qua đó em", "bản thân em", "em sẽ", "chúng ta cần", "mỗi học sinh cần"}
	// Lỗi chính tả/dùng từ hay gặp ở học sinh (chỉ gợi ý kiểm tra lại).
	commonTypos = map[string]string{
		"sảy ra": "xảy ra", "xẩy ra": "xảy ra", "chẳn hạn": "chẳng hạn",
		"dành dụm": "dành dụm (kiểm tra: dành/giữ)", "giành giật": "giành giật (kiểm tra: giành)",
		"chung qui": "chung quy", "xum họp": "sum họp", "sáng lạng": "sáng lạn",
		"chín mùi": "chín muồi", "vô hình chung": "vô hình trung",
		"yếu điểm":      "yếu điểm = điểm quan trọng, nếu muốn nói điểm yếu hãy dùng 'điểm yếu'",
		"điểm yếu điểm": "điểm yếu", "bàng quang": "bàng quan (nếu nói thái độ thờ ơ)",
		"chấp bút": "chắp bút (nếu nói cùng viết)", "sáp nhập": "sáp nhập (kiểm tra: sáp/sát)",
	}
)

// spellingIssues: kiểm tra trình bày cơ bản, trả danh sách mô tả lỗi.
func spellingIssues(essay string) []string {
	var issues []string
	lower := strings.ToLower(essay)
	for wrong, right := range commonTypos {
		if strings.Contains(lower, wrong) {
			issues = append(issues, fmt.Sprintf("Kiểm tra cụm \"%s\" — có thể phải viết là \"%s\"", wrong, right))
		}
	}
	// Lặp từ liên tiếp (vd "là là", "của của") — trừ vài từ lặp hợp lệ.
	words := strings.Fields(lower)
	repeatOK := map[string]bool{"xa": true, "dần": true, "nhẹ": true, "đều": true, "mãi": true, "luôn": true}
	seenRepeat := map[string]bool{}
	for i := 1; i < len(words); i++ {
		w := strings.Trim(words[i], ".,;:!?…\"'()")
		prev := strings.Trim(words[i-1], ".,;:!?…\"'()")
		if w != "" && w == prev && !repeatOK[w] && !seenRepeat[w] {
			seenRepeat[w] = true
			issues = append(issues, fmt.Sprintf("Lặp từ \"%s %s\" — kiểm tra lại", prev, w))
		}
	}
	// Câu không viết hoa đầu câu (sau dấu chấm).
	runes := []rune(essay)
	lowerStarts := 0
	for i := 0; i+2 < len(runes); i++ {
		if (runes[i] == '.' || runes[i] == '!' || runes[i] == '?') && runes[i+1] == ' ' &&
			unicode.IsLower(runes[i+2]) {
			lowerStarts++
		}
	}
	if lowerStarts > 0 {
		issues = append(issues, fmt.Sprintf("Có %d chỗ sau dấu chấm chưa viết hoa đầu câu", lowerStarts))
	}
	if reMultiSpace.MatchString(essay) {
		issues = append(issues, "Có chỗ thừa khoảng trắng đôi")
	}
	trimmed := strings.TrimSpace(essay)
	if trimmed != "" && !strings.ContainsRune(".!?…\"”", []rune(trimmed)[len([]rune(trimmed))-1]) {
		issues = append(issues, "Bài chưa kết thúc bằng dấu chấm câu")
	}
	sort.Strings(issues)
	return issues
}

func clampScore(v, max float64) float64 {
	if v < 0 {
		v = 0
	}
	if v > max {
		v = max
	}
	return round2(v)
}

// gradeEssayOffline: chấm gợi ý không cần mạng/key. Điểm suy từ dấu hiệu
// đo được (độ dài, số đoạn/câu, từ nối, dấu hiệu dẫn chứng/phân tích,
// lỗi trình bày) trộn với rubric tự chấm của học sinh nếu có tick
// (selfRubric: criterionID -> danh sách tick đạt theo đúng thứ tự Rubric).
// Đây là điểm THAM KHẢO để tự sửa bài, không thay giáo viên/AI đọc hiểu.
func gradeEssayOffline(kind, prompt, essay string, selfRubric map[string][]bool) EssayGrade {
	paras := splitParagraphs(essay)
	words := strings.Fields(essay)
	wordCount := len(words)
	sentences := countSentences(essay)
	lower := strings.ToLower(essay)

	targetMin, targetMax := 350, 700
	if kind == "doan-van" {
		targetMin, targetMax = 150, 280
	}
	lengthRatio := float64(wordCount) / float64(targetMin)
	if lengthRatio > 1 {
		lengthRatio = 1
	}
	nConn := countMarkers(lower, connectors)
	nEvidence := countMarkers(lower, evidenceMarkers)
	nAnalysis := countMarkers(lower, analysisMarkers)
	hasIntro := len(paras) > 0 && (countMarkers(strings.ToLower(paras[0]), introMarkers) > 0 || len(strings.Fields(paras[0])) >= 25)
	hasConclusion := len(paras) > 0 && countMarkers(strings.ToLower(paras[len(paras)-1]), conclusionMarkers) > 0
	issues := spellingIssues(essay)

	// Điểm heuristic theo tỉ lệ 0..1 cho từng tiêu chí.
	ratio := map[string]float64{}
	// Nội dung: độ dài đủ + có phân tích + câu văn đủ dài trung bình.
	avgSentLen := 0.0
	if sentences > 0 {
		avgSentLen = float64(wordCount) / float64(sentences)
	}
	ratio["noi-dung"] = 0.45*lengthRatio + 0.3*minF(1, float64(nAnalysis)/3) +
		0.25*minF(1, avgSentLen/14)
	// Cấu trúc: số đoạn + mở/kết.
	wantParas := 4.0
	if kind == "doan-van" {
		wantParas = 1
	}
	paraRatio := minF(1, float64(len(paras))/wantParas)
	if kind == "doan-van" && len(paras) > 2 {
		paraRatio = 0.6 // đoạn văn mà chia nhiều đoạn là sai dạng
	}
	ratio["cau-truc"] = 0.5*paraRatio + boolF(hasIntro)*0.25 + boolF(hasConclusion)*0.25
	// Dẫn chứng: dấu hiệu dẫn chứng + phân tích kèm theo.
	ratio["dan-chung"] = 0.65*minF(1, float64(nEvidence)/4) + 0.35*minF(1, float64(nAnalysis)/3)
	// Diễn đạt: từ nối + độ dài câu vừa phải.
	sentLenScore := 1.0
	if avgSentLen > 0 && (avgSentLen < 7 || avgSentLen > 32) {
		sentLenScore = 0.55
	}
	ratio["dien-dat"] = 0.6*minF(1, float64(nConn)/5) + 0.4*sentLenScore
	// Chính tả: trừ theo số lỗi trình bày phát hiện.
	ratio["chinh-ta"] = 1 - minF(0.8, float64(len(issues))*0.18)

	comments := map[string]string{
		"noi-dung":  fmt.Sprintf("Bài dài %d chữ (gợi ý %d–%d), %d câu; dấu hiệu phân tích/bình luận: %d chỗ. Điểm offline chỉ đo dấu hiệu bề mặt — nội dung sâu cần giáo viên hoặc Gemini đọc.", wordCount, targetMin, targetMax, sentences, nAnalysis),
		"cau-truc":  fmt.Sprintf("Bài có %d đoạn; mở bài %s, kết bài %s.", len(paras), yesNo(hasIntro, "có dấu hiệu dẫn dắt", "chưa rõ phần dẫn dắt"), yesNo(hasConclusion, "có dấu hiệu khép lại", "chưa thấy câu khép lại/khẳng định")),
		"dan-chung": fmt.Sprintf("Phát hiện %d dấu hiệu dẫn chứng/ví dụ (ví dụ, chẳng hạn, chi tiết, nhân vật…) và %d chỗ phân tích sau dẫn chứng.", nEvidence, nAnalysis),
		"dien-dat":  fmt.Sprintf("Từ nối liên kết: %d chỗ; độ dài câu trung bình %.0f chữ/câu (vừa phải khoảng 12–25).", nConn, avgSentLen),
		"chinh-ta":  fmt.Sprintf("Kiểm tra trình bày cơ bản phát hiện %d điểm cần xem lại (chi tiết ở mục kiểm tra).", len(issues)),
	}

	g := EssayGrade{Source: "offline", WordCount: wordCount, SentenceCount: sentences,
		ParagraphCount: len(paras),
		Note: "Chấm offline theo rubric tự chấm + kiểm tra độ dài/cấu trúc cơ bản (không có API key Gemini). " +
			"Điểm là tham khảo để tự sửa bài; nhập API key Gemini ở mục Trợ lý AI để được chấm sâu từng tiêu chí."}
	total := 0.0
	for _, c := range essayCriteria {
		r := ratio[c.ID]
		if ticks, ok := selfRubric[c.ID]; ok && len(ticks) > 0 {
			achieved := 0
			for _, t := range ticks {
				if t {
					achieved++
				}
			}
			selfRatio := float64(achieved) / float64(len(c.Rubric))
			r = 0.6*r + 0.4*selfRatio // trộn tự chấm 40%
			comments[c.ID] += fmt.Sprintf(" Tự chấm rubric: đạt %d/%d mục.", achieved, len(c.Rubric))
		}
		score := clampScore(r*c.Max, c.Max)
		total += score
		g.Criteria = append(g.Criteria, CriterionScore{c.ID, c.Name, c.Max, score, comments[c.ID]})
	}
	// Bài ngắn hơn gợi ý thì trần điểm giảm theo tỉ lệ độ dài, tránh
	// bài 250 chữ đạt điểm gần tuyệt đối chỉ nhờ dấu hiệu bề mặt.
	if wordCount < targetMin {
		capTotal := 5 + 4*float64(wordCount)/float64(targetMin)
		if total > capTotal {
			scale := capTotal / total
			total = 0
			for i := range g.Criteria {
				g.Criteria[i].Score = clampScore(g.Criteria[i].Score*scale, g.Criteria[i].Max)
				total += g.Criteria[i].Score
			}
		}
	}
	g.Total10 = round2(total)

	// Kiểm tra cơ bản + gợi ý sửa từng đoạn.
	if wordCount < targetMin {
		g.Checks = append(g.Checks, fmt.Sprintf("Bài hơi ngắn: %d chữ, nên viết khoảng %d–%d chữ cho dạng này.", wordCount, targetMin, targetMax))
	} else if wordCount > targetMax+150 {
		g.Checks = append(g.Checks, fmt.Sprintf("Bài khá dài: %d chữ (gợi ý %d–%d) — cân nhắc cắt ý lặp.", wordCount, targetMin, targetMax))
	} else {
		g.Checks = append(g.Checks, fmt.Sprintf("Độ dài đạt gợi ý: %d chữ (%d–%d).", wordCount, targetMin, targetMax))
	}
	if kind != "doan-van" && len(paras) < 3 {
		g.Checks = append(g.Checks, "Bài nghị luận nên có ít nhất 3 đoạn (mở – thân – kết), tốt hơn là 4–5 đoạn.")
	}
	if kind == "doan-van" && len(paras) > 1 {
		g.Checks = append(g.Checks, "Đoạn văn khoảng 200 chữ thường viết thành MỘT đoạn; bài đang chia "+fmt.Sprint(len(paras))+" đoạn.")
	}
	if nEvidence == 0 {
		g.Checks = append(g.Checks, "Chưa thấy dấu hiệu dẫn chứng/ví dụ cụ thể — bổ sung ví dụ đời sống hoặc chi tiết tác phẩm.")
	}
	if nConn < 2 {
		g.Checks = append(g.Checks, "Ít từ nối liên kết — thêm: trước hết, bên cạnh đó, tuy nhiên, vì vậy, tóm lại…")
	}
	g.Checks = append(g.Checks, issues...)

	for i, p := range paras {
		pw := len(strings.Fields(p))
		tip := ""
		switch {
		case i == 0 && kind != "doan-van" && !hasIntro:
			tip = "Đoạn mở: thêm câu dẫn dắt và nêu rõ vấn đề/luận điểm sẽ bàn."
		case i == len(paras)-1 && len(paras) > 1 && !hasConclusion:
			tip = "Đoạn kết: khẳng định lại ý chính và rút bài học/liên hệ bản thân (tóm lại, qua đó em…)."
		case pw < 35 && kind != "doan-van":
			tip = fmt.Sprintf("Đoạn này ngắn (%d chữ) — bổ sung ý phân tích hoặc dẫn chứng, hoặc gộp với đoạn kề.", pw)
		case pw > 220:
			tip = fmt.Sprintf("Đoạn này dài (%d chữ) — tách thành hai đoạn theo hai ý để dễ theo dõi.", pw)
		case countMarkers(strings.ToLower(p), evidenceMarkers) == 0 && i > 0 && i < len(paras)-1:
			tip = "Đoạn thân bài chưa có dẫn chứng/ví dụ — thêm một ví dụ cụ thể rồi phân tích ý nghĩa của nó."
		default:
			tip = "Đoạn ổn về độ dài; đọc lại xem câu chủ đề có rõ và các câu sau có bám câu chủ đề không."
		}
		g.ParagraphTips = append(g.ParagraphTips, ParagraphTip{i + 1, tip})
	}

	g.Comment = "Điểm offline tham khảo " + fmt.Sprintf("%.1f/10", g.Total10) +
		". Hãy tự tick rubric thật trung thực, sửa theo gợi ý từng đoạn rồi chấm lại; " +
		"có API key Gemini sẽ được nhận xét sâu và bài mẫu cải thiện."
	g.ImprovedEssay = offlineImprovedSkeleton(kind, prompt)
	return g
}

func offlineImprovedSkeleton(kind, prompt string) string {
	if kind == "doan-van" {
		return "[Khung đoạn văn mẫu cải thiện — offline không viết thay bài]\n" +
			"Câu chủ đề nêu ý chính về đề bài. → 2–3 câu triển khai: giải thích + ví dụ cụ thể. " +
			"→ Câu phân tích ý nghĩa/bài học. → Câu kết khẳng định lại ý chính. " +
			"Giữ một đoạn duy nhất khoảng 200 chữ, dùng từ nối: trước hết, bên cạnh đó, vì vậy."
	}
	return "[Khung bài mẫu cải thiện — offline không viết thay bài]\n" +
		"Mở bài: dẫn dắt + giới thiệu vấn đề của đề. Thân bài: đoạn 1 giải thích/khái niệm, " +
		"đoạn 2 phân tích ý chính kèm dẫn chứng cụ thể, đoạn 3 mở rộng/phản đề hoặc liên hệ thực tế. " +
		"Kết bài: khẳng định lại luận điểm + bài học cho bản thân. " +
		"Đề: " + prompt
}

func minF(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
func boolF(b bool) float64 {
	if b {
		return 1
	}
	return 0
}
func yesNo(b bool, y, n string) string {
	if b {
		return y
	}
	return n
}

// ---- Chấm bằng Gemini ----

func essayGeminiPrompt(kind, prompt, essay string) string {
	var crit strings.Builder
	for _, c := range essayCriteria {
		fmt.Fprintf(&crit, "- %s (%s): tối đa %.0f điểm. %s\n", c.ID, c.Name, c.Max, c.Desc)
	}
	kindName := essayKindNames[kind]
	if kindName == "" {
		kindName = "Bài văn nghị luận"
	}
	return fmt.Sprintf(`Bạn là giáo viên Ngữ văn lớp 9 tại Việt Nam, chấm bài ôn thi vào lớp 10.
Dạng bài: %s.
Đề bài: %s

Tiêu chí chấm (thang 10):
%s
Bài làm của học sinh (giữa hai dòng ---):
---
%s
---

Hãy chấm nghiêm túc nhưng khích lệ, chỉ dựa trên bài làm. Chỉ trả về JSON thuần (không markdown), đúng cấu trúc:
{"criteria":[{"id":"noi-dung","score":2.5,"comment":"nhận xét ngắn gọn tiếng Việt"}, ... đủ 5 tiêu chí theo đúng id ở trên, score không vượt tối đa],
"comment":"nhận xét chung 2-4 câu",
"strengths":["điểm mạnh 1","điểm mạnh 2"],
"improvements":["điểm cần sửa 1","điểm cần sửa 2"],
"paragraph_tips":[{"paragraph":1,"tip":"gợi ý sửa đoạn 1 cụ thể"}, ... cho từng đoạn của bài],
"improved_essay":"bài mẫu cải thiện viết lại từ chính ý của học sinh, giữ độ dài tương đương, sửa lỗi và nâng diễn đạt (không viết bài hoàn toàn khác)"}`,
		kindName, prompt, crit.String(), essay)
}

// parseEssayGradeJSON đọc JSON Gemini trả về, kẹp điểm theo tối đa từng
// tiêu chí, bổ sung tiêu chí thiếu (0 điểm + ghi chú), tự tính tổng.
func parseEssayGradeJSON(text, essay string) (EssayGrade, error) {
	text = strings.TrimSpace(text)
	if i := strings.Index(text, "{"); i >= 0 {
		text = text[i:]
	}
	if j := strings.LastIndex(text, "}"); j >= 0 {
		text = text[:j+1]
	}
	var raw struct {
		Criteria []struct {
			ID      string  `json:"id"`
			Score   float64 `json:"score"`
			Comment string  `json:"comment"`
		} `json:"criteria"`
		Comment       string         `json:"comment"`
		Strengths     []string       `json:"strengths"`
		Improvements  []string       `json:"improvements"`
		ParagraphTips []ParagraphTip `json:"paragraph_tips"`
		ImprovedEssay string         `json:"improved_essay"`
	}
	if err := json.Unmarshal([]byte(text), &raw); err != nil {
		return EssayGrade{}, errors.New("Gemini trả về không đúng định dạng chấm bài, thử chấm lại")
	}
	byID := map[string]struct {
		Score   float64
		Comment string
	}{}
	for _, c := range raw.Criteria {
		byID[c.ID] = struct {
			Score   float64
			Comment string
		}{c.Score, c.Comment}
	}
	g := EssayGrade{Source: "gemini", Comment: raw.Comment, Strengths: raw.Strengths,
		Improvements: raw.Improvements, ParagraphTips: raw.ParagraphTips,
		ImprovedEssay:  raw.ImprovedEssay,
		WordCount:      len(strings.Fields(essay)),
		SentenceCount:  countSentences(essay),
		ParagraphCount: len(splitParagraphs(essay)),
		Note:           "Điểm do Gemini chấm theo tiêu chí — tham khảo để sửa bài, không thay điểm của giáo viên."}
	total := 0.0
	for _, c := range essayCriteria {
		got, ok := byID[c.ID]
		score, comment := 0.0, "Gemini không chấm tiêu chí này — chấm lại để có đủ nhận xét."
		if ok {
			score = clampScore(got.Score, c.Max)
			comment = got.Comment
		}
		total += score
		g.Criteria = append(g.Criteria, CriterionScore{c.ID, c.Name, c.Max, score, comment})
	}
	g.Total10 = round2(total)
	if g.Comment == "" && len(raw.Criteria) == 0 {
		return EssayGrade{}, errors.New("Gemini không trả về kết quả chấm, thử lại sau")
	}
	return g, nil
}

func geminiGradeEssay(apiKey, model, kind, prompt, essay string) (EssayGrade, error) {
	return gradeEssayAI(aiClient{Mode: "own", APIKey: apiKey, Model: model}, kind, prompt, essay)
}

func gradeEssayAI(c aiClient, kind, prompt, essay string) (EssayGrade, error) {
	text, err := c.call("grade-essay", essayGeminiPrompt(kind, prompt, essay), 0.4)
	if err != nil {
		return EssayGrade{}, err
	}
	return parseEssayGradeJSON(text, essay)
}

// ---- Luyện nói tiếng Anh ----

type SpeakingItem struct {
	ID    string `json:"id"`
	Topic string `json:"topic"`
	Title string `json:"title"`
	Text  string `json:"text"`
	VI    string `json:"vi"` // nghĩa tiếng Việt tham khảo
}

// Câu/đoạn mẫu tự biên soạn theo chủ đề lớp 9 (dùng chung Windows/Android).
var speakingItems = []SpeakingItem{
	{"spk-01", "Trường học", "My school", "My school is not far from my house, so I usually walk there with my friends.", "Trường em không xa nhà nên em thường đi bộ tới trường cùng bạn."},
	{"spk-02", "Trường học", "Favourite subject", "English is my favourite subject because it helps me talk to people from other countries.", "Tiếng Anh là môn em thích nhất vì giúp em nói chuyện với người nước ngoài."},
	{"spk-03", "Trường học", "After school", "After school, I often play football with my classmates in the school yard.", "Sau giờ học, em thường đá bóng với bạn cùng lớp ở sân trường."},
	{"spk-04", "Trường học", "Exam preparation", "I am preparing for the entrance exam, so I study a little every day.", "Em đang ôn thi vào lớp mười nên ngày nào em cũng học một ít."},
	{"spk-05", "Gia đình", "My family", "There are four people in my family: my parents, my younger sister and me.", "Gia đình em có bốn người: bố mẹ, em gái và em."},
	{"spk-06", "Gia đình", "Weekend at home", "At the weekend, my family often cooks together and watches a film in the evening.", "Cuối tuần, gia đình em thường nấu ăn cùng nhau và xem phim vào buổi tối."},
	{"spk-07", "Gia đình", "Helping parents", "I help my mother wash the dishes and clean the house every day.", "Em giúp mẹ rửa bát và dọn nhà mỗi ngày."},
	{"spk-08", "Sở thích", "Reading books", "I love reading books because every story teaches me something new about life.", "Em thích đọc sách vì mỗi câu chuyện dạy em điều mới về cuộc sống."},
	{"spk-09", "Sở thích", "Music", "Listening to music helps me relax after a long day at school.", "Nghe nhạc giúp em thư giãn sau một ngày dài ở trường."},
	{"spk-10", "Sở thích", "Playing sports", "Playing sports keeps me healthy and makes me feel happy and strong.", "Chơi thể thao giúp em khỏe mạnh, vui vẻ và mạnh mẽ."},
	{"spk-11", "Môi trường", "Protecting the environment", "We should protect the environment by planting more trees and saving water.", "Chúng ta nên bảo vệ môi trường bằng cách trồng thêm cây và tiết kiệm nước."},
	{"spk-12", "Môi trường", "Plastic bags", "Using fewer plastic bags is a simple way to keep our town clean.", "Dùng ít túi ni lông hơn là cách đơn giản để giữ thị trấn sạch đẹp."},
	{"spk-13", "Môi trường", "Clean air", "Trees give us clean air and shade on hot summer days.", "Cây xanh cho chúng ta không khí sạch và bóng mát vào những ngày hè nóng."},
	{"spk-14", "Công nghệ", "The Internet", "The Internet helps students find information and learn new skills quickly.", "Internet giúp học sinh tìm thông tin và học kỹ năng mới nhanh chóng."},
	{"spk-15", "Công nghệ", "Smartphones", "Smartphones are useful, but we should not spend too much time on them.", "Điện thoại thông minh rất hữu ích, nhưng chúng ta không nên dùng quá nhiều."},
	{"spk-16", "Công nghệ", "Online learning", "Online lessons allow me to review difficult topics at home.", "Bài học trực tuyến giúp em ôn lại những chủ đề khó ở nhà."},
	{"spk-17", "Quê hương", "My hometown", "My hometown is a small town with green fields and friendly people.", "Quê em là một thị trấn nhỏ với cánh đồng xanh và những người thân thiện."},
	{"spk-18", "Quê hương", "Tet holiday", "During Tet, families gather together, cook special food and visit relatives.", "Dịp Tết, các gia đình sum họp, nấu món ăn đặc biệt và thăm họ hàng."},
	{"spk-19", "Quê hương", "Traffic in the city", "Traffic in big cities is busy, so people should drive carefully.", "Giao thông ở thành phố lớn rất đông, nên mọi người cần lái xe cẩn thận."},
	{"spk-20", "Ước mơ", "My dream job", "In the future, I want to become a teacher and help children love learning.", "Tương lai em muốn trở thành giáo viên và giúp trẻ em yêu việc học."},
	{"spk-21", "Ước mơ", "Learning English", "If I speak English well, I will have more chances to study abroad.", "Nếu em nói tiếng Anh tốt, em sẽ có nhiều cơ hội du học hơn."},
	{"spk-22", "Sức khỏe", "Healthy habits", "Eating vegetables, drinking enough water and sleeping early keep us healthy.", "Ăn rau, uống đủ nước và ngủ sớm giúp chúng ta khỏe mạnh."},
	{"spk-23", "Sức khỏe", "Morning exercise", "I get up early and do exercise in the park every morning.", "Em dậy sớm và tập thể dục ở công viên mỗi buổi sáng."},
	{"spk-24", "Du lịch", "A trip to the beach", "Last summer, my family travelled to the beach and swam in the clear blue sea.", "Mùa hè trước, gia đình em đi biển và bơi trong làn nước xanh trong."},
}

func speakingItemByID(id string) (SpeakingItem, bool) {
	for _, it := range speakingItems {
		if it.ID == id {
			return it, true
		}
	}
	return SpeakingItem{}, false
}

type SpeakingWord struct {
	Word    string `json:"word"`
	Correct bool   `json:"correct"`
}

type SpeakingResult struct {
	Percent       int            `json:"percent"`
	CorrectWords  int            `json:"correct_words"`
	TotalWords    int            `json:"total_words"`
	Words         []SpeakingWord `json:"words"`          // từng từ mẫu đúng/sai
	PracticeWords []string       `json:"practice_words"` // từ cần luyện lại
	ExtraWords    []string       `json:"extra_words,omitempty"`
	Heard         string         `json:"heard"`
	Comment       string         `json:"comment"`
}

type SpeakingRec struct {
	ItemID  string    `json:"item_id"`
	Topic   string    `json:"topic"`
	Percent int       `json:"percent"`
	Heard   string    `json:"heard"`
	At      time.Time `json:"at"`
}

// expandContractions: "don't" -> "do not" để so khớp công bằng khi máy
// nhận dạng trả dạng đầy đủ hoặc rút gọn.
var contractions = map[string]string{
	"don't": "do not", "doesn't": "does not", "didn't": "did not",
	"can't": "cannot", "won't": "will not", "isn't": "is not",
	"aren't": "are not", "i'm": "i am", "it's": "it is",
	"i've": "i have", "we're": "we are", "they're": "they are",
	"i'll": "i will", "you're": "you are", "that's": "that is",
	"there's": "there is", "let's": "let us", "couldn't": "could not",
	"shouldn't": "should not", "wouldn't": "would not", "haven't": "have not",
}

func speakingWords(s string) []string {
	var out []string
	for _, w := range normalizeWords(s) {
		w = strings.Trim(w, "'")
		if exp, ok := contractions[w]; ok {
			out = append(out, strings.Fields(exp)...)
		} else if w != "" {
			out = append(out, w)
		}
	}
	return out
}

// scorePronunciation so khớp dãy từ mẫu với văn bản nhận dạng bằng LCS,
// truy vết để biết từng từ mẫu đúng hay bị bỏ/sai, từ thừa là phần còn lại.
func scorePronunciation(target, heard string) SpeakingResult {
	want, got := speakingWords(target), speakingWords(heard)
	res := SpeakingResult{TotalWords: len(want), Heard: strings.TrimSpace(heard)}
	if len(want) == 0 {
		res.Comment = "Chưa có câu mẫu để chấm."
		return res
	}
	dp := make([][]int, len(want)+1)
	for i := range dp {
		dp[i] = make([]int, len(got)+1)
	}
	for i := 1; i <= len(want); i++ {
		for j := 1; j <= len(got); j++ {
			if want[i-1] == got[j-1] {
				dp[i][j] = dp[i-1][j-1] + 1
			} else if dp[i-1][j] >= dp[i][j-1] {
				dp[i][j] = dp[i-1][j]
			} else {
				dp[i][j] = dp[i][j-1]
			}
		}
	}
	correct := make([]bool, len(want))
	usedGot := make([]bool, len(got))
	i, j := len(want), len(got)
	for i > 0 && j > 0 {
		if want[i-1] == got[j-1] {
			correct[i-1] = true
			usedGot[j-1] = true
			i--
			j--
		} else if dp[i-1][j] >= dp[i][j-1] {
			i--
		} else {
			j--
		}
	}
	for k, w := range want {
		res.Words = append(res.Words, SpeakingWord{w, correct[k]})
		if correct[k] {
			res.CorrectWords++
		} else {
			res.PracticeWords = append(res.PracticeWords, w)
		}
	}
	for k, w := range got {
		if !usedGot[k] {
			res.ExtraWords = append(res.ExtraWords, w)
		}
	}
	res.Percent = int(round2(float64(res.CorrectWords)/float64(len(want))*100) + 0.5)
	switch {
	case res.Percent >= 90:
		res.Comment = "Phát âm rất tốt! Nghe TTS một lần nữa rồi thử câu khó hơn."
	case res.Percent >= 70:
		res.Comment = "Khá tốt — luyện lại các từ đỏ bên dưới, đọc chậm từng từ rồi đọc cả câu."
	case res.Percent >= 40:
		res.Comment = "Đang tiến bộ — nghe TTS đọc mẫu, đọc theo từng cụm ngắn rồi ghi âm lại."
	default:
		res.Comment = "Chưa khớp nhiều — nghe TTS chậm, đọc to rõ từng từ, kiểm tra micro và tiếng ồn xung quanh."
	}
	if res.PracticeWords == nil {
		res.PracticeWords = []string{}
	}
	return res
}

// ---- Handlers ----

func (a *App) essayPromptsList(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	client := aiClientOf(a.store)
	a.mu.Unlock()
	writeJSON(w, map[string]any{"criteria": essayCriteria, "prompts": essayPrompts,
		"kinds": essayKindNames, "gemini_set": client.ready(), "ai_mode": client.Mode,
		"note": "Có AI (key riêng hoặc máy chủ QuangDev, mục Trợ lý AI) + mạng: chấm sâu từng tiêu chí. " +
			"Chưa cấu hình AI: chấm offline theo rubric tự chấm + kiểm tra độ dài/cấu trúc cơ bản."})
}

func (a *App) essayGrade(w http.ResponseWriter, r *http.Request) {
	var in struct {
		StudentID  string            `json:"student_id"`
		Kind       string            `json:"kind"`
		PromptID   string            `json:"prompt_id"`
		Prompt     string            `json:"prompt"`
		Essay      string            `json:"essay"`
		Mode       string            `json:"mode"` // auto | gemini | offline
		SelfRubric map[string][]bool `json:"self_rubric"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, "Dữ liệu gửi lên không đọc được")
		return
	}
	essay := strings.TrimSpace(in.Essay)
	if len([]rune(essay)) > 20000 {
		writeErr(w, 400, "Bài văn quá dài (tối đa 20.000 ký tự) — rút gọn rồi chấm lại")
		return
	}
	if len(strings.Fields(essay)) < 30 {
		writeErr(w, 400, "Bài còn quá ngắn (dưới 30 chữ) — viết thêm rồi chấm nhé")
		return
	}
	prompt := strings.TrimSpace(in.Prompt)
	kind := in.Kind
	if p, ok := essayPromptByID(in.PromptID); ok {
		if prompt == "" {
			prompt = p.Text
		}
		if kind == "" {
			kind = p.Kind
		}
	}
	if prompt == "" {
		writeErr(w, 400, "Chọn đề mẫu hoặc tự nhập đề bài")
		return
	}
	if essayKindNames[kind] == "" {
		kind = "nghi-luan-xa-hoi"
	}
	mode := in.Mode
	if mode == "" {
		mode = "auto"
	}

	a.mu.Lock()
	client := aiClientOf(a.store)
	a.mu.Unlock()

	var grade EssayGrade
	switch {
	case mode == "offline":
		grade = gradeEssayOffline(kind, prompt, essay, in.SelfRubric)
	case mode == "gemini" && !client.ready():
		writeErr(w, 400, "Chưa cấu hình AI nên chưa chấm bằng AI được. "+
			client.notReadyMsg()+" Hoặc bấm Chấm offline theo rubric để chấm không cần mạng.")
		return
	case mode == "gemini" || (mode == "auto" && client.ready()):
		g, err := gradeEssayAI(client, kind, prompt, essay)
		if err != nil {
			writeErr(w, 502, err.Error()+" — kiểm tra cấu hình AI/mạng rồi thử lại, hoặc chấm offline theo rubric.")
			return
		}
		grade = g
	default: // auto + chưa cấu hình AI
		grade = gradeEssayOffline(kind, prompt, essay, in.SelfRubric)
	}

	rec := EssayRec{ID: randID("van-"), Kind: kind, Prompt: prompt, Essay: essay,
		Grade: grade, CreatedAt: time.Now()}
	saved := false
	if in.StudentID != "" {
		a.mu.Lock()
		if a.studentByID(in.StudentID) != nil {
			if a.store.EssayLog == nil {
				a.store.EssayLog = map[string][]EssayRec{}
			}
			a.store.EssayLog[in.StudentID] = append(a.store.EssayLog[in.StudentID], rec)
			if n := len(a.store.EssayLog[in.StudentID]); n > 100 {
				a.store.EssayLog[in.StudentID] = a.store.EssayLog[in.StudentID][n-100:]
			}
			a.saveLocked()
			saved = true
		}
		a.mu.Unlock()
	}
	writeJSON(w, map[string]any{"grade": grade, "record_id": rec.ID, "saved": saved,
		"gemini_set": client.ready(), "ai_mode": client.Mode})
}

func (a *App) essayHistory(w http.ResponseWriter, r *http.Request) {
	studentID := r.URL.Query().Get("student_id")
	a.mu.Lock()
	defer a.mu.Unlock()
	recs := a.store.EssayLog[studentID]
	out := make([]EssayRec, 0, len(recs))
	for i := len(recs) - 1; i >= 0; i-- { // mới nhất trước
		out = append(out, recs[i])
	}
	writeJSON(w, map[string]any{"history": out})
}

func (a *App) essayDelete(w http.ResponseWriter, r *http.Request) {
	var in struct {
		StudentID string `json:"student_id"`
		ID        string `json:"id"`
	}
	readJSON(r, &in)
	a.mu.Lock()
	defer a.mu.Unlock()
	var kept []EssayRec
	for _, rec := range a.store.EssayLog[in.StudentID] {
		if rec.ID != in.ID {
			kept = append(kept, rec)
		}
	}
	if a.store.EssayLog == nil {
		a.store.EssayLog = map[string][]EssayRec{}
	}
	a.store.EssayLog[in.StudentID] = kept
	a.saveLocked()
	writeJSON(w, map[string]any{"ok": true})
}

func (a *App) speakingList(w http.ResponseWriter, r *http.Request) {
	studentID := r.URL.Query().Get("student_id")
	a.mu.Lock()
	defer a.mu.Unlock()
	topics := []string{}
	seen := map[string]bool{}
	for _, it := range speakingItems {
		if !seen[it.Topic] {
			seen[it.Topic] = true
			topics = append(topics, it.Topic)
		}
	}
	history := a.store.SpeakingLog[studentID]
	if history == nil {
		history = []SpeakingRec{}
	}
	writeJSON(w, map[string]any{"items": speakingItems, "topics": topics, "history": history,
		"note": "Quyền micro chỉ xin khi bấm Ghi âm. App không lưu bản ghi; giọng nói chỉ đi tới " +
			"dịch vụ nhận dạng của trình duyệt/Android (thường cần mạng), máy chủ chỉ nhận văn bản để chấm."})
}

func (a *App) speakingScore(w http.ResponseWriter, r *http.Request) {
	var in struct {
		StudentID string `json:"student_id"`
		ItemID    string `json:"item_id"`
		Target    string `json:"target"` // câu tự nhập (nếu không chọn mẫu)
		Heard     string `json:"heard"`  // văn bản nhận dạng giọng nói trả về
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, "Dữ liệu gửi lên không đọc được")
		return
	}
	target, topic := strings.TrimSpace(in.Target), ""
	if it, ok := speakingItemByID(in.ItemID); ok {
		target, topic = it.Text, it.Topic
	}
	if target == "" {
		writeErr(w, 400, "Chọn câu mẫu hoặc tự nhập câu tiếng Anh để luyện nói")
		return
	}
	if strings.TrimSpace(in.Heard) == "" {
		writeErr(w, 400, "Chưa nghe được giọng nói nào — bấm Ghi âm, đọc to rõ rồi thử lại "+
			"(kiểm tra quyền micro và mạng cho dịch vụ nhận dạng).")
		return
	}
	res := scorePronunciation(target, in.Heard)
	saved := false
	if in.StudentID != "" {
		a.mu.Lock()
		if a.studentByID(in.StudentID) != nil {
			if a.store.SpeakingLog == nil {
				a.store.SpeakingLog = map[string][]SpeakingRec{}
			}
			a.store.SpeakingLog[in.StudentID] = append(a.store.SpeakingLog[in.StudentID],
				SpeakingRec{ItemID: in.ItemID, Topic: topic, Percent: res.Percent,
					Heard: res.Heard, At: time.Now()})
			if n := len(a.store.SpeakingLog[in.StudentID]); n > 200 {
				a.store.SpeakingLog[in.StudentID] = a.store.SpeakingLog[in.StudentID][n-200:]
			}
			a.saveLocked()
			saved = true
		}
		a.mu.Unlock()
	}
	writeJSON(w, map[string]any{"result": res, "saved": saved})
}

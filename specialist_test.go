package main

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

// v0.8: đúng 60 đề/môn, đáp án/giải thích đầy đủ, tổng điểm khớp.
func TestSpecialistDataIntegrity(t *testing.T) {
	counts := map[string]int{}
	ids := map[string]bool{}
	totalQ := 0
	for _, e := range specialistData.Exams {
		counts[e.Subject]++
		if ids[e.ID] {
			t.Fatalf("trùng id đề %s", e.ID)
		}
		ids[e.ID] = true
		if e.TimeMinutes <= 0 || e.TotalScore != 10 || e.Topic == "" || e.Difficulty == "" {
			t.Fatalf("đề %s thiếu metadata", e.ID)
		}
		pts := 0.0
		for _, q := range e.Questions {
			totalQ++
			pts += q.Points
			if q.Prompt == "" || q.Answer == "" || len(strings.Fields(q.Explanation)) < 15 {
				t.Fatalf("%s/%s thiếu prompt/đáp án/giải thích", e.ID, q.ID)
			}
			if q.Type == "trac-nghiem" {
				if len(q.Options) != 4 || !strings.Contains("ABCD", strings.ToUpper(strings.TrimSpace(q.Answer))) {
					t.Fatalf("%s/%s MCQ không hợp lệ", e.ID, q.ID)
				}
			}
		}
		if pts < 9.999 || pts > 10.001 {
			t.Fatalf("đề %s tổng điểm câu %.3f", e.ID, pts)
		}
	}
	for _, s := range []string{"toan", "van", "anh"} {
		if counts[s] != 60 {
			t.Fatalf("môn %s có %d đề, cần 60", s, counts[s])
		}
	}
	t.Logf("180 đề chuyên, %d câu", totalQ)
}

// Đề trả cho học sinh không được lộ đáp án/giải thích trước khi nộp.
func TestSpecialistExamHidesAnswers(t *testing.T) {
	app := &App{store: Store{}}
	e := specialistData.Exams[0]
	req := httptest.NewRequest("GET", "/api/specialist/exam?id="+e.ID, nil)
	rec := httptest.NewRecorder()
	app.specialistExam(rec, req)
	body := rec.Body.String()
	var decoded map[string]any
	if err := json.Unmarshal([]byte(body), &decoded); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{`"answer"`, `"explanation"`, `"rubric"`} {
		if strings.Contains(body, bad) {
			t.Fatalf("đề lộ %s trước khi nộp", bad)
		}
	}
	// Nộp đáp án đúng của câu tự động đầu tiên phải được điểm.
	for _, q := range e.Questions {
		if specialistAutoType(q.Type) {
			if got := gradeSpecialistAuto(q, q.Answer); got != q.Points {
				t.Fatalf("chấm câu %s đáp án đúng được %.2f/%.2f", q.ID, got, q.Points)
			}
			if got := gradeSpecialistAuto(q, ""); got != 0 {
				t.Fatalf("câu bỏ trống phải 0 điểm")
			}
			break
		}
	}
}

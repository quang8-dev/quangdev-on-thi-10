package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGuideContent(t *testing.T) {
	g := loadGuide()
	if len(g.Sections) < 20 {
		t.Fatalf("hướng dẫn chỉ có %d mục, cần >= 20", len(g.Sections))
	}
	seen := map[string]bool{}
	for _, s := range g.Sections {
		if s.ID == "" || s.Title == "" || s.Group == "" || len(strings.Fields(s.Body)) < 250 {
			t.Fatalf("mục hướng dẫn thiếu/ngắn: %+v", s.ID)
		}
		if seen[s.ID] {
			t.Fatalf("trùng id mục hướng dẫn %s", s.ID)
		}
		seen[s.ID] = true
	}
	blob := string(embeddedGuide)
	if strings.Contains(blob, defaultAdminPassword) {
		t.Fatal("hướng dẫn lộ mật khẩu quản trị thật")
	}
	if strings.Contains(blob, "AQ.Ab") || strings.Contains(blob, "AIza") {
		t.Fatal("hướng dẫn chứa dấu hiệu API key thật")
	}
	if !strings.Contains(blob, "***-*-20**") {
		t.Fatal("hướng dẫn phải hiện mật khẩu quản trị dạng ***-*-20**")
	}
}

func TestGuideMarkdownAndPrint(t *testing.T) {
	g := loadGuide()
	md := guideMarkdown(g)
	if !strings.Contains(md, "Mục lục") || !strings.Contains(md, g.Sections[0].Title) {
		t.Fatal("markdown hướng dẫn thiếu mục lục/mục đầu")
	}
	html := mdToHTML("## Tiêu đề\n\n1. Bấm **Luyện tập**\n2. Nhập `mã lớp`\n\n> Lưu ý quan trọng\n")
	for _, want := range []string{"<h3>Tiêu đề</h3>", "<ol>", "<b>Luyện tập</b>", "<code>mã lớp</code>", "<blockquote>"} {
		if !strings.Contains(html, want) {
			t.Fatalf("mdToHTML thiếu %s trong %s", want, html)
		}
	}
	a := &App{}
	rec := httptest.NewRecorder()
	a.guidePrint(rec, httptest.NewRequest("GET", "/print/guide?muc="+g.Sections[0].ID, nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), g.Sections[0].Title) {
		t.Fatalf("trang in một mục lỗi: %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	a.guideAPI(rec, httptest.NewRequest("GET", "/api/guide", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"sections"`) {
		t.Fatalf("API hướng dẫn lỗi: %d", rec.Code)
	}
}

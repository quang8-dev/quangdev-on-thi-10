package main

// Hướng dẫn sử dụng chi tiết tích hợp trong app (v0.7.1).
// Nguồn dữ liệu duy nhất: data/guide.json — bản Windows nhúng bằng
// go:embed, bản Android copy cùng file vào assets khi build
// (android-app/build-manual.sh), file Markdown/PDF trong gói trọn bộ
// sinh từ cùng nguồn bằng scripts/make-guide.py.

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"regexp"
	"strings"
)

//go:embed data/guide.json
var embeddedGuide []byte

type GuideSection struct {
	ID       string `json:"id"`
	Group    string `json:"group"`
	Title    string `json:"title"`
	Icon     string `json:"icon"`
	Keywords string `json:"keywords"`
	Body     string `json:"body"`
}

type GuideDoc struct {
	Version  string         `json:"version"`
	Title    string         `json:"title"`
	Sections []GuideSection `json:"sections"`
}

func loadGuide() GuideDoc {
	var g GuideDoc
	_ = json.Unmarshal(embeddedGuide, &g)
	return g
}

// guideMarkdown dựng toàn bộ hướng dẫn dạng Markdown từ nguồn chung.
func guideMarkdown(g GuideDoc) string {
	var b strings.Builder
	b.WriteString("# " + g.Title + "\n\n")
	b.WriteString("Phiên bản hướng dẫn: " + g.Version + " · QuangDev Ôn Thi 10 — ôn thi vào lớp 10: Toán, Ngữ văn, Tiếng Anh.\n\n")
	b.WriteString("## Mục lục\n\n")
	group := ""
	for i, s := range g.Sections {
		if s.Group != group {
			group = s.Group
			b.WriteString("\n**" + group + "**\n\n")
		}
		fmt.Fprintf(&b, "%d. %s %s\n", i+1, s.Icon, s.Title)
	}
	for i, s := range g.Sections {
		fmt.Fprintf(&b, "\n---\n\n# %d. %s %s\n\n", i+1, s.Icon, s.Title)
		b.WriteString(strings.TrimSpace(s.Body) + "\n")
	}
	return b.String()
}

var (
	mdBold = regexp.MustCompile(`\*\*([^*]+)\*\*`)
	mdCode = regexp.MustCompile("`([^`]+)`")
	mdNum  = regexp.MustCompile(`^\d+[.)]\s+`)
)

// mdToHTML chuyển Markdown đơn giản (tiêu đề, in đậm, code, danh sách,
// đoạn văn, trích dẫn) sang HTML an toàn cho trang in hướng dẫn.
func mdToHTML(md string) string {
	var b strings.Builder
	inUL, inOL := false, false
	closeLists := func() {
		if inUL {
			b.WriteString("</ul>\n")
			inUL = false
		}
		if inOL {
			b.WriteString("</ol>\n")
			inOL = false
		}
	}
	inline := func(s string) string {
		s = html.EscapeString(s)
		s = mdBold.ReplaceAllString(s, "<b>$1</b>")
		s = mdCode.ReplaceAllString(s, "<code>$1</code>")
		return s
	}
	for _, raw := range strings.Split(md, "\n") {
		line := strings.TrimRight(raw, " \t")
		trim := strings.TrimSpace(line)
		switch {
		case trim == "":
			closeLists()
		case strings.HasPrefix(trim, "### "):
			closeLists()
			b.WriteString("<h4>" + inline(trim[4:]) + "</h4>\n")
		case strings.HasPrefix(trim, "## "):
			closeLists()
			b.WriteString("<h3>" + inline(trim[3:]) + "</h3>\n")
		case strings.HasPrefix(trim, "# "):
			closeLists()
			b.WriteString("<h2>" + inline(trim[2:]) + "</h2>\n")
		case strings.HasPrefix(trim, "- ") || strings.HasPrefix(trim, "* "):
			if inOL {
				b.WriteString("</ol>\n")
				inOL = false
			}
			if !inUL {
				b.WriteString("<ul>\n")
				inUL = true
			}
			b.WriteString("<li>" + inline(trim[2:]) + "</li>\n")
		case mdNum.MatchString(trim):
			if inUL {
				b.WriteString("</ul>\n")
				inUL = false
			}
			if !inOL {
				b.WriteString("<ol>\n")
				inOL = true
			}
			b.WriteString("<li>" + inline(mdNum.ReplaceAllString(trim, "")) + "</li>\n")
		case strings.HasPrefix(trim, "> "):
			closeLists()
			b.WriteString("<blockquote>" + inline(trim[2:]) + "</blockquote>\n")
		case trim == "---":
			closeLists()
			b.WriteString("<hr>\n")
		default:
			closeLists()
			b.WriteString("<p>" + inline(trim) + "</p>\n")
		}
	}
	closeLists()
	return b.String()
}

func (a *App) guideAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Write(embeddedGuide)
}

func (a *App) guideMarkdownDownload(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=Huong-dan-QuangDevOnThi10-chi-tiet.md")
	fmt.Fprint(w, guideMarkdown(loadGuide()))
}

// guidePrint trang in/xuất PDF toàn bộ hướng dẫn (trình duyệt: Ctrl+P →
// Lưu dưới dạng PDF). ?muc=<id> chỉ in một mục.
func (a *App) guidePrint(w http.ResponseWriter, r *http.Request) {
	g := loadGuide()
	only := r.URL.Query().Get("muc")
	var body strings.Builder
	if only == "" {
		body.WriteString(mdToHTML(guideMarkdown(g)))
	} else {
		found := false
		for i, s := range g.Sections {
			if s.ID == only {
				fmt.Fprintf(&body, "<h1>%d. %s %s</h1>\n", i+1, html.EscapeString(s.Icon), html.EscapeString(s.Title))
				body.WriteString(mdToHTML(s.Body))
				found = true
			}
		}
		if !found {
			http.NotFound(w, r)
			return
		}
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `<!DOCTYPE html><html lang="vi"><head><meta charset="utf-8">
<title>Hướng dẫn QuangDev Ôn Thi 10</title>
<style>body{font-family:system-ui,Segoe UI,Arial,sans-serif;max-width:820px;margin:24px auto;padding:0 18px;line-height:1.65;color:#16213c}
h1{color:#0b1f4b}h2{color:#0b1f4b;border-bottom:2px solid #d7e0f2;padding-bottom:4px;margin-top:34px}
h3{color:#14306e;margin-top:22px}code{background:#e8eefc;padding:1px 5px;border-radius:5px}
blockquote{background:#fff7e0;border-left:4px solid #f5b301;margin:12px 0;padding:8px 14px}
.toolbar{background:#0b1f4b;color:#fff;padding:12px 16px;border-radius:12px;margin-bottom:20px}
.toolbar button{background:#fff;color:#0b1f4b;border:0;border-radius:8px;padding:8px 14px;font-weight:700;cursor:pointer}
@media print{.toolbar{display:none}body{margin:0}h2{break-before:page}}</style></head><body>
<div class="toolbar"><b>📖 Hướng dẫn QuangDev Ôn Thi 10 v%s</b>
<button onclick="window.print()">🖨 In / Lưu PDF</button>
<span>Trong hộp thoại in chọn máy in “Lưu dưới dạng PDF” để xuất file PDF.</span></div>
%s</body></html>`, html.EscapeString(g.Version), body.String())
}

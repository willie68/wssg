package mdtohtml

import (
	"strings"
	"testing"

	"github.com/willie68/wssg/internal/model"
)

func TestMarkdownProcessor(t *testing.T) {
	p := New()
	if p.Name() != "markdown" {
		t.Fatalf("name = %q", p.Name())
	}
	if !p.CanRenderPage(model.Page{}) {
		t.Fatal("markdown pages should render")
	}
	if p.HTMLTemplateName() != "layout.html" {
		t.Fatalf("template = %q", p.HTMLTemplateName())
	}
	if !strings.Contains(p.GetPageTemplate("index"), "pagename") {
		t.Fatal("expected embedded page template")
	}
	if _, err := p.AddPage(".", "index.md"); err != nil {
		t.Fatalf("AddPage: %v", err)
	}

	src := []byte("---\ntitle: Hello\n---\n# Title\n\nA paragraph.")
	res, err := p.CreateBody(src, model.Page{})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Render {
		t.Fatal("expected render")
	}
	if !strings.Contains(res.Body, "<h1") || !strings.Contains(res.Body, "A paragraph.") {
		t.Fatalf("body = %q", res.Body)
	}
}

func TestMdToHTMLImageLazyLoad(t *testing.T) {
	html := string(MdToHTML([]byte("![alt](img.png)")))
	if !strings.Contains(html, "img.png") {
		t.Fatalf("html = %q", html)
	}
}

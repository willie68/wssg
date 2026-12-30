package plain

import (
	"testing"

	"github.com/willie68/wssg/internal/model"
)

func TestPlainProcessor(t *testing.T) {
	p := New()
	if p.Name() != "plain" {
		t.Fatalf("name = %q", p.Name())
	}
	if !p.CanRenderPage(model.Page{}) {
		t.Fatal("plain pages should render")
	}
	if p.HTMLTemplateName() != "layout.html" {
		t.Fatalf("template = %q", p.HTMLTemplateName())
	}
	if p.GetPageTemplate("about") == "" {
		t.Fatal("expected page template")
	}
	if _, err := p.AddPage(".", "about.md"); err != nil {
		t.Fatalf("AddPage: %v", err)
	}

	res, err := p.CreateBody([]byte("<p>raw</p>"), model.Page{})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Render || res.Body != "<p>raw</p>" {
		t.Fatalf("CreateBody = %#v", res)
	}
}

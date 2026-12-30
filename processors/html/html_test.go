package html

import (
	"testing"

	"github.com/willie68/wssg/internal/model"
)

func TestHTMLProcessor(t *testing.T) {
	p := New()
	if p.Name() != "html" {
		t.Fatalf("name = %q", p.Name())
	}
	if !p.CanRenderPage(model.Page{}) {
		t.Fatal("html pages should render")
	}
	if p.HTMLTemplateName() != "layout.html" {
		t.Fatalf("template = %q", p.HTMLTemplateName())
	}
	if p.GetPageTemplate("index") == "" {
		t.Fatal("expected page template")
	}
	if _, err := p.AddPage(".", "index.html"); err != nil {
		t.Fatalf("AddPage: %v", err)
	}

	res, err := p.CreateBody([]byte("<h1>Hi</h1>"), model.Page{})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Render || res.Body != "<h1>Hi</h1>" {
		t.Fatalf("CreateBody = %#v", res)
	}
}

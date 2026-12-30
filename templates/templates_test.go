package templates

import "testing"

func TestEmbeddedTemplates(t *testing.T) {
	if LayoutHTML == "" {
		t.Fatal("layout.html not embedded")
	}
	if AutoreloadJS == "" {
		t.Fatal("reload.js not embedded")
	}
	if Cookiebanner == "" || CookiebannerText == "" {
		t.Fatal("cookie banner not embedded")
	}
}

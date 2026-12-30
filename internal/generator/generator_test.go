package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/objx"
	"github.com/willie68/wssg/internal/config"
	"github.com/willie68/wssg/internal/model"
	"github.com/willie68/wssg/templates"

	_ "github.com/willie68/wssg/processors/blog"
	_ "github.com/willie68/wssg/processors/gallery"
	_ "github.com/willie68/wssg/processors/html"
	_ "github.com/willie68/wssg/processors/mdtohtml"
	_ "github.com/willie68/wssg/processors/plain"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func newTestSite(t *testing.T, basepath string) string {
	t.Helper()
	config.Reset()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, ".wssg", "siteconfig.yaml"), "title: Test Site\nlanguage: en\n")
	writeFile(t, filepath.Join(root, ".wssg", "generate.yaml"), "output: ./.wssg/output\nbasepath: "+basepath+"\n")
	writeFile(t, filepath.Join(root, ".wssg", "layout.html"), templates.LayoutHTML)
	writeFile(t, filepath.Join(root, "index.md"), "---\nname: index\ntitle: Home\norder: 1\n---\n# Hello\n")
	writeFile(t, filepath.Join(root, "about.md"), "---\nname: about\ntitle: About\norder: 2\n---\nAbout us\n")
	writeFile(t, filepath.Join(root, "images", "logo.txt"), "logo")
	writeFile(t, filepath.Join(root, "blog", ".wssg", "section.yaml"), "name: blog\ntitle: News\nprocessor: blog\norder: 1\n")
	writeFile(t, filepath.Join(root, "blog", "index.md"), "---\nname: index\ntitle: News\nprocessor: blog\npagination: 1\n---\n{{.blogentries}}\n")
	writeFile(t, filepath.Join(root, "blog", "_content.yaml"), "- name: post.md\n  created: 2024-02-18T11:00:00Z\n")
	writeFile(t, filepath.Join(root, "blog", "post.md"), "---\ntitle: Post\n---\nBlog post\n")
	writeFile(t, filepath.Join(root, "html", ".wssg", "section.yaml"), "name: html\ntitle: HTML\nprocessor: plain\norder: 2\n")
	writeFile(t, filepath.Join(root, "html", "index.html"), "<p>plain html</p>\n")
	writeFile(t, filepath.Join(root, ".hidden", "secret.md"), "nope")
	writeFile(t, filepath.Join(root, "_skip.md"), "nope")
	return root
}

func TestExecuteGeneratesSite(t *testing.T) {
	root := newTestSite(t, "/")
	gen := New(root, true)
	if err := gen.Execute(); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if !gen.IsRefreshed() {
		t.Fatal("expected refreshed after Execute")
	}
	if gen.IsRefreshed() {
		t.Fatal("IsRefreshed should reset the flag")
	}

	index := filepath.Join(root, ".wssg", "output", "index.html")
	data, err := os.ReadFile(index)
	if err != nil {
		t.Fatal(err)
	}
	html := string(data)
	if !strings.Contains(html, "Hello") {
		t.Fatalf("index missing content: %s", html)
	}
	if !strings.Contains(html, `href="/blog/"`) {
		t.Fatalf("index missing blog nav: %s", html)
	}
	if _, err := os.Stat(filepath.Join(root, ".wssg", "output", "images", "logo.txt")); err != nil {
		t.Fatalf("static file not copied: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, ".wssg", "output", "blog", "index.html")); err != nil {
		t.Fatalf("blog index missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, ".wssg", "output", "html", "index.html")); err != nil {
		t.Fatalf("plain html page missing: %v", err)
	}
}

func TestExecuteUsesBasepathAndAutoreload(t *testing.T) {
	root := newTestSite(t, "/demo/")
	gen := New(root, true, WithAutoreload(true))
	if gen.GenConfig().Basepath != "/demo/" {
		t.Fatalf("basepath = %q", gen.GenConfig().Basepath)
	}
	if !strings.Contains(gen.GenConfig().Autoreload, "/demo/_refresh") {
		t.Fatalf("autoreload = %q", gen.GenConfig().Autoreload)
	}
	if err := gen.Execute(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, ".wssg", "output", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `href="/demo/blog/"`) {
		t.Fatalf("expected demo nav, got %s", data)
	}
	if gen.SiteConfig().Title != "Test Site" {
		t.Fatalf("site title = %q", gen.SiteConfig().Title)
	}
}

func TestClearOutput(t *testing.T) {
	root := newTestSite(t, "/")
	gen := New(root, true)
	if err := gen.Execute(); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(root, ".wssg", "output", "index.html")
	if _, err := os.Stat(out); err != nil {
		t.Fatal(err)
	}
	gen.ClearOutput()
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("ClearOutput should remove generated files")
	}
}

func TestPageAndSectionURLs(t *testing.T) {
	g := Generator{config: config.Generate{Basepath: "/demo/"}}
	pg := g.pageURLPath(&model.Page{Name: "index"})
	if pg.URLPath != "/demo/index.html" {
		t.Fatalf("root page url = %q", pg.URLPath)
	}
	pg = g.pageURLPath(&model.Page{Name: "post", Section: "blog"})
	if pg.URLPath != "/demo/blog/post.html" {
		t.Fatalf("section page url = %q", pg.URLPath)
	}
	if g.sectionURLPath("blog") != "/demo/blog/" {
		t.Fatalf("section url = %q", g.sectionURLPath("blog"))
	}
	if g.sectionURLPath("_root") != "/demo/" {
		t.Fatalf("root section url = %q", g.sectionURLPath("_root"))
	}
}

func TestFilterSortAndSectionConvert(t *testing.T) {
	g := Generator{
		config: config.Generate{Basepath: "/"},
		pages: []model.Page{
			{Name: "b", Section: "blog", Order: 2},
			{Name: "a", Section: "blog", Order: 1},
			{Name: "home", Section: "", Order: 1},
		},
		sections: map[string]objx.Map{
			"_root": {"name": "_root", "title": "root"},
			"blog":  {"name": "blog", "title": "News", "processor": "blog", "order": 2, "extra": "x"},
			"about": {"name": "about", "title": "About", "order": 1},
		},
	}
	pages := g.filterSortPages("blog")
	if len(pages) != 2 || pages[0].Name != "a" {
		t.Fatalf("sorted pages = %#v", pages)
	}
	secs := g.filterSortSections()
	if len(secs) != 2 || secs[0].Name != "about" {
		t.Fatalf("sorted sections = %#v", secs)
	}
	sec := g.G2Section(g.sections["blog"])
	if sec.Title != "News" || sec.UserProperties.Get("extra").Str() != "x" {
		t.Fatalf("G2Section = %#v", sec)
	}
}

func TestMergeHTMLAndTemplateFuncs(t *testing.T) {
	g := Generator{config: config.Generate{Basepath: "/demo/"}}
	out, err := g.mergeHTML(`<a href="{{sitePath "/index.html"}}">{{.title}}</a>`, objx.Map{"title": "Home"})
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != `<a href="/demo/index.html">Home</a>` {
		t.Fatalf("mergeHTML = %s", out)
	}
	if _, err := g.mergeHTML(`{{.broken`, objx.Map{}); err == nil {
		t.Fatal("expected parse error")
	}
}

func TestIsTemplate(t *testing.T) {
	g := Generator{}
	if !g.isTemplate("Page.MD") || !g.isTemplate("index.HTML") {
		t.Fatal("md/html should be templates")
	}
	if g.isTemplate("logo.png") {
		t.Fatal("png should not be a template")
	}
}

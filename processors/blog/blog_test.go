package blog

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/samber/do/v2"
	"github.com/stretchr/objx"
	"github.com/willie68/wssg/internal/interfaces"
	"github.com/willie68/wssg/internal/model"
	_ "github.com/willie68/wssg/processors/mdtohtml"
)

type stubGenerator struct {
	pages []model.Page
}

func (s *stubGenerator) RenderHTML(layoutName string, pg model.Page) error {
	s.pages = append(s.pages, pg)
	return os.MkdirAll(pg.DestFolder, 0755)
}

func TestBlogMetadata(t *testing.T) {
	p := New()
	if p.Name() != "blog" {
		t.Fatalf("name = %q", p.Name())
	}
	if p.HTMLTemplateName() != "layout.html" {
		t.Fatalf("template = %q", p.HTMLTemplateName())
	}
	if !p.CanRenderPage(model.Page{Name: "index"}) {
		t.Fatal("index should render")
	}
	if p.CanRenderPage(model.Page{Name: "entry1"}) {
		t.Fatal("entries should not render as standalone pages")
	}
	if p.GetPageTemplate("index") == "" || p.GetPageTemplate("post") == "" {
		t.Fatal("expected blog templates")
	}
}

func TestAddPageWritesContentIndex(t *testing.T) {
	p := New()
	dir := t.TempDir()

	cfg, err := p.AddPage(dir, "index.md")
	if err != nil {
		t.Fatal(err)
	}
	if cfg != nil {
		t.Fatalf("index AddPage = %#v, want nil", cfg)
	}

	cfg, err = p.AddPage(dir, "first.md")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Get("created").Data() == nil {
		t.Fatal("expected created timestamp")
	}

	entries, err := readEntries(filepath.Join(dir, "_content.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name != "first.md" {
		t.Fatalf("entries = %#v", entries)
	}

	if _, err := p.AddPage(dir, "first.md"); err != nil {
		t.Fatal(err)
	}
	entries, err = readEntries(filepath.Join(dir, "_content.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("duplicate AddPage should replace, got %#v", entries)
	}
}

func TestCreateBodyPaginatesAndRenders(t *testing.T) {
	stub := &stubGenerator{}
	if _, err := do.Invoke[interfaces.Generator](do.DefaultRootScope); err != nil {
		do.ProvideValue[interfaces.Generator](do.DefaultRootScope, stub)
	} else {
		do.OverrideValue[interfaces.Generator](do.DefaultRootScope, stub)
	}

	dir := t.TempDir()
	created := time.Date(2024, 2, 18, 11, 0, 0, 0, time.UTC)
	entries := []BlogEntry{
		{Name: "new.md", Created: created.Add(2 * time.Hour)},
		{Name: "old.md", Created: created},
	}
	if err := writeEntries(filepath.Join(dir, "_content.yaml"), entries); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "new.md"), []byte("---\ntitle: New\n---\nNewest post"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "old.md"), []byte("---\ntitle: Old\n---\nOldest post"), 0644); err != nil {
		t.Fatal(err)
	}

	index := []byte("---\nname: index\npagination: 1\n---\n{{.blogentries}}\n")
	pg := model.Page{
		Name:         "index",
		SourceFolder: dir,
		DestFolder:   t.TempDir(),
		Cnf: objx.Map{
			"pagination": 1,
			"order":      "desc",
		},
	}

	res, err := New().CreateBody(index, pg)
	if err != nil {
		t.Fatal(err)
	}
	if res.Render {
		t.Fatal("blog index renders pages itself")
	}
	if len(stub.pages) != 2 {
		t.Fatalf("rendered pages = %d, want 2", len(stub.pages))
	}
	if stub.pages[0].Name != "index" || stub.pages[1].Name != "page1" {
		t.Fatalf("page names = %q, %q", stub.pages[0].Name, stub.pages[1].Name)
	}
}

func TestGetPageName(t *testing.T) {
	if getPageName(0) != "index" {
		t.Fatal("page 0 should be index")
	}
	if getPageName(2) != "page2" {
		t.Fatalf("page 2 = %q", getPageName(2))
	}
}

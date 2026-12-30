package config

import (
	"os"
	"path/filepath"
	"testing"
)

func writeSite(t *testing.T, root, siteYAML, genYAML string) {
	t.Helper()
	dir := filepath.Join(root, WssgFolder)
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if siteYAML != "" {
		if err := os.WriteFile(filepath.Join(dir, SiteFile), []byte(siteYAML), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if genYAML != "" {
		if err := os.WriteFile(filepath.Join(dir, GenerateFile), []byte(genYAML), 0644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestLoadSiteAndGenConfig(t *testing.T) {
	Reset()
	root := t.TempDir()
	writeSite(t, root, "title: Demo Site\nlanguage: de\nfont: Arial\n", "output: ./out\nbasepath: demo\n")

	site := LoadSite(root)
	if site.Title != "Demo Site" {
		t.Fatalf("title = %q, want Demo Site", site.Title)
	}
	if site.Language != "de" {
		t.Fatalf("language = %q, want de", site.Language)
	}
	if site.UserProperties.Get("font").Str() != "Arial" {
		t.Fatalf("font = %q, want Arial", site.UserProperties.Get("font").Str())
	}

	again := LoadSite(root)
	if again.Title != "Demo Site" {
		t.Fatal("cached LoadSite should return the same site")
	}

	gen := LoadGenConfig(root)
	if gen.Output != "./out" {
		t.Fatalf("output = %q, want ./out", gen.Output)
	}
	if gen.Basepath != "/demo/" {
		t.Fatalf("basepath = %q, want /demo/", gen.Basepath)
	}
	if LoadGenConfig(root).Output != "./out" {
		t.Fatal("cached LoadGenConfig should return the same config")
	}
}

func TestLoadSiteMissingFileUsesDefaults(t *testing.T) {
	Reset()
	root := t.TempDir()
	site := LoadSite(root)
	if site.Title != SiteDefault.Title {
		t.Fatalf("title = %q, want default %q", site.Title, SiteDefault.Title)
	}
}

func TestLoadGenConfigMissingFileUsesDefaults(t *testing.T) {
	Reset()
	root := t.TempDir()
	gen := LoadGenConfig(root)
	if gen.Basepath != "/" {
		t.Fatalf("basepath = %q, want /", gen.Basepath)
	}
	if gen.Output != GenDefault.Output {
		t.Fatalf("output = %q, want %q", gen.Output, GenDefault.Output)
	}
}

func TestSiteAndSectionMSA(t *testing.T) {
	site := SiteDefault
	m := site.MSA()
	if m.Get("title").Str() != SiteDefault.Title {
		t.Fatalf("site MSA title = %q", m.Get("title").Str())
	}

	page := PageDefault.MSA()
	if page.Get("processor").Str() == "" {
		t.Fatal("page MSA missing processor")
	}

	sec := SectionDefault
	sec.UserProperties = map[string]any{"extra": "yes"}
	sm := sec.MSA()
	if sm.Get("name").Str() != SectionDefault.Name {
		t.Fatalf("section name = %q", sm.Get("name").Str())
	}
	if sm.Get("extra").Str() != "yes" {
		t.Fatalf("section extra = %q", sm.Get("extra").Str())
	}
}

func TestVersion(t *testing.T) {
	v := NewVersion().WithVersion("1.2.3").WithCommit("abc").WithDate("2026-12-30")
	if v.Version() != "1.2.3" || v.Commit() != "abc" || v.Date() != "2026-12-30" {
		t.Fatalf("version = %#v", v)
	}
}

func TestJoinSitePathEmpty(t *testing.T) {
	if got := JoinSitePath("/demo/", ""); got != "/demo/" {
		t.Fatalf("JoinSitePath empty = %q, want /demo/", got)
	}
}

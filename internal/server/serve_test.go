package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/willie68/wssg/internal/config"
	"github.com/willie68/wssg/internal/generator"
	"github.com/willie68/wssg/templates"

	_ "github.com/willie68/wssg/processors/mdtohtml"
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

func newGeneratedSite(t *testing.T, basepath string) (string, generator.Generator) {
	t.Helper()
	config.Reset()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, ".wssg", "siteconfig.yaml"), "title: Serve Test\n")
	writeFile(t, filepath.Join(root, ".wssg", "generate.yaml"), "output: ./.wssg/output\nbasepath: "+basepath+"\n")
	writeFile(t, filepath.Join(root, ".wssg", "layout.html"), templates.LayoutHTML)
	writeFile(t, filepath.Join(root, "index.md"), "---\nname: index\ntitle: Home\n---\nServe me\n")
	gen := generator.New(root, true)
	if err := gen.Execute(); err != nil {
		t.Fatal(err)
	}
	return root, gen
}

func TestRoutesDefaultBasepath(t *testing.T) {
	root, gen := newGeneratedSite(t, "/")
	srv := New(root, gen)
	mux := srv.routes()

	req := httptest.NewRequest(http.MethodGet, "/index.html", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK && rec.Code != http.StatusMovedPermanently {
		t.Fatalf("index status = %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/_refresh", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("refresh status = %d body=%s", rec.Code, rec.Body.String())
	}
	var payload struct {
		Refresh bool `json:"refresh"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if !payload.Refresh {
		t.Fatal("first refresh after Execute should be true")
	}

	req = httptest.NewRequest(http.MethodGet, "/_refresh", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Refresh {
		t.Fatal("second refresh should be false")
	}
}

func TestRoutesSubpath(t *testing.T) {
	root, gen := newGeneratedSite(t, "/demo/")
	srv := New(root, gen)
	mux := srv.routes()

	req := httptest.NewRequest(http.MethodGet, "/demo/index.html", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK && rec.Code != http.StatusMovedPermanently {
		t.Fatalf("demo index status = %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/index.html", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("root index status = %d, want 404", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/demo/_refresh", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("demo refresh status = %d", rec.Code)
	}
}

func TestStartWatcherAndGenerate(t *testing.T) {
	root, gen := newGeneratedSite(t, "/")
	srv := New(root, gen)
	if err := srv.StartWatcher(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = srv.watcher.Close()
	})
	srv.generate(filepath.Join(root, "index.md"))
}

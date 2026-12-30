package gallery

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/objx"
	"github.com/willie68/wssg/internal/config"
	"github.com/willie68/wssg/internal/model"
)

func writePNG(t *testing.T, path string) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 12, 8))
	for y := 0; y < 8; y++ {
		for x := 0; x < 12; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x * 20), G: uint8(y * 20), B: 80, A: 255})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func TestGalleryMetadata(t *testing.T) {
	p := New()
	if p.Name() != "gallery" {
		t.Fatalf("name = %q", p.Name())
	}
	if !p.CanRenderPage(model.Page{}) {
		t.Fatal("gallery pages should render")
	}
	if p.HTMLTemplateName() != "layout.html" {
		t.Fatalf("template = %q", p.HTMLTemplateName())
	}
	if p.GetPageTemplate("index") == "" {
		t.Fatal("expected gallery template")
	}
	if _, err := p.AddPage(".", "index.md"); err != nil {
		t.Fatal(err)
	}
}

func TestCreateBodyRequiresImageFolder(t *testing.T) {
	_, err := New().CreateBody([]byte("gallery"), model.Page{Cnf: objx.Map{}})
	if err == nil {
		t.Fatal("expected error without images folder")
	}
}

func TestCreateBodyBuildsGallery(t *testing.T) {
	src := t.TempDir()
	imgDir := filepath.Join(src, "images")
	if err := os.MkdirAll(imgDir, 0755); err != nil {
		t.Fatal(err)
	}
	writePNG(t, filepath.Join(imgDir, "b.png"))
	writePNG(t, filepath.Join(imgDir, "a.png"))
	if err := os.WriteFile(filepath.Join(imgDir, "skip.txt"), []byte("no"), 0644); err != nil {
		t.Fatal(err)
	}

	dst := t.TempDir()
	pg := model.Page{
		Name:         "index",
		SourceFolder: src,
		DestFolder:   dst,
		Cnf: objx.Map{
			"images":          "images",
			"thumbswidth":     6,
			"crop":            true,
			"fluid":           false,
			"imageproperties": []string{"description"},
			"generator":       config.Generate{Force: true},
		},
	}

	res, err := New().CreateBody([]byte("---\ntitle: Gal\n---\nGallery body {{.images}}"), pg)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Render {
		t.Fatal("expected gallery to render")
	}
	images := pg.Cnf.Get("images").Str()
	if !strings.Contains(images, "a") || !strings.Contains(images, "b") {
		t.Fatalf("gallery images html = %q", images)
	}
	if !strings.Contains(res.Body, "Gallery body") {
		t.Fatalf("body = %q", res.Body)
	}
	if _, err := os.Stat(filepath.Join(dst, "images", "index", "a.png")); err != nil {
		t.Fatalf("copied image missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dst, "images", "index", "a_thb.png")); err != nil {
		t.Fatalf("thumbnail missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(src, "_index.props")); err != nil {
		t.Fatalf("props file missing: %v", err)
	}
}

func TestCreateBodyFluidAndListOnly(t *testing.T) {
	src := t.TempDir()
	imgDir := filepath.Join(src, "images")
	if err := os.MkdirAll(imgDir, 0755); err != nil {
		t.Fatal(err)
	}
	writePNG(t, filepath.Join(imgDir, "one.png"))
	writePNG(t, filepath.Join(imgDir, "two.png"))
	writePNG(t, filepath.Join(imgDir, "_hidden.png"))

	pg := model.Page{
		Name:         "fluid",
		SourceFolder: src,
		DestFolder:   t.TempDir(),
		Cnf: objx.Map{
			"images":    "images",
			"fluid":     true,
			"listonly":  true,
			"imagelist": []string{"two"},
			"style":     "custom-style",
		},
	}
	res, err := New().CreateBody([]byte("fluid gallery {{.images}}"), pg)
	if err != nil {
		t.Fatal(err)
	}
	if res.Style != "custom-style" {
		t.Fatalf("style = %q", res.Style)
	}
	images := pg.Cnf.Get("images").Str()
	if !strings.Contains(images, "two") {
		t.Fatalf("expected listed image in gallery html: %q", images)
	}
	if strings.Contains(images, "one") {
		t.Fatalf("listonly should hide unlisted image: %q", images)
	}
}

func TestOrientationWithoutExif(t *testing.T) {
	path := filepath.Join(t.TempDir(), "plain.png")
	writePNG(t, path)
	ori, err := orientation(path)
	if err != nil {
		t.Fatal(err)
	}
	if ori != 0 {
		t.Fatalf("orientation = %d, want 0", ori)
	}
	if _, err := orientation(filepath.Join(t.TempDir(), "missing.png")); err == nil {
		t.Fatal("expected error for missing file")
	}
}

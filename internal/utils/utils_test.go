package utils

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFileExists(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(file, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}

	ok, err := FileExists(file)
	if err != nil || !ok {
		t.Fatalf("FileExists(%q) = %v, %v; want true, nil", file, ok, err)
	}

	ok, err = FileExists(filepath.Join(dir, "missing.txt"))
	if err != nil || ok {
		t.Fatalf("FileExists(missing) = %v, %v; want false, nil", ok, err)
	}
}

func TestWriteAndLoadYAML(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "cfg.yaml")
	in := map[string]string{"title": "demo"}
	if err := WriteAsYaml(file, in); err != nil {
		t.Fatalf("WriteAsYaml: %v", err)
	}

	var out map[string]string
	if err := LoadYAML(file, &out); err != nil {
		t.Fatalf("LoadYAML: %v", err)
	}
	if out["title"] != "demo" {
		t.Fatalf("LoadYAML title = %q, want demo", out["title"])
	}

	if err := LoadYAML(filepath.Join(dir, "missing.yaml"), &out); err == nil {
		t.Fatal("LoadYAML(missing) expected error")
	}
}

func TestFileCopy(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src.txt")
	dst := filepath.Join(dir, "dst.txt")
	if err := os.WriteFile(src, []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}

	n, err := FileCopy(src, dst)
	if err != nil {
		t.Fatalf("FileCopy: %v", err)
	}
	if n != 5 {
		t.Fatalf("FileCopy bytes = %d, want 5", n)
	}
	got, err := os.ReadFile(dst)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "hello" {
		t.Fatalf("copied content = %q, want hello", got)
	}

	if _, err := FileCopy(dir, filepath.Join(dir, "nope")); err == nil {
		t.Fatal("FileCopy(dir) expected error")
	}
	if _, err := FileCopy(filepath.Join(dir, "missing"), dst); err == nil {
		t.Fatal("FileCopy(missing) expected error")
	}
}

func TestFileNameWOExt(t *testing.T) {
	if got := FileNameWOExt("photo.jpg"); got != "photo" {
		t.Fatalf("FileNameWOExt = %q, want photo", got)
	}
	if got := FileNameWOExt("readme"); got != "readme" {
		t.Fatalf("FileNameWOExt = %q, want readme", got)
	}
}

func TestByteCount(t *testing.T) {
	if got := ByteCountBinary(512); got != "512 B" {
		t.Fatalf("ByteCountBinary(512) = %q", got)
	}
	if got := ByteCountBinary(2048); got != "2.0 KiB" {
		t.Fatalf("ByteCountBinary(2048) = %q", got)
	}
	if got := ByteCountDecimal(1500); got != "1.5 kB" {
		t.Fatalf("ByteCountDecimal(1500) = %q", got)
	}
	if got := ByteCountDecimal(10); got != "10 B" {
		t.Fatalf("ByteCountDecimal(10) = %q", got)
	}
}

func TestConvertArrIntToArrString(t *testing.T) {
	if got := ConvertArrIntToArrString(nil); got != nil {
		t.Fatalf("nil input = %#v, want nil", got)
	}
	got := ConvertArrIntToArrString([]string{"a", "b"})
	if len(got) != 2 || got[0] != "a" {
		t.Fatalf("[]string = %#v", got)
	}
	got = ConvertArrIntToArrString("solo")
	if len(got) != 1 || got[0] != "solo" {
		t.Fatalf("string = %#v", got)
	}
	got = ConvertArrIntToArrString([]interface{}{"x", 2})
	if len(got) != 2 || got[1] != "2" {
		t.Fatalf("[]interface{} = %#v", got)
	}
	got = ConvertArrIntToArrString(42)
	if len(got) != 0 {
		t.Fatalf("default = %#v, want empty", got)
	}
}

func TestConvertMapIntToMapString(t *testing.T) {
	got := ConvertMapIntToMapString(nil)
	if len(got) != 0 {
		t.Fatalf("nil = %#v", got)
	}
	got = ConvertMapIntToMapString(map[string]string{"a": "1"})
	if got["a"] != "1" {
		t.Fatalf("map = %#v", got)
	}
	got = ConvertMapIntToMapString("nope")
	if len(got) != 0 {
		t.Fatalf("invalid map source should return empty, got %#v", got)
	}
}

package cmd

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/willie68/wssg/internal/config"
	"github.com/willie68/wssg/internal/utils"

	_ "github.com/willie68/wssg/processors/blog"
	_ "github.com/willie68/wssg/processors/gallery"
	_ "github.com/willie68/wssg/processors/html"
	_ "github.com/willie68/wssg/processors/mdtohtml"
	_ "github.com/willie68/wssg/processors/plain"
)

func TestInitWebsiteCreatesSite(t *testing.T) {
	config.Reset()
	root := t.TempDir()
	rootFolder = root
	cmd := &cobra.Command{}
	cmd.Flags().Bool("force", false, "")

	if err := initWebsite(cmd, []string{"site"}); err != nil {
		t.Fatalf("initWebsite: %v", err)
	}
	site := filepath.Join(root, "site")
	for _, rel := range []string{
		filepath.Join(".wssg", "siteconfig.yaml"),
		filepath.Join(".wssg", "generate.yaml"),
		filepath.Join(".wssg", "layout.html"),
		"index.md",
	} {
		ok, err := utils.FileExists(filepath.Join(site, rel))
		if err != nil || !ok {
			t.Fatalf("missing %s: %v", rel, err)
		}
	}
}

func TestInitFoldersRejectsNonEmpty(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "keep.txt"), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := initFolders(root, false); err == nil {
		t.Fatal("expected error for non-empty folder")
	}
	if err := initFolders(root, true); err != nil {
		t.Fatalf("force initFolders: %v", err)
	}
}

func TestCreateSectionAndPage(t *testing.T) {
	config.Reset()
	root := t.TempDir()
	rootFolder = root
	cmd := &cobra.Command{}
	cmd.Flags().Bool("force", true, "")
	if err := cmd.Flags().Set("force", "true"); err != nil {
		t.Fatal(err)
	}
	if err := initWebsite(cmd, nil); err != nil {
		t.Fatal(err)
	}

	if err := CreateSection(root, "markdown", nil, false); err == nil {
		t.Fatal("expected missing section name")
	}
	if err := CreateSection(root, "markdown", []string{"news"}, false); err != nil {
		t.Fatalf("CreateSection: %v", err)
	}
	if err := CreateSection(root, "markdown", []string{"news"}, false); err == nil {
		t.Fatal("expected section already exists")
	}
	if err := CreatePage(root, "news/story", "markdown", false); err != nil {
		t.Fatalf("CreatePage: %v", err)
	}
	if err := CreatePage(root, "news/story", "markdown", false); err == nil {
		t.Fatal("expected page already exists")
	}
	if err := CreatePage(root, "missing/page", "markdown", false); err == nil {
		t.Fatal("expected missing section error")
	}
}

func TestGenerateCommand(t *testing.T) {
	config.Reset()
	root := t.TempDir()
	rootFolder = root
	cmd := &cobra.Command{}
	cmd.Flags().Bool("force", true, "")
	_ = cmd.Flags().Set("force", "true")
	if err := initWebsite(cmd, nil); err != nil {
		t.Fatal(err)
	}
	if err := Generate(root, true, true); err != nil {
		t.Fatalf("Generate: %v", err)
	}
	ok, err := utils.FileExists(filepath.Join(root, ".wssg", "output", "index.html"))
	if err != nil || !ok {
		t.Fatalf("generated index missing: %v", err)
	}
}

func TestVersionAndExecute(t *testing.T) {
	CmdVersion = *config.NewVersion().WithVersion("test").WithCommit("c").WithDate("d")
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	rootCmd.SetArgs([]string{"--skip-update-check", "version"})
	execErr := Execute()
	_ = w.Close()
	os.Stdout = old
	if execErr != nil {
		t.Fatalf("version: %v", execErr)
	}
	var buf bytes.Buffer
	if _, err := io.Copy(&buf, r); err != nil {
		t.Fatal(err)
	}
	_ = r.Close()
	out := buf.String()
	if !strings.Contains(out, "Version: test, c, builded d") {
		t.Fatalf("version output = %q", out)
	}
	if !strings.Contains(out, "License: MIT (see LICENSE)") {
		t.Fatalf("missing license hint: %q", out)
	}
}

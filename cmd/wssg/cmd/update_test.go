package cmd

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestCheckForUpdatePrintsNewerRelease(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("expected User-Agent header")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"tag_name":"v0.17.0","html_url":"https://github.com/willie68/wssg/releases/tag/v0.17.0"}`))
	}))
	defer server.Close()

	var out bytes.Buffer
	checkForUpdateWith("0.16.0", server.URL, server.Client(), &out)

	got := out.String()
	if !strings.Contains(got, "v0.17.0") {
		t.Fatalf("expected newer version in output, got %q", got)
	}
	if !strings.Contains(got, "https://github.com/willie68/wssg/releases/tag/v0.17.0") {
		t.Fatalf("expected release URL in output, got %q", got)
	}
}

func TestCheckForUpdateSilentWhenCurrent(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"tag_name":"v0.16.0","html_url":"https://github.com/willie68/wssg/releases/tag/v0.16.0"}`))
	}))
	defer server.Close()

	var out bytes.Buffer
	checkForUpdateWith("v0.16.0", server.URL, server.Client(), &out)
	if out.Len() != 0 {
		t.Fatalf("expected no output for current version, got %q", out.String())
	}
}

func TestCheckForUpdateSilentOnHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "unavailable", http.StatusBadGateway)
	}))
	defer server.Close()

	var out bytes.Buffer
	checkForUpdateWith("0.16.0", server.URL, server.Client(), &out)
	if out.Len() != 0 {
		t.Fatalf("expected silent failure, got %q", out.String())
	}
}

func TestCheckForUpdateSilentOnUnreachableHost(t *testing.T) {
	var out bytes.Buffer
	client := &http.Client{Timeout: 50 * time.Millisecond}
	checkForUpdateWith("0.16.0", "http://127.0.0.1:1", client, &out)
	if out.Len() != 0 {
		t.Fatalf("expected silent failure, got %q", out.String())
	}
}

func TestCheckForUpdateSkipsDevVersion(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("dev builds should not query GitHub")
	}))
	defer server.Close()

	var out bytes.Buffer
	checkForUpdateWith("dev", server.URL, server.Client(), &out)
	if out.Len() != 0 {
		t.Fatalf("expected no output for dev version, got %q", out.String())
	}
}

func TestSkipUpdateCheckFlagRegistered(t *testing.T) {
	flag := rootCmd.PersistentFlags().Lookup("skip-update-check")
	if flag == nil {
		t.Fatal("expected --skip-update-check to be registered")
	}
	if flag.DefValue != "false" {
		t.Fatalf("default = %q, want false", flag.DefValue)
	}
}

func TestIsNewerVersion(t *testing.T) {
	if !isNewerVersion("v0.17.0", "0.16.0") {
		t.Fatal("expected v0.17.0 to be newer than 0.16.0")
	}
	if isNewerVersion("v0.16.0", "0.16.0") {
		t.Fatal("expected equal versions not to count as newer")
	}
	if isNewerVersion("v0.15.9", "0.16.0") {
		t.Fatal("expected older version not to count as newer")
	}
}

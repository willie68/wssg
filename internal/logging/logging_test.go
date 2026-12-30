package logging

import (
	"bytes"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	log.SetOutput(&buf)
	t.Cleanup(func() {
		log.SetOutput(os.Stdout)
	})
	return &buf
}

func TestSetLevelAndChecks(t *testing.T) {
	l := New().WithName("test")
	cases := []struct {
		level                 string
		debug, info, alert    bool
		err, fatal            bool
	}{
		{Debug, true, true, true, true, true},
		{Info, false, true, true, true, true},
		{Alert, false, false, true, true, true},
		{Error, false, false, false, true, true},
		{Fatal, false, false, false, false, true},
	}
	for _, tt := range cases {
		l.SetLevel(tt.level)
		if l.IsDebug() != tt.debug || l.IsInfo() != tt.info || l.IsAlert() != tt.alert || l.IsError() != tt.err || l.IsFatal() != tt.fatal {
			t.Fatalf("level %s: debug=%v info=%v alert=%v error=%v fatal=%v", tt.level, l.IsDebug(), l.IsInfo(), l.IsAlert(), l.IsError(), l.IsFatal())
		}
	}
	l.WithLevel("info")
	if l.LevelInt != 1 {
		t.Fatalf("WithLevel info LevelInt = %d", l.LevelInt)
	}
}

func TestLogMethodsRespectLevel(t *testing.T) {
	buf := captureLog(t)
	l := New().WithName("unit")
	l.SetLevel(Error)

	l.Debug("hidden-debug")
	l.Info("hidden-info")
	l.Alert("hidden-alert")
	l.Error("visible-error")
	l.Fatal("visible-fatal")
	l.Errorf("visible-%s", "errorf")

	out := buf.String()
	for _, hidden := range []string{"hidden-debug", "hidden-info", "hidden-alert"} {
		if strings.Contains(out, hidden) {
			t.Fatalf("did not expect %q in %q", hidden, out)
		}
	}
	for _, want := range []string{"visible-error", "visible-fatal", "visible-errorf", "unit:"} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected %q in %q", want, out)
		}
	}
}

func TestFormatWithoutArgsKeepsPercent(t *testing.T) {
	l := New().WithName("fmt")
	got := l.format("100%")
	if got != "fmt: 100%" {
		t.Fatalf("format = %q", got)
	}
	got = l.format("n=%d", 3)
	if got != "fmt: n=3" {
		t.Fatalf("format args = %q", got)
	}
}

func TestInitWritesToFile(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "app.log")
	l := New().WithName("file")
	l.Filename = file
	l.SetLevel(Info)
	l.Init()
	l.Info("to-file")
	l.Close()
	log.SetOutput(os.Stdout)

	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "to-file") {
		t.Fatalf("log file = %q, want to-file", data)
	}
}

func TestPackageInit(t *testing.T) {
	Init(Config{Level: Info})
	if Root.LevelInt != 1 {
		t.Fatalf("Init level = %d, want 1", Root.LevelInt)
	}
	Root.SetLevel(Debug)
}

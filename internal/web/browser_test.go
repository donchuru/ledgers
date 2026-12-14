package web

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeBrowsers puts stand-in browsers on PATH that write how they were called
// to opened.txt, and returns that file's path
func fakeBrowsers(t *testing.T, names ...string) string {
	dir := t.TempDir()
	opened := filepath.Join(dir, "opened.txt")
	for _, name := range names {
		script := "#!/bin/sh\necho " + name + " \"$@\" > \"" + opened + "\"\n"
		if err := os.WriteFile(filepath.Join(dir, name), []byte(script), 0755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir)
	return opened
}

// waitForFile returns path's contents once something writes them, since
// browsers are started without waiting
func waitForFile(t *testing.T, path string) string {
	for deadline := time.Now().Add(2 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if b, err := os.ReadFile(path); err == nil && len(b) > 0 {
			return strings.TrimSpace(string(b))
		}
	}
	t.Fatalf("no browser was opened")
	return ""
}

func TestOpenBrowserOnLinux(t *testing.T) {
	const url = "http://127.0.0.1:8000/token/"
	tests := []struct {
		name      string
		installed []string
		want      string
	}{
		{"chrome app window first", []string{"xdg-open", "chromium", "google-chrome"}, "google-chrome --app=" + url},
		{"chromium when there's no chrome", []string{"xdg-open", "chromium-browser"}, "chromium-browser --app=" + url},
		{"default browser otherwise", []string{"xdg-open"}, "xdg-open " + url},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opened := fakeBrowsers(t, tt.installed...)

			if err := openBrowser("linux", url); err != nil {
				t.Fatal(err)
			}

			if got := waitForFile(t, opened); got != tt.want {
				t.Errorf("opened with %q, want %q", got, tt.want)
			}
		})
	}
}

func TestOpenBrowserOnLinuxWithoutABrowser(t *testing.T) {
	fakeBrowsers(t)

	err := openBrowser("linux", "http://127.0.0.1:8000/token/")

	if err == nil || !strings.Contains(err.Error(), "no browser found") {
		t.Errorf("error = %v, want one saying no browser was found", err)
	}
}

package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestEditorOpensPathWithSpacesAsOneFile(t *testing.T) {
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "touch") // a stand-in editor that leaves a trace
	path := filepath.Join(t.TempDir(), "on going back to work")

	cmd, inTerminal, _ := editorCommand(path)
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(path); !inTerminal || err != nil {
		t.Errorf("inTerminal = %v, stat = %v; want $EDITOR to have opened %q", inTerminal, err, path)
	}
}

func TestEditorAcceptsFlags(t *testing.T) {
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "touch -c") // -c: don't create, so nothing appears
	path := filepath.Join(t.TempDir(), "today.txt")

	cmd, _, _ := editorCommand(path)

	if err := cmd.Run(); err != nil {
		t.Fatalf("editor with flags failed: %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("the -c flag was ignored")
	}
}

func TestVisualWinsOverEditor(t *testing.T) {
	t.Setenv("VISUAL", "touch")
	t.Setenv("EDITOR", "false")

	cmd, _, _ := editorCommand(filepath.Join(t.TempDir(), "today.txt"))

	if err := cmd.Run(); err != nil {
		t.Errorf("ran $EDITOR instead of $VISUAL: %v", err)
	}
}

func TestNoEditorSetOnMacUsesTextEdit(t *testing.T) {
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "")

	cmd, inTerminal, _ := editorFor("darwin", "/j/today.txt")

	if want := []string{"open", "-a", "TextEdit", "/j/today.txt"}; inTerminal || !slices.Equal(cmd.Args, want) {
		t.Errorf("got (%q, inTerminal %v), want %q", cmd.Args, inTerminal, want)
	}
}

// fakeEditors puts stand-in editors on PATH that write how they were called
// to opened.txt, and returns the folder they're in
func fakeEditors(t *testing.T, names ...string) string {
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "")
	dir := t.TempDir()
	for _, name := range names {
		script := "#!/bin/sh\necho " + name + " \"$@\" > \"" + filepath.Join(dir, "opened.txt") + "\"\n"
		if err := os.WriteFile(filepath.Join(dir, name), []byte(script), 0755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir)
	return dir
}

func TestNoEditorSetOnLinuxOpensAtTheEnd(t *testing.T) {
	tests := []struct {
		name      string
		installed []string
		want      string
	}{
		{"prefers nano", []string{"nano", "vi"}, "nano +6"},
		{"falls back to vi without nano", []string{"vi"}, "vi +6"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := fakeEditors(t, tt.installed...)
			// a new entry: header, blank line, date stamp, then the empty line 6
			journal := filepath.Join(dir, "today.txt")
			os.WriteFile(journal, []byte("---\nTitle: today\n---\n\nMonday, Dec 14, 2026\n\n"), 0644)

			cmd, inTerminal, err := editorFor("linux", journal)
			if err != nil {
				t.Fatal(err)
			}
			if err := cmd.Run(); err != nil {
				t.Fatal(err)
			}

			got, _ := os.ReadFile(filepath.Join(dir, "opened.txt"))
			if want := tt.want + " " + journal; !inTerminal || strings.TrimSpace(string(got)) != want {
				t.Errorf("opened %q (inTerminal %v), want %q in the terminal", got, inTerminal, want)
			}
		})
	}
}

func TestNoEditorAtAllOnLinux(t *testing.T) {
	fakeEditors(t)

	_, _, err := editorFor("linux", "/j/today.txt")

	if err == nil || !strings.Contains(err.Error(), "set $EDITOR") {
		t.Errorf("error = %v, want one saying to set $EDITOR", err)
	}
}

func TestLastLine(t *testing.T) {
	dir := t.TempDir()
	tests := []struct {
		contents string
		want     int
	}{
		{"one\ntwo\n\n", 3},
		{"one\ntwo", 2},
		{"", 1},
	}
	for _, tt := range tests {
		path := filepath.Join(dir, "j.txt")
		os.WriteFile(path, []byte(tt.contents), 0644)
		if got := lastLine(path); got != tt.want {
			t.Errorf("lastLine(%q) = %d, want %d", tt.contents, got, tt.want)
		}
	}
	if got := lastLine(filepath.Join(dir, "missing.txt")); got != 1 {
		t.Errorf("lastLine(missing) = %d, want 1", got)
	}
}

package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestEditorOpensPathWithSpacesAsOneFile(t *testing.T) {
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "touch") // a stand-in editor that leaves a trace
	path := filepath.Join(t.TempDir(), "on going back to work")

	cmd, inTerminal := editorCommand(path)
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

	cmd, _ := editorCommand(path)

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

	cmd, _ := editorCommand(filepath.Join(t.TempDir(), "today.txt"))

	if err := cmd.Run(); err != nil {
		t.Errorf("ran $EDITOR instead of $VISUAL: %v", err)
	}
}

func TestNoEditorSetOnMacUsesTextEdit(t *testing.T) {
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "")

	cmd, inTerminal := editorFor("darwin", "/j/today.txt")

	if want := []string{"open", "-a", "TextEdit", "/j/today.txt"}; inTerminal || !slices.Equal(cmd.Args, want) {
		t.Errorf("got (%q, inTerminal %v), want %q", cmd.Args, inTerminal, want)
	}
}

// fakeEditors puts stand-in editors on PATH that write the file they were
// given to opened.txt, and returns the folder they're in
func fakeEditors(t *testing.T, names ...string) string {
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "")
	dir := t.TempDir()
	for _, name := range names {
		script := "#!/bin/sh\nprintf '" + name + " %s' \"$1\" > \"" + filepath.Join(dir, "opened.txt") + "\"\n"
		if err := os.WriteFile(filepath.Join(dir, name), []byte(script), 0755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir)
	return dir
}

func TestNoEditorSetOnLinux(t *testing.T) {
	tests := []struct {
		name      string
		installed []string
		want      string
	}{
		{"prefers nano", []string{"nano", "vi"}, "nano /j/today.txt"},
		{"falls back to vi without nano", []string{"vi"}, "vi /j/today.txt"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := fakeEditors(t, tt.installed...)

			cmd, inTerminal := editorFor("linux", "/j/today.txt")
			if err := cmd.Run(); err != nil {
				t.Fatal(err)
			}

			got, _ := os.ReadFile(filepath.Join(dir, "opened.txt"))
			if !inTerminal || string(got) != tt.want {
				t.Errorf("opened %q (inTerminal %v), want %q in the terminal", got, inTerminal, tt.want)
			}
		})
	}
}

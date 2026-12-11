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

	cmd, custom := editorCommand(path)
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(path); !custom || err != nil {
		t.Errorf("custom = %v, stat = %v; want $EDITOR to have opened %q", custom, err, path)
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

func TestNoEditorSetFallsBackToTextEdit(t *testing.T) {
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "")

	cmd, custom := editorCommand("/j/today.txt")

	if want := []string{"open", "-a", "TextEdit", "/j/today.txt"}; custom || !slices.Equal(cmd.Args, want) {
		t.Errorf("got (%q, custom %v), want %q", cmd.Args, custom, want)
	}
}

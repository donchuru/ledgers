package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeHome points the home directory at an empty temp dir for one test
func fakeHome(t *testing.T) string {
	home := t.TempDir()
	t.Setenv("HOME", home)
	return home
}

func TestJournalsDirBeforeConfigAsksForSetup(t *testing.T) {
	fakeHome(t)

	_, err := journalsDir()

	if err == nil || !strings.Contains(err.Error(), "ledgers config") {
		t.Errorf("journalsDir() error = %v, want one pointing to `ledgers config`", err)
	}
}

func TestJournalsDirReadsSavedFolder(t *testing.T) {
	home := fakeHome(t)
	os.MkdirAll(filepath.Join(home, ".ledgers_config"), 0755)
	os.WriteFile(filepath.Join(home, ".ledgers_config", "init.txt"), []byte("Ada\n/journals/here\n"), 0644)

	dir, err := journalsDir()

	if err != nil || dir != "/journals/here" {
		t.Errorf("journalsDir() = (%q, %v), want /journals/here", dir, err)
	}
}

func TestConfigureExpandsTildeAndCreatesFolder(t *testing.T) {
	home := fakeHome(t)

	err := configure(strings.NewReader("Ada\n~/my journals \n"))

	want := filepath.Join(home, "my journals")
	if dir, _ := journalsDir(); err != nil || dir != want {
		t.Errorf("after configure, journalsDir() = %q (err %v), want %q", dir, err, want)
	}
	if info, err := os.Stat(want); err != nil || !info.IsDir() {
		t.Errorf("journals folder %q wasn't created: %v", want, err)
	}
}

func TestRunRejectsUnknownCommands(t *testing.T) {
	fakeHome(t)

	err := run([]string{"bogus"})

	if err == nil || !strings.Contains(err.Error(), "Usage:") {
		t.Errorf("run(bogus) error = %v, want the usage", err)
	}
}

func TestRunWithoutConfigAsksForSetup(t *testing.T) {
	fakeHome(t)

	for _, args := range [][]string{nil, {"-m"}, {"write", "today"}} {
		if err := run(args); err == nil || !strings.Contains(err.Error(), "ledgers config") {
			t.Errorf("run(%q) error = %v, want one pointing to `ledgers config`", args, err)
		}
	}
}

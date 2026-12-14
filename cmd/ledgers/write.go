package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/donchuru/ledgers/internal/header"
	"github.com/donchuru/ledgers/internal/web"
)

// write adds a dated entry to the journal named by args, creating it if
// needed, and opens it for writing
func write(args []string) error {
	args, inBrowser := removeFlag(args, "-web")
	entry := createLedgerEntry(args)
	if err := entry.save(location); err != nil {
		return fmt.Errorf("couldn't save journal: %w", err)
	}
	file := filepath.Join(location, entry.filename)

	if inBrowser {
		if err := web.Open(file); err != nil {
			return err
		}
		fmt.Printf("Opening up '%s' in your browser...\n", entry.filename)
		return nil
	}

	cmd, inTerminal, err := editorCommand(file)
	if err != nil {
		return err
	}
	if inTerminal {
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
		return cmd.Run()
	}
	fmt.Println("Don't forget to save (⌘S)")
	return cmd.Start()
}

// removeFlag returns args without flag, and whether flag was there
func removeFlag(args []string, flag string) ([]string, bool) {
	i := slices.Index(args, flag)
	if i == -1 {
		return args, false
	}
	return slices.Delete(slices.Clone(args), i, i+1), true
}

type LedgerEntry struct {
	filename string
	tags     []string
}

// createLedgerEntry reads a title and -t tags from args; no title means today's date
func createLedgerEntry(args []string) LedgerEntry {
	entry := LedgerEntry{}

	// Check for -t flag and extract tags
	tIndex := slices.Index(args, "-t")
	if tIndex != -1 && tIndex < len(args)-1 {
		entry.tags = args[tIndex+1:]
		args = args[:tIndex] // Remove -t and tags from args
	}

	if len(args) == 0 {
		entry.filename = time.Now().Format("2006-01-02") + ".txt"
	} else {
		entry.filename = strings.Join(args, " ") + ".txt"
	}

	return entry
}

func (entry LedgerEntry) save(location string) error {
	filepath := filepath.Join(location, entry.filename)
	title := strings.TrimSuffix(entry.filename, ".txt")

	// New journals get a fresh header; existing ones keep theirs (or get one
	// built from the old format) and have the new entry appended
	h := header.Header{Title: title, Created: time.Now().Format(header.DateLayout)}
	body := "\n"
	info, err := os.Stat(filepath)
	if err == nil {
		raw, err := os.ReadFile(filepath)
		if err != nil {
			return err
		}
		var ok bool
		if h, body, ok = header.Parse(string(raw)); !ok {
			h, body = header.FromLegacy(title, string(raw), info.ModTime())
		}
		body += "\n\n"
	} else if !os.IsNotExist(err) {
		return err
	}
	h.AddTags(entry.tags...)

	content := h.String() + body + time.Now().Format(header.StampLayout) + "\n\n"
	return os.WriteFile(filepath, []byte(content), 0644)
}

package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// configPath is where `ledgers config` saves your name and journals folder
func configPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".ledgers_config", "init.txt"), nil
}

// journalsDir returns the journals folder saved by `ledgers config`
func journalsDir() (string, error) {
	path, err := configPath()
	if err != nil {
		return "", err
	}
	raw, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	lines := strings.Split(string(raw), "\n")
	if len(lines) < 2 || strings.TrimSpace(lines[1]) == "" {
		return "", errors.New("no journals folder set up yet: run `ledgers config` first")
	}
	return strings.TrimSpace(lines[1]), nil
}

// configure asks for your name and journals folder, creates the folder and
// saves both
func configure(in io.Reader) error {
	scanner := bufio.NewScanner(in)

	fmt.Println("Prompt 1/2: Please enter your name: ")
	scanner.Scan()
	name := scanner.Text()

	fmt.Println("Prompt 2/2: Please enter where you'd like to store your journals (Paste with Command+V): ")
	scanner.Scan()
	dir := strings.TrimSpace(scanner.Text())

	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	if rest, ok := strings.CutPrefix(dir, "~/"); ok {
		dir = filepath.Join(home, rest)
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	path, err := configPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(name+"\n"+dir), 0644)
}

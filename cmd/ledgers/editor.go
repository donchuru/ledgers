package main

import (
	"errors"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
)

// editorCommand opens path in $VISUAL or $EDITOR. With neither set, it uses
// TextEdit on macOS and nano (or vi, if nano is missing) elsewhere.
// inTerminal is false only for TextEdit, whose command returns at once; the
// rest may need this terminal, so run them to completion.
func editorCommand(path string) (cmd *exec.Cmd, inTerminal bool, err error) {
	return editorFor(runtime.GOOS, path)
}

func editorFor(goos, path string) (cmd *exec.Cmd, inTerminal bool, err error) {
	for _, name := range []string{"VISUAL", "EDITOR"} {
		if editor := os.Getenv(name); editor != "" {
			// through sh, like git, so editors with flags ("code --wait") work
			// and a path with spaces stays one argument
			return exec.Command("sh", "-c", editor+` "$1"`, "sh", path), true, nil
		}
	}
	if goos == "darwin" {
		return exec.Command("open", "-a", "TextEdit", path), false, nil
	}
	for _, editor := range []string{"nano", "vi"} {
		if _, err := exec.LookPath(editor); err == nil {
			// start on the last line, where the new entry goes, so typing
			// right away can't land in the header
			return exec.Command(editor, "+"+strconv.Itoa(lastLine(path)), path), true, nil
		}
	}
	return nil, false, errors.New("no editor found: set $EDITOR, or install nano or vi")
}

// lastLine returns the number of path's last line, or 1 if it can't be read
func lastLine(path string) int {
	raw, err := os.ReadFile(path)
	if err != nil || len(raw) == 0 {
		return 1
	}
	text := string(raw)
	n := strings.Count(text, "\n")
	if !strings.HasSuffix(text, "\n") {
		n++ // the last line has no newline of its own
	}
	return n
}

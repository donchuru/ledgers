package main

import (
	"os"
	"os/exec"
	"runtime"
)

// editorCommand opens path in $VISUAL or $EDITOR. With neither set, it uses
// TextEdit on macOS and nano (or vi, if nano is missing) elsewhere.
// inTerminal is false only for TextEdit, whose command returns at once; the
// rest may need this terminal, so run them to completion.
func editorCommand(path string) (cmd *exec.Cmd, inTerminal bool) {
	return editorFor(runtime.GOOS, path)
}

func editorFor(goos, path string) (cmd *exec.Cmd, inTerminal bool) {
	for _, name := range []string{"VISUAL", "EDITOR"} {
		if editor := os.Getenv(name); editor != "" {
			// through sh, like git, so editors with flags ("code --wait") work
			// and a path with spaces stays one argument
			return exec.Command("sh", "-c", editor+` "$1"`, "sh", path), true
		}
	}
	if goos == "darwin" {
		return exec.Command("open", "-a", "TextEdit", path), false
	}
	if _, err := exec.LookPath("nano"); err == nil {
		return exec.Command("nano", path), true
	}
	return exec.Command("vi", path), true
}

package main

import (
	"os"
	"os/exec"
)

// editorCommand opens path in $VISUAL or $EDITOR, or in TextEdit if neither is
// set. custom is true for $VISUAL or $EDITOR: they may need this terminal, so
// run them to completion. TextEdit's command returns at once.
func editorCommand(path string) (cmd *exec.Cmd, custom bool) {
	for _, name := range []string{"VISUAL", "EDITOR"} {
		if editor := os.Getenv(name); editor != "" {
			// through sh, like git, so editors with flags ("code --wait") work
			// and a path with spaces stays one argument
			return exec.Command("sh", "-c", editor+` "$1"`, "sh", path), true
		}
	}
	return exec.Command("open", "-a", "TextEdit", path), false
}

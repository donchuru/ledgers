# Records the README demo with https://github.com/charmbracelet/vhs
# Run from the repo root: vhs demo/demo.tape
# It uses sample journals in a throwaway home, never your own.

Output demo/demo.gif

Set Shell "bash"
Set FontSize 22
Set Width 1200
Set Height 640
Set Padding 30
Set Theme "Catppuccin Mocha"
Set TypingSpeed 70ms

Hide
Type 'export HOME="$(demo/setup.sh)" && export PATH="$HOME/bin:$PATH" EDITOR=vim && cd ~ && clear'
Enter
Sleep 4s
Show

# browse, then fuzzy-search: "gbw" finds "on going back to work"
Type "ledgers"
Sleep 400ms
Enter
Sleep 2s
Type@250ms "gbw"
Sleep 1.5s

# open it in $EDITOR, add a line, and come back to the list
Enter
Sleep 1.5s
Type "Go"
Enter
Type "Second week back. Mornings are getting easier."
Escape
Sleep 800ms
Type ":wq"
Enter
Sleep 1s
Escape
Sleep 600ms
Escape
Sleep 600ms
Hide
Type "clear"
Enter
Show

# start a new journal with a tag
Type 'ledgers write "trip to lisbon" -t travel'
Sleep 500ms
Enter
Sleep 1.5s
Type "Go"
Type "Landed at 7am. Pastel de nata before anything else."
Escape
Sleep 800ms
Type ":wq"
Enter
Sleep 600ms
Hide
Type "clear"
Enter
Show

# most recently modified first
Type "ledgers -m"
Sleep 400ms
Enter
Sleep 3.5s
Escape
Sleep 500ms

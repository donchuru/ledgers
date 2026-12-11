#!/bin/bash
# Builds ledgers into a throwaway home holding the sample journals, and prints
# that home's path. demo.tape uses it, so recordings never touch your own
# config or journals.
set -euo pipefail

repo=$(cd "$(dirname "$0")/.." && pwd)
home=$(mktemp -d)
mkdir -p "$home/bin" "$home/.ledgers_config"
go build -C "$repo" -o "$home/bin/ledgers" ./ledgers_mac/ledgers
cp -R "$repo/demo/journals" "$home/journals"
printf 'Demo\n%s\n' "$home/journals" > "$home/.ledgers_config/init.txt"

# spread out last-modified dates so `ledgers -m` has something to sort
cd "$home/journals"
touch -t 202606120900 "letters to future me.txt"
touch -t 202608030900 "ideas for the garden.txt"
touch -t 202609300900 "dream journal.txt"
touch -t 202610140900 "reading notes.txt"
touch -t 202611050900 "on going back to work.txt"
touch -t 202611200900 "running log.txt"
touch -t 202612080900 "2026-12-08.txt"

echo "$home"

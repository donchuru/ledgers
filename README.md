# Ledgers

Plain-text journals you write and search from the terminal, on macOS.

![Searching journals, editing one in vim, and starting a new one](demo/demo.gif)

Each journal is a `.txt` file in a folder you choose, with a short header for its title, creation date and tags. `ledgers` lists them; type a few letters to fuzzy-search titles and tags, then press `Return` to write in your own editor.

*"ledgers" === "journals". I may use them interchangeably.*

## Install

With [Homebrew](https://brew.sh):

```sh
brew install donchuru/tap/ledgers
```

Or with Go 1.24 or later:

```sh
go install github.com/donchuru/ledgers/ledgers_mac/ledgers@latest
```

Then set your name and the folder your journals live in:

```sh
ledgers config
```

## Usage

| Command | What it does |
|---|---|
| `ledgers` | Browse and search your journals, A to Z |
| `ledgers -m` | Same, most recently modified first |
| `ledgers write <title>` | Add a dated entry to a journal, creating it if needed |
| `ledgers write` | Same, for a journal named after today's date |
| `ledgers write <title> -t <tag> ...` | Also tag it (put `-t` last) |
| `ledgers write <title> -web` | Write in a Chrome window instead of your editor |
| `ledgers --help` | List these commands |

In the list, start typing to search: `gbw` finds "on going back to work", best match first. Use ↑/↓ to move, `enter` to open the journal in your editor, `tab` to open it in Chrome, `esc` to clear the search (or quit if it's already empty) and `ctrl+c` to quit.

Quote titles and tags that have spaces, e.g. `ledgers write "dream log" -t "dream interpretations" sleep`.

Journals open in `$VISUAL` or `$EDITOR`. A terminal editor like vim takes over the terminal and hands it back to the list when you quit. With neither variable set, journals open in TextEdit.

## Writing in the browser

Add `-web` to write in a Chrome window instead, e.g. `ledgers write newDoc -web`.
The page is plain and quiet, styled like [donchuru.github.io](https://donchuru.github.io/): the title, the date and tags, then the journal itself with your cursor at the end.

- Everything you type autosaves a second after you pause, and `⌘S` saves right away. The note in the bottom-right corner says `saved`, or `not saved — retrying` in red if something's wrong.
- Edit the tags under the title (comma-separated) and they're saved to the header.
- The journal is still a plain text file, so it opens in your editor and shows up in `ledgers` like any other.
- The terminal is free as soon as Chrome opens. A small local server runs in the background while the window is open, then exits a few seconds after you close it.

To open an existing journal in the browser without adding a new entry, select it in `ledgers` and press `tab`.

<img width="1467" height="956" alt="A journal open in the browser editor" src="https://github.com/user-attachments/assets/5797ab11-04f6-4661-b58c-79cf91802872" />

## Journal format

Every journal starts with a header:

```
----------------------------------------------------
Title:   newDoc
Created: 2024-09-09
Tags:    random, dream interpretations
----------------------------------------------------
```

You can edit the header by hand (e.g. to add tags). Keep tags comma-separated.

Journals created before headers existed can be converted once (back up your journals folder first):

```sh
go run ./ledgers_mac/migrate_headers /path/to/your/journals
```

## Development

```sh
make build            # builds ledgers_mac/mac_dist/ledgers
go test ./...
vhs demo/demo.tape    # re-records the demo GIF from the sample journals in demo/
```

`ledgers_windows/` holds an older Windows version that isn't maintained.

## License

[MIT](LICENSE)

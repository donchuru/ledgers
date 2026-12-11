.PHONY: build

# The web editor pulls in Apple frameworks, and macOS won't launch binaries that
# link them without an LC_UUID, which Go 1.22's own linker doesn't write.
# The system linker does.
LINK := -ldflags=-linkmode=external

build:
	go build $(LINK) -o ledgers_mac/mac_dist/ledgers ./ledgers_mac/ledgers

# MacMix task runner. Run `just` to see everything.

# Where `just install` puts the binary.
install-dir := env('MACMIX_INSTALL_DIR', env('HOME') / '.local/bin')

# Local build output, kept out of the install path.
build-dir := 'bin'

[private]
default:
    @just --list --unsorted

# Compile the mixer into ./bin/macmix
build:
    go build -o {{ build-dir }}/macmix ./cmd/macmix

# Run the test suite
test *args:
    go test {{ args }} ./...

# Run the test suite with the race detector, as CI does
test-race *args:
    go test -race {{ args }} ./...

# Report suspicious constructs
vet:
    go vet ./...

# Run golangci-lint with .golangci.yml (version pinned in mise.toml)
lint:
    golangci-lint run ./...

# Fail if go.mod or go.sum need tidying
tidy-check:
    go mod tidy -diff

# Format every Go file in place
fmt:
    gofmt -w .

# Fail if any Go file is unformatted
fmt-check:
    #!/usr/bin/env sh
    unformatted=$(gofmt -l ./cmd ./internal)
    if [ -n "$unformatted" ]; then
        echo "unformatted files:" >&2
        echo "$unformatted" >&2
        exit 1
    fi

# Everything CI checks: fmt, tidy, vet, lint, race tests
check: fmt-check tidy-check vet lint test-race

# Build and install macmix into ~/.local/bin
install:
    go build -o {{ install-dir }}/macmix ./cmd/macmix
    @echo "installed {{ install-dir }}/macmix"

# Remove the installed binary
uninstall:
    rm -f {{ install-dir }}/macmix

# Start the mixer without installing it
run *args:
    go run ./cmd/macmix {{ args }}

# Build the universal release binary into ./dist, unsigned: just dist 1.2.3
dist version:
    scripts/build-release.sh {{ version }} dist

# Delete build output
clean:
    rm -rf {{ build-dir }} dist

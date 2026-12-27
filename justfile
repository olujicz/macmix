# MacMix task runner. Run `just` to see everything.

# Where `just install` puts the binary.
install-dir := env('MACMIX_INSTALL_DIR', env('HOME') / '.local/bin')

# Local build output, kept out of the install path.
build-dir := 'bin'

# Find Blood where its installer puts it, even when it is not on PATH.
export PATH := env('HOME') / '.blood/bin:' + env('PATH')

[private]
default:
    @just --list --unsorted

# Compile the mixer into ./bin/macmix
build:
    @mkdir -p {{ build-dir }}
    blood build -o {{ build-dir }}/macmix

# Run the test suite; pass arguments, as in: just test -k mouse
test *args:
    blood test {{ args }}

# Run the test suite with the thread sanitizer, as CI does
test-race *args:
    blood test --tsan {{ args }}

# Check types and ownership
typecheck:
    blood check

# Report suspicious or dead code
lint:
    blood lint

# Everything CI checks: types, lint, thread-sanitized tests
check: typecheck lint test-race

# Build and install macmix into ~/.local/bin
install:
    @mkdir -p {{ install-dir }}
    blood build -o {{ install-dir }}/macmix
    @echo "installed {{ install-dir }}/macmix"

# Remove the installed binary
uninstall:
    rm -f {{ install-dir }}/macmix

# Start the mixer without installing it
run *args: build
    {{ build-dir }}/macmix {{ args }}

# Build the release binary into ./dist, unsigned: just dist 1.2.3
dist version:
    scripts/build-release.sh {{ version }} dist

# Delete build output
clean:
    rm -rf {{ build-dir }} dist

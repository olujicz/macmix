package main

import (
	"os/exec"
	"slices"
	"strings"
	"testing"
)

// Importing Lip Gloss's compat package queries the terminal from an init
// function. That would put escape sequences in front of the output of every
// command, including "macmix status --json".
func TestBinaryDoesNotQueryTheTerminalAtStartup(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", ".").Output()
	if err != nil {
		t.Skipf("cannot list dependencies: %v", err)
	}
	if slices.Contains(strings.Fields(string(out)), "charm.land/lipgloss/v2/compat") {
		t.Fatal("macmix imports charm.land/lipgloss/v2/compat")
	}
}

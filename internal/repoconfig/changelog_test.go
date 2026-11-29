package repoconfig

import (
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// TestChangelogKeepsItsShape: CHANGELOG.md begins with what is not yet
// released, lists releases newest first with their dates, and sorts
// entries under the few headings it knows, each entry one line of a list
// (ADR-draft-a-changelog-in-the-repository).
func TestChangelogKeepsItsShape(t *testing.T) {
	data, err := os.ReadFile("../../CHANGELOG.md")
	if err != nil {
		t.Fatal(err)
	}
	release := regexp.MustCompile(`^## (\d+)\.(\d+)\.(\d+) — \d{4}-\d{2}-\d{2}$`)
	kinds := map[string]int{"Security": 1, "Added": 2, "Changed": 3, "Fixed": 4, "Removed": 5}
	var sections, last, lastKind int
	var prev [3]int
	inSection, entries := false, 0
	closeSection := func(line int) {
		if inSection && last > 0 && entries == 0 {
			t.Errorf("line %d: the heading on line %d has no entry", line, last)
		}
	}
	for i, line := range strings.Split(string(data), "\n") {
		n := i + 1
		switch {
		case strings.HasPrefix(line, "## "):
			closeSection(n)
			sections++
			lastKind, inSection, last, entries = 0, false, 0, 0
			if sections == 1 {
				if line != "## Unreleased" {
					t.Fatalf("line %d: the first section is %q, want ## Unreleased", n, line)
				}
				continue
			}
			m := release.FindStringSubmatch(line)
			if m == nil {
				t.Errorf("line %d: %q is not a release heading such as ## 0.21.7 — 2026-11-28", n, line)
				continue
			}
			var v [3]int
			for j := range v {
				v[j], _ = strconv.Atoi(m[j+1])
			}
			if sections > 2 && !older(v, prev) {
				t.Errorf("line %d: release %s is not older than the one above it", n, line[3:])
			}
			prev = v
		case strings.HasPrefix(line, "### "):
			closeSection(n)
			k, ok := kinds[line[4:]]
			if !ok {
				t.Errorf("line %d: %q is not one of Security, Added, Changed, Fixed, Removed", n, line)
			}
			if sections == 0 {
				t.Errorf("line %d: a heading of entries before the first section", n)
			}
			if ok && k <= lastKind {
				t.Errorf("line %d: %q stands out of order or twice in its release", n, line)
			}
			lastKind, inSection, last, entries = k, true, n, 0
		case strings.HasPrefix(line, "- "):
			if !inSection {
				t.Errorf("line %d: an entry outside Security, Added, Changed, Fixed or Removed", n)
			}
			entries++
		case inSection && strings.TrimSpace(line) != "":
			t.Errorf("line %d: an entry is one line beginning with \"- \"", n)
		}
	}
	closeSection(0)
	if sections < 1 {
		t.Fatal("CHANGELOG.md has no section")
	}
}

// older reports whether version a is older than b.
func older(a, b [3]int) bool {
	for i := range a {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return false
}

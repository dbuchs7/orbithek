package manualcheck

import (
	"path"
	"regexp"
	"slices"
	"strings"
)

// Check D (ADR-draft-a-pull-request-says-what-changes): a pull request
// that changes what ships changes CHANGELOG.md, or says in its description
// why it need not. The rule judges by files, not by meaning: what ships is
// the server's code, the UI it serves and the files an operator starts it
// with. A change of those that nobody sees or relies on, such as a
// refactoring, gives the reason in a line of its own, "Changelog: not
// needed — <reason>".

// Changelog is the file that says what changes from release to release
// (ADR-0269).
const Changelog = "CHANGELOG.md"

// shippedFiles are the files outside the code that an operator starts the
// server with.
var shippedFiles = []string{"Dockerfile", "compose.yaml"}

// Ships reports whether a path is part of what ships: a Go file of the
// server that is no test, a file the UI serves, or a file an operator
// starts the server with. Tests, their data, the checks of the repository
// itself and the documents are none.
func Ships(p string) bool {
	if slices.Contains(shippedFiles, p) {
		return true
	}
	if strings.HasPrefix(p, "internal/web/static/") {
		return true
	}
	if path.Ext(p) != ".go" || strings.HasSuffix(p, "_test.go") || strings.Contains(p, "/testdata/") {
		return false
	}
	if strings.HasPrefix(p, "cmd/orbithek/") {
		return true
	}
	if !strings.HasPrefix(p, "internal/") {
		return false
	}
	for _, tool := range []string{"internal/manualcheck/", "internal/repoconfig/", "internal/budget/"} {
		if strings.HasPrefix(p, tool) {
			return false
		}
	}
	return true
}

// shipped lists the changed files that ship, sorted.
func shipped(changed []string) []string {
	var out []string
	for _, p := range changed {
		if Ships(p) {
			out = append(out, p)
		}
	}
	slices.Sort(out)
	return out
}

// changelogNotNeededRE is the line by which a description says the
// changelog needs no line: "Changelog: not needed — <reason>".
var changelogNotNeededRE = regexp.MustCompile(`(?im)^[ \t]*Changelog:[ \t]*not needed[ \t]*(?:—|–|-{1,2})[ \t]*(\S[^\r\n]*?)[ \t]*\r?$`)

// ChangelogNotNeeded returns the reason of the description's "Changelog:
// not needed" line, or "" when it has none or the line gives no reason.
func ChangelogNotNeeded(body string) string {
	if m := changelogNotNeededRE.FindStringSubmatch(body); m != nil {
		return m[1]
	}
	return ""
}

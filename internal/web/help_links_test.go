package web

import (
	"io/fs"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// helpCallRE finds a call of helpLink or helpHref (assets/help.js) and
// its argument, up to the closing bracket: a literal, a name, or a name
// indexed, as in helpLink(helpFor[id]).
var helpCallRE = regexp.MustCompile(`\bhelp(?:Link|Href)\(\s*([^()]*?)\s*\)`)

// directRE finds a link to a chapter of the manual written out, as in
// "#/manual?section=roadmap" or "#/manual?lang=de&section=roadmap", in
// code or in a comment; the section it names, or nothing where the
// address is put together, as in "#/manual?section=" + name.
var directRE = regexp.MustCompile(`#/manual\?(?:[^"'\s#)]*&)?section=([a-z0-9][a-z0-9-]*)?`)

// helpLiteralRE is a section written as a string literal.
var helpLiteralRE = regexp.MustCompile(`^"([^"]*)"$`)

// helpNameRE is a section held by a name, optionally indexed: the name is
// what the module declares.
var helpNameRE = regexp.MustCompile(`^([A-Za-z_$][\w$]*)(?:\[[^\]]*\])?$`)

// stringRE finds the string literals of a declaration.
var stringRE = regexp.MustCompile(`"([^"\\]*)"`)

// anchorRE is a heading of the manual with its anchor, {#roadmap}, as
// assets/manual.js reads it.
var anchorRE = regexp.MustCompile(`^#{1,6}\s.*?\s*\{#([a-z0-9][a-z0-9-]*)\}\s*$`)

// manualAnchors lists the anchors of a manual's headings, leaving out
// fenced code, where a heading is no heading.
func manualAnchors(text string) map[string]bool {
	anchors := map[string]bool{}
	fence := false
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "```") || strings.HasPrefix(line, "~~~") {
			fence = !fence
			continue
		}
		if m := anchorRE.FindStringSubmatch(line); !fence && m != nil {
			anchors[m[1]] = true
		}
	}
	return anchors
}

// declaration is the statement that declares name in a module, from
// "const name =" (or let) up to the first ";" at the end of a line, so
// that an object or a ternary over several lines is read whole.
func declaration(src, name string) (string, bool) {
	re := regexp.MustCompile(`\b(?:const|let)\s+` + regexp.QuoteMeta(name) + `\s*=`)
	loc := re.FindStringIndex(src)
	if loc == nil {
		return "", false
	}
	rest := src[loc[1]:]
	if end := strings.Index(rest, ";\n"); end >= 0 {
		rest = rest[:end]
	}
	return rest, true
}

// helpSections lists the sections the UI's help links name, each with
// where it is named. A section written as a literal is taken as it is; one
// held by a name is every string literal of that name's declaration in the
// same module, such as the values of helpFor or the branches of a ternary.
// A help link whose section cannot be read so is a problem: the test
// would no longer see every link.
func helpSections(t *testing.T) (map[string][]string, []string) {
	t.Helper()
	sections := map[string][]string{}
	var problems []string
	err := fs.WalkDir(FS(), "assets", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".js") || path == "assets/help.js" {
			return err
		}
		data, err := fs.ReadFile(FS(), path)
		if err != nil {
			return err
		}
		found, bad := sectionsOf(string(data))
		for _, sec := range found {
			sections[sec] = append(sections[sec], path)
		}
		for _, p := range bad {
			problems = append(problems, path+": "+p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return sections, problems
}

// sectionsOf reads the sections the help links of one module name, and
// what keeps one from being read.
func sectionsOf(src string) (sections, problems []string) {
	for _, m := range helpCallRE.FindAllStringSubmatch(src, -1) {
		arg := m[1]
		if l := helpLiteralRE.FindStringSubmatch(arg); l != nil {
			sections = append(sections, l[1])
			continue
		}
		n := helpNameRE.FindStringSubmatch(arg)
		if n == nil {
			problems = append(problems, "help link with the section "+arg+": write a literal or a name declared in the module")
			continue
		}
		decl, ok := declaration(src, n[1])
		if !ok {
			problems = append(problems, "help link with the section "+arg+": no const or let declares "+n[1]+" in the module")
			continue
		}
		found := stringRE.FindAllStringSubmatch(decl, -1)
		if len(found) == 0 {
			problems = append(problems, "help link with the section "+arg+": the declaration of "+n[1]+" names no section")
		}
		for _, f := range found {
			sections = append(sections, f[1])
		}
	}
	for _, m := range directRE.FindAllStringSubmatch(src, -1) {
		if m[1] == "" {
			problems = append(problems, "a link to the manual is put together ("+m[0]+"…): use helpLink or helpHref with a literal or a declared name")
			continue
		}
		sections = append(sections, m[1])
	}
	return sections, problems
}

// TestHelpLinksReachTheManual: every chapter a help link of the UI opens
// (ADR-0253), through helpLink, helpHref or an address #/manual?section=
// written out, is an anchor of a heading in the manual of every language, so
// renaming or removing a section leaves no link that opens the manual at
// its top instead.
func TestHelpLinksReachTheManual(t *testing.T) {
	sections, problems := helpSections(t)
	for _, p := range problems {
		t.Error(p)
	}
	if len(sections) == 0 {
		t.Fatal("no help link found in the UI modules: the test no longer reads them")
	}
	names := make([]string, 0, len(sections))
	for s := range sections {
		names = append(names, s)
	}
	sort.Strings(names)
	for _, lang := range Languages {
		data, err := fs.ReadFile(FS(), "assets/manual/"+lang+".md")
		if err != nil {
			t.Errorf("no manual in %s: %v", lang, err)
			continue
		}
		anchors := manualAnchors(string(data))
		for _, s := range names {
			if !anchors[s] {
				t.Errorf("%s links the help section %q, which no heading of manual/%s.md carries as {#%s}: add the anchor, or link a section that exists", strings.Join(unique(sections[s]), ", "), s, lang, s)
			}
		}
	}
}

// TestHelpSectionsAreRead guards the reading of the help links itself: a
// literal, a name declared as an object and a name declared as a ternary
// over several lines each yield their sections, and an argument that is
// neither is reported; so are links to the manual written out, and one
// put together is reported.
func TestHelpSectionsAreRead(t *testing.T) {
	src := `const helpFor = { engines: "process-engines", connectors: "connectors" };
const pick = a ? "connectors-atlassian"
  : "connectors-ckan";
h("h1", {}, helpLink("roadmap"), helpLink(helpFor[id]), helpLink(pick), helpLink(x + y));
link("#/manual?section=tasks", t("tasks.help")); // see #/manual?lang=de&section=calendar
const bad = "#/manual?section=" + name;
`
	got, problems := sectionsOf(src)
	want := "roadmap process-engines connectors connectors-atlassian connectors-ckan tasks calendar"
	if strings.Join(got, " ") != want || len(problems) != 2 {
		t.Errorf("read %q with problems %q, want %q with two", strings.Join(got, " "), problems, want)
	}
	if a := manualAnchors("## A {#a}\n```\n## B {#b}\n```\n### C {#c-d}\n"); len(a) != 2 || !a["a"] || !a["c-d"] {
		t.Errorf("anchors %v, want a and c-d", a)
	}
}

// unique keeps the first of each value, in order.
func unique(list []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, v := range list {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

// Command go-skills installs the convention files as Claude Code skills.
package main

import (
	"embed"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

//go:embed skills
var skillsFS embed.FS

const usage = `usage:
  go run . install --global [skill ...]   install for all projects (~/.claude/skills)
  go run . install --local [skill ...]    install for the current project (./.claude/skills)

Skills:
  go           base Go conventions
  encore       conventions merged with Encore overrides — use instead of "go" in Encore apps
  gorelo       guide for the gorelo refactoring CLI
  ixdiff       guide for the ixdiff binary-assembly comparison CLI
  benchstat    guide for the benchstat benchmark comparison CLI
  pprof        guide for profiling with go tool pprof
  goda         guide for the goda dependency analysis CLI
  diagnostics  guide for reading Go compiler diagnostics (-gcflags)
  govulncheck  guide for the govulncheck vulnerability scanner
  deadcode     guide for the deadcode unreachable-function finder

With no skills listed, installs the default set: go gorelo.`

// selections maps CLI skill arguments to installed skill names.
var selections = map[string]string{
	"go":          "go-conventions",
	"encore":      "encore-conventions",
	"gorelo":      "gorelo",
	"ixdiff":      "ixdiff",
	"benchstat":   "benchstat",
	"pprof":       "pprof",
	"goda":        "goda",
	"diagnostics": "compiler-diagnostics",
	"govulncheck": "govulncheck",
	"deadcode":    "deadcode",
}

var defaultSelection = []string{"go", "gorelo"}

func main() {
	log.SetFlags(0)
	if err := run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run(args []string) error {
	if len(args) < 2 || args[0] != "install" {
		return errors.New(usage)
	}

	var skillsDir string
	switch args[1] {
	case "--global":
		home, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("finding home directory: %w", err)
		}
		skillsDir = filepath.Join(home, ".claude", "skills")
	case "--local":
		skillsDir = filepath.Join(".claude", "skills")
	default:
		return errors.New(usage)
	}

	selection := args[2:]
	if len(selection) == 0 {
		selection = defaultSelection
	}

	// Validate the full selection before installing anything.
	var names []string
	for _, s := range selection {
		name, ok := selections[s]
		if !ok {
			return fmt.Errorf("unknown skill %q\n%s", s, usage)
		}
		names = append(names, name)
	}

	for _, name := range names {
		dir := filepath.Join(skillsDir, name)
		files, err := skillFiles(name)
		if err != nil {
			return err
		}
		if err := install(dir, files); err != nil {
			return fmt.Errorf("installing skill %q: %w", name, err)
		}

		abs, err := filepath.Abs(dir)
		if err != nil {
			abs = dir
		}
		fmt.Printf("installed skill %q to %s\n", name, abs)
	}
	return nil
}

// skillFiles returns the file set to install, keyed by destination name.
// Every skill ships SKILL.md plus <name>.md; encore-conventions
// additionally merges the base rules into its file.
func skillFiles(name string) (map[string][]byte, error) {
	files, err := readSkillDir(name, name+".md")
	if err != nil {
		return nil, err
	}
	if name == "encore-conventions" {
		base, err := skillsFS.ReadFile("skills/go-conventions/go-conventions.md")
		if err != nil {
			return nil, err
		}
		files["encore-conventions.md"] = mergeConventions(string(base), string(files["encore-conventions.md"]))
	}
	return files, nil
}

// readSkillDir loads SKILL.md plus the named files from skills/<name>/.
func readSkillDir(name string, extra ...string) (map[string][]byte, error) {
	files := make(map[string][]byte)
	for _, f := range append([]string{"SKILL.md"}, extra...) {
		data, err := skillsFS.ReadFile("skills/" + name + "/" + f)
		if err != nil {
			return nil, err
		}
		files[f] = data
	}
	return files, nil
}

func install(dir string, files map[string][]byte) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

type section struct {
	title string // the "## ..." heading line, "" for the preamble
	body  []string
}

// mergeConventions merges the Encore delta into the base rules: delta
// sections are appended to the base section with the same title, and
// sections without a base counterpart (e.g. the Encore API reference)
// are appended at the end. The delta's preamble (title and loading
// instructions) is dropped.
func mergeConventions(base, delta string) []byte {
	baseSecs := splitSections(base)
	deltaSecs := splitSections(delta)

	baseSecs[0].body = []string{
		"",
		"Go coding conventions merged with Encore framework overrides.",
		"Where a rule below is marked as an override, it replaces the general rule for Encore apps.",
	}

	for _, d := range deltaSecs[1:] { // [0] is the delta preamble, dropped
		merged := false
		for i := range baseSecs {
			if baseSecs[i].title == d.title {
				baseSecs[i].body = append(trimBlank(baseSecs[i].body), "")
				baseSecs[i].body = append(baseSecs[i].body, trimBlank(d.body)...)
				merged = true
				break
			}
		}
		if !merged {
			baseSecs = append(baseSecs, d)
		}
	}

	var out strings.Builder
	out.WriteString("# Go + Encore Conventions\n\n")
	for _, s := range baseSecs {
		if s.title != "" {
			out.WriteString(s.title)
			out.WriteString("\n\n")
		}
		for _, line := range trimBlank(s.body) {
			out.WriteString(line)
			out.WriteString("\n")
		}
		out.WriteString("\n")
	}
	return []byte(strings.TrimRight(out.String(), "\n") + "\n")
}

// splitSections splits markdown into a preamble (index 0, everything
// before the first "## " heading) and one section per "## " heading.
func splitSections(doc string) []section {
	secs := []section{{}}
	inCode := false
	for line := range strings.SplitSeq(doc, "\n") {
		if strings.HasPrefix(line, "```") {
			inCode = !inCode
		}
		if !inCode && strings.HasPrefix(line, "## ") {
			// flush: heading starts a new section whose body follows it
			secs[len(secs)-1].body = trimBlank(secs[len(secs)-1].body)
			secs = append(secs, section{title: line})
			continue
		}
		secs[len(secs)-1].body = append(secs[len(secs)-1].body, line)
	}
	return secs
}

func trimBlank(lines []string) []string {
	for len(lines) > 0 && strings.TrimSpace(lines[0]) == "" {
		lines = lines[1:]
	}
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

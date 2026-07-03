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
  go run . install --global [encore|gorelo]   install for all projects (~/.claude/skills)
  go run . install --local [encore|gorelo]    install for the current project (./.claude/skills)

Installs the go-conventions skill. "encore" installs the
encore-conventions skill instead (base rules merged with the Encore
overrides into a single file); "gorelo" installs the gorelo
refactoring skill.`

func main() {
	log.SetFlags(0)
	if err := run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run(args []string) error {
	if len(args) < 2 || len(args) > 3 || args[0] != "install" {
		return errors.New(usage)
	}

	name := "go-conventions"
	if len(args) == 3 {
		switch args[2] {
		case "encore":
			name = "encore-conventions"
		case "gorelo":
			name = "gorelo"
		default:
			return errors.New(usage)
		}
	}

	var dir string
	switch args[1] {
	case "--global":
		home, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("finding home directory: %w", err)
		}
		dir = filepath.Join(home, ".claude", "skills", name)
	case "--local":
		dir = filepath.Join(".claude", "skills", name)
	default:
		return errors.New(usage)
	}

	files, err := skillFiles(name)
	if err != nil {
		return err
	}
	if err := install(dir, files); err != nil {
		return fmt.Errorf("installing skill: %w", err)
	}

	abs, err := filepath.Abs(dir)
	if err != nil {
		abs = dir
	}
	fmt.Printf("installed skill %q to %s\n", name, abs)
	return nil
}

// skillFiles returns the file set to install, keyed by destination name.
func skillFiles(name string) (map[string][]byte, error) {
	switch name {
	case "go-conventions":
		return readSkillDir(name, "go-conventions.md")

	case "encore-conventions":
		files, err := readSkillDir(name, "encore-conventions.md")
		if err != nil {
			return nil, err
		}
		base, err := skillsFS.ReadFile("skills/go-conventions/go-conventions.md")
		if err != nil {
			return nil, err
		}
		files["encore-conventions.md"] = mergeConventions(string(base), string(files["encore-conventions.md"]))
		return files, nil

	case "gorelo":
		return readSkillDir(name, "gorelo.md")
	}
	return nil, fmt.Errorf("unknown skill %q", name)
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

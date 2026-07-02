// Command go-skills installs the convention files as Claude Code skills.
package main

import (
	"embed"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

//go:embed go-conventions.md encore-conventions.md
var conventionFiles embed.FS

const usage = `usage:
  go run . install --global [encore]   install for all projects (~/.claude/skills)
  go run . install --local [encore]    install for the current project (./.claude/skills)

Installs the go-conventions skill. With "encore", installs the
encore-conventions skill instead (bundles the base rules).`

type skill struct {
	name    string
	skillMD string
	files   []string
}

var goSkill = skill{
	name: "go-conventions",
	skillMD: `---
name: go-conventions
description: Go coding conventions. Use when writing, reviewing, or refactoring Go code.
---

# Go Conventions

Read [go-conventions.md](go-conventions.md) and apply its rules to all Go code.
`,
	files: []string{"go-conventions.md"},
}

var encoreSkill = skill{
	name: "encore-conventions",
	skillMD: `---
name: encore-conventions
description: Go coding conventions with Encore framework overrides. Use when writing, reviewing, or refactoring Go code in an Encore app.
---

# Encore Conventions

Read [go-conventions.md](go-conventions.md) and apply its rules to all Go code.

Then read [encore-conventions.md](encore-conventions.md) — it overrides and extends the base rules, and wins on conflict.
`,
	files: []string{"go-conventions.md", "encore-conventions.md"},
}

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

	sk := goSkill
	if len(args) == 3 {
		if args[2] != "encore" {
			return errors.New(usage)
		}
		sk = encoreSkill
	}

	var dir string
	switch args[1] {
	case "--global":
		home, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("finding home directory: %w", err)
		}
		dir = filepath.Join(home, ".claude", "skills", sk.name)
	case "--local":
		dir = filepath.Join(".claude", "skills", sk.name)
	default:
		return errors.New(usage)
	}

	if err := install(dir, sk); err != nil {
		return fmt.Errorf("installing skill: %w", err)
	}

	abs, err := filepath.Abs(dir)
	if err != nil {
		abs = dir
	}
	fmt.Printf("installed skill %q to %s\n", sk.name, abs)
	return nil
}

func install(dir string, sk skill) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(sk.skillMD), 0o644); err != nil {
		return err
	}
	for _, name := range sk.files {
		data, err := conventionFiles.ReadFile(name)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

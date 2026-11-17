//go:build ignore

// new turns this template into a named project, like `rails new`: it renames
// the Go module, the brand shown in the layout and the Postgres database, then
// deletes itself and its Makefile target.
//
//	make new MODULE=github.com/acme/blog [NAME=blog] [TITLE="Acme Blog"]
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

const templateModule = "example.com/app"

var (
	modulePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._~-]*(/[A-Za-z0-9._~-]+)*$`)
	versionSuffix = regexp.MustCompile(`^v[0-9]+$`)
	nonIdentChars = regexp.MustCompile(`[^a-z0-9]+`)
)

func main() {
	modulePath := flag.String("module", "", "new Go module path, e.g. github.com/acme/blog (required)")
	name := flag.String("name", "", "project name; defaults to the last element of the module path")
	title := flag.String("title", "", "name shown in the page title and header; defaults to NAME in title case")
	flag.Parse()

	if err := run(*modulePath, *name, *title); err != nil {
		fmt.Fprintln(os.Stderr, "new:", err)
		os.Exit(1)
	}
}

func run(modulePath, name, title string) error {
	if modulePath == "" {
		return errors.New(`MODULE is required: make new MODULE=github.com/you/project`)
	}
	if !modulePattern.MatchString(modulePath) {
		return fmt.Errorf("%q is not a valid module path", modulePath)
	}

	gomod, err := os.ReadFile("go.mod")
	if err != nil {
		return fmt.Errorf("run from the project root: %w", err)
	}
	if !bytes.HasPrefix(gomod, []byte("module "+templateModule+"\n")) {
		return fmt.Errorf("go.mod is no longer %q; this project has already been renamed", templateModule)
	}

	if name == "" {
		name = defaultName(modulePath)
	}
	dbName := strings.Trim(nonIdentChars.ReplaceAllString(strings.ToLower(name), "_"), "_")
	if dbName == "" || dbName[0] >= '0' && dbName[0] <= '9' {
		return fmt.Errorf("NAME %q must start with a letter", name)
	}
	if title == "" {
		title = titleCase(dbName)
	}

	fmt.Printf("module   %s\nname     %s\ntitle    %s\ndatabase %s_development\n\n", modulePath, name, title, dbName)

	// 1. Module path in go.mod and every import.
	if err := sh("go", "mod", "edit", "-module", modulePath); err != nil {
		return err
	}
	err = filepath.WalkDir(".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "bin", "tmp", "storage", "node_modules":
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(p, "_templ.go") || p == filepath.Join("scripts", "new.go") {
			return nil // generated files are rebuilt below
		}
		if ext := filepath.Ext(p); ext != ".go" && ext != ".templ" {
			return nil
		}
		return replaceIn(p, false, templateModule, modulePath)
	})
	if err != nil {
		return err
	}

	// 2. Brand in the layout.
	if err := replaceIn("internal/web/views/layouts/base.templ", true,
		"· App</title>", "· "+title+"</title>",
		">App</a>", ">"+title+"</a>",
	); err != nil {
		return err
	}

	// 3. Postgres user and database names.
	pg := []string{
		"postgres://app:app@", "postgres://" + dbName + ":" + dbName + "@",
		"app_development", dbName + "_development",
		"POSTGRES_USER: app\n", "POSTGRES_USER: " + dbName + "\n",
		"POSTGRES_PASSWORD: app\n", "POSTGRES_PASSWORD: " + dbName + "\n",
	}
	for _, p := range []string{"compose.yaml", ".env.example", ".env", "README.md"} {
		if err := replaceIn(p, false, pg...); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}

	// 4. README heading, and the template-only sections of README and Makefile.
	if err := replaceIn("README.md", true, "# Go web template\n", "# "+title+"\n"); err != nil {
		return err
	}
	if err := cutBlock("README.md", "<!-- template:new:start -->\n", "<!-- template:new:end -->\n"); err != nil {
		return err
	}
	if err := cutBlock("Makefile", "# template:new:start\n", "# template:new:end\n"); err != nil {
		return err
	}

	// 5. Regenerate templ output, check it all compiles, and remove this script.
	if err := sh("go", "tool", "templ", "generate"); err != nil {
		return err
	}
	if err := sh("go", "build", "./..."); err != nil {
		return err
	}
	if err := os.Remove(filepath.Join("scripts", "new.go")); err != nil {
		return err
	}
	_ = os.Remove("scripts") // only succeeds if nothing else lives there

	fmt.Printf(`
%s is ready. Next:

  cp .env.example .env
  make run

To start with fresh git history instead of the template's:

  rm -rf .git && git init && git add -A && git commit -m "Initial commit"
`, title)
	return nil
}

// defaultName is the last module path element, skipping a /vN suffix.
func defaultName(modulePath string) string {
	base := path.Base(modulePath)
	if versionSuffix.MatchString(base) {
		base = path.Base(path.Dir(modulePath))
	}
	return base
}

// titleCase turns "acme_blog" into "Acme Blog".
func titleCase(snake string) string {
	words := strings.Split(snake, "_")
	for i, w := range words {
		words[i] = strings.ToUpper(w[:1]) + w[1:]
	}
	return strings.Join(words, " ")
}

// replaceIn applies old/new pairs to the file at p. With strict, every old
// string must be present, so a template edit can't silently skip a rename.
func replaceIn(p string, strict bool, pairs ...string) error {
	b, err := os.ReadFile(p)
	if err != nil {
		return err
	}
	s := string(b)
	for i := 0; i < len(pairs); i += 2 {
		if strict && !strings.Contains(s, pairs[i]) {
			return fmt.Errorf("%s: expected to find %q", p, pairs[i])
		}
		s = strings.ReplaceAll(s, pairs[i], pairs[i+1])
	}
	if s == string(b) {
		return nil
	}
	return os.WriteFile(p, []byte(s), 0o644)
}

// cutBlock removes the lines from start to end, markers included, without
// leaving two blank lines where the block was.
func cutBlock(p, start, end string) error {
	b, err := os.ReadFile(p)
	if err != nil {
		return err
	}
	s := string(b)
	i := strings.Index(s, start)
	j := strings.Index(s, end)
	if i < 0 || j < i {
		return fmt.Errorf("%s: missing %q ... %q block", p, strings.TrimSpace(start), strings.TrimSpace(end))
	}
	before, after := s[:i], s[j+len(end):]
	if strings.HasSuffix(before, "\n\n") && strings.HasPrefix(after, "\n") {
		after = after[1:]
	}
	return os.WriteFile(p, []byte(before+after), 0o644)
}

func sh(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s %s: %w", name, strings.Join(args, " "), err)
	}
	return nil
}

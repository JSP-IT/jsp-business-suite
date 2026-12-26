// Command appdocs writes the public tables about the apps from the registry (internal/modules/registry) into README.md
// and docs/, between the comments <!-- appdocs:name --> and <!-- /appdocs:name -->.
//
//	go run ./scripts/appdocs          check that the tables, counts and links are right (go test does the same)
//	go run ./scripts/appdocs -write   write the tables again after a change of the registry
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/JSP-IT/jsp-business-suite/internal/modules"
)

func main() {
	write := flag.Bool("write", false, "write the tables")
	flag.Parse()
	problems, err := run(".", *write)
	if err != nil {
		problems = append(problems, err.Error())
	}
	for _, p := range problems {
		fmt.Fprintln(os.Stderr, p)
	}
	if len(problems) > 0 {
		os.Exit(1)
	}
}

// run checks the documents under root, or writes them first.
func run(root string, write bool) ([]string, error) {
	reg, err := modules.Load()
	if err != nil {
		return nil, err
	}
	var problems []string
	used := map[string]bool{}
	files, err := documents(root)
	if err != nil {
		return nil, err
	}
	texts := map[string]string{}
	for _, name := range files {
		b, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			return nil, err
		}
		old := string(b)
		text, names, err := fill(old, reg)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		for _, n := range names {
			used[n] = true
		}
		if text != old {
			if !write {
				problems = append(problems, name+": the tables are out of date; run: go run ./scripts/appdocs -write")
			} else if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o644); err != nil {
				return nil, err
			}
		}
		texts[name] = text
	}
	for name := range blocks {
		if !used[name] {
			problems = append(problems, "no document has the table "+name)
		}
	}
	slices.Sort(problems)
	problems = append(problems, counts(texts["README.md"])...)
	return append(problems, links(root, texts)...), nil
}

// documents are README.md, CONTRIBUTING.md and docs/*.md.
func documents(root string) ([]string, error) {
	docs, err := filepath.Glob(filepath.Join(root, "docs", "*.md"))
	if err != nil {
		return nil, err
	}
	out := []string{"README.md", "CONTRIBUTING.md"}
	for _, d := range docs {
		out = append(out, "docs/"+filepath.Base(d))
	}
	return out, nil
}

var blocks = map[string]func(*modules.Registry) string{
	"matrix": matrix, "versions": versions, "modes-by-app": modesByApp, "owners": owners, "benefits": benefits,
	"who-uses-whom": whoUsesWhom, "all-apps": allApps, "technical": technical, "details": details, "connections-by-app": connectionsByApp,
}

var blockPattern = regexp.MustCompile(`(?s)<!-- appdocs:([a-z-]+) -->\n.*?<!-- /appdocs:([a-z-]+) -->`)

// fill replaces the content of every block, and tells which blocks there were.
func fill(text string, reg *modules.Registry) (string, []string, error) {
	var names []string
	var err error
	out := blockPattern.ReplaceAllStringFunc(text, func(s string) string {
		m := blockPattern.FindStringSubmatch(s)
		f, ok := blocks[m[1]]
		if !ok || m[1] != m[2] {
			err = fmt.Errorf("the block %s ends as %s or is unknown", m[1], m[2])
			return s
		}
		names = append(names, m[1])
		return "<!-- appdocs:" + m[1] + " -->\n" + strings.TrimSpace(f(reg)) + "\n<!-- /appdocs:" + m[1] + " -->"
	})
	return out, names, err
}

var words = []string{"no", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten", "eleven", "twelve", "thirteen",
	"fourteen", "fifteen", "sixteen", "seventeen", "eighteen", "nineteen", "twenty"}

// counts checks the numbers of apps in the README's first paragraph.
func counts(readme string) []string {
	server := 0
	for _, m := range modules.All {
		if m.IsServer() {
			server++
		}
	}
	word := func(n int) string {
		if n < len(words) {
			return words[n]
		}
		return fmt.Sprint(n)
	}
	var out []string
	down := word(len(modules.All) - server)
	for _, want := range []string{"brings " + word(server) + " JSP-IT business apps", strings.ToUpper(down[:1]) + down[1:] + " desktop and mobile apps are installed"} {
		if !strings.Contains(strings.Join(strings.Fields(readme), " "), want) {
			out = append(out, fmt.Sprintf("README.md: the number of apps is wrong, expected %q", want))
		}
	}
	return out
}

var (
	linkPattern    = regexp.MustCompile(`\]\(([^)\s]+)\)`)
	headingPattern = regexp.MustCompile(`(?m)^#{1,6} +(.+?) *$`)
	fencePattern   = regexp.MustCompile("(?ms)^ *```.*?^ *```$")
	slugDrop       = regexp.MustCompile(`[^\p{L}\p{N}_ -]`)
)

// links checks the links inside the repository: the file and the heading must be there.
func links(root string, texts map[string]string) []string {
	anchors := map[string]map[string]bool{}
	for name, text := range texts {
		set, seen := map[string]bool{}, map[string]int{}
		for _, m := range headingPattern.FindAllStringSubmatch(fencePattern.ReplaceAllString(text, ""), -1) {
			h := linkText.ReplaceAllString(m[1], "$1")
			slug := strings.ReplaceAll(slugDrop.ReplaceAllString(strings.ToLower(h), ""), " ", "-")
			if n := seen[slug]; n > 0 {
				set[fmt.Sprintf("%s-%d", slug, n)] = true
			} else {
				set[slug] = true
			}
			seen[slug]++
		}
		anchors[name] = set
	}
	var out []string
	for name, text := range texts {
		for _, m := range linkPattern.FindAllStringSubmatch(fencePattern.ReplaceAllString(text, ""), -1) {
			target, anchor, _ := strings.Cut(m[1], "#")
			if strings.Contains(target, ":") {
				continue
			}
			file := name
			if target != "" {
				file = filepath.ToSlash(filepath.Join(filepath.Dir(name), target))
				if _, err := os.Stat(filepath.Join(root, file)); err != nil {
					out = append(out, fmt.Sprintf("%s: the link %s leads nowhere", name, m[1]))
					continue
				}
			}
			if set, ok := anchors[file]; ok && anchor != "" && !set[anchor] {
				out = append(out, fmt.Sprintf("%s: the link %s has no such heading", name, m[1]))
			}
		}
	}
	slices.Sort(out)
	return out
}

var linkText = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)

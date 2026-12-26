package main

import (
	"strings"
	"testing"
)

// The public tables, the counts of apps and the links in the documents are right.
func TestDocumentsAreUpToDate(t *testing.T) {
	problems, err := run("../..", false)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range problems {
		t.Error(p)
	}
}

func TestLinks(t *testing.T) {
	texts := map[string]string{
		"README.md": "# Title\n\n## Same\n\n## Same\n\n### A `code`, and [a link](https://example.com)\n\n[ok](#same-1) [ok](#a-code-and-a-link) [no](#missing) [no](nothing.md) [out](https://example.com/#x)\n\n```\n[not](#read)\n```\n",
	}
	got := strings.Join(links(t.TempDir(), texts), "\n")
	if strings.Count(got, "\n") != 1 || !strings.Contains(got, "#missing has no such heading") || !strings.Contains(got, "nothing.md leads nowhere") {
		t.Errorf("links: %s", got)
	}
}

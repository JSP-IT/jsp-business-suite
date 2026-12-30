package web

import "testing"

func TestLocalPath(t *testing.T) {
	for next, want := range map[string]string{
		"/":                    "/",
		"/calendar":            "/calendar",
		"/a?b=//c":             "/a?b=//c",
		"":                     "/",
		"calendar":             "/",
		"//evil.example":       "/",
		"/\\evil.example":      "/",
		"/\t/evil.example":     "/",
		"/a\\b":                "/",
		"https://evil.example": "/",
	} {
		if got := localPath(next); got != want {
			t.Errorf("localPath(%q) = %q, want %q", next, got, want)
		}
	}
}

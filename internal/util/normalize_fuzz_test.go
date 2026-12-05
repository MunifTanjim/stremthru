package util

import (
	"regexp"
	"strings"
	"testing"
)

var normalizeSizeRegex = regexp.MustCompile("(?i)(.+)([^i])b$")

func FuzzNormalizeSize(f *testing.F) {
	for _, seed := range []string{"", "b", "B", "1b", "ib", "2.5 GB", "2.5 GiB", " 700 mb ", "a\nb", "\nxb", "İb", "ıb", "\xffb", "x\xffb"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, size string) {
		expected := normalizeSizeRegex.ReplaceAllString(strings.TrimSpace(size), "${1}${2}iB")
		if actual := normalizeSize(size); actual != expected {
			t.Fatalf("normalizeSize(%q) = %q, expected %q", size, actual, expected)
		}
	})
}


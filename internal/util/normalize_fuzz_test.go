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

func FuzzNormalizeASCII(f *testing.F) {
	for _, seed := range []string{"", "Hello World!", `"Quoted" 'String'`, "   Multiple    Spaces   ", "Special_characters-are_here.", "a'b\"c", "--x--", "\t\n\x00\x7f"} {
		f.Add(seed)
	}
	sn := NewStringNormalizer()
	f.Fuzz(func(t *testing.T, input string) {
		if !isASCII(input) {
			return
		}
		if actual, expected := normalizeASCII(input), sn.normalize(input); actual != expected {
			t.Fatalf("normalizeASCII(%q) = %q, expected %q", input, actual, expected)
		}
	})
}

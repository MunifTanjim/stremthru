package util

import (
	"strings"
	"unicode/utf8"

	"github.com/dustin/go-humanize"
)

// normalizeSize turns decimal-looking units into binary ones ("2.5 GB" ->
// "2.5 GiB"), matching the regex `(?i)(.+)([^i])b$` -> `${1}${2}iB`.
func normalizeSize(size string) string {
	size = strings.TrimSpace(size)
	n := len(size)
	if n == 0 || (size[n-1] != 'b' && size[n-1] != 'B') {
		return size
	}
	prefix := size[:n-1]
	r, w := utf8.DecodeLastRuneInString(prefix)
	if w == 0 || r == 'i' || r == 'I' {
		return size
	}
	// `(.+)` needs at least one char right before `([^i])`, and `.` does not match '\n'.
	if r, w := utf8.DecodeLastRuneInString(prefix[:len(prefix)-w]); w == 0 || r == '\n' {
		return size
	}
	return prefix + "iB"
}

func ToBytes(size string) int64 {
	bytes, err := humanize.ParseBytes(normalizeSize(size))
	if err != nil {
		return -1
	}
	return int64(bytes)
}

func ToSize(bytes int64) string {
	return strings.Replace(humanize.IBytes(uint64(bytes)), "iB", "B", 1)
}

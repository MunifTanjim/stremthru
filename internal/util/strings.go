package util

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/agnivade/levenshtein"
	fuzzy "github.com/paul-mannino/go-fuzzywuzzy"
	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

func RepeatJoin(s string, count int, sep string) string {
	if count == 0 {
		return ""
	}
	return strings.Repeat(s+sep, count-1) + s
}

func MustParseInt(s string) int {
	i, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return i
}

var numericRegex = regexp.MustCompile(`^[0-9]+$`)

func IsNumericString(s string) bool {
	return numericRegex.MatchString(s)
}

var quoteRegex = regexp.MustCompile(`['"]+`)
var separatorRegex = regexp.MustCompile(`[ ._-]+`)

type StringNormalizer struct {
	t transform.Transformer
}

func (sn *StringNormalizer) Normalize(input string) string {
	if isASCII(input) {
		return normalizeASCII(input)
	}
	return sn.normalize(input)
}

func (sn *StringNormalizer) normalize(input string) string {
	input = strings.ToLower(input)
	input = quoteRegex.ReplaceAllLiteralString(input, "")
	if result, _, err := transform.String(sn.t, input); err == nil {
		input = result
	}
	input = fuzzy.Cleanse(input, false)
	input = separatorRegex.ReplaceAllLiteralString(input, " ")
	return strings.TrimSpace(input)
}

func isASCII(s string) bool {
	for i := range len(s) {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

// normalizeASCII is Normalize for ASCII input in a single pass: the unicode
// transform is a no-op, quotes are dropped, letters are lowercased, and every
// run of other characters becomes one space, trimmed at both ends.
func normalizeASCII(input string) string {
	var sb strings.Builder
	sb.Grow(len(input))
	pendingSpace := false
	for i := range len(input) {
		c := input[i]
		switch {
		case c == '\'' || c == '"':
			continue
		case 'A' <= c && c <= 'Z':
			c += 'a' - 'A'
		case 'a' <= c && c <= 'z', '0' <= c && c <= '9':
		default:
			pendingSpace = sb.Len() > 0
			continue
		}
		if pendingSpace {
			sb.WriteByte(' ')
			pendingSpace = false
		}
		sb.WriteByte(c)
	}
	return sb.String()
}

func NewStringNormalizer() *StringNormalizer {
	sn := StringNormalizer{}
	sn.t = transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	return &sn
}

func FuzzyTokenSetRatio(query, input string, normalizer *StringNormalizer) int {
	if normalizer == nil {
		normalizer = NewStringNormalizer()
	}
	return FuzzyTokenSetRatioNormalized(normalizer.Normalize(query), normalizer.Normalize(input))
}

// FuzzyTokenSetRatioNormalized is FuzzyTokenSetRatio for inputs that are
// already normalized with StringNormalizer.Normalize.
func FuzzyTokenSetRatioNormalized(normalizedQuery, normalizedInput string) int {
	return fuzzy.TokenSetRatio(normalizedQuery, normalizedInput)
}

func MinFuzzyTokenSetRatio(ratio int, query, input string, normalizer *StringNormalizer) bool {
	if normalizer == nil {
		normalizer = NewStringNormalizer()
	}
	return fuzzy.TokenSetRatio(normalizer.Normalize(query), normalizer.Normalize(input)) >= ratio
}

func LevenshteinDistance(a, b string, normalizer *StringNormalizer) int {
	if normalizer == nil {
		normalizer = NewStringNormalizer()
	}
	return LevenshteinDistanceNormalized(normalizer.Normalize(a), normalizer.Normalize(b))
}

// LevenshteinDistanceNormalized is LevenshteinDistance for inputs that are
// already normalized with StringNormalizer.Normalize.
func LevenshteinDistanceNormalized(normalizedA, normalizedB string) int {
	return levenshtein.ComputeDistance(normalizedA, normalizedB)
}

func MaxLevenshteinDistance(distance int, a, b string, normalizer *StringNormalizer) bool {
	return LevenshteinDistance(a, b, normalizer) < distance
}

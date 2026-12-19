package lzstring

import (
	"errors"
	"unicode/utf8"
)

//
// Decompress uri encoded lz-string
// http://pieroxy.net/blog/pages/lz-string/index.html
// https://github.com/pieroxy/lz-string/
//

const keyStrUriSafe = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+-$"

var baseValueByChar = func() (m [256]int) {
	for i := range len(keyStrUriSafe) {
		m[keyStrUriSafe[i]] = i
	}
	return m
}()

// span is a dictionary entry. Every entry is a run of the output, so it is kept
// as offsets into the output instead of a string of its own.
type span struct {
	start, end int
}

type dataStruct struct {
	input      string
	val        int
	position   int
	index      int
	dictionary []span
	enlargeIn  int
	numBits    int
	out        []byte
}

func getBaseValue(char byte) int {
	return baseValueByChar[char]
}

// Input is composed of ASCII characters, so accessing it by array has no UTF-8 pb.
func readBits(nb int, data *dataStruct) int {
	result := 0
	power := 1
	for range nb {
		respB := data.val & data.position
		data.position = data.position / 2
		if data.position == 0 {
			data.position = 32
			data.val = 0
			if data.index < len(data.input) {
				data.val = getBaseValue(data.input[data.index])
			}
			data.index += 1
		}
		if respB > 0 {
			result |= power
		}
		power *= 2
	}
	return result
}

func appendValue(data *dataStruct, s span) {
	data.dictionary = append(data.dictionary, s)
	data.enlargeIn -= 1
	if data.enlargeIn == 0 {
		data.enlargeIn = 1 << data.numBits
		data.numBits += 1
	}
}

// writeString reads the next string and appends it to the output. It returns
// the span of the string in the output.
func writeString(last span, data *dataStruct) (span, bool, error) {
	start := len(data.out)
	c := readBits(data.numBits, data)
	switch c {
	case 0, 1:
		nb := 8
		if c == 1 {
			nb = 16
		}
		data.out = utf8.AppendRune(data.out, rune(readBits(nb, data)))
		s := span{start, len(data.out)}
		appendValue(data, s)
		return s, false, nil
	case 2:
		return span{}, true, nil
	}
	if c < len(data.dictionary) {
		s := data.dictionary[c]
		data.out = append(data.out, data.out[s.start:s.end]...)
		return span{start, len(data.out)}, false, nil
	}
	if c == len(data.dictionary) {
		// last followed by its own first rune
		data.out = append(data.out, data.out[last.start:last.end]...)
		data.out = utf8.AppendRune(data.out, firstRune(data.out[last.start:last.end]))
		return span{start, len(data.out)}, false, nil
	}
	return span{}, false, errors.New("Bad character encoding.")
}

// firstRune is U+FFFD for an empty string.
func firstRune(b []byte) rune {
	r, _ := utf8.DecodeRune(b)
	return r
}

func DecompressFromEncodedUriComponent(input string) (string, error) {
	if input == "" {
		return "", errors.New("input empty")
	}

	// Sized from typical lz-string ratios: about 0.5-0.7 dictionary entries per
	// input char, and 2-4 output bytes per input char.
	data := dataStruct{
		input:      input,
		val:        getBaseValue(input[0]),
		position:   32,
		index:      1,
		dictionary: make([]span, 3, 3+len(input)*3/4),
		enlargeIn:  5,
		numBits:    2,
		out:        make([]byte, 0, 4*len(input)),
	}

	last, isEnd, err := writeString(span{}, &data)
	if err != nil || isEnd {
		return string(data.out), err
	}
	data.numBits += 1
	for data.index <= len(data.input) {
		str, isEnd, err := writeString(last, &data)
		if err != nil || isEnd {
			return string(data.out), err
		}

		// last followed by the first rune of str. The output is valid UTF-8,
		// so that rune is the bytes right after last.
		_, size := utf8.DecodeRune(data.out[str.start:str.end])
		appendValue(&data, span{last.start, str.start + size})
		last = str
	}

	return "", errors.New("Unexpected end of buffer reached.")
}

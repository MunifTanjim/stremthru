package lzstring

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf16"
)

// compressToEncodedURIComponent is a port of lz-string's
// compressToEncodedURIComponent, used to build large inputs. It works on
// UTF-16 code units, like the reference implementation.
func compressToEncodedURIComponent(units []uint16) string {
	const bitsPerChar = 6

	var out strings.Builder
	dataVal, dataPosition := 0, 0
	writeBits := func(nb, value int) {
		for range nb {
			dataVal = (dataVal << 1) | (value & 1)
			if dataPosition == bitsPerChar-1 {
				dataPosition = 0
				out.WriteByte(keyStrUriSafe[dataVal])
				dataVal = 0
			} else {
				dataPosition++
			}
			value >>= 1
		}
	}

	key := func(units []uint16) string {
		b := make([]byte, 0, 2*len(units))
		for _, u := range units {
			b = append(b, byte(u>>8), byte(u))
		}
		return string(b)
	}

	dictionary := map[string]int{}
	toCreate := map[string]bool{}
	enlargeIn, dictSize, numBits := 2, 3, 2

	enlarge := func() {
		enlargeIn--
		if enlargeIn == 0 {
			enlargeIn = 1 << numBits
			numBits++
		}
	}
	writeW := func(w []uint16) {
		wKey := key(w)
		if toCreate[wKey] {
			if w[0] < 256 {
				writeBits(numBits, 0)
				writeBits(8, int(w[0]))
			} else {
				// 1 written in numBits bits, most significant bit first
				// like the reference implementation does.
				for i := range numBits {
					if i == 0 {
						dataVal = (dataVal << 1) | 1
					} else {
						dataVal = dataVal << 1
					}
					if dataPosition == bitsPerChar-1 {
						dataPosition = 0
						out.WriteByte(keyStrUriSafe[dataVal])
						dataVal = 0
					} else {
						dataPosition++
					}
				}
				writeBits(16, int(w[0]))
			}
			enlarge()
			delete(toCreate, wKey)
		} else {
			writeBits(numBits, dictionary[wKey])
		}
		enlarge()
	}

	var w []uint16
	for i := range units {
		c := units[i : i+1]
		cKey := key(c)
		if _, ok := dictionary[cKey]; !ok {
			dictionary[cKey] = dictSize
			dictSize++
			toCreate[cKey] = true
		}
		wc := append(append([]uint16{}, w...), c...)
		if _, ok := dictionary[key(wc)]; ok {
			w = wc
			continue
		}
		writeW(w)
		dictionary[key(wc)] = dictSize
		dictSize++
		w = append([]uint16{}, c...)
	}
	if len(w) > 0 {
		writeW(w)
	}

	writeBits(numBits, 2)

	for {
		dataVal <<= 1
		if dataPosition == bitsPerChar-1 {
			out.WriteByte(keyStrUriSafe[dataVal])
			break
		}
		dataPosition++
	}
	return out.String()
}

// benchHashlist is shaped like a DMM hashlist: a JSON array of torrents.
func benchHashlist(n int) string {
	var sb strings.Builder
	sb.WriteString(`{"title":"Bench List","torrents":[`)
	for i := range n {
		if i > 0 {
			sb.WriteByte(',')
		}
		fmt.Fprintf(&sb, `{"filename":"Some.Show.S%02dE%02d.1080p.WEB-DL.DDP5.1.H.264-GRP.mkv","hash":"%040x","bytes":%d}`, i/20+1, i%20+1, uint64(i)*0x9e3779b97f4a7c15, 1_000_000_000+i*7919)
	}
	sb.WriteString(`]}`)
	return sb.String()
}

func BenchmarkDecompressFromEncodedUriComponent(b *testing.B) {
	for _, n := range []int{10, 1000} {
		decoded := benchHashlist(n)
		input := compressToEncodedURIComponent(utf16.Encode([]rune(decoded)))
		if got, err := DecompressFromEncodedUriComponent(input); err != nil || got != decoded {
			b.Fatalf("round trip failed: %v", err)
		}
		b.Run(fmt.Sprintf("torrents=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(decoded)))
			for b.Loop() {
				DecompressFromEncodedUriComponent(input)
			}
		})
	}
}

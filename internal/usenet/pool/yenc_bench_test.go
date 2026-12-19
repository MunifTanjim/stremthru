package usenet_pool

import (
	"bufio"
	"bytes"
	"testing"
)

// benchPartSize is the decoded size of a typical usenet article part.
const benchPartSize = 716800

// benchArticleBody returns segment num of a file of total segments of
// benchPartSize bytes, yEnc encoded and terminated the way an NNTP BODY
// response is.
func benchArticleBody(num, total int) (decoded, raw []byte) {
	decoded = makeSegmentBytes(num, benchPartSize)
	encoded := encodeYenc(decoded, "bench.bin", num, total, int64(total*benchPartSize), int64((num-1)*benchPartSize)+1)
	raw = append(bytes.TrimSuffix(encoded, []byte("\r\n")), "\r\n.\r\n"...)
	return decoded, raw
}

func BenchmarkYEncDecoder_ReadAll(b *testing.B) {
	decoded, raw := benchArticleBody(1, 100)

	br := bytes.NewReader(raw)
	// textproto reads a body through a bufio.Reader of this size.
	r := bufio.NewReaderSize(br, 4096)

	b.SetBytes(benchPartSize)
	b.ReportAllocs()
	for b.Loop() {
		br.Reset(raw)
		r.Reset(br)
		data, err := NewYEncDecoder(r).ReadAll()
		if err != nil {
			b.Fatal(err)
		}
		if len(data.body) != len(decoded) {
			b.Fatalf("decoded %d bytes, want %d", len(data.body), len(decoded))
		}
	}
}

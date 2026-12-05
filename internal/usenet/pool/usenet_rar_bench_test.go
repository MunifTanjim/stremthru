package usenet_pool

import (
	"encoding/binary"
	"hash/crc32"
	"io"
	"strconv"
	"testing"

	"github.com/MunifTanjim/stremthru/internal/usenet/nzb"
)

func appendRARVint(b []byte, v uint64) []byte {
	for v >= 0x80 {
		b = append(b, byte(v)|0x80)
		v >>= 7
	}
	return append(b, byte(v))
}

// appendRAR5Block appends a RAR5 block header of htype, with dataSize bytes
// of data after it when dataSize > 0, and fields after the common ones.
func appendRAR5Block(b []byte, htype uint64, dataSize int64, fields []byte) []byte {
	var flags uint64
	if dataSize > 0 {
		flags |= 0x0002 // data area present
	}
	header := appendRARVint(nil, htype)
	header = appendRARVint(header, flags)
	if dataSize > 0 {
		header = appendRARVint(header, uint64(dataSize))
	}
	header = append(header, fields...)

	sized := appendRARVint(nil, uint64(len(header)))
	sized = append(sized, header...)
	b = binary.LittleEndian.AppendUint32(b, crc32.ChecksumIEEE(sized))
	return append(b, sized...)
}

// benchStoredRAR returns a RAR5 archive that stores data, uncompressed, as
// name.
func benchStoredRAR(name string, data []byte) []byte {
	b := []byte("Rar!\x1A\x07\x01\x00")
	b = appendRAR5Block(b, 1, 0, appendRARVint(nil, 0)) // main archive header

	var fields []byte
	fields = appendRARVint(fields, 0)                 // file flags
	fields = appendRARVint(fields, uint64(len(data))) // unpacked size
	fields = appendRARVint(fields, 0x20)              // attributes
	fields = appendRARVint(fields, 0)                 // compression: stored
	fields = appendRARVint(fields, 1)                 // host os: unix
	fields = appendRARVint(fields, uint64(len(name)))
	fields = append(fields, name...)
	b = appendRAR5Block(b, 2, int64(len(data)), fields)
	b = append(b, data...)

	return appendRAR5Block(b, 5, 0, appendRARVint(nil, 0)) // end of archive
}

// BenchmarkRARStream_Read opens a video stored in a RAR archive and reads it
// in 32 KB reads, as an HTTP response does.
func BenchmarkRARStream_Read(b *testing.B) {
	video := make([]byte, 0, benchSegmentCount/2*benchPartSize)
	for num := 1; num <= benchSegmentCount/2; num++ {
		video = append(video, makeSegmentBytes(num, benchPartSize)...)
	}
	archive := benchStoredRAR("bench.mkv", video)

	cache := newMockSegmentCache()
	segments := addBenchFile(b, cache, "rar", archive)
	p := newBenchPool(cache)
	nzbDoc := createTestNZB(nzb.File{
		Subject:  `Bench - "bench.rar" yEnc (1/` + strconv.Itoa(len(segments)) + `)`,
		Segments: segments,
		Groups:   benchGroups,
	})
	ctx := b.Context()
	buf := make([]byte, benchReadSize)

	b.SetBytes(int64(len(video)))
	b.ReportAllocs()
	for b.Loop() {
		stream, err := p.StreamLargestFile(ctx, nzbDoc, &StreamConfig{SegmentBufferSize: benchBufferSize})
		if err != nil {
			b.Fatal(err)
		}
		n, err := io.CopyBuffer(io.Discard, struct{ io.Reader }{stream}, buf)
		stream.Close()
		if err != nil || n != int64(len(video)) {
			b.Fatalf("read %d bytes, err %v", n, err)
		}
	}
}

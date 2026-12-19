package usenet_pool

import (
	"io"
	"sync"

	"github.com/MunifTanjim/stremthru/internal/logger"
	"github.com/mnightingale/rapidyenc"
)

var (
	_ io.ReadCloser = (*YEncDecoder)(nil)
)

var yencLog = logger.Scoped("usenet/pool/yenc")

// yencBufferSize is the least room given to a rapidyenc read. rapidyenc
// reads raw bytes into the buffer it is given and decodes them in place, and
// it fails when the buffer is shorter than the bytes it held back from the
// previous read.
const yencBufferSize = 32 * 1024

var yencBufferPool = sync.Pool{
	New: func() any {
		buf := make([]byte, yencBufferSize)
		return &buf
	},
}

type YEncHeader struct{ rapidyenc.DecodedMeta }

func (h *YEncHeader) ByteRange() ByteRange {
	return ByteRange{
		Start: h.Begin() - 1,
		End:   h.End(),
	}
}

type prependReader struct {
	prepended []byte
	reader    io.Reader
}

func (p *prependReader) Read(buf []byte) (n int, err error) {
	if len(p.prepended) > 0 {
		n = copy(buf, p.prepended)
		p.prepended = p.prepended[n:]
		return n, nil
	}
	return p.reader.Read(buf)
}

type YEncDecoder struct {
	decoder *rapidyenc.Decoder
	closer  io.Closer
	reader  io.Reader
	header  *YEncHeader
}

func NewYEncDecoder(r io.Reader) *YEncDecoder {
	decoder := rapidyenc.NewDecoder(r)
	yd := &YEncDecoder{
		decoder: decoder,
		reader:  decoder,
	}

	if closer, ok := r.(io.Closer); ok {
		yd.closer = closer
	}

	return yd
}

// readHeader decodes the first chunk of the article into buf, which parses
// the header lines, and returns the number of decoded bytes in buf.
func (d *YEncDecoder) readHeader(buf []byte) (int, error) {
	n, err := d.decoder.Read(buf)
	if err != nil && err != io.EOF {
		return 0, err
	}

	meta := d.decoder.Meta
	d.header = &YEncHeader{meta}

	if logEnabled(logger.LevelTrace) {
		yencLog.Trace("yenc - header parsed", "filename", meta.FileName, "file_size", meta.FileSize, "part_number", meta.PartNumber, "begin", meta.Begin(), "end", meta.End())
	}

	return n, nil
}

func (d *YEncDecoder) Header() (*YEncHeader, error) {
	if d.header != nil {
		return d.header, nil
	}

	buf := make([]byte, yencBufferSize)
	n, err := d.readHeader(buf)
	if err != nil {
		return nil, err
	}

	if n > 0 {
		d.reader = &prependReader{
			prepended: buf[:n],
			reader:    d.decoder,
		}
	}

	return d.header, nil
}

func (d *YEncDecoder) Read(p []byte) (n int, err error) {
	if d.header == nil {
		if _, err := d.Header(); err != nil {
			return 0, err
		}
	}

	return d.reader.Read(p)
}

func (d *YEncDecoder) Close() error {
	if d.closer != nil {
		return d.closer.Close()
	}
	return nil
}

type YEncDecodedData struct {
	header *YEncHeader
	body   []byte
}

func (d *YEncDecodedData) ToSegmentData() SegmentData {
	return SegmentData{
		Body:      d.body,
		ByteRange: d.header.ByteRange(),
		FileSize:  d.header.FileSize,
		Size:      d.header.PartSize,
	}
}

// ReadAll decodes the rest of the article. rapidyenc decodes in place, so
// the body is decoded straight into the body buffer while at least
// yencBufferSize bytes of it are free, and through a pooled buffer after.
func (d *YEncDecoder) ReadAll() (*YEncDecodedData, error) {
	trace := logEnabled(logger.LevelTrace)
	if trace {
		yencLog.Trace("yenc - read all started")
	}

	var scratch *[]byte
	defer func() {
		if scratch != nil {
			yencBufferPool.Put(scratch)
		}
	}()

	var first []byte
	if d.header == nil {
		scratch = yencBufferPool.Get().(*[]byte)
		n, err := d.readHeader(*scratch)
		if err != nil {
			return nil, err
		}
		first = (*scratch)[:n]
	} else if pr, ok := d.reader.(*prependReader); ok {
		first = pr.prepended
		pr.prepended = nil
	}
	header := d.header

	body := make([]byte, 0, header.PartSize)
	body = append(body, first...)

	for {
		var n int
		var err error
		if cap(body)-len(body) >= yencBufferSize {
			n, err = d.decoder.Read(body[len(body):cap(body)])
			body = body[:len(body)+n]
		} else {
			if scratch == nil {
				scratch = yencBufferPool.Get().(*[]byte)
			}
			n, err = d.decoder.Read(*scratch)
			body = append(body, (*scratch)[:n]...)
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
	}

	if trace {
		yencLog.Trace("yenc - read all done", "decoded_size", len(body))
	}

	return &YEncDecodedData{
		header: header,
		body:   body,
	}, nil
}

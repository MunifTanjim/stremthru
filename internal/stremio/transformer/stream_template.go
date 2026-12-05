package stremio_transformer

import (
	"bytes"
	"sync"
	"text/template"

	"github.com/MunifTanjim/stremthru/internal/util"
	"github.com/MunifTanjim/stremthru/stremio"
)

type StreamTemplateBlob struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (blob StreamTemplateBlob) IsEmpty() bool {
	return blob.Name == "" && blob.Description == ""
}

func (blob StreamTemplateBlob) Equal(o StreamTemplateBlob) bool {
	return blob.Name == o.Name && blob.Description == o.Description
}

type StreamTemplate struct {
	Blob        StreamTemplateBlob
	Name        *template.Template
	Description *template.Template
}

func (t StreamTemplate) IsEmpty() bool {
	return t.Name == nil && t.Description == nil
}

func (t StreamTemplate) IsRaw() bool {
	return t.Blob.Equal(StreamTemplateRaw.Blob)
}

// parsedTemplates holds successfully parsed templates. The parsed
// *template.Template values are shared and only ever executed.
var parsedTemplates = newParseCache[StreamTemplateBlob, StreamTemplate](256)

func (blob StreamTemplateBlob) Parse() (*StreamTemplate, error) {
	if t, ok := parsedTemplates.get(blob); ok {
		return &t, nil
	}
	t, err := blob.parse()
	if err != nil {
		return t, err
	}
	if !blob.IsEmpty() {
		parsedTemplates.add(blob, *t)
	}
	return t, nil
}

func (blob StreamTemplateBlob) parse() (*StreamTemplate, error) {
	t := &StreamTemplate{
		Blob: blob,
	}
	if blob.IsEmpty() {
		return t, nil
	}
	var err error
	t.Name, err = template.New("name").Funcs(funcMap).Parse(blob.Name)
	if err != nil {
		log.Error("failed to parse name template", "error", err)
		return t, err
	}
	t.Description, err = template.New("description").Funcs(funcMap).Parse(blob.Description)
	if err != nil {
		log.Error("failed to parse description template", "error", err)
		return t, err
	}
	return t, nil
}

func (blob StreamTemplateBlob) MustParse() *StreamTemplate {
	st, err := blob.Parse()
	if err != nil {
		panic(err)
	}
	return st
}

type StreamTemplateDataRaw struct {
	Name        string
	Description string
}

var templateBufferPool = sync.Pool{
	New: func() any {
		return new(bytes.Buffer)
	},
}

const maxPooledTemplateBufferSize = 64 << 10

func putTemplateBuffer(buf *bytes.Buffer) {
	if buf.Cap() <= maxPooledTemplateBufferSize {
		templateBufferPool.Put(buf)
	}
}

// collapseNewlines replaces every run of two or more '\n' in b with a single
// '\n', in place.
func collapseNewlines(b []byte) []byte {
	i := bytes.Index(b, []byte("\n\n"))
	if i < 0 {
		return b
	}
	w := i + 1
	for _, c := range b[i+1:] {
		if c == '\n' && b[w-1] == '\n' {
			continue
		}
		b[w] = c
		w++
	}
	return b[:w]
}

func (t StreamTemplate) Execute(stream *stremio.Stream, data *StreamExtractorResult) (s *stremio.Stream, err error) {
	defer func() {
		if perr, stack := util.HandlePanic(recover(), true); perr != nil {
			err = perr
			log.Error("StreamTemplate panic", "error", err, "stack", stack)
		}
	}()

	s = stream
	if t.Name == nil && t.Description == nil {
		return stream, nil
	}

	buf := templateBufferPool.Get().(*bytes.Buffer)
	defer putTemplateBuffer(buf)

	if t.Name != nil {
		buf.Reset()
		if err := t.Name.Execute(buf, data); err != nil {
			return stream, err
		}
		stream.Name = string(bytes.TrimSpace(buf.Bytes()))
	}

	if t.Description != nil {
		buf.Reset()
		if err := t.Description.Execute(buf, data); err != nil {
			return stream, err
		}
		stream.Description = string(collapseNewlines(bytes.TrimSpace(buf.Bytes())))
		if stream.Title != "" {
			stream.Title = ""
		}
	}

	return stream, nil
}

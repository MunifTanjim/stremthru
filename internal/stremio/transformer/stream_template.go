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

	// nameForResult and descriptionForResult, when set, are Name and
	// Description reading the fields promoted from *ptt.Result directly.
	nameForResult        *template.Template
	descriptionForResult *template.Template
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
	t.nameForResult = withDirectResultFields(t.Name)
	t.descriptionForResult = withDirectResultFields(t.Description)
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

// executeTemplate executes tmpl into buf. If tmpl is a rewritten copy of
// original and fails, it executes original instead, so the error shows the
// nodes the user wrote.
func executeTemplate(buf *bytes.Buffer, tmpl, original *template.Template, data *StreamExtractorResult) error {
	buf.Reset()
	err := tmpl.Execute(buf, data)
	if err != nil && tmpl != original {
		buf.Reset()
		err = original.Execute(buf, data)
	}
	return err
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

	original := t
	t = t.forResult(data)
	buf := templateBufferPool.Get().(*bytes.Buffer)
	defer putTemplateBuffer(buf)

	if t.Name != nil {
		if err := executeTemplate(buf, t.Name, original.Name, data); err != nil {
			return stream, err
		}
		stream.Name = string(bytes.TrimSpace(buf.Bytes()))
	}

	if t.Description != nil {
		if err := executeTemplate(buf, t.Description, original.Description, data); err != nil {
			return stream, err
		}
		stream.Description = string(collapseNewlines(bytes.TrimSpace(buf.Bytes())))
		if stream.Title != "" {
			stream.Title = ""
		}
	}

	return stream, nil
}

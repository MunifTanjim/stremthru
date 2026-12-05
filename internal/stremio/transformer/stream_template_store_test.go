package stremio_transformer

import (
	"testing"

	"github.com/MunifTanjim/go-ptt"
	"github.com/MunifTanjim/stremthru/stremio"
	"github.com/stretchr/testify/assert"
)

func TestTemplateMayReadStore(t *testing.T) {
	for _, tc := range []struct {
		text     string
		expected bool
	}{
		{`{{.Addon.Name}} {{.Age}} {{str_join .HDR " "}}`, false},
		{`{{if .File.Size}}{{.File.Size}}{{else}}{{.Size}}{{end}}`, false},
		{`{{.Store.Code}}`, true},
		{`{{if .Store.IsCached}}+{{end}}`, true},
		{`{{with .Store}}{{.Code}}{{end}}`, true},
		{`{{(.Store).Code}}`, true},
		{`{{$s := .Store}}{{$s.Code}}`, true},
		{`{{.}}`, true},
		{`{{$.Addon.Name}}`, true},
		{`{{range .HDR}}{{.}}{{end}}`, true},
		{`{{define "x"}}{{.Store.Name}}{{end}}{{template "x" .}}`, true},
		{`{{define "x"}}{{.Name}}{{end}}{{template "x" .Addon}}`, false},
	} {
		tmpl := StreamTemplateBlob{Name: "", Description: tc.text}.MustParse()
		assert.Equal(t, tc.expected, templateMayReadStore(tmpl.Description), tc.text)
	}

	assert.True(t, templateMayReadStore(StreamTemplateDefault.Name))
	assert.False(t, templateMayReadStore(StreamTemplateDefault.Description))
}

func TestStreamTemplateForStores(t *testing.T) {
	for _, tmpl := range []*StreamTemplate{
		StreamTemplateDefault,
		StreamTemplateBlob{Name: "{{.Store.Code}}", Description: "{{.Store.Name}} {{.Quality}}"}.MustParse(),
	} {
		st := NewStreamTemplateForStores(tmpl)
		data := &StreamExtractorResult{
			Result: &ptt.Result{
				Resolution: "1080p",
				Quality:    "BluRay",
				HDR:        []string{"HDR10", "DV"},
				Size:       "2.5 GB",
				Languages:  []string{"en", "ja"},
			},
			Addon:   StreamExtractorResultAddon{Name: "Torz"},
			File:    StreamExtractorResultFile{Name: "movie.mkv", Size: "2.4 GB"},
			Kind:    StreamExtractorResultKindTorz,
			Seeders: 42,
			TTitle:  "Movie.2024.1080p.BluRay",
		}
		orig := stremio.Stream{Name: "Torz", Description: data.TTitle, Title: data.TTitle}
		var memo StreamTemplateDescriptionMemo
		for _, store := range []StreamExtractorResultStore{
			{Code: "RD", Name: "realdebrid", IsProxied: true},
			{Code: "TB", Name: "torbox"},
			{Code: "AD", Name: "alldebrid", IsCached: true},
		} {
			data.Store = store
			expected := orig
			_, err := tmpl.Execute(&expected, data)
			assert.NoError(t, err)

			actual := orig
			_, err = st.Execute(&actual, data, &memo)
			assert.NoError(t, err)

			assert.Equal(t, expected.Name, actual.Name)
			assert.Equal(t, expected.Description, actual.Description)
			assert.Equal(t, expected.Title, actual.Title)
		}
	}
}

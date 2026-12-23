package stremio_transformer

import (
	"testing"

	"github.com/MunifTanjim/go-ptt"
	"github.com/MunifTanjim/stremthru/stremio"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Templates read promoted *ptt.Result fields through a rewritten tree when the
// result is set. Their output must match the tree as written.
func TestStreamTemplateDirectResultFields(t *testing.T) {
	templates := []string{
		StreamTemplateDefault.Blob.Name,
		StreamTemplateDefault.Blob.Description,
		`{{.Title}} {{.Size}} {{.Date.Year}} {{.Episode}} {{len .Episodes}} {{.Result.Codec}}`,
		`{{with .File}}{{.Name}} {{.Size}}{{else}}{{.Size}}{{end}}`,
		`{{with .File.Name}}{{.}}{{else with .Codec}}{{.}} {{.Size}}{{end}}`,
		`{{range .Languages}}{{.}} {{$.Size}} {{$.Result.Codec}} {{end}}{{range .Volumes}}x{{else}}{{.Quality}}{{end}}`,
		`{{range $i, $l := .Languages}}{{$i}}{{$l}}{{$.Group}}{{end}}`,
		`{{$r := .}}{{$r.Size}} {{(.).Size}} {{.Size | printf "%q"}}`,
		`{{$ := .File}}{{$.Name}} {{$.Size}} {{.Size}}`,
		`{{define "x"}}{{.Size}}{{end}}{{template "x" .}}|{{template "x" .File}}|{{.Size}}`,
		`{{define "y"}}{{.Codec}}{{end}}{{template "y" .Result}}`,
		`{{if eq (printf "%T" .) "*ptt.Result"}}{{.Size}}{{else}}{{template "name" .Result}}{{end}}`,
		`{{if .Store.IsCached}}{{.Resolution}}{{end}}{{.Age}}{{if .Error}}err{{end}}`,
	}
	results := []*StreamExtractorResult{
		makeTemplateBenchData(),
		{Result: &ptt.Result{Title: "T", Size: "1 GB", Episodes: []int{1, 2}}, Episode: 3},
	}
	for _, text := range templates {
		tmpl, err := StreamTemplateBlob{Name: text, Description: text}.Parse()
		require.NoError(t, err, text)
		original := StreamTemplate{Name: tmpl.Name, Description: tmpl.Description}
		for _, data := range results {
			expected, expectedErr := original.Execute(&stremio.Stream{}, data)
			actual, err := tmpl.Execute(&stremio.Stream{}, data)
			assert.Equal(t, expectedErr, err, text)
			assert.Equal(t, expected, actual, text)
		}
	}

	nilResult := StreamTemplateBlob{Name: "{{.Size}}", Description: "{{.Size}}"}.MustParse()
	_, err := nilResult.Execute(&stremio.Stream{}, &StreamExtractorResult{})
	assert.ErrorContains(t, err, "<.Size>")

	failing := StreamTemplateBlob{Name: "{{.Size.Foo}}", Description: "{{$.Size.Foo}}"}.MustParse()
	require.NotNil(t, failing.nameForResult)
	require.NotNil(t, failing.descriptionForResult)
	data := makeTemplateBenchData()
	_, err = failing.Execute(&stremio.Stream{}, data)
	assert.ErrorContains(t, err, "<.Size.Foo>")
	assert.NotContains(t, err.Error(), ".Result")
	_, err = StreamTemplateBlob{Name: "x", Description: "{{$.Size.Foo}}"}.MustParse().Execute(&stremio.Stream{}, data)
	assert.ErrorContains(t, err, "<$.Size.Foo>")
	assert.NotContains(t, err.Error(), ".Result")
}

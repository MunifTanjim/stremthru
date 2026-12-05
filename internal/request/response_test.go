package request

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestReadResponseBody(t *testing.T) {
	body := strings.Repeat("0123456789", 100)

	for _, tc := range []struct {
		name          string
		contentLength int64
	}{
		{"unknown length", -1},
		{"zero length", 0},
		{"exact length", int64(len(body))},
		{"declared shorter", int64(len(body) / 2)},
		{"declared longer", int64(len(body) * 2)},
		{"declared above cap", maxPresizedBodySize * 32},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := &http.Response{
				Body:          io.NopCloser(strings.NewReader(body)),
				ContentLength: tc.contentLength,
			}
			b, err := ReadResponseBody(res)
			assert.NoError(t, err)
			assert.Equal(t, body, string(b))
			assert.LessOrEqual(t, cap(b), max(2*len(body), maxPresizedBodySize+1))
		})
	}
}

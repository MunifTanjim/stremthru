package shared

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCopyHeaders(t *testing.T) {
	src := http.Header{
		"Accept":          {"application/json"},
		"x-custom":        {"a", "b"},
		"X-Forwarded-For": {"203.0.113.7"},
		"x-real-ip":       {"203.0.113.7"},
		"Empty":           {},
	}

	t.Run("keep ip headers", func(t *testing.T) {
		dest := http.Header{"X-Custom": {"z"}}
		copyHeaders(src, dest, false)
		assert.Equal(t, http.Header{
			"Accept":          {"application/json"},
			"X-Custom":        {"z", "a", "b"},
			"X-Forwarded-For": {"203.0.113.7"},
			"X-Real-Ip":       {"203.0.113.7"},
		}, dest)
	})

	t.Run("strip ip headers", func(t *testing.T) {
		dest := http.Header{}
		copyHeaders(src, dest, true)
		assert.Equal(t, http.Header{
			"Accept":   {"application/json"},
			"X-Custom": {"a", "b"},
		}, dest)
	})

	t.Run("no aliasing of source values", func(t *testing.T) {
		dest := http.Header{}
		copyHeaders(src, dest, false)
		dest["X-Custom"][0] = "changed"
		assert.Equal(t, []string{"a", "b"}, src["x-custom"])
	})
}

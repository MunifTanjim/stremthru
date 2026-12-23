package log

import (
	"bytes"
	"context"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
)

func setDefault(t *testing.T, level slog.Level) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{
		Level: level,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey && len(groups) == 0 {
				return slog.Attr{}
			}
			return a
		},
	})))
	t.Cleanup(func() { slog.SetDefault(prev) })
	return &buf
}

func TestNew(t *testing.T) {
	t.Run("args appear in output", func(t *testing.T) {
		buf := setDefault(t, slog.LevelInfo)
		l := New(context.Background(), "scope", "test", "req.id", "abc")
		l.Info("first", "count", 1)
		l.Info("second")
		assert.Equal(t,
			"level=INFO msg=first scope=test req.id=abc count=1\n"+
				"level=INFO msg=second scope=test req.id=abc\n",
			buf.String())
	})

	t.Run("with keeps attribute order", func(t *testing.T) {
		buf := setDefault(t, slog.LevelInfo)
		l := New(context.Background(), "scope", "test").With("req.id", "abc")
		l.Info("msg")
		assert.Equal(t, "level=INFO msg=msg scope=test req.id=abc\n", buf.String())
	})

	t.Run("with group", func(t *testing.T) {
		buf := setDefault(t, slog.LevelInfo)
		l := New(context.Background(), "scope", "test")
		l.L = l.L.WithGroup("g")
		l.Info("msg", "k", "v")
		assert.Equal(t, "level=INFO msg=msg scope=test g.k=v\n", buf.String())
	})

	t.Run("disabled level writes nothing", func(t *testing.T) {
		buf := setDefault(t, slog.LevelInfo)
		l := New(context.Background(), "scope", "test")
		l.Debug("msg")
		assert.Empty(t, buf.String())
	})
}

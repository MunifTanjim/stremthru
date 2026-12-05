package logger

import (
	"context"
	"io"
	"log/slog"
	"testing"
)

func BenchmarkNew(b *testing.B) {
	ctx := context.Background()
	b.ReportAllocs()
	for b.Loop() {
		_ = New(ctx, "req.id", "cslq3v2m1p5s73f0abcd")
	}
}

func BenchmarkNewDebugDisabled(b *testing.B) {
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelInfo})))
	b.Cleanup(func() { slog.SetDefault(prev) })

	ctx := context.Background()
	b.ReportAllocs()
	for b.Loop() {
		l := New(ctx, "req.id", "cslq3v2m1p5s73f0abcd")
		l.Debug("store.check_magnet", "count", 42)
	}
}

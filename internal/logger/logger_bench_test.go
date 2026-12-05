package logger

import (
	"context"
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
	ctx := context.Background()
	b.ReportAllocs()
	for b.Loop() {
		l := New(ctx, "req.id", "cslq3v2m1p5s73f0abcd")
		l.Debug("store.check_magnet", "count", 42)
	}
}

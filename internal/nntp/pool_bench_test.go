package nntp_test

import (
	"strings"
	"testing"
	"time"

	. "github.com/MunifTanjim/stremthru/internal/nntp"
	"github.com/MunifTanjim/stremthru/internal/nntp/nntptest"
)

// BenchmarkPool_AcquireBody acquires a connection, reads one article and
// releases it, over one connection to a server 2 ms away.
func BenchmarkPool_AcquireBody(b *testing.B) {
	line := strings.Repeat("x", 128)
	body := make([]string, 512)
	for i := range body {
		body[i] = line
	}

	server := nntptest.NewServer(b, "200 NNTP Service Ready")
	server.SetResponse("BODY *", "222 0 <msg@bench>", body)
	server.SetLatency(2 * time.Millisecond)
	server.Start(b)

	pool := nntptest.NewPool(b, server, &PoolConfig{MaxSize: 1})
	ctx := b.Context()

	b.ReportAllocs()
	for b.Loop() {
		conn, err := pool.Acquire(ctx)
		if err != nil {
			b.Fatal(err)
		}
		article, err := conn.Body("<msg@bench>")
		if err != nil {
			b.Fatal(err)
		}
		if _, err := article.Body.ReadAll(); err != nil {
			b.Fatal(err)
		}
		article.Body.Close()
		conn.Release()
	}
}

package usenet_pool

import (
	"bytes"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/MunifTanjim/stremthru/internal/logger"
	"github.com/MunifTanjim/stremthru/internal/nntp"
	"github.com/MunifTanjim/stremthru/internal/nntp/nntptest"
	"github.com/MunifTanjim/stremthru/internal/usenet/nzb"
)

// nntpBenchPartSize is the decoded size of a typical usenet article part.
const nntpBenchPartSize = 716800

// slowSegmentCache misses on every Get and takes setCost for a Set, as a
// disk cache that encodes and writes a segment does.
type slowSegmentCache struct {
	setCost time.Duration
}

func (c *slowSegmentCache) Get(messageId string) (SegmentData, bool) {
	return SegmentData{}, false
}

func (c *slowSegmentCache) Set(messageId string, data SegmentData) {
	time.Sleep(c.setCost)
}

// newBenchNNTPPool returns a pool with one provider of maxSize connections
// to a server that answers every BODY with one article, latency after each
// command.
func newBenchNNTPPool(b *testing.B, maxSize int32, latency time.Duration, cache SegmentCache) *Pool {
	b.Helper()

	data := makeSegmentBytes(1, nntpBenchPartSize)
	encoded := encodeYenc(data, "bench.bin", 1, 100, 100*nntpBenchPartSize, 1)
	// The server ends each line with CRLF and adds the terminator.
	article := string(bytes.TrimSuffix(encoded, []byte("\r\n")))

	server := nntptest.NewServer(b, "200 NNTP Service Ready")
	server.SetResponse("BODY *", "222 0 <seg@bench>", []string{article})
	server.SetLatency(latency)
	server.Start(b)

	provider := nntptest.NewPool(b, server, &nntp.PoolConfig{MaxSize: maxSize})

	return &Pool{
		Log:          logger.Scoped("bench/usenet/pool"),
		providers:    []*providerPool{{Pool: provider}},
		segmentCache: cache,
	}
}

func fetchBenchArticle(b *testing.B, p *Pool, n int) {
	segment := nzb.Segment{MessageId: "seg" + strconv.Itoa(n) + "@bench", Bytes: 740000, Number: 1}
	data, err := p.fetchSegment(b.Context(), &segment, []string{"alt.binaries.test"})
	if err != nil {
		b.Error(err)
		return
	}
	if len(data.Body) != nntpBenchPartSize {
		b.Error("short body")
	}
}

// BenchmarkFetchSegment_NNTP fetches one article after another over one
// connection to a server 2 ms away.
func BenchmarkFetchSegment_NNTP(b *testing.B) {
	p := newBenchNNTPPool(b, 1, 2*time.Millisecond, getNoopSegmentCache())

	b.SetBytes(nntpBenchPartSize)
	b.ReportAllocs()
	n := 0
	for b.Loop() {
		n++
		fetchBenchArticle(b, p, n)
	}
}

// BenchmarkFetchSegment_NNTPSlowCache fetches 4 articles at once over 2
// connections to a server 1 ms away, with a segment cache that takes 3 ms to
// store a segment. One op is the batch of 4.
func BenchmarkFetchSegment_NNTPSlowCache(b *testing.B) {
	const batch = 4
	p := newBenchNNTPPool(b, 2, time.Millisecond, &slowSegmentCache{setCost: 3 * time.Millisecond})

	b.SetBytes(batch * nntpBenchPartSize)
	b.ReportAllocs()
	n := 0
	for b.Loop() {
		var wg sync.WaitGroup
		for range batch {
			n++
			id := n
			wg.Go(func() {
				fetchBenchArticle(b, p, id)
			})
		}
		wg.Wait()
	}
}

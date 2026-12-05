package usenet_pool

import (
	"fmt"
	"io"
	"testing"

	"github.com/MunifTanjim/stremthru/internal/nntp/nntptest"
	"github.com/MunifTanjim/stremthru/internal/usenet/nzb"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newTestSegmentsStream streams 10 segments of 50 bytes, where segment 8,
// bytes [350, 400), is missing.
func newTestSegmentsStream(t *testing.T) *SegmentsStream {
	t.Helper()

	const segmentCount, segmentSize, missing = 10, 50, 8
	totalSize := int64(segmentCount * segmentSize)

	server := nntptest.NewServer(t, "200 NNTP Service Ready")
	server.SetResponse("GROUP alt.binaries.test", "211 1 1 1 alt.binaries.test")
	segments := make([]nzb.Segment, segmentCount)
	for i := range segmentCount {
		num := i + 1
		messageId := fmt.Sprintf("msg%d@test", num)
		segments[i] = nzb.Segment{MessageId: messageId, Bytes: segmentSize, Number: num}
		if num == missing {
			setupServerArticleNotFound(server, messageId)
			continue
		}
		yencData := encodeYenc(makeSegmentBytes(num, segmentSize), "test.bin", num, segmentCount, totalSize, int64(i*segmentSize)+1)
		server.SetResponse("BODY <"+messageId+">", "222 0 <"+messageId+">", []string{string(yencData)})
	}
	server.Start(t)

	s := NewSegmentsStream(t.Context(), createTestPoolWithSize(t, server, 1), segments, []string{"alt.binaries.test"}, 1<<20)
	t.Cleanup(func() {
		s.Close()
	})
	return s
}

func TestSegmentsStream_Discard(t *testing.T) {
	t.Run("skips the whole count", func(t *testing.T) {
		s := newTestSegmentsStream(t)

		skipped, err := s.discard(120)
		require.NoError(t, err)
		assert.Equal(t, int64(120), skipped)

		buf := make([]byte, 10)
		n, err := s.Read(buf)
		require.NoError(t, err)
		assert.Equal(t, makeSegmentBytes(3, 50)[20:30], buf[:n], "read should continue after the skipped bytes")
	})

	t.Run("stops at a failed segment with its error", func(t *testing.T) {
		s := newTestSegmentsStream(t)

		skipped, err := s.discard(380)
		require.ErrorIs(t, err, ErrArticleNotFound)
		assert.Equal(t, int64(350), skipped)

		// The error stays rather than turning into EOF.
		skipped, err = s.discard(10)
		require.ErrorIs(t, err, ErrArticleNotFound)
		assert.Zero(t, skipped)
	})

	t.Run("returns EOF after close", func(t *testing.T) {
		s := newTestSegmentsStream(t)
		require.NoError(t, s.Close())

		skipped, err := s.discard(10)
		require.ErrorIs(t, err, io.EOF)
		assert.Zero(t, skipped)
	})
}

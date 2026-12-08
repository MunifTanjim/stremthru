package worker

import (
	"testing"
	"time"

	"github.com/MunifTanjim/stremthru/internal/db"
	"github.com/MunifTanjim/stremthru/internal/torrent_info"
	"github.com/stretchr/testify/require"
)

// Repeated no-matches wait 7, then 30, then 90 days; a match resets the count.
func TestMatchLabNoMatchBacksOff(t *testing.T) {
	setupMatchLabQueueDB(t)
	hash := insertQueuedTorrent(t, "a", "Unknown Title", nil)
	ti := torrent_info.TorrentInfo{Hash: hash, TorrentTitle: "Unknown Title", ParserInput: "Unknown Title"}
	day := 24 * time.Hour

	for _, want := range []time.Duration{7 * day, 30 * day, 90 * day, 90 * day} {
		require.NoError(t, saveMatchLabMapping(ti, matchLabMapping{}, 0))
		mapped, retryIn := queueState(t, hash)
		require.False(t, mapped)
		require.InDelta(t, want.Hours(), retryIn.Hours(), 1)
		// Make the row pending again, as the retry query would.
		_, err := db.Exec("UPDATE torrent_info SET matchlab_retry_at = NULL WHERE hash = ?", hash)
		require.NoError(t, err)
	}

	require.NoError(t, saveMatchLabMapping(ti, matchLabMapping{IMDbIDs: []string{"tt0111161"}}, 0))
	var count int
	require.NoError(t, db.QueryRow("SELECT matchlab_retry_count FROM torrent_info WHERE hash = ?", hash).Scan(&count))
	require.Zero(t, count)
}

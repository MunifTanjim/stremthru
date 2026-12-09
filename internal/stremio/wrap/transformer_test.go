package stremio_wrap

import (
	"testing"

	stremio_transformer "github.com/MunifTanjim/stremthru/internal/stremio/transformer"
	"github.com/MunifTanjim/stremthru/stremio"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStreamTransformerReconfigureDoesNotMutateUpstreamHints(t *testing.T) {
	const hash = "e4f5d7a2f3dd6b7b1826bd77e316b6b5ba31eb72"
	const fileName = "Some.Movie.2016.2160p.BluRay.REMUX.mkv"

	// hints are shared by every stream copied from a singleflight-shared upstream response
	upstreamHints := &stremio.StreamBehaviorHints{BingeGroup: "torrentio|4k"}
	upstream := stremio.Stream{
		Name:          "[RD+] Torrentio\n4k",
		Title:         "Some Movie 2016\n" + fileName + "\n👤 47 💾 40.33 GB ⚙️ TorrentGalaxy",
		URL:           "https://torrentio.strem.fun/realdebrid/APIKEY/" + hash + "/null/0/" + fileName,
		BehaviorHints: upstreamHints,
	}

	st := StreamTransformer{Extractor: stremio_transformer.StreamExtractorTorrentio}
	stream := upstream
	ws, err := st.Do(&stream, "movie", true)
	require.NoError(t, err)

	assert.Equal(t, hash, ws.InfoHash)
	assert.Equal(t, fileName, ws.BehaviorHints.Filename)
	assert.Equal(t, "torrentio|4k", ws.BehaviorHints.BingeGroup)
	assert.Equal(t, stremio.StreamBehaviorHints{BingeGroup: "torrentio|4k"}, *upstreamHints)
}

package stremio_store

import (
	"context"
	"fmt"
	"net/url"
	"testing"

	logger "github.com/MunifTanjim/stremthru/internal/logger/log"
	"github.com/MunifTanjim/stremthru/store"
	"github.com/MunifTanjim/stremthru/stremio"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeStore struct {
	store.Store
}

func (fakeStore) GetName() store.StoreName {
	return store.StoreNameRealDebrid
}

func TestResolveMatcherStreamsKeepsSeasonEpisodePerMatcher(t *testing.T) {
	const count = 16

	meta := &stremio.Meta{}
	for e := 1; e <= count; e++ {
		meta.Videos = append(meta.Videos, stremio.MetaVideo{
			Season:  1,
			Episode: stremio.ZeroIndexedInt(e),
			Name:    fmt.Sprintf("Episode Title %d", e),
		})
	}

	// webdl skips the torrent_stream db lookups
	idr := &ParsedId{storeCode: "rd", storeName: store.StoreNameRealDebrid, isWebDL: true}
	matchers := make([]StreamFileMatcher, count)
	for i := range matchers {
		matchers[i] = StreamFileMatcher{
			MagnetId:       fmt.Sprintf("%d", i+1),
			UseLargestFile: true,
			IdR:            idr,
			Store:          fakeStore{},
		}
	}

	baseUrl, err := url.Parse("http://localhost/stremio/store/_/_/strem/")
	require.NoError(t, err)

	streams, errs := resolveMatcherStreams(matcherStreamsParams{
		log:           logger.New(context.Background()),
		streamBaseUrl: baseUrl,
		meta:          meta,
		season:        -1,
		episode:       -1,
		getContentInfo: func(m *StreamFileMatcher) (*contentInfo, error) {
			name := fmt.Sprintf("Show.S01E%02s.1080p.WEB.mkv", m.MagnetId)
			return &contentInfo{GetMagnetData: &store.GetMagnetData{
				Id:   m.MagnetId,
				Name: name,
				Files: []store.MagnetFile{
					{Idx: 0, Link: "link-" + m.MagnetId, Name: name, Size: 1024},
				},
			}}, nil
		},
	}, matchers)

	for i := range matchers {
		require.NoError(t, errs[i])
		require.NotNil(t, streams[i], "matcher %d", i+1)
		assert.Contains(t, streams[i].Description, fmt.Sprintf("Episode Title %d\n", i+1), "matcher %d", i+1)
	}
}

package torrent_stream

import (
	"testing"

	"github.com/MunifTanjim/stremthru/internal/torrent_stream/media_info"
	"github.com/stretchr/testify/assert"
)

func TestToStoreMagnetFilesMergesRootFolderVariants(t *testing.T) {
	mi := &media_info.MediaInfo{}
	files := Files{
		{Path: "/S01/E01.mkv", Idx: 0, Size: 100, Source: "tb"},
		{Path: "/Pack/S01/E01.mkv", Idx: -1, Size: 100, Source: "ad", VideoHash: "abc", MediaInfo: mi},
		{Path: "/./movie.mkv", Idx: -1, Size: 50, Source: "ed"},
		{Path: "/movie.mkv", Idx: 1, Size: 50, Source: "tor"},
	}

	result := files.ToStoreMagnetFiles("hash")

	assert.Len(t, result, 2)
	assert.Equal(t, "/S01/E01.mkv", result[0].Path)
	assert.Equal(t, "abc", result[0].VideoHash)
	assert.Same(t, mi, result[0].MediaInfo)
	assert.Equal(t, "/movie.mkv", result[1].Path)
	assert.Equal(t, "", files[0].VideoHash, "input must not be modified")
}

func TestToStoreMagnetFilesKeepsDistinctFiles(t *testing.T) {
	files := Files{
		{Path: "/a.mkv", Size: 100, Source: "tb"},
		{Path: "/Extras/a.mkv", Size: 100, Source: "tb"},
		{Path: "/b.mkv", Size: 100, Source: "tb"},
		{Path: "/Extras/b.mkv", Size: 200, Source: "ad"},
	}

	assert.Len(t, files.ToStoreMagnetFiles("hash"), 4)
}

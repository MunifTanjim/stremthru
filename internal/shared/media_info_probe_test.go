package shared

import (
	"testing"

	"github.com/MunifTanjim/stremthru/store/realdebrid"
	"github.com/stretchr/testify/assert"
)

func TestRDStreamIndex(t *testing.T) {
	assert.Equal(t, 0, *rdStreamIndex("0:0"))
	assert.Equal(t, 3, *rdStreamIndex("0:3"))
	assert.Nil(t, rdStreamIndex(""))
	assert.Nil(t, rdStreamIndex("1"))
	assert.Nil(t, rdStreamIndex("0:x"))
}

func TestRDFormatMediaInfo(t *testing.T) {
	data := &realdebrid.GetMediaInfoData{}
	data.Details.Video = map[string]realdebrid.MediaInfoVideo{
		"und1": {Stream: "0:0", Codec: "hevc", Colorspace: "yuv420p10le", Width: 1920, Height: 1080},
	}
	data.Details.Audio = map[string]realdebrid.MediaInfoAudio{
		"eng1": {Stream: "0:1", Codec: "eac3", LangISO: "eng", Sampling: 48000, Channels: 5.1},
	}
	data.Details.Subtitles = map[string]realdebrid.MediaInfoSubtitle{
		"eng1": {Stream: "0:2", Type: "SRT", LangIso: "eng"},
	}

	mi := rdFormatMediaInfo(data)

	assert.Equal(t, 0, *mi.Video.Index)
	assert.Equal(t, 10, mi.Video.BitDepth)
	assert.Equal(t, 1, *mi.Audio[0].Index)
	assert.Equal(t, 48000, mi.Audio[0].SampleRate)
	assert.Equal(t, 2, *mi.Subtitle[0].Index)
}

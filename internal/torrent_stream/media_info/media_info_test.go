package media_info

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"gopkg.in/vansante/go-ffprobe.v2"
)

func TestDetectBitDepth(t *testing.T) {
	assert.Equal(t, 10, DetectBitDepth("yuv420p10le"))
	assert.Equal(t, 12, DetectBitDepth("yuv444p12be"))
	assert.Equal(t, 10, DetectBitDepth("p010le"))
	assert.Equal(t, 8, DetectBitDepth("yuv420p"))
	assert.Equal(t, 8, DetectBitDepth("yuvj420p"))
	assert.Equal(t, 0, DetectBitDepth("gray10le"))
	assert.Equal(t, 0, DetectBitDepth("rgb48le"))
	assert.Equal(t, 0, DetectBitDepth(""))
}

func TestDetectVideoBitDepth(t *testing.T) {
	assert.Equal(t, 10, detectVideoBitDepth(&ffprobe.Stream{BitsPerRawSample: "10", PixFmt: "yuv420p"}))
	assert.Equal(t, 10, detectVideoBitDepth(&ffprobe.Stream{BitsPerRawSample: "", PixFmt: "yuv420p10le"}))
	assert.Equal(t, 8, detectVideoBitDepth(&ffprobe.Stream{BitsPerRawSample: "0", PixFmt: "yuv420p"}))
	assert.Equal(t, 0, detectVideoBitDepth(&ffprobe.Stream{}))
}

func TestDetectAudioBitRate(t *testing.T) {
	assert.Equal(t, int64(640000), detectAudioBitRate(&ffprobe.Stream{BitRate: "640000"}))
	assert.Equal(t, int64(3456000), detectAudioBitRate(&ffprobe.Stream{BitRate: "1509000", TagList: ffprobe.Tags{"BPS": "3456000"}}))
	assert.Equal(t, int64(4500000), detectAudioBitRate(&ffprobe.Stream{TagList: ffprobe.Tags{"BPS-eng": "4500000"}}))
	assert.Equal(t, int64(0), detectAudioBitRate(&ffprobe.Stream{}))
}

func TestShouldOverwrite(t *testing.T) {
	old := &MediaInfo{Version: Version - 1}
	assert.True(t, (&MediaInfo{}).ShouldOverwrite(old), "ffprobe re-probes old ffprobe data")
	assert.False(t, (&MediaInfo{Source: "rd"}).ShouldOverwrite(old), "store never replaces ffprobe data")
	assert.False(t, (&MediaInfo{}).ShouldOverwrite(&MediaInfo{Version: Version}), "current data is kept")
}

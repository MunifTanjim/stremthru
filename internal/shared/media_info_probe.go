package shared

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/MunifTanjim/stremthru/internal/torrent_stream/media_info"
	"github.com/MunifTanjim/stremthru/internal/util"
	"github.com/MunifTanjim/stremthru/store"
	"github.com/MunifTanjim/stremthru/store/realdebrid"
)

var trailingDigitsRegex = regexp.MustCompile(`\d+$`)

func rdLinkIdToDownloadId(linkId string) string {
	return trailingDigitsRegex.ReplaceAllLiteralString(linkId, "")
}

func rdProbeMediaInfo(apiKey, linkId string) (*media_info.MediaInfo, error) {
	params := &realdebrid.GetMediaInfoParams{ID: rdLinkIdToDownloadId(linkId)}
	params.APIKey = apiKey
	res, err := rdStore.GetClient().GetMediaInfo(params)
	if err != nil {
		return nil, fmt.Errorf("realdebrid media info: %w", err)
	}
	return rdFormatMediaInfo(&res.Data), nil
}

// RD stream ids are "<input>:<index>", e.g. "0:1"
func rdStreamIndex(stream string) *int {
	_, idx, ok := strings.Cut(stream, ":")
	if !ok {
		return nil
	}
	i, err := strconv.Atoi(idx)
	if err != nil {
		return nil
	}
	return &i
}

func rdFormatMediaInfo(data *realdebrid.GetMediaInfoData) *media_info.MediaInfo {
	mi := &media_info.MediaInfo{
		Source: string(store.StoreCodeRealDebrid),
	}

	for _, v := range data.GetVideos() {
		mi.Video = &media_info.MediaInfoVideo{
			BitDepth: media_info.DetectBitDepth(v.Colorspace),
			Codec:    v.Codec,
			Height:   v.Height,
			Index:    rdStreamIndex(v.Stream),
			Width:    v.Width,
		}
		break
	}

	for _, a := range data.GetAudios() {
		aud := media_info.MediaInfoAudio{
			Codec:      a.Codec,
			Index:      rdStreamIndex(a.Stream),
			Language:   a.LangISO,
			SampleRate: a.Sampling,
		}
		if a.Channels == 2.0 {
			aud.Channels = 2
			aud.ChannelLayout = "stereo"
		} else if ch := math.Ceil(a.Channels); ch == a.Channels {
			aud.Channels = int(ch)
		} else {
			aud.ChannelLayout = fmt.Sprintf("%g", a.Channels)
			x, y, _ := strings.Cut(aud.ChannelLayout, ".")
			aud.Channels = util.SafeParseInt(x, 0) + util.SafeParseInt(y, 0)
		}
		mi.Audio = append(mi.Audio, aud)
	}

	for _, s := range data.GetSubtitles() {
		mi.Subtitle = append(mi.Subtitle, media_info.MediaInfoSubtitle{
			Codec:    strings.ToLower(s.Type),
			Index:    rdStreamIndex(s.Stream),
			Language: s.LangIso,
		})
	}

	mi.Format = &media_info.MediaInfoFormat{
		Duration: time.Duration(data.Duration * float64(time.Second)),
		Size:     data.Size,
		BitRate:  int64(data.Bitrate),
	}

	return mi
}

func init() {
	media_info.RegisterStoreProber(string(store.StoreCodeRealDebrid), rdProbeMediaInfo)
}

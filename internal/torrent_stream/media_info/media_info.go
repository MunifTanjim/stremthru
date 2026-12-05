package media_info

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/MunifTanjim/stremthru/internal/util"
	"gopkg.in/vansante/go-ffprobe.v2"
)

const Version = 2

type MediaInfoStreamLanger interface {
	Lang() string
}

type MediaInfoVideo struct {
	BitDepth int      `json:"bit_depth,omitempty"`
	Codec    string   `json:"codec,omitempty"`
	HDR      []string `json:"hdr,omitempty"`
	Height   int      `json:"h,omitempty"`
	Index    *int     `json:"index,omitempty"`
	Width    int      `json:"w,omitempty"`
}

type MediaInfoAudio struct {
	BitRate       int64  `json:"br,omitempty"`
	ChannelLayout string `json:"ch_layout,omitempty"`
	Channels      int    `json:"ch,omitempty"`
	Codec         string `json:"codec,omitempty"`
	Index         *int   `json:"index,omitempty"`
	Language      string `json:"lang,omitempty"`
	Profile       string `json:"profile,omitempty"`
	SampleRate    int    `json:"sample_rate,omitempty"`
	Title         string `json:"title,omitempty"`

	Commentary      bool `json:"commentary,omitempty"`
	Default         bool `json:"default,omitempty"`
	Dub             bool `json:"dub,omitempty"`
	HearingImpaired bool `json:"hearing_impaired,omitempty"`
	Original        bool `json:"original,omitempty"`
	VisualImpaired  bool `json:"visual_impaired,omitempty"`
}

func (s MediaInfoAudio) Lang() string {
	return s.Language
}

func (aud *MediaInfoAudio) Channel() string {
	if aud.ChannelLayout == "" {
		switch aud.Channels {
		case 0:
			return ""
		case 1:
			return "mono"
		case 2:
			return "stereo"
		default:
			return strconv.Itoa(aud.Channels)
		}
	}
	ch, _, _ := strings.Cut(aud.ChannelLayout, "(")
	ch = strings.TrimSpace(ch)
	switch ch {
	case "", "mono", "stereo", "quad":
		return ch
	default:
		ch, _, _ := strings.Cut(ch, " ")
		return ch
	}
}

type MediaInfoSubtitle struct {
	Codec    string `json:"codec,omitempty"`
	Index    *int   `json:"index,omitempty"`
	Language string `json:"lang,omitempty"`
	Title    string `json:"title,omitempty"`

	Default         bool `json:"default,omitempty"`
	Forced          bool `json:"forced,omitempty"`
	HearingImpaired bool `json:"hearing_impaired,omitempty"`
}

func (s MediaInfoSubtitle) Lang() string {
	switch s.Language {
	case "spa":
		if strings.Contains(strings.ToLower(s.Title), "latin") {
			return "spa(la)"
		}
		return s.Language
	case "por":
		if strings.Contains(strings.ToLower(s.Title), "br") {
			return "por(br)"
		}
		return s.Language
	default:
		return s.Language
	}
}

type MediaInfoFormat struct {
	Name     string        `json:"n,omitempty"`
	Duration time.Duration `json:"dur,omitempty"`
	Size     int64         `json:"s,omitempty"`
	BitRate  int64         `json:"br,omitempty"`
}

type MediaInfo struct {
	Video       *MediaInfoVideo     `json:"video,omitempty"`
	Audio       []MediaInfoAudio    `json:"audio,omitempty"`
	Subtitle    []MediaInfoSubtitle `json:"subtitle,omitempty"`
	Format      *MediaInfoFormat    `json:"format,omitempty"`
	HasChapters bool                `json:"has_chapters,omitempty"`
	Source      string              `json:"src,omitempty"`
	Version     int                 `json:"v,omitempty"`
}

func (mi *MediaInfo) Channels() []string {
	chs := make([]string, 0, 1)
	seen := util.NewSet[string]()
	for i := range mi.Audio {
		aud := &mi.Audio[i]
		ch := aud.Channel()
		if seen.Has(ch) {
			continue
		}
		seen.Add(ch)
		chs = append(chs, ch)
	}
	return chs
}

func (mi *MediaInfo) ShouldOverwrite(existing *MediaInfo) bool {
	if existing == nil {
		return true
	}
	if existing.Source == "" {
		if existing.Version < 1 {
			return true
		}
		return mi.Source == "" && existing.Version < Version
	}
	return mi.Source == ""
}

var pixFmtBitDepthRegex = regexp.MustCompile(`p(\d+)(?:le|be)$`)

// 8-bit pixel formats carry no depth suffix. Others without a suffix match
// (e.g. gray10le, rgb48le) are not assumed to be 8-bit.
var pixFmt8Bit = map[string]struct{}{
	"gray":     {},
	"nv12":     {},
	"nv16":     {},
	"nv21":     {},
	"yuv410p":  {},
	"yuv411p":  {},
	"yuv420p":  {},
	"yuv422p":  {},
	"yuv440p":  {},
	"yuv444p":  {},
	"yuva420p": {},
	"yuva422p": {},
	"yuva444p": {},
	"yuvj411p": {},
	"yuvj420p": {},
	"yuvj422p": {},
	"yuvj440p": {},
	"yuvj444p": {},
}

// Returns 0 if the depth is unknown.
func DetectBitDepth(pixFmt string) int {
	if m := pixFmtBitDepthRegex.FindStringSubmatch(pixFmt); m != nil {
		return util.SafeParseInt(m[1], 0)
	}
	if _, ok := pixFmt8Bit[pixFmt]; ok {
		return 8
	}
	return 0
}

// bits_per_raw_sample comes from the codec bitstream, but not every decoder sets it.
func detectVideoBitDepth(stream *ffprobe.Stream) int {
	if depth := util.SafeParseInt(stream.BitsPerRawSample, 0); depth > 0 {
		return depth
	}
	return DetectBitDepth(stream.PixFmt)
}

// mkvmerge's BPS statistics tag is preferred: for VBR/lossless streams in
// Matroska ffprobe reports no bit_rate, or only the core's (DTS-HD MA).
func detectAudioBitRate(stream *ffprobe.Stream) int64 {
	for _, tag := range []string{"BPS", "BPS-eng"} {
		if br, err := stream.TagList.GetInt(tag); err == nil && br > 0 {
			return br
		}
	}
	return util.SafeParseInt[int64](stream.BitRate, 0)
}

func detectHDR(stream *ffprobe.Stream) []string {
	var hdr []string

	switch stream.CodecTagString {
	case "dvhe", "dvh1", "dvav", "dva1", "dav1":
		hdr = append(hdr, "DV")
	default:
		switch stream.CodecName {
		case "dvhe", "dvh1", "dvav", "dva1", "dav1":
			hdr = append(hdr, "DV")
		}
	}

	for _, sd := range stream.SideDataList {
		switch sd.Type {
		case "DOVI configuration record":
			if !slices.Contains(hdr, "DV") {
				hdr = append(hdr, "DV")
			}
		case "HDR10+ Dynamic Metadata (SMPTE 2094-40)":
			hdr = append(hdr, "HDR10+")
		}
	}

	switch stream.ColorTransfer {
	case "smpte2084":
		if !slices.Contains(hdr, "HDR10+") {
			hdr = append(hdr, "HDR10")
		}
	case "arib-std-b67":
		hdr = append(hdr, "HLG")
	}

	return hdr
}

func getTagString(stream *ffprobe.Stream, key string) string {
	val, _ := stream.TagList.GetString(key)
	return val
}

func Probe(ctx context.Context, url string) (*MediaInfo, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	data, err := ffprobe.ProbeURL(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("ffprobe: %w", err)
	}

	mi := MediaInfo{}

	for _, stream := range data.StreamType(ffprobe.StreamVideo) {
		if mi.Video != nil || stream.Disposition.AttachedPic == 1 {
			continue
		}
		video := &MediaInfoVideo{
			BitDepth: detectVideoBitDepth(&stream),
			Codec:    stream.CodecName,
			HDR:      detectHDR(&stream),
			Height:   stream.Height,
			Index:    &stream.Index,
			Width:    stream.Width,
		}
		mi.Video = video
	}
	for _, stream := range data.StreamType(ffprobe.StreamAudio) {
		mi.Audio = append(mi.Audio, MediaInfoAudio{
			BitRate:       detectAudioBitRate(&stream),
			ChannelLayout: stream.ChannelLayout,
			Channels:      stream.Channels,
			Codec:         stream.CodecName,
			Index:         &stream.Index,
			Language:      getTagString(&stream, "language"),
			Profile:       stream.Profile,
			SampleRate:    util.SafeParseInt(stream.SampleRate, 0),
			Title:         getTagString(&stream, "title"),

			Commentary:      stream.Disposition.Comment == 1,
			Default:         stream.Disposition.Default == 1,
			Dub:             stream.Disposition.Dub == 1,
			HearingImpaired: stream.Disposition.HearingImpaired == 1,
			Original:        stream.Disposition.Original == 1,
			VisualImpaired:  stream.Disposition.VisualImpaired == 1,
		})
	}
	for _, stream := range data.StreamType(ffprobe.StreamSubtitle) {
		mi.Subtitle = append(mi.Subtitle, MediaInfoSubtitle{
			Codec:    stream.CodecName,
			Index:    &stream.Index,
			Language: getTagString(&stream, "language"),
			Title:    getTagString(&stream, "title"),

			Default:         stream.Disposition.Default == 1,
			Forced:          stream.Disposition.Forced == 1,
			HearingImpaired: stream.Disposition.HearingImpaired == 1,
		})
	}

	if data.Format != nil {
		fi := &MediaInfoFormat{
			Name:     data.Format.FormatName,
			Duration: data.Format.Duration(),
		}
		if size, err := strconv.ParseInt(data.Format.Size, 10, 64); err == nil {
			fi.Size = size
		}
		if br, err := strconv.ParseInt(data.Format.BitRate, 10, 64); err == nil {
			fi.BitRate = br
		}
		mi.Format = fi
	}

	mi.HasChapters = len(data.Chapters) > 0

	return &mi, nil
}

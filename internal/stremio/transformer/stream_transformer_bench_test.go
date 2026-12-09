package stremio_transformer

import (
	"testing"
	"time"

	"github.com/MunifTanjim/go-ptt"
	"github.com/MunifTanjim/stremthru/stremio"
)

var benchExtractorStreams = map[string]struct {
	extractor StreamExtractor
	sType     string
	streams   []stremio.Stream
}{
	"Torrentio": {
		extractor: StreamExtractorTorrentio,
		sType:     "movie",
		streams: []stremio.Stream{
			{
				Name:      "Torrentio\n4k DV",
				Title:     "Deadpool.2016.UHD.BluRay.2160p.TrueHD.Atmos.7.1.DV.HEVC.HYBRiD.REMUX-FraMeSToR\n👤 47 💾 40.33 GB ⚙️ TorrentGalaxy",
				InfoHash:  "e4f5d7a2f3dd6b7b1826bd77e316b6b5ba31eb72",
				FileIndex: 0,
				BehaviorHints: &stremio.StreamBehaviorHints{
					BingeGroup: "torrentio|4k|BluRay REMUX|hevc|DV",
					Filename:   "Deadpool.2016.UHD.BluRay.2160p.TrueHD.Atmos.7.1.DV.HEVC.HYBRiD.REMUX-FraMeSToR.mkv",
				},
			},
			{
				Name:  "[RD+] Torrentio\n1080p",
				Title: "Sherlock.S01.1080p.BluRay.x264-SHORTBREHD\nSherlock.S01E01.1080p.BluRay.x264-SHORTBREHD.mkv\n👤 12 💾 7.65 GB ⚙️ ThePirateBay\nMulti Audio / 🇬🇧 / 🇮🇹",
				URL:   "https://torrentio.strem.fun/realdebrid/xyz/ce146cce125215f5e6615d2375ffa6a881c8eedd/null/1/Sherlock.S01E01.1080p.BluRay.x264-SHORTBREHD.mkv",
				BehaviorHints: &stremio.StreamBehaviorHints{
					BingeGroup: "torrentio|1080p|BluRay|x264",
					Filename:   "Sherlock.S01E01.1080p.BluRay.x264-SHORTBREHD.mkv",
				},
			},
		},
	},
	"MediaFusion": {
		extractor: StreamExtractorMediaFusion,
		sType:     "series",
		streams: []stremio.Stream{
			{
				Name:        "MediaFusion | ElfHosted 🧲 P2P ⏳ 720P",
				Description: "📺 BluRay 🎞️ avc \n📦 983.4 MB 👤 30\n🌐 English + Hindi\n🔗 TheRARBG",
				InfoHash:    "2decf5e42220711acf7a2515ed14ee78f13413fe",
				BehaviorHints: &stremio.StreamBehaviorHints{
					BingeGroup: "MediaFusion-|-ElfHosted-📺 BluRay 🎞️ avc-720P",
					Filename:   "Deadpool 2016 x264 720p BluRay Eng Subs Dual Audio Hindi 5 1 English 5 1 Downloadhub",
					VideoSize:  1031169664,
				},
			},
			{
				Name:        "MediaFusion | ElfHosted 🧲 P2P ⏳ 1080P",
				Description: "📺 BluRay 🎞️ avc 🎵 Dolby Digital \n📦 2.43 GB / 33.48 GB \n🌐 English\n🔗 Zilean DMM",
				InfoHash:    "ce146cce125215f5e6615d2375ffa6a881c8eedd",
				FileIndex:   1,
				BehaviorHints: &stremio.StreamBehaviorHints{
					BingeGroup: "MediaFusion-|-ElfHosted-📺 BluRay 🎞️ avc 🎵 Dolby Digital-1080P",
					Filename:   "Sherlock S01 E01 BluRay 1080p English DD 5.1 x264 ESub - mkvCinemas.mkv",
					VideoSize:  2608894683,
				},
			},
		},
	},
	"Fallback": {
		extractor: StreamExtractor{},
		sType:     "movie",
		streams: []stremio.Stream{
			{
				Name:        "TPB+",
				Description: "Interstellar.2014.UHD.BluRay.2160p.DTS-HD.MA.5.1.HEVC.REMUX-FraMeSToR\n📺 4k BluRay REMUX\n👤 99 💾 65.74 GB",
				InfoHash:    "e4f5d7a2f3dd6b7b1826bd77e316b6b5ba31eb72",
			},
		},
	},
}

func BenchmarkStreamExtractorBlobParse(b *testing.B) {
	for name, blob := range map[string]StreamExtractorBlob{
		"Torrentio":   StreamExtractorTorrentio.Blob,
		"MediaFusion": StreamExtractorMediaFusion.Blob,
		"Comet":       StreamExtractorComet.Blob,
	} {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := blob.Parse(); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkStreamExtractorParse(b *testing.B) {
	for name, tc := range benchExtractorStreams {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				for i := range tc.streams {
					stream := tc.streams[i]
					if r := tc.extractor.Parse(&stream, tc.sType); r == nil {
						b.Fatal("nil result")
					}
				}
			}
		})
	}
}

func makeTemplateBenchData() *StreamExtractorResult {
	return &StreamExtractorResult{
		Result: &ptt.Result{
			Resolution: "1080p",
			Quality:    "BluRay",
			Codec:      "x265",
			HDR:        []string{"HDR10", "DV"},
			Audio:      []string{"DDP"},
			Channels:   []string{"5.1"},
			Size:       "2.5 GB",
			Group:      "GROUP",
			Edition:    "Extended Edition",
			Site:       "example.com",
			Languages:  []string{"en", "ja"},
		},
		Addon: StreamExtractorResultAddon{
			Name: "Torz",
		},
		Date: time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC),
		File: StreamExtractorResultFile{
			Name: "Movie.2024.1080p.BluRay.x265-GROUP.mkv",
			Size: "2.4 GB",
		},
		Indexer: StreamExtractorResultIndexer{
			Name: "Indexer",
		},
		BitRate:   12_000_000,
		IsPrivate: true,
		Kind:      StreamExtractorResultKindTorz,
		Seeders:   42,
		Store: StreamExtractorResultStore{
			Code:      "RD",
			IsCached:  true,
			IsProxied: true,
		},
		Subtitles: []string{"en"},
		TTitle:    "Movie.2024.1080p.BluRay.x265-GROUP",
	}
}

func BenchmarkStreamTemplateBlobParse(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if _, err := StreamTemplateDefault.Blob.Parse(); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkStreamTemplateExecute(b *testing.B) {
	for name, tmpl := range map[string]StreamTemplate{
		"Default":                StreamTemplate{Name: StreamTemplateDefault.Name, Description: StreamTemplateDefault.Description},
		"DefaultNameOnly":        StreamTemplate{Name: StreamTemplateDefault.Name},
		"DefaultDescriptionOnly": StreamTemplate{Description: StreamTemplateDefault.Description},
	} {
		b.Run(name, func(b *testing.B) {
			data := makeTemplateBenchData()
			b.ReportAllocs()
			for b.Loop() {
				stream := stremio.Stream{Name: "Torz", Description: data.TTitle, Title: data.TTitle}
				if _, err := tmpl.Execute(&stream, data); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

const benchStreamFilter = `Resolution >= "1080p" && Quality != "CAM" && Size < "20 GB" && File.Size > "700 MB" && (Codec == "HEVC" || "DV" in HDR)`

func BenchmarkStreamFilterBlobParse(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if _, err := StreamFilterBlob(benchStreamFilter).Parse(); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkStreamFilterMatch(b *testing.B) {
	filter, err := StreamFilterBlob(benchStreamFilter).Parse()
	if err != nil {
		b.Fatal(err)
	}
	data := makeTemplateBenchData()
	data.Codec = "HEVC"
	b.ReportAllocs()
	for b.Loop() {
		if !filter.Match(data) {
			b.Fatal("expected match")
		}
	}
}

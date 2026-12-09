package torrent_info

import (
	"testing"

	"github.com/MunifTanjim/stremthru/stremio"
)

func BenchmarkExtractCreateDataFromStream(b *testing.B) {
	streams := []stremio.Stream{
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
			Title: "Sherlock.S01.1080p.BluRay.x264-SHORTBREHD\nSherlock.S01E01.1080p.BluRay.x264-SHORTBREHD.mkv\n👤 12 💾 7.65 GB ⚙️ ThePirateBay",
			URL:   "https://torrentio.strem.fun/realdebrid/xyz/ce146cce125215f5e6615d2375ffa6a881c8eedd/null/1/Sherlock.S01E01.1080p.BluRay.x264-SHORTBREHD.mkv",
		},
	}
	for _, hostname := range []string{"torrentio.strem.fun", "example.com"} {
		b.Run(hostname, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				for i := range streams {
					ExtractCreateDataFromStream(hostname, "tt1431045", &streams[i])
				}
			}
		})
	}
}

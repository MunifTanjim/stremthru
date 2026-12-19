package stremio

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"
)

func benchMetaJSON() []byte {
	var sb strings.Builder
	sb.WriteString(`{"id":"tt0903747","type":"series","name":"Breaking Bad","videos":[`)
	for i := range 500 {
		if i > 0 {
			sb.WriteByte(',')
		}
		s, e := strconv.Itoa(i/20+1), strconv.Itoa(i%20+1)
		sb.WriteString(`{"id":"tt0903747:` + s + `:` + e + `","title":"Episode ` + e + `","released":"2008-01-20T00:00:00.000Z","thumbnail":"https://episodes.metahub.space/tt0903747/` + s + `/` + e + `/w780.jpg","season":` + s + `,"episode":` + e + `,"overview":"Lorem ipsum dolor sit amet, consectetur adipiscing elit."}`)
	}
	sb.WriteString(`]}`)
	return []byte(sb.String())
}

func BenchmarkMetaUnmarshalJSON(b *testing.B) {
	data := benchMetaJSON()
	b.ReportAllocs()
	for b.Loop() {
		var meta Meta
		if err := json.Unmarshal(data, &meta); err != nil {
			b.Fatal(err)
		}
	}
}

const benchManifestJSON = `{"id":"com.example.addon","version":"1.0.0","name":"Example","description":"Example addon","types":["movie","series"],"catalogs":[],"resources":["catalog",{"name":"meta","types":["movie","series"],"idPrefixes":["tt","kitsu:"]},{"name":"stream","types":["movie","series"],"idPrefixes":["tt"]},"subtitles"]}`

func BenchmarkManifestUnmarshalJSON(b *testing.B) {
	data := []byte(benchManifestJSON)
	b.ReportAllocs()
	for b.Loop() {
		var manifest Manifest
		if err := json.Unmarshal(data, &manifest); err != nil {
			b.Fatal(err)
		}
	}
}

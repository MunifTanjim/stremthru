package db

import (
	"strings"
	"testing"
)

func benchAdaptQuery(b *testing.B, query string) {
	prev := Dialect
	Dialect = DBDialectPostgres
	b.Cleanup(func() { Dialect = prev })

	b.ReportAllocs()
	b.SetBytes(int64(len(query)))
	for b.Loop() {
		adaptQuery(query)
	}
}

func BenchmarkAdaptQuery(b *testing.B) {
	// Shaped like the torrent_info upsert: a VALUES list of 150 rows with 9
	// placeholders each, followed by a long ON CONFLICT clause.
	upsert := "INSERT INTO torrent_info AS ti (hash,t_title,size,indexer,src,category,seeders,leechers,private) VALUES " +
		strings.Repeat("(?,?,?,?,?,?,?,?,?),", 149) + "(?,?,?,?,?,?,?,?,?)" +
		" ON CONFLICT (hash) DO UPDATE SET " +
		strings.Repeat("t_title = CASE WHEN (EXCLUDED.src = 'dht' OR (EXCLUDED.src != 'ato' AND ti.src IN ('', 'ato', 'mfn'))) THEN EXCLUDED.t_title ELSE ti.t_title END, ", 8) +
		"seeders = CASE WHEN (EXCLUDED.seeders > 0 AND ti.updated_at < ?) THEN EXCLUDED.seeders ELSE ti.seeders END, updated_at = current_timestamp WHERE ti.updated_at < ?"

	for _, tc := range []struct {
		name  string
		query string
	}{
		{"select", `SELECT "hash","t_title","src" FROM torrent_info WHERE hash = ? AND src = ? LIMIT ?`},
		{"no-placeholder", `SELECT count(*) FROM torrent_info WHERE t_title != parser_input`},
		{"upsert", upsert},
	} {
		b.Run(tc.name, func(b *testing.B) {
			benchAdaptQuery(b, tc.query)
		})
	}
}

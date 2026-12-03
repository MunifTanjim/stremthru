package torrent_info

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCommaSeperatedIntValue(t *testing.T) {
	v, err := CommaSeperatedInt{1, 2, 3}.Value()
	assert.NoError(t, err)
	assert.Equal(t, "1,2,3", v)

	_, err = CommaSeperatedInt(make([]int, maxCommaSeperatedIntLen+1)).Value()
	assert.Error(t, err)
}

func TestUpsertQuery(t *testing.T) {
	expected_query := "INSERT INTO torrent_info AS ti (hash,t_title,size,indexer,src,category,seeders,leechers,private) VALUES " +
		"(?,?,?,?,?,?,?,?,?) " +
		"ON CONFLICT (hash) DO UPDATE SET " +
		"t_title = CASE WHEN (EXCLUDED.src = 'dht' OR (EXCLUDED.src != 'ato' AND (ti.src IN ('', 'ato', 'mfn') OR (ti.src NOT IN ('dht','tio','ad','dl','rd') AND (EXCLUDED.src IN ('tio','ad','dl','rd') OR (EXCLUDED.src NOT IN ('', 'mfn') AND length(ti.t_title) < length(EXCLUDED.t_title) / 2)))))) THEN EXCLUDED.t_title ELSE ti.t_title END, " +
		"size = CASE WHEN (EXCLUDED.src = 'dht' OR (EXCLUDED.size > 0 AND ti.size < 1)) THEN EXCLUDED.size ELSE ti.size END, " +
		"indexer = CASE WHEN (EXCLUDED.indexer NOT IN ('', 'bitmagnet') AND ti.indexer IN ('', 'bitmagnet')) THEN EXCLUDED.indexer ELSE ti.indexer END, " +
		"src = CASE WHEN (EXCLUDED.src = 'dht' OR (EXCLUDED.src != 'ato' AND (ti.src IN ('', 'ato', 'mfn') OR (ti.src NOT IN ('dht','tio','ad','dl','rd') AND (EXCLUDED.src IN ('tio','ad','dl','rd') OR (EXCLUDED.src NOT IN ('', 'mfn') AND length(ti.t_title) < length(EXCLUDED.t_title) / 2)))))) THEN EXCLUDED.src ELSE ti.src END, " +
		"category = CASE WHEN (EXCLUDED.category != '' AND ti.category = '') THEN EXCLUDED.category ELSE ti.category END, " +
		"seeders = CASE WHEN (EXCLUDED.src = 'dht' OR (EXCLUDED.seeders > 0 AND ti.seeders != EXCLUDED.seeders AND (ti.seeders < 1 OR (EXCLUDED.src = 'ixr' AND ti.src != 'dht' AND ti.updated_at < ?)))) THEN EXCLUDED.seeders ELSE ti.seeders END, " +
		"leechers = CASE WHEN EXCLUDED.src = 'dht' THEN EXCLUDED.leechers ELSE ti.leechers END, " +
		"private = CASE WHEN (EXCLUDED.private = 1 AND ti.private = 0) THEN EXCLUDED.private ELSE ti.private END, " +
		"updated_at = unixepoch() " +
		"WHERE (EXCLUDED.src = 'dht' AND (ti.t_title,ti.size,ti.src,ti.seeders,ti.leechers) != (EXCLUDED.t_title,EXCLUDED.size,EXCLUDED.src,EXCLUDED.seeders,EXCLUDED.leechers)) " +
		"OR ((EXCLUDED.src != 'ato' AND (ti.src IN ('', 'ato', 'mfn') OR (ti.src NOT IN ('dht','tio','ad','dl','rd') AND (EXCLUDED.src IN ('tio','ad','dl','rd') OR (EXCLUDED.src NOT IN ('', 'mfn') AND length(ti.t_title) < length(EXCLUDED.t_title) / 2))))) AND (ti.t_title,ti.src) != (EXCLUDED.t_title,EXCLUDED.src)) " +
		"OR (EXCLUDED.size > 0 AND ti.size < 1) OR (EXCLUDED.indexer NOT IN ('', 'bitmagnet') AND ti.indexer IN ('', 'bitmagnet')) OR (EXCLUDED.category != '' AND ti.category = '') OR (EXCLUDED.seeders > 0 AND ti.seeders != EXCLUDED.seeders AND (ti.seeders < 1 OR (EXCLUDED.src = 'ixr' AND ti.src != 'dht' AND ti.updated_at < ?))) OR (EXCLUDED.private = 1 AND ti.private = 0)"

	assert.Equal(t, expected_query, get_upsert_query(1))

	for _, count := range []int{1, 3} {
		assert.Equal(t, 9*count+len(upsertConflictArgs()), strings.Count(get_upsert_query(count), "?"), "placeholder count")
	}
}

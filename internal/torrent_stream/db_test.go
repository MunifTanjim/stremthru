package torrent_stream

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRecordQuery(t *testing.T) {
	expected_query := `INSERT INTO torrent_stream AS ts ("h","p","i","s","sid","asid","src","vhash","mi") VALUES ` +
		"(?,?,?,?,?,?,?,?,?) " +
		"ON CONFLICT (h,p) DO UPDATE SET " +
		"i = CASE WHEN (ts.src NOT IN ('dht','tor') AND EXCLUDED.i != -1 AND ts.i != EXCLUDED.i) THEN EXCLUDED.i ELSE ts.i END, " +
		"s = CASE WHEN (ts.src NOT IN ('dht','tor') AND EXCLUDED.s != -1 AND ts.s != EXCLUDED.s) THEN EXCLUDED.s ELSE ts.s END, " +
		"sid = CASE WHEN (EXCLUDED.sid NOT IN ('', '*') AND ts.sid != EXCLUDED.sid) THEN EXCLUDED.sid ELSE ts.sid END, " +
		"asid = CASE WHEN (EXCLUDED.asid != '' AND ts.asid != EXCLUDED.asid) THEN EXCLUDED.asid ELSE ts.asid END, " +
		"vhash = CASE WHEN (EXCLUDED.vhash != '' AND ts.vhash = '') THEN EXCLUDED.vhash ELSE ts.vhash END, " +
		"mi = CASE WHEN (EXCLUDED.mi IS NOT NULL AND (ts.mi IS NULL OR (ts.mi->>'src' IS NOT NULL AND EXCLUDED.mi->>'src' IS NULL))) THEN EXCLUDED.mi ELSE ts.mi END, " +
		"src = CASE WHEN (ts.src != EXCLUDED.src AND EXCLUDED.src != '' AND (EXCLUDED.src = 'dht' OR (EXCLUDED.src = 'tor' AND ts.src != 'dht') OR ts.src IN ('', 'mfn'))) THEN EXCLUDED.src ELSE ts.src END, " +
		"uat = unixepoch() " +
		"WHERE (ts.src NOT IN ('dht','tor') AND EXCLUDED.i != -1 AND ts.i != EXCLUDED.i) OR (ts.src NOT IN ('dht','tor') AND EXCLUDED.s != -1 AND ts.s != EXCLUDED.s) OR (EXCLUDED.sid NOT IN ('', '*') AND ts.sid != EXCLUDED.sid) OR (EXCLUDED.asid != '' AND ts.asid != EXCLUDED.asid) OR (EXCLUDED.vhash != '' AND ts.vhash = '') OR (EXCLUDED.mi IS NOT NULL AND (ts.mi IS NULL OR (ts.mi->>'src' IS NOT NULL AND EXCLUDED.mi->>'src' IS NULL))) OR (ts.src != EXCLUDED.src AND EXCLUDED.src != '' AND (EXCLUDED.src = 'dht' OR (EXCLUDED.src = 'tor' AND ts.src != 'dht') OR ts.src IN ('', 'mfn')))"

	assert.Equal(t, expected_query, get_record_query(1))
}

func TestNormalizeImportedStreamIdentity(t *testing.T) {
	original := InsertData{File: File{SId: "tt1234567:1:2", ASId: "42:2", Path: "/Episode.mkv"}}

	native := original
	normalizeImportedStreamIdentity(&native, false)
	assert.Equal(t, original.SId, native.SId)
	assert.Equal(t, original.ASId, native.ASId)

	external := original
	normalizeImportedStreamIdentity(&external, true)
	assert.Empty(t, external.SId)
	assert.Empty(t, external.ASId)
	assert.Equal(t, original.Path, external.Path)
}

func TestFilesScanClipsSlices(t *testing.T) {
	items := make([]string, 5)
	for i := range items {
		items[i] = fmt.Sprintf(`{"i":%d,"p":"/dir/file%d.mkv","s":100,"mi":{"audio":[{},{},{},{},{}]}}`, i, i)
	}

	var files Files
	assert.NoError(t, files.Scan("["+strings.Join(items, ",")+"]"))

	assert.Len(t, files, 5)
	// json.Unmarshal leaves cap 8 for 5 elements. Clone can round up to the
	// allocator size class, but not by a full element.
	assert.LessOrEqual(t, cap(files), len(files)+1)
	for _, f := range files {
		assert.Len(t, f.MediaInfo.Audio, 5)
		assert.LessOrEqual(t, cap(f.MediaInfo.Audio), len(f.MediaInfo.Audio)+1)
	}
}

func TestFilesScanEmptyPath(t *testing.T) {
	var files Files
	assert.NoError(t, files.Scan(`[{"i":0,"p":"","s":0}]`))
	assert.NotNil(t, files)
	assert.Len(t, files, 0)
}

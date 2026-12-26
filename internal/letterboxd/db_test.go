package letterboxd

import (
	"strconv"
	"testing"

	"github.com/MunifTanjim/stremthru/internal/meta"
	"github.com/stretchr/testify/assert"
)

func testItems(ids ...string) []LetterboxdItem {
	items := make([]LetterboxdItem, len(ids))
	for i, id := range ids {
		items[i] = LetterboxdItem{Id: id, Name: "Film " + id, IdMap: &meta.IdMap{}, Rank: i}
	}
	return items
}

func testItemsN(n int) []LetterboxdItem {
	ids := make([]string, n)
	for i := range ids {
		ids[i] = strconv.Itoa(i)
	}
	return testItems(ids...)
}

func TestIsSyncedAt(t *testing.T) {
	for _, tc := range []struct {
		name      string
		version   int64
		itemCount int
		fetched   int
		expected  bool
	}{
		{"same version, all items", 1, 3, 3, true},
		{"same version, partial items", 1, 848, 200, false},
		{"new version, all items", 2, 3, 3, false},
		{"same version, items at max count", 1, MAX_LIST_ITEM_COUNT + 1, MAX_LIST_ITEM_COUNT, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l := LetterboxdList{Version: 1, ItemCount: tc.itemCount, Items: testItemsN(tc.fetched)}
			assert.Equal(t, tc.expected, l.IsSyncedAt(tc.version))
		})
	}
}

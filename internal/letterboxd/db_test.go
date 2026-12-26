package letterboxd

import (
	"database/sql"
	"strconv"
	"testing"
	"time"

	"github.com/MunifTanjim/stremthru/internal/db"
	"github.com/MunifTanjim/stremthru/internal/meta"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestDB(t *testing.T) {
	t.Helper()

	sqlDB, err := sql.Open("sqlite3", ":memory:")
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)

	goose.SetLogger(goose.NopLogger())
	require.NoError(t, goose.SetDialect("sqlite"))
	require.NoError(t, goose.Up(sqlDB, "../../migrations/sqlite"))

	db.SetForTesting(sqlDB, t.Cleanup)
}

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

func TestCountDistinctItems(t *testing.T) {
	for _, tc := range []struct {
		name     string
		items    []LetterboxdItem
		expected int
	}{
		{"no items", nil, 0},
		{"distinct items", testItems("a", "b", "c"), 3},
		{"duplicate items", testItems("a", "b", "a"), 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, CountDistinctItems(tc.items))
		})
	}
}

func TestTouchList(t *testing.T) {
	setupTestDB(t)

	oldUpdatedAt := time.Now().Add(-48 * time.Hour).Truncate(time.Second)
	l := &LetterboxdList{
		Id:        "JWxI",
		UserId:    "dEDp",
		UserName:  "user",
		Name:      "List",
		Slug:      "list",
		ItemCount: 3,
		Version:   872,
		UpdatedAt: db.Timestamp{Time: oldUpdatedAt},
		Items:     testItems("a", "b", "c"),
	}
	require.NoError(t, UpsertList(l))

	before := time.Now().Truncate(time.Second)
	require.NoError(t, TouchList(l))
	assert.False(t, l.UpdatedAt.Before(before))

	stored, err := GetListById(l.Id)
	require.NoError(t, err)
	require.NotNil(t, stored)

	assert.False(t, stored.UpdatedAt.Before(before))
	assert.False(t, stored.IsStale())
}

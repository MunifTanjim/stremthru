package torznab_indexer

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"strconv"
	"testing"

	"github.com/MunifTanjim/stremthru/internal/db"
	torznab_client "github.com/MunifTanjim/stremthru/internal/torznab/client"
	_ "github.com/mattn/go-sqlite3"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeIndexer serves total items in pages of the requested limit.
type fakeIndexer struct {
	total        int
	ignoreOffset bool
	failOnPage   int
	queries      []url.Values
}

func (f *fakeIndexer) GetId() string   { return "fake" }
func (f *fakeIndexer) GetName() string { return "fake" }
func (f *fakeIndexer) NewSearchQuery(fn func(caps torznab_client.Caps) torznab_client.Function) (*torznab_client.Query, error) {
	return nil, nil
}
func (f *fakeIndexer) Search(ctx context.Context, query url.Values) ([]torznab_client.Torz, error) {
	clone := url.Values{}
	for k, v := range query {
		clone[k] = append([]string(nil), v...)
	}
	f.queries = append(f.queries, clone)
	if f.failOnPage == len(f.queries) {
		return nil, errors.New("boom")
	}
	limit, _ := strconv.Atoi(query.Get("limit"))
	if limit == 0 {
		limit = 5
	}
	offset, _ := strconv.Atoi(query.Get("offset"))
	if f.ignoreOffset {
		offset = 0
	}
	items := []torznab_client.Torz{}
	for i := offset; i < f.total && i < offset+limit; i++ {
		items = append(items, torznab_client.Torz{Hash: strconv.Itoa(i)})
	}
	return items, nil
}

func search(t *testing.T, s Settings, f *fakeIndexer, allow func() bool) []torznab_client.Torz {
	t.Helper()
	items, err := s.Search(context.Background(), f, url.Values{"t": {"search"}}, allow)
	require.NoError(t, err)
	return items
}

func TestSearchWithoutPaginationFetchesOnePage(t *testing.T) {
	f := &fakeIndexer{total: 50}
	assert.Len(t, search(t, Settings{Limit: 10}, f, nil), 10)
	assert.Len(t, f.queries, 1)
	assert.Equal(t, "10", f.queries[0].Get("limit"))
}

func TestSearchPaginatesUpToMaxPages(t *testing.T) {
	f := &fakeIndexer{total: 50}
	items := search(t, Settings{Limit: 10, Pagination: true, MaxPages: 3}, f, nil)
	assert.Len(t, items, 30)
	assert.Equal(t, []string{"", "10", "20"}, []string{f.queries[0].Get("offset"), f.queries[1].Get("offset"), f.queries[2].Get("offset")})
}

func TestSearchContinuesPastShortPageUntilEmpty(t *testing.T) {
	f := &fakeIndexer{total: 15}
	assert.Len(t, search(t, Settings{Limit: 10, Pagination: true, MaxPages: 5}, f, nil), 15)
	assert.Equal(t, []string{"", "10", "20"}, []string{f.queries[0].Get("offset"), f.queries[1].Get("offset"), f.queries[2].Get("offset")})
}

func TestSearchAutoPagesIgnoresMaxPages(t *testing.T) {
	f := &fakeIndexer{total: 95}
	assert.Len(t, search(t, Settings{Limit: 10, Pagination: true, MaxPages: 2, AutoPages: true}, f, nil), 95)
	assert.Len(t, f.queries, 11)
}

func TestSearchAutoPagesStopsAtCeiling(t *testing.T) {
	f := &fakeIndexer{total: 1 << 20}
	assert.Len(t, search(t, Settings{Limit: 1, Pagination: true, AutoPages: true}, f, nil), AutoPagesCeiling)
}

func TestSearchUsesFirstPageSizeWhenLimitUnset(t *testing.T) {
	f := &fakeIndexer{total: 12}
	assert.Len(t, search(t, Settings{Pagination: true}, f, nil), 12)
	assert.Equal(t, "5", f.queries[1].Get("offset"))
	assert.Equal(t, "10", f.queries[2].Get("offset"))
}

func TestSearchStopsWhenIndexerIgnoresOffset(t *testing.T) {
	f := &fakeIndexer{total: 50, ignoreOffset: true}
	assert.Len(t, search(t, Settings{Limit: 10, Pagination: true, MaxPages: 5}, f, nil), 10)
	assert.Len(t, f.queries, 2)
}

func TestSearchStopsWhenRateLimited(t *testing.T) {
	f := &fakeIndexer{total: 50}
	assert.Len(t, search(t, Settings{Limit: 10, Pagination: true, MaxPages: 5}, f, func() bool { return false }), 10)
	assert.Len(t, f.queries, 1)
}

func TestSearchKeepsEarlierPagesOnLaterError(t *testing.T) {
	f := &fakeIndexer{total: 50, failOnPage: 2}
	assert.Len(t, search(t, Settings{Limit: 10, Pagination: true, MaxPages: 3}, f, nil), 10)

	f = &fakeIndexer{total: 50, failOnPage: 1}
	_, err := Settings{Limit: 10, Pagination: true}.Search(context.Background(), f, url.Values{}, nil)
	assert.Error(t, err)
}

func TestSettingsValidate(t *testing.T) {
	assert.NoError(t, Settings{}.Validate())
	assert.NoError(t, Settings{Limit: 500, Pagination: true, MaxPages: 10}.Validate())
	assert.Error(t, Settings{Limit: -1}.Validate())
	assert.Error(t, Settings{Limit: MaxSettingsLimit + 1}.Validate())
	assert.Error(t, Settings{MaxPages: MaxSettingsPages + 1}.Validate())
}

func TestSettingsPersist(t *testing.T) {
	sqlDB, err := sql.Open("sqlite3", ":memory:")
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	goose.SetLogger(goose.NopLogger())
	require.NoError(t, goose.SetDialect("sqlite"))
	require.NoError(t, goose.Up(sqlDB, "../../../migrations/sqlite"))
	db.SetForTesting(sqlDB, t.Cleanup)

	idxr := &TorznabIndexer{Type: IndexerTypeGeneric, Name: "x", URL: "http://example.test/api"}
	require.NoError(t, idxr.Insert())
	got, err := GetById(idxr.Id)
	require.NoError(t, err)
	assert.Equal(t, Settings{}, got.Settings.Data)

	got.Settings.Data = Settings{Limit: 200, Pagination: true, MaxPages: 4}
	require.NoError(t, got.Update())
	got, err = GetById(idxr.Id)
	require.NoError(t, err)
	assert.Equal(t, Settings{Limit: 200, Pagination: true, MaxPages: 4}, got.Settings.Data)
}

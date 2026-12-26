package endpoint

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/MunifTanjim/stremthru/internal/db"
	"github.com/MunifTanjim/stremthru/internal/logger"
	"github.com/MunifTanjim/stremthru/internal/server"
	storecontext "github.com/MunifTanjim/stremthru/internal/store/context"
	"github.com/MunifTanjim/stremthru/store"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// upperHashStore answers with uppercase hashes, as a store API may.
type upperHashStore struct {
	store.Store
	hash string
}

func (s upperHashStore) GetName() store.StoreName {
	// not a store whose listed magnets are recorded into torrent_info
	return store.StoreNameEasyDebrid
}

func (s upperHashStore) CheckMagnet(params *store.CheckMagnetParams) (*store.CheckMagnetData, error) {
	return &store.CheckMagnetData{Items: []store.CheckMagnetDataItem{{Hash: s.hash, Status: store.MagnetStatusCached}}}, nil
}

func (s upperHashStore) ListMagnets(params *store.ListMagnetsParams) (*store.ListMagnetsData, error) {
	return &store.ListMagnetsData{Items: []store.ListMagnetsDataItem{{Id: "1", Hash: s.hash}}, TotalItems: 1}, nil
}

// setupStoreHashTest returns a store context whose store answers with the
// uppercase form of hash, and records hash in torrent_info.
func setupStoreHashTest(t *testing.T) (*storecontext.Context, string) {
	t.Helper()

	sqlDB, err := sql.Open("sqlite3", ":memory:")
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	goose.SetLogger(goose.NopLogger())
	require.NoError(t, goose.SetDialect("sqlite"))
	require.NoError(t, goose.Up(sqlDB, "../../migrations/sqlite"))
	db.SetForTesting(sqlDB, t.Cleanup)

	hash := strings.Repeat("ab", 20)
	_, err = db.Exec("INSERT INTO torrent_info (hash, t_title, src) VALUES (?, ?, ?)", hash, "Some.Movie.2024.1080p", "tio")
	require.NoError(t, err)

	return &storecontext.Context{Store: upperHashStore{hash: strings.ToUpper(hash)}}, hash
}

func newStoreHashRequest(target string) *http.Request {
	r := httptest.NewRequest(http.MethodGet, target, nil)
	return server.SetReqCtx(r, &server.ReqCtx{Log: logger.Scoped("test")})
}

func TestCheckMagnetLowercasesHashes(t *testing.T) {
	ctx, hash := setupStoreHashTest(t)

	data, err := checkMagnet(newStoreHashRequest("/v0/store/magnets/check"), ctx, []string{hash}, "", false)
	require.NoError(t, err)
	require.Len(t, data.Items, 1)
	assert.Equal(t, hash, data.Items[0].Hash)
	// the torrent name is looked up by the lowercase hash
	assert.Equal(t, "Some.Movie.2024.1080p", data.Items[0].Name)
}

func TestListMagnetsLowercasesHashes(t *testing.T) {
	ctx, hash := setupStoreHashTest(t)

	data, err := listMagnets(ctx, newStoreHashRequest("/v0/store/magnets"))
	require.NoError(t, err)
	require.Len(t, data.Items, 1)
	assert.Equal(t, hash, data.Items[0].Hash)
}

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

const (
	testHash  = "abababababababababababababababababababab"
	testTitle = "Some.Movie.2024.1080p"
)

// upperHashStore answers with uppercase hashes, as a store API may. It is
// EasyDebrid, whose listed magnets are not recorded into torrent_info.
type upperHashStore struct {
	store.Store
}

func (s upperHashStore) GetName() store.StoreName {
	return store.StoreNameEasyDebrid
}

func (s upperHashStore) CheckMagnet(params *store.CheckMagnetParams) (*store.CheckMagnetData, error) {
	return &store.CheckMagnetData{Items: []store.CheckMagnetDataItem{{Hash: strings.ToUpper(testHash), Status: store.MagnetStatusCached}}}, nil
}

func (s upperHashStore) ListMagnets(params *store.ListMagnetsParams) (*store.ListMagnetsData, error) {
	return &store.ListMagnetsData{Items: []store.ListMagnetsDataItem{{Id: "1", Hash: strings.ToUpper(testHash)}}, TotalItems: 1}, nil
}

func setupStoreHashTest(t *testing.T) *storecontext.Context {
	t.Helper()

	sqlDB, err := sql.Open("sqlite3", ":memory:")
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	goose.SetLogger(goose.NopLogger())
	require.NoError(t, goose.SetDialect("sqlite"))
	require.NoError(t, goose.Up(sqlDB, "../../migrations/sqlite"))
	db.SetForTesting(sqlDB, t.Cleanup)

	_, err = db.Exec("INSERT INTO torrent_info (hash, t_title, src) VALUES (?, ?, ?)", testHash, testTitle, "tio")
	require.NoError(t, err)

	return &storecontext.Context{Store: upperHashStore{}}
}

func newStoreHashRequest() *http.Request {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	return server.SetReqCtx(r, &server.ReqCtx{Log: logger.Scoped("test")})
}

func TestCheckMagnetLowercasesHashes(t *testing.T) {
	ctx := setupStoreHashTest(t)

	for _, input := range []string{
		testHash,
		strings.ToUpper(testHash),
		"magnet:?xt=urn:btih:" + strings.ToUpper(testHash) + "&dn=x",
	} {
		data, err := checkMagnet(newStoreHashRequest(), ctx, []string{input}, "", false)
		require.NoError(t, err)
		require.Len(t, data.Items, 1)
		assert.Equal(t, testHash, data.Items[0].Hash, input)
		assert.Equal(t, testTitle, data.Items[0].Name, input)
	}
}

func TestListMagnetsLowercasesHashes(t *testing.T) {
	ctx := setupStoreHashTest(t)

	data, err := listMagnets(ctx, newStoreHashRequest())
	require.NoError(t, err)
	require.Len(t, data.Items, 1)
	assert.Equal(t, testHash, data.Items[0].Hash)
}

package db

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSQLiteDSNBusyTimeout(t *testing.T) {
	for _, tc := range []struct {
		name        string
		uri         string
		busyTimeout string
	}{
		{"default", "sqlite://./data/stremthru.db", "5000"},
		{"set in the URI", "sqlite://./data/stremthru.db?_busy_timeout=20000", "20000"},
		{"below minimum", "sqlite://./data/stremthru.db?_busy_timeout=1000", "5000"},
		{"invalid", "sqlite://./data/stremthru.db?_busy_timeout=abc", "5000"},
		{"empty", "sqlite://./data/stremthru.db?_busy_timeout=", "5000"},
		{"_timeout alias", "sqlite://./data/stremthru.db?_timeout=20000", "20000"},
		{"_timeout alias below minimum", "sqlite://./data/stremthru.db?_timeout=1000", "5000"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			u, err := url.Parse(tc.uri)
			require.NoError(t, err)

			dsn, err := url.Parse(ConnectionURI{URL: u}.DSN())
			require.NoError(t, err)

			assert.Equal(t, tc.busyTimeout, dsn.Query().Get("_busy_timeout"))
			assert.False(t, dsn.Query().Has("_timeout"))
		})
	}
}

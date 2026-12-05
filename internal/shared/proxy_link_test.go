package shared

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/MunifTanjim/stremthru/core"
	"github.com/MunifTanjim/stremthru/internal/config"
	"github.com/MunifTanjim/stremthru/internal/server"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testAuthUser returns a configured user and password. Without STREMTHRU_AUTH
// the config generates a random admin user, which is only reachable through
// unexported fields.
func testAuthUser(t *testing.T) (user, password string) {
	t.Helper()
	v := reflect.ValueOf(config.Auth)
	for _, field := range []string{"user_pass", "admin_pass"} {
		iter := v.FieldByName(field).MapRange()
		for iter.Next() {
			user := iter.Key().String()
			if password := config.Auth.GetPassword(user); password != "" {
				return user, password
			}
		}
	}
	t.Fatal("no configured user")
	return "", ""
}

func TestUnwrapProxyLinkTokenCachedEntryRespectsExpiry(t *testing.T) {
	user, password := testAuthUser(t)

	r := httptest.NewRequest(http.MethodGet, "http://stremthru.example.com/", nil)
	const link = "https://download.example.com/d/abcdef/file.mkv"
	proxyLink, err := CreateProxyLink(r, link, nil, config.TUNNEL_TYPE_NONE, 2*time.Second, user, password, true, "")
	require.NoError(t, err)
	token, _, _ := strings.Cut(strings.TrimPrefix(proxyLink, "http://stremthru.example.com/v0/proxy/"), "/")

	claims := &core.JWTClaims[proxyLinkTokenData]{}
	_, _, err = jwt.NewParser().ParseUnverified(token, claims)
	require.NoError(t, err)
	require.NotNil(t, claims.ExpiresAt)

	_, gotLink, _, _, err := UnwrapProxyLinkToken(token)
	require.NoError(t, err)
	require.Equal(t, link, gotLink)

	time.Sleep(time.Until(claims.ExpiresAt.Time) + 50*time.Millisecond)

	_, gotLink, _, _, err = UnwrapProxyLinkToken(token)
	assert.Error(t, err, "expired token must not be served from cache")
	assert.Empty(t, gotLink)
}

func TestProxyResponseUnknownTunnelType(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "http://stremthru.example.com/v0/proxy/token", nil)
	r = server.SetReqCtx(r, &server.ReqCtx{})
	w := httptest.NewRecorder()

	ProxyResponse(w, r, "http://127.0.0.1:1/file.mkv", config.TunnelType("x"))

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

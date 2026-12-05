package shared

import (
	"net/http"
	"net/url"
	"path"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/MunifTanjim/stremthru/internal/config"
)

// benchAuthUser returns a configured user and password. Without STREMTHRU_AUTH
// the config generates a random admin user, which is only reachable through
// unexported fields.
func benchAuthUser(b *testing.B) (user, password string) {
	v := reflect.ValueOf(config.Auth)
	for _, field := range []string{"user_pass", "admin_pass"} {
		m := v.FieldByName(field)
		iter := m.MapRange()
		for iter.Next() {
			user := iter.Key().String()
			if password := config.Auth.GetPassword(user); password != "" {
				return user, password
			}
		}
	}
	b.Fatal("no configured user")
	return "", ""
}

const benchProxyLink = "https://download.example-debrid.com/d/ABCDEFGHIJKLMNOP/Some.Movie.Title.2024.2160p.WEB-DL.DDP5.1.Atmos.DV.HDR.H.265-GROUP.mkv"

func benchProxyRequest(b *testing.B) *http.Request {
	r, err := http.NewRequest(http.MethodGet, "http://stremthru.example.com/stremio/wrap/abc/stream/movie/tt0111161.json", nil)
	if err != nil {
		b.Fatal(err)
	}
	r.Header.Set("X-Forwarded-Proto", "https")
	return r
}

func BenchmarkCreateProxyLink(b *testing.B) {
	user, password := benchAuthUser(b)
	r := benchProxyRequest(b)

	b.Run("encrypted", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if _, err := CreateProxyLink(r, benchProxyLink, nil, config.TUNNEL_TYPE_AUTO, 12*time.Hour, user, password, true, ""); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("encrypted_with_headers", func(b *testing.B) {
		headers := map[string]string{"Referer": "https://example-debrid.com/"}
		b.ReportAllocs()
		for b.Loop() {
			if _, err := CreateProxyLink(r, benchProxyLink, headers, config.TUNNEL_TYPE_AUTO, 12*time.Hour, user, password, true, "Movie.mkv"); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func BenchmarkUnwrapProxyLinkTokenMiss(b *testing.B) {
	user, password := benchAuthUser(b)
	r := benchProxyRequest(b)

	pLink, err := CreateProxyLink(r, benchProxyLink, nil, config.TUNNEL_TYPE_AUTO, 12*time.Hour, user, password, true, "")
	if err != nil {
		b.Fatal(err)
	}
	u, err := url.Parse(pLink)
	if err != nil {
		b.Fatal(err)
	}
	token := path.Base(path.Dir(u.Path))
	if !strings.HasPrefix(token, "ey") {
		b.Fatalf("unexpected token: %s", token)
	}

	b.ReportAllocs()
	for b.Loop() {
		proxyLinkTokenCache.Remove(token)
		gotUser, link, _, _, err := UnwrapProxyLinkToken(token)
		if err != nil || gotUser != user || link != benchProxyLink {
			b.Fatalf("unexpected result: %s, %s, %v", gotUser, link, err)
		}
	}
}

package shared

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/MunifTanjim/stremthru/core"
	"github.com/MunifTanjim/stremthru/internal/config"
	"github.com/MunifTanjim/stremthru/internal/util"
	"github.com/stretchr/testify/assert"
)

func TestCreateProxyLink(t *testing.T) {
	r := benchProxyRequest(t)

	link, err := CreateProxyLink(r, "https://example.com/", nil, config.TUNNEL_TYPE_AUTO, 0, "user", "pass", false, "x")
	assert.NoError(t, err)
	tokenLink, err := url.Parse(strings.TrimSuffix(link, "/x"))
	assert.NoError(t, err)

	for _, filename := range []string{
		"Movie.mkv",
		"Some Movie (2024).mkv",
		"Movie?.mkv",
		"Movie#1.mkv",
		"100%.mkv",
		"%zz.mkv",
		"..",
		"../Movie.mkv",
	} {
		t.Run(filename, func(t *testing.T) {
			link, err := CreateProxyLink(r, "https://example.com/", nil, config.TUNNEL_TYPE_AUTO, 0, "user", "pass", false, filename)
			assert.NoError(t, err)
			// the old code joined the filename after the token
			assert.Equal(t, tokenLink.JoinPath(filename).String(), link)
		})
	}
}

func TestUnwrapProxyLinkTokenInvalidStatus(t *testing.T) {
	for name, token := range map[string]string{
		"not a token":        "not-a-token",
		"base64 not decoded": "base64.!!!",
		"base64 not json":    "base64." + util.Base64Encode("x"),
	} {
		t.Run(name, func(t *testing.T) {
			_, _, _, _, err := UnwrapProxyLinkToken(token)
			var apiErr *core.APIError
			if assert.ErrorAs(t, err, &apiErr) {
				assert.Equal(t, http.StatusBadRequest, apiErr.StatusCode)
			}
		})
	}
}

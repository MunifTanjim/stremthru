package shared

import (
	"net/url"
	"strings"
	"testing"

	"github.com/MunifTanjim/stremthru/internal/config"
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

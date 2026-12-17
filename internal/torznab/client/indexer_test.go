package torznab_client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestEnsureMagnetReusesCacheAcrossChangingDownloadLinks(t *testing.T) {
	const magnet = "magnet:?xt=urn:btih:0123456789abcdef0123456789abcdef01234567&dn=x"
	var hits atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		http.Redirect(w, r, magnet, http.StatusFound)
	}))
	defer srv.Close()

	// The GUID is unique per server so -count=N does not reuse an earlier run's entry.
	// The same release, fetched twice with the per-request token Prowlarr and Jackett add.
	for _, token := range []string{"a", "b"} {
		item := &Torz{GUID: srv.URL + "/details/42", Indexer: "test", SourceLink: srv.URL + "/dl?file=x&link=" + token}
		if err := item.EnsureMagnet(context.Background()); err != nil {
			t.Fatal(err)
		}
		if item.Hash != "0123456789abcdef0123456789abcdef01234567" {
			t.Fatalf("hash = %q", item.Hash)
		}
	}
	if got := hits.Load(); got != 1 {
		t.Fatalf("downloads = %d, want 1", got)
	}
}

package config

import (
	"context"
	"crypto/tls"
	"net"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIPResolverGetMachineIPConcurrentFirstCallsDetectOnce(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		time.Sleep(50 * time.Millisecond)
		w.Write([]byte("203.0.113.7\n"))
	}))
	t.Cleanup(srv.Close)

	// route the ip checker request to the local server
	prevTransport := DefaultHTTPTransport
	transport := DefaultHTTPTransport.Clone()
	transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	transport.DialContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
		var d net.Dialer
		return d.DialContext(ctx, network, srv.Listener.Addr().String())
	}
	DefaultHTTPTransport = transport
	t.Cleanup(func() { DefaultHTTPTransport = prevTransport })

	ipr := &IPResolver{checkers: []string{"api.ipify.org"}}

	const n = 16
	ips := make([]string, n)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			<-start
			ips[i] = ipr.GetMachineIP()
		})
	}
	close(start)
	wg.Wait()

	for i := range n {
		require.Equal(t, "203.0.113.7", ips[i])
	}
	require.Equal(t, int32(1), hits.Load(), "machine ip should be detected once")
}

func TestIPResolverTunnelIPMapConcurrentRefresh(t *testing.T) {
	// the machine ip is known, so resolving entries without proxy needs no network
	ipr := &IPResolver{machineIP: "203.0.113.7"}

	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Go(func() {
		for {
			select {
			case <-stop:
				return
			default:
			}
			// expire the map, as happens after the refresh interval
			ipr.m.Lock()
			ipr.proxyIpMapStaleAt = time.Time{}
			ipr.m.Unlock()
		}
	})
	var readers sync.WaitGroup
	for range 4 {
		readers.Go(func() {
			for range 200 {
				_, err := ipr.GetTunnelIPByProxyHost()
				assert.NoError(t, err)
				_, err = ipr.GetTunnelIPByHostname()
				assert.NoError(t, err)
			}
		})
	}
	readers.Wait()
	close(stop)
	wg.Wait()
}

package core

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetClientIPFromXForwardedFor(t *testing.T) {
	for _, tc := range []struct {
		name   string
		input  string
		output string
		ok     bool
	}{
		{"empty", "", "", false},
		{"ipv4", "8.8.8.8", "8.8.8.8", true},
		{"ipv4 with port", "8.8.8.8:1234", "8.8.8.8", true},
		{"ipv6", "2001:4860::8888", "2001:4860::8888", true},
		{"ipv6 with port", "[2001:4860::8888]:1234", "2001:4860::8888", true},
		{"ipv6 bracketed", "[2001:4860::8888]", "2001:4860::8888", true},
		{"skip private", "10.0.0.1, 8.8.8.8", "8.8.8.8", true},
		{"skip private ipv6", "fd00::1, 2001:4860::8888", "2001:4860::8888", true},
		{"only private", "10.0.0.1, 127.0.0.1", "", false},
		{"invalid", "garbage", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ip, ok := getClientIPFromXForwardedFor(tc.input)
			assert.Equal(t, tc.ok, ok)
			assert.Equal(t, tc.output, ip)
		})
	}
}

func TestGetRequestIP(t *testing.T) {
	for _, tc := range []struct {
		name       string
		headers    map[string]string
		remoteAddr string
		output     string
	}{
		{"no headers, public remote addr", nil, "8.8.8.8:1234", "8.8.8.8"},
		{"no headers, private remote addr", nil, "10.0.0.1:1234", ""},
		{"no headers, invalid remote addr", nil, "garbage", ""},
		{"x-client-ip", map[string]string{"X-Client-Ip": "8.8.8.8"}, "1.1.1.1:1234", "8.8.8.8"},
		{"lowercase header name", map[string]string{"cf-connecting-ip": "8.8.8.8"}, "", "8.8.8.8"},
		{"cf-pseudo-ipv4", map[string]string{"Cf-Pseudo-IPv4": "8.8.8.8"}, "", "8.8.8.8"},
		{"header order", map[string]string{"X-Real-Ip": "9.9.9.9", "X-Client-Ip": "8.8.8.8"}, "", "8.8.8.8"},
		{"skip private header", map[string]string{"X-Client-Ip": "10.0.0.1", "X-Real-Ip": "8.8.8.8"}, "", "8.8.8.8"},
		{"skip loopback header", map[string]string{"X-Client-Ip": "127.0.0.1"}, "8.8.4.4:1234", "8.8.4.4"},
		{"skip zoned ipv6", map[string]string{"X-Client-Ip": "2001:4860::8888%eth0"}, "8.8.4.4:1234", "8.8.4.4"},
		{"skip header with port", map[string]string{"X-Real-Ip": "8.8.8.8:1234"}, "", ""},
		{"x-forwarded-for", map[string]string{"X-Forwarded-For": "10.0.0.1, 8.8.8.8:1234"}, "", "8.8.8.8"},
		{"x-forwarded-for private only", map[string]string{"X-Forwarded-For": "10.0.0.1"}, "8.8.4.4:1234", "8.8.4.4"},
		{"ipv6 remote addr", nil, "[2001:4860::8888]:1234", "2001:4860::8888"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.RemoteAddr = tc.remoteAddr
			for k, v := range tc.headers {
				r.Header.Set(k, v)
			}
			assert.Equal(t, tc.output, GetRequestIP(r))
		})
	}
}

func TestGetClientIP(t *testing.T) {
	for _, tc := range []struct {
		name   string
		query  string
		output string
	}{
		{"no query", "", "8.8.4.4"},
		{"unrelated query", "a=b", "8.8.4.4"},
		{"client_ip", "client_ip=8.8.8.8", "8.8.8.8"},
		{"client_ip after other keys", "a=b&client_ip=8.8.8.8", "8.8.8.8"},
		{"encoded key", "client%5Fip=8.8.8.8", "8.8.8.8"},
		{"encoded value", "client_ip=2001%3A4860%3A%3A8888", "2001:4860::8888"},
		{"private client_ip", "client_ip=10.0.0.1", "8.8.4.4"},
		{"invalid client_ip", "client_ip=garbage", "8.8.4.4"},
		{"empty client_ip", "client_ip=", "8.8.4.4"},
		{"similar key", "xclient_ip=8.8.8.8", "8.8.4.4"},
		{"percent without key", "a=%20", "8.8.4.4"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/?"+tc.query, nil)
			r.RemoteAddr = "8.8.4.4:1234"
			assert.Equal(t, tc.output, GetClientIP(r))
		})
	}
}

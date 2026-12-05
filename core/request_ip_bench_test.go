package core

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func BenchmarkGetRequestIP(b *testing.B) {
	for _, bc := range []struct {
		name    string
		target  string
		headers map[string]string
	}{
		{"no_headers", "/v0/store/magnets", nil},
		{"x_forwarded_for", "/v0/store/magnets", map[string]string{
			"X-Forwarded-For": "10.0.0.2, 172.16.4.1, 203.0.113.7:4711, 198.51.100.3",
		}},
		{"cf_connecting_ip", "/v0/store/magnets", map[string]string{
			"Cf-Connecting-Ip": "2001:db8:85a3::8a2e:370:7334",
			"Cf-Ray":           "8a1b2c3d4e5f6a7b-AMS",
		}},
		{"cf_pseudo_ipv4", "/v0/store/magnets", map[string]string{
			"Cf-Pseudo-Ipv4": "203.0.113.9",
		}},
	} {
		r := httptest.NewRequest(http.MethodGet, bc.target, nil)
		r.RemoteAddr = "192.168.1.10:51234"
		for k, v := range bc.headers {
			r.Header.Set(k, v)
		}
		b.Run(bc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				_ = GetRequestIP(r)
			}
		})
	}
}

func BenchmarkGetClientIP(b *testing.B) {
	for _, bc := range []struct {
		name   string
		target string
	}{
		{"no_query", "/v0/store/link/generate"},
		{"other_query", "/v0/store/magnets/check?magnet=abcdef0123456789abcdef0123456789abcdef01&sid=tt0111161&local_only=1"},
		{"client_ip_query", "/v0/store/link/generate?client_ip=203.0.113.7&link=https%3A%2F%2Fexample.com%2Ffile"},
	} {
		r := httptest.NewRequest(http.MethodGet, bc.target, nil)
		r.RemoteAddr = "203.0.113.50:51234"
		r.Header.Set("X-Forwarded-For", "10.0.0.2, 198.51.100.3")
		b.Run(bc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				_ = GetClientIP(r)
			}
		})
	}
}

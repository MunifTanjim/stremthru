package core

import (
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

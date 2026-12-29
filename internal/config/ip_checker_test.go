package config

import (
	"context"
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
)

type ipCheckerTransport func(*http.Request) (*http.Response, error)

func (f ipCheckerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestIPResolverResponse(t *testing.T) {
	const ip = "192.0.2.1"
	atLimit := ip + strings.Repeat(" ", ipCheckerMaxBody-len(ip))
	for _, tc := range []struct {
		name   string
		status int
		body   string
		want   string // empty means the response must fail
	}{
		{"IPv4", 200, "\t" + ip + "\r\n", ip},
		{"IPv6", 200, " 2001:db8::1\n", "2001:db8::1"},
		{"IPv4-mapped IPv6", 200, "::ffff:" + ip, ip},
		{"uncompressed IPv6", 200, "2001:DB8:0:0:0:0:0:1", "2001:db8::1"},
		{"at limit", 200, atLimit, ip},
		{"over limit", 200, atLimit + "\n", ""},
		{"large body", 200, atLimit + strings.Repeat(" ", 4096), ""},
		{"empty", 200, "", ""},
		{"whitespace", 200, " \r\n", ""},
		{"malformed", 200, "192.0.2.999", ""},
		{"HTML", 200, "<html>unavailable</html>", ""},
		{"multiple", 200, ip + "\n2001:db8::1", ""},
		{"zone", 200, "fe80::1%eth0", ""},
		{"empty 503", 503, "", ""},
		{"text 503", 503, "unavailable", ""},
		{"IP on 503", 503, ip, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := strings.NewReader(tc.body)
			client := &http.Client{Transport: ipCheckerTransport(func(*http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: tc.status, Body: io.NopCloser(body)}, nil
			})}
			resolver := IPResolver{checkers: []string{"aws"}}
			got, err := resolver.GetIP(client)
			if got != tc.want || (err != nil) != (tc.want == "") {
				t.Errorf("GetIP returned %q, %v; want %q", got, err, tc.want)
			}
			if n := len(tc.body) - body.Len(); n > ipCheckerMaxBody+1 {
				t.Errorf("read %d bytes; expected at most %d plus one overflow byte", n, ipCheckerMaxBody)
			}
		})
	}
}

func textResponse(status int, body string) (*http.Response, error) {
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
}

// failingCheckers fails aws with a 503 and akamai with a malformed body.
// Every other checker returns 192.0.2.2. It records each requested host.
func failingCheckers(hosts *[]string) *http.Client {
	return &http.Client{Transport: ipCheckerTransport(func(req *http.Request) (*http.Response, error) {
		*hosts = append(*hosts, req.URL.Host)
		switch req.URL.Host {
		case "checkip.amazonaws.com":
			return textResponse(503, "unavailable")
		case "whatismyip.akamai.com":
			return textResponse(200, "bad IP")
		default:
			return textResponse(200, "192.0.2.2")
		}
	})}
}

func TestIPResolverFallback(t *testing.T) {
	resolver := IPResolver{checkers: []string{"aws", "akamai", "api.ipify.org", "ifconfig.co"}}
	var hosts []string
	got, err := resolver.GetIP(failingCheckers(&hosts))
	want := []string{"checkip.amazonaws.com", "whatismyip.akamai.com", "api.ipify.org"}
	if err != nil || got != "192.0.2.2" || !slices.Equal(hosts, want) {
		t.Fatalf("GetIP returned %q, %v; attempted %v", got, err, hosts)
	}
}

func TestIPResolverExhaustionTransport(t *testing.T) {
	resolver := IPResolver{checkers: []string{"aws", "akamai"}}
	client := &http.Client{Transport: ipCheckerTransport(func(req *http.Request) (*http.Response, error) {
		if req.URL.Host == "checkip.amazonaws.com" {
			return nil, io.ErrUnexpectedEOF
		}
		return nil, context.DeadlineExceeded
	})}
	got, err := resolver.GetIP(client)
	if got != "" || !errors.Is(err, io.ErrUnexpectedEOF) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected both transport failures, got %q, %v", got, err)
	}
}

func TestIPResolverExhaustionValidation(t *testing.T) {
	resolver := IPResolver{checkers: []string{"aws", "akamai"}}
	var hosts []string
	got, err := resolver.GetIP(failingCheckers(&hosts))
	if got != "" || err == nil {
		t.Fatalf("expected both validation failures, got %q, %v", got, err)
	}
	for _, msg := range []string{"HTTP 503 from ip checker: aws", "invalid address from ip checker: akamai"} {
		if !strings.Contains(err.Error(), msg) {
			t.Errorf("error %q does not contain %q", err, msg)
		}
	}
}

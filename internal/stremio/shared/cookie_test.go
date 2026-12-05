package stremio_shared

import (
	"net/url"
	"testing"
)

func TestAdminCookieValueIsAuthedRejectsForgedCookie(t *testing.T) {
	for name, values := range map[string]url.Values{
		"empty cookie":           {},
		"unknown user, no pass":  {"user": {"unknown-user"}},
		"unknown user, any pass": {"user": {"unknown-user"}, "pass": {"x"}},
	} {
		t.Run(name, func(t *testing.T) {
			cv := &AdminCookieValue{Values: values}
			if cv.IsAuthed() {
				t.Fatal("expected forged cookie to be rejected")
			}
		})
	}
}

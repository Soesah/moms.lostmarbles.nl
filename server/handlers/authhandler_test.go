package handlers

import (
	"net/http"
	"testing"
	"time"

	"github.com/Soesah/moms.lostmarbles.nl/server/config"
)

func TestSessionCookieFlags(t *testing.T) {
	for _, tc := range []struct {
		env    string
		secure bool
	}{{"", false}, {"master", true}} {
		t.Run(tc.env, func(t *testing.T) {
			t.Setenv("ENVIRONMENT", tc.env)
			config.Init()
			cookie := sessionCookie("session", time.Now().Add(time.Hour))
			if cookie.Secure != tc.secure || !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode {
				t.Fatalf("cookie flags: %+v", cookie)
			}
		})
	}
}

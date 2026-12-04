// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/app/graphical_test.go

package app

import (
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/config"
)

func TestGraphicalAdministrationBoundaries(t *testing.T) {
	r, err := catalog.Load("")
	if err != nil {
		t.Fatal(err)
	}
	a, err := newGraphicalAdmin(config.Config{DataDir: t.TempDir()}, r, "127.0.0.1:8091")
	if err != nil {
		t.Fatal(err)
	}
	request := func(method, path, host, origin, body, session string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, "http://"+host+path, strings.NewReader(body))
		req.RemoteAddr = "127.0.0.1:50000"
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Origin", origin)
		if session != "" {
			req.Header.Set("Cookie", "shiapedia-admin="+session)
		}
		w := httptest.NewRecorder()
		a.ServeHTTP(w, req)
		return w
	}
	if w := request("GET", "/", "127.0.0.1:8091", "", "", ""); w.Code != 200 || !strings.Contains(w.Body.String(), "Session secret") || strings.Contains(w.Body.String(), a.secret) {
		t.Fatal("unauthenticated view leaked a secret", w.Code)
	}
	if w := request("GET", "/", a.host, "", "", ""); w.Header().Get("Referrer-Policy") != "same-origin" {
		t.Fatal("native Firefox form Origin context must be preserved without cross-origin referrer disclosure")
	}
	for _, tc := range []struct{ host, origin, body string }{
		{"evil.example", "http://evil.example", "secret=" + a.secret},
		{a.host, "http://evil.example", "secret=" + a.secret},
		{a.host, "", "secret=" + a.secret},
		{a.host, "http://" + a.host, "secret=incorrect"},
		{a.host, "http://" + a.host, "secret=" + a.secret + "&secret=" + a.secret},
	} {
		if w := request("POST", "/login", tc.host, tc.origin, tc.body, ""); w.Code < 400 {
			t.Fatal("unsafe login accepted", tc, w.Code)
		}
	}
	w := request("POST", "/login", a.host, "http://"+a.host, url.Values{"secret": {a.secret}}.Encode(), "")
	if w.Code != 303 || !strings.Contains(w.Header().Get("Set-Cookie"), "HttpOnly") || !strings.Contains(w.Header().Get("Set-Cookie"), "SameSite=Strict") {
		t.Fatal("session cookie", w.Code, w.Header())
	}
	if w := request("POST", "/action", a.host, "http://"+a.host, "action=publish", a.session); w.Code != 403 {
		t.Fatal("CSRF bypass", w.Code)
	}
	if w := request("GET", "/action", a.host, "", "", a.session); w.Code != 405 {
		t.Fatal("GET mutation", w.Code)
	}
	if w := request("GET", "/private-artifact", a.host, "", "", a.session); w.Code != 404 {
		t.Fatal("unexpected route", w.Code)
	}
}

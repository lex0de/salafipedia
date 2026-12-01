// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/web/web_test.go

package web

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/config"
	"github.com/lex0de/salafipedia/internal/store"
)

func testSite(t *testing.T, seed bool) (http.Handler, *store.Store, config.Config, *catalog.Registry) {
	t.Helper()
	ctx := context.Background()
	dir := filepath.Join(t.TempDir(), "library")
	r, err := catalog.Load("")
	if err != nil {
		t.Fatal(err)
	}
	w, err := store.Open(ctx, dir, true, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Migrate(ctx, r, "test"); err != nil {
		t.Fatal(err)
	}
	if seed {
		if err := w.SeedDevelopment(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	s, err := store.Open(ctx, dir, false, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	})
	cfg, err := config.Load(map[string]string{"data-dir": dir, "base-url": "https://library.example"}, func(string) (string, bool) { return "", false })
	if err != nil {
		t.Fatal(err)
	}
	h, err := New(ctx, cfg, s, r, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	return h, s, cfg, r
}

func TestRoutesAndSecurity(t *testing.T) {
	h, _, _, _ := testSite(t, true)
	for _, tc := range []struct {
		method, path string
		status       int
		contains     string
	}{
		{"GET", "/", 200, "Synthetic development library"}, {"GET", "/library", 200, "Synthetic Arabic reading sample"}, {"GET", "/sources", 200, "IslamQA.info"}, {"GET", "/sources/islamqa-info-links", 200, "External links only"}, {"GET", "/sources/missing", 404, "unavailable"}, {"GET", "/healthz", 200, "ok"}, {"GET", "/readyz", 200, "ready"},
		{"GET", "/documents/synthetic-arabic", 200, "نَصٌّ"}, {"GET", "/documents/synthetic-arabic/versions/synthetic-arabic-v1", 200, "https://library.example/documents/"}, {"GET", "/documents/synthetic-denied", 404, "unavailable"}, {"GET", "/documents/synthetic-denied/versions/synthetic-denied-v1", 404, "unavailable"}, {"GET", "/documents/synthetic-unknown", 404, "unavailable"}, {"GET", "/citations/cite-synthetic-denied", 404, "unavailable"}, {"GET", "/citations/cite-synthetic-arabic", 303, ""},
		{"GET", "/documents/synthetic-mixed", 200, "&lt;script&gt;"}, {"GET", "/search?q=" + url.QueryEscape("مكتبة"), 200, "Synthetic Arabic"}, {"GET", "/search?q=privatebluebook", 200, "No matching admitted text"}, {"GET", "/search?q=quiet&mode=fuzzy", 400, "Choose"}, {"GET", "/search?q=***", 400, "word"}, {"GET", "/search?q=x%00", 400, "control"}, {"GET", "/search?q=a&q=b", 400, "repeated"}, {"GET", "/search?q=%zz", 400, "Invalid"}, {"GET", "/library?cursor=invalid", 400, "cursor"}, {"POST", "/migrate", 405, "no web administration"}, {"GET", "/quran", 200, "No Quran edition"}, {"GET", "/hadith", 200, "Sahih al-Bukhari"}, {"GET", "/missing", 404, "unavailable"}, {"GET", "/static/style.css", 200, "--paper"}, {"GET", "/static/citation.js", 200, "clipboard"}, {"GET", "/static/missing", 404, "asset"},
	} {
		t.Run(tc.method+tc.path, func(t *testing.T) {
			request := httptest.NewRequest(tc.method, tc.path, nil)
			request.Host = "attacker.invalid"
			response := httptest.NewRecorder()
			h.ServeHTTP(response, request)
			if response.Code != tc.status {
				t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
			}
			body := response.Body.String()
			if !strings.Contains(body, tc.contains) {
				t.Fatalf("missing %q", tc.contains)
			}
			for _, secret := range []string{"SYNTHETIC_DENIED_BODY_SENTINEL", "SYNTHETIC_UNKNOWN_BODY_SENTINEL", "permission_record", "evidence_urls", "attacker.invalid"} {
				if strings.Contains(body, secret) {
					t.Fatal("leaked", secret)
				}
			}
			if strings.Contains(body, "<script>alert") {
				t.Fatal("HTML injection")
			}
			for _, header := range []string{"Content-Security-Policy", "X-Content-Type-Options", "Referrer-Policy", "Permissions-Policy"} {
				if response.Header().Get(header) == "" {
					t.Fatal("missing header", header)
				}
			}
		})
	}
	for _, input := range []string{`<img src=x onerror=alert(1)>`, `" OR * NOT near()`, `body:secret OR 1=1`} {
		response := httptest.NewRecorder()
		h.ServeHTTP(response, httptest.NewRequest("GET", "/search?q="+url.QueryEscape(input), nil))
		if response.Code != 200 {
			t.Fatal("hostile literal failed", response.Code)
		}
		if strings.Contains(response.Body.String(), `<img src=x`) {
			t.Fatal("query XSS")
		}
	}
	response := httptest.NewRecorder()
	h.ServeHTTP(response, httptest.NewRequest("HEAD", "/", nil))
	if response.Body.Len() != 0 {
		t.Fatal("HEAD body")
	}
	response = httptest.NewRecorder()
	h.ServeHTTP(response, httptest.NewRequest("GET", "/", strings.NewReader("body")))
	if response.Code != 413 {
		t.Fatal("request body allowed")
	}
}

func TestEmptyOfflineAndReadiness(t *testing.T) {
	h, s, _, _ := testSite(t, false)
	previous := http.DefaultTransport
	http.DefaultTransport = blockedTransport{}
	t.Cleanup(func() { http.DefaultTransport = previous })
	for _, path := range []string{"/", "/library", "/sources", "/search?q=quiet"} {
		response := httptest.NewRecorder()
		h.ServeHTTP(response, httptest.NewRequest("GET", path, nil))
		if response.Code != 200 {
			t.Fatal(path, response.Code)
		}
		if strings.Contains(response.Body.String(), "Synthetic development library") {
			t.Fatal("automatic synthetic seeding")
		}
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		path   string
		status int
	}{{"/healthz", 200}, {"/readyz", 503}} {
		response := httptest.NewRecorder()
		h.ServeHTTP(response, httptest.NewRequest("GET", tc.path, nil))
		if response.Code != tc.status {
			t.Fatal(tc.path, response.Code)
		}
	}
}

type blockedTransport struct{}

func TestUnsafePublicMetadata(t *testing.T) {
	h, _, _, r := testSite(t, false)
	r.Sources[0].URL = "javascript:alert(1)"
	r.Sources[0].Title = `<img src=x onerror=alert(1)>`
	response := httptest.NewRecorder()
	h.ServeHTTP(response, httptest.NewRequest("GET", "/sources/"+r.Sources[0].ID, nil))
	if response.Code != 200 {
		t.Fatal(response.Code)
	}
	body := response.Body.String()
	if strings.Contains(body, `href="javascript:`) || strings.Contains(body, `<img src=x`) {
		t.Fatal("unsafe metadata rendered")
	}
	if !strings.Contains(body, "&lt;img") {
		t.Fatal("title escaping not exercised")
	}
}

func TestFixtureEditionCatalogue(t *testing.T) {
	h, _, _, _ := testSite(t, true)
	response := httptest.NewRecorder()
	h.ServeHTTP(response, httptest.NewRequest("GET", "/sources/synthetic-open", nil))
	if response.Code != 200 {
		t.Fatal(response.Code)
	}
	for _, id := range []string{"synthetic-ar-edition", "synthetic-en-edition", "synthetic-latin-edition"} {
		if !strings.Contains(response.Body.String(), id) {
			t.Fatalf("missing actual fixture edition %s", id)
		}
	}
}

func (blockedTransport) RoundTrip(*http.Request) (*http.Response, error) {
	panic("outbound network call in offline reader")
}

func TestGracefulShutdown(t *testing.T) {
	_, s, cfg, r := testSite(t, true)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	cfg.Listen = listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- Serve(ctx, cfg, s, r, slog.New(slog.NewTextHandler(io.Discard, nil))) }()
	client := http.Client{Timeout: 100 * time.Millisecond}
	address := "http://" + cfg.Listen + "/readyz"
	deadline := time.After(3 * time.Second)
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		response, err := client.Get(address)
		if err == nil {
			response.Body.Close()
			if response.StatusCode == 200 {
				break
			}
		}
		select {
		case <-deadline:
			t.Fatal("server did not become ready")
		case <-ticker.C:
		}
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("shutdown did not finish")
	}
	if response, err := client.Get(address); err == nil {
		response.Body.Close()
		t.Fatal("listener remained open")
	}
}

package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func newDist(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"index.html":    "<html>INDEX</html>",
		"assets/app.js": "console.log(1)",
		"favicon.svg":   "<svg/>",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestSPAHandler(t *testing.T) {
	h := spaHandler(newDist(t))

	cases := []struct {
		name      string
		path      string
		wantCode  int
		wantBody  string
		wantCache string
	}{
		{"корень", "/", 200, "INDEX", "no-cache"},
		{"клиентский маршрут поста", "/post/welcome", 200, "INDEX", "no-cache"},
		{"клиентский маршрут about", "/about", 200, "INDEX", "no-cache"},
		{"статика из assets", "/assets/app.js", 200, "console.log(1)", "public, max-age=31536000, immutable"},
		{"обычный файл", "/favicon.svg", 200, "<svg/>", "no-cache"},
		{"каталог assets без индекса", "/assets/", 200, "INDEX", "no-cache"},
		// http.ServeFile отвергает пути с ".." — наружу из dist не выйти
		{"выход за корень", "/../../etc/passwd", 400, "invalid URL path", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest("GET", c.path, nil))
			if rec.Code != c.wantCode {
				t.Errorf("status = %d, want %d", rec.Code, c.wantCode)
			}
			if !strings.Contains(rec.Body.String(), c.wantBody) {
				t.Errorf("body = %q, want to contain %q", rec.Body.String(), c.wantBody)
			}
			if got := rec.Header().Get("Cache-Control"); got != c.wantCache {
				t.Errorf("Cache-Control = %q, want %q", got, c.wantCache)
			}
		})
	}
}

func TestSecurityHeaders(t *testing.T) {
	h := securityHeaders(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))

	csp := rec.Header().Get("Content-Security-Policy")
	if strings.Contains(csp, "unsafe-inline") {
		t.Errorf("CSP содержит unsafe-inline: %q", csp)
	}
	for _, name := range []string{"X-Content-Type-Options", "X-Frame-Options", "Referrer-Policy", "Content-Security-Policy"} {
		if rec.Header().Get(name) == "" {
			t.Errorf("нет заголовка %s", name)
		}
	}
	if rec.Header().Get("X-XSS-Protection") != "" {
		t.Error("устаревший X-XSS-Protection не должен ставиться")
	}
}

func TestGetenv(t *testing.T) {
	t.Setenv("BLOG_TEST_VAR", "")
	if got := getenv("BLOG_TEST_VAR", "def"); got != "def" {
		t.Errorf("got %q, want def", got)
	}
	t.Setenv("BLOG_TEST_VAR", "val")
	if got := getenv("BLOG_TEST_VAR", "def"); got != "val" {
		t.Errorf("got %q, want val", got)
	}
}

package handlers

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

func TestIsValidMediaName(t *testing.T) {
	cases := []struct {
		name string
		want bool
	}{
		{"photo.png", true},
		{"my-photo-2.jpeg", true},
		{"diagram.svg", true},
		{"clip.mp4", true},
		{"track.mp3", true},
		{"Photo.png", false},                       // только строчные, как у slug
		{"my_photo.png", false},                    // подчёркивание запрещено
		{"welcome.md", false},                      // исходник поста отдавать нельзя
		{"secret-draft.md", false},                 // черновик тем более
		{"photo.exe", false},                       // расширение вне allowlist'а
		{"photo", false},                           // без расширения
		{".png", false},                            // пустое имя
		{"two..dots.png", false},                   // точка в имени
		{"../etc/passwd", false},                   // path traversal
		{"a/b.png", false},                         // вложенный путь
		{"-lead.png", false},                       // дефис в начале
		{strings.Repeat("a", 200) + ".png", false}, // длиннее 200 символов
	}
	for _, c := range cases {
		if got := isValidMediaName(c.name); got != c.want {
			t.Errorf("isValidMediaName(%q) = %v, want %v", c.name, got, c.want)
		}
	}
}

// newMediaServer поднимает роутер с Media над каталогом dir.
func newMediaServer(t *testing.T, dir string) *httptest.Server {
	t.Helper()
	media := NewMedia(dir)
	r := mux.NewRouter()
	r.HandleFunc("/api/media/{name}", media.ServeMedia).Methods("GET")
	r.PathPrefix("/api/").Handler(http.NotFoundHandler())
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	return srv
}

func TestServeMedia(t *testing.T) {
	dir := t.TempDir()
	// Содержимое не обязано быть настоящим PNG: тип берётся из allowlist'а
	// расширений, а не определяется по байтам.
	png := []byte("fake-png-bytes")
	if err := os.WriteFile(filepath.Join(dir, "photo.png"), png, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "diagram.svg"), []byte("<svg/>"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Пост и черновик лежат рядом с медиа — их отдавать нельзя.
	writePost(t, dir, "welcome.md", "---\ntitle: T\ndraft: true\n---\nсекрет\n")
	if err := os.Mkdir(filepath.Join(dir, "album.png"), 0o755); err != nil {
		t.Fatal(err)
	}
	srv := newMediaServer(t, dir)

	t.Run("картинка", func(t *testing.T) {
		resp, err := http.Get(srv.URL + "/api/media/photo.png")
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d", resp.StatusCode)
		}
		if got := resp.Header.Get("Content-Type"); got != "image/png" {
			t.Errorf("Content-Type = %q", got)
		}
		// Файлы не хэшируются, поэтому immutable кэшировать нельзя.
		if got := resp.Header.Get("Cache-Control"); got != "no-cache" {
			t.Errorf("Cache-Control = %q", got)
		}
		body, _ := io.ReadAll(resp.Body)
		if string(body) != string(png) {
			t.Errorf("body = %q", body)
		}
	})

	t.Run("svg получает жёсткий CSP", func(t *testing.T) {
		resp, err := http.Get(srv.URL + "/api/media/diagram.svg")
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d", resp.StatusCode)
		}
		if got := resp.Header.Get("Content-Type"); got != "image/svg+xml" {
			t.Errorf("Content-Type = %q", got)
		}
		if csp := resp.Header.Get("Content-Security-Policy"); !strings.Contains(csp, "sandbox") {
			t.Errorf("CSP = %q, want sandbox (SVG открывается как документ того же origin)", csp)
		}
	})

	t.Run("markdown недоступен", func(t *testing.T) {
		if code := get(t, srv.URL+"/api/media/welcome.md", nil); code != http.StatusBadRequest {
			t.Errorf("status = %d, want 400", code)
		}
	})

	t.Run("каталог с разрешённым именем", func(t *testing.T) {
		if code := get(t, srv.URL+"/api/media/album.png", nil); code != http.StatusNotFound {
			t.Errorf("status = %d, want 404", code)
		}
	})

	t.Run("несуществующий файл", func(t *testing.T) {
		if code := get(t, srv.URL+"/api/media/none.png", nil); code != http.StatusNotFound {
			t.Errorf("status = %d, want 404", code)
		}
	})

	t.Run("path traversal", func(t *testing.T) {
		if code := get(t, srv.URL+"/api/media/..%2f..%2fetc%2fpasswd", nil); code == http.StatusOK {
			t.Errorf("status = %d, traversal не должен отдавать файл", code)
		}
	})
}

// ServeContent обязан поддерживать Range, иначе видео нельзя перемотать.
func TestServeMediaRangeRequest(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "clip.mp4"), []byte("0123456789"), 0o644); err != nil {
		t.Fatal(err)
	}
	srv := newMediaServer(t, dir)

	req, err := http.NewRequest("GET", srv.URL+"/api/media/clip.mp4", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Range", "bytes=2-4")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusPartialContent {
		t.Fatalf("status = %d, want 206", resp.StatusCode)
	}
	if got := resp.Header.Get("Content-Type"); got != "video/mp4" {
		t.Errorf("Content-Type = %q", got)
	}
	body, _ := io.ReadAll(resp.Body)
	if string(body) != "234" {
		t.Errorf("body = %q, want 234", body)
	}
}

package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

func TestIsValidSlug(t *testing.T) {
	cases := []struct {
		slug string
		want bool
	}{
		{"welcome", true},
		{"go-react-blog", true},
		{"a1-b2-c3", true},
		{"", false},
		{"Welcome", false},
		{"two--dashes", false},
		{"-leading", false},
		{"trailing-", false},
		{"with_underscore", false},
		{"../etc/passwd", false},
		{"a/b", false},
		{"post.md", false},
		{strings.Repeat("a", 201), false},
	}
	for _, c := range cases {
		if got := isValidSlug(c.slug); got != c.want {
			t.Errorf("isValidSlug(%q) = %v, want %v", c.slug, got, c.want)
		}
	}
}

func TestSplitFrontmatter(t *testing.T) {
	t.Run("обычный блок", func(t *testing.T) {
		front, body, err := splitFrontmatter([]byte("---\ntitle: Привет\ndate: 2025-01-02\ncategory: Go\n---\n\nТекст\n"))
		if err != nil {
			t.Fatal(err)
		}
		if front.Title != "Привет" || front.Date != "2025-01-02" || front.Category != "Go" {
			t.Errorf("front = %+v", front)
		}
		if string(body) != "Текст\n" {
			t.Errorf("body = %q", body)
		}
	})

	t.Run("CRLF и BOM", func(t *testing.T) {
		src := "\xef\xbb\xbf---\r\ntitle: T\r\ndate: 2025-01-02\r\n---\r\nbody\r\n"
		front, body, err := splitFrontmatter([]byte(src))
		if err != nil {
			t.Fatal(err)
		}
		if front.Title != "T" || front.Date != "2025-01-02" {
			t.Errorf("front = %+v", front)
		}
		if string(body) != "body\n" {
			t.Errorf("body = %q", body)
		}
	})

	t.Run("без frontmatter", func(t *testing.T) {
		front, body, err := splitFrontmatter([]byte("# Просто текст\n"))
		if err != nil {
			t.Fatal(err)
		}
		// frontmatter содержит срез Tags, поэтому только DeepEqual.
		if !reflect.DeepEqual(front, frontmatter{}) {
			t.Errorf("front = %+v, want empty", front)
		}
		if string(body) != "# Просто текст\n" {
			t.Errorf("body = %q", body)
		}
	})

	t.Run("нет закрывающей черты", func(t *testing.T) {
		src := "---\ntitle: T\nтекст без закрытия\n"
		front, body, err := splitFrontmatter([]byte(src))
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(front, frontmatter{}) || string(body) != src {
			t.Errorf("front = %+v, body = %q", front, body)
		}
	})

	t.Run("пустой блок", func(t *testing.T) {
		front, body, err := splitFrontmatter([]byte("---\n---\nbody\n"))
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(front, frontmatter{}) || string(body) != "body\n" {
			t.Errorf("front = %+v, body = %q", front, body)
		}
	})

	t.Run("блок в конце файла", func(t *testing.T) {
		front, body, err := splitFrontmatter([]byte("---\ntitle: T\n---"))
		if err != nil {
			t.Fatal(err)
		}
		if front.Title != "T" || len(body) != 0 {
			t.Errorf("front = %+v, body = %q", front, body)
		}
	})

	t.Run("невалидный YAML", func(t *testing.T) {
		if _, _, err := splitFrontmatter([]byte("---\ntitle: [oops\n---\nbody\n")); err == nil {
			t.Error("ожидалась ошибка для невалидного YAML")
		}
	})
}

func TestParsePostStripsFrontmatterAndEscapesHTML(t *testing.T) {
	post, err := parsePost("x", []byte("---\ntitle: T\n---\n\nтекст <script>alert(1)</script>\n"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(post.Content, "title:") {
		t.Errorf("frontmatter попал в content: %q", post.Content)
	}
	// html.WithUnsafe() выключен: сырой HTML не должен проходить как есть.
	if strings.Contains(post.Content, "<script>") {
		t.Errorf("сырой HTML не вырезан: %q", post.Content)
	}
}

// newTestServer поднимает роутер с Store над каталогом dir.
func newTestServer(t *testing.T, dir string) *httptest.Server {
	t.Helper()
	store := NewStore(dir)
	r := mux.NewRouter()
	r.HandleFunc("/api/posts", store.ListPosts).Methods("GET")
	r.HandleFunc("/api/posts/{slug}", store.GetPost).Methods("GET")
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	return srv
}

func writePost(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func get(t *testing.T, url string, v any) int {
	t.Helper()
	resp, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if v != nil && resp.StatusCode == http.StatusOK {
		if err := json.NewDecoder(resp.Body).Decode(v); err != nil {
			t.Fatal(err)
		}
	}
	return resp.StatusCode
}

func TestListPosts(t *testing.T) {
	dir := t.TempDir()
	writePost(t, dir, "old.md", "---\ntitle: Old\ndate: 2024-01-01\ncategory: Go\n---\nold\n")
	writePost(t, dir, "new.md", "---\ntitle: New\ndate: 2025-06-01\ncategory: Go\n---\nnew\n")
	writePost(t, dir, "broken-date.md", "---\ntitle: Broken\ndate: вчера\ncategory: Go\n---\nx\n")
	writePost(t, dir, "bad-yaml.md", "---\ntitle: [oops\n---\nx\n")
	writePost(t, dir, "notes.txt", "не пост")
	srv := newTestServer(t, dir)

	var list []Post
	if code := get(t, srv.URL+"/api/posts", &list); code != http.StatusOK {
		t.Fatalf("status = %d", code)
	}

	var slugs []string
	for _, p := range list {
		slugs = append(slugs, p.Slug)
		if p.Content != "" {
			t.Errorf("в списке не должно быть content (%s)", p.Slug)
		}
	}
	// новые первыми, пост с невалидной датой — в конце, битый YAML и .txt пропущены
	want := []string{"new", "old", "broken-date"}
	if strings.Join(slugs, ",") != strings.Join(want, ",") {
		t.Errorf("slugs = %v, want %v", slugs, want)
	}
}

func TestListPostsEmptyDir(t *testing.T) {
	srv := newTestServer(t, t.TempDir())
	resp, err := http.Get(srv.URL + "/api/posts")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	// фронтенд ждёт массив, а не null
	body, _ := io.ReadAll(resp.Body)
	if got := strings.TrimSpace(string(body)); got != "[]" {
		t.Errorf("тело = %q, want []", got)
	}
}

func TestListPostsMissingDir(t *testing.T) {
	srv := newTestServer(t, filepath.Join(t.TempDir(), "nope"))
	if code := get(t, srv.URL+"/api/posts", nil); code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", code)
	}
}

func TestGetPost(t *testing.T) {
	dir := t.TempDir()
	writePost(t, dir, "hello.md", "---\ntitle: Hello\ndate: 2025-01-02\ncategory: Go\n---\n\n**жирный**\n")
	srv := newTestServer(t, dir)

	var post Post
	if code := get(t, srv.URL+"/api/posts/hello", &post); code != http.StatusOK {
		t.Fatalf("status = %d", code)
	}
	if post.Title != "Hello" || post.Slug != "hello" || post.Category != "Go" {
		t.Errorf("post = %+v", post)
	}
	if !strings.Contains(post.Content, "<strong>жирный</strong>") {
		t.Errorf("content = %q", post.Content)
	}

	if code := get(t, srv.URL+"/api/posts/missing", nil); code != http.StatusNotFound {
		t.Errorf("missing: status = %d, want 404", code)
	}
	if code := get(t, srv.URL+"/api/posts/Bad_Slug", nil); code != http.StatusBadRequest {
		t.Errorf("invalid slug: status = %d, want 400", code)
	}
	// path traversal не должен доходить до файловой системы
	if code := get(t, srv.URL+"/api/posts/..%2f..%2fetc%2fpasswd", nil); code == http.StatusOK {
		t.Errorf("path traversal: status = %d", code)
	}
}

func TestStoreReloadsOnChange(t *testing.T) {
	dir := t.TempDir()
	writePost(t, dir, "a.md", "---\ntitle: A\ndate: 2025-01-01\n---\na\n")
	srv := newTestServer(t, dir)

	var list []Post
	get(t, srv.URL+"/api/posts", &list)
	if len(list) != 1 {
		t.Fatalf("len = %d, want 1", len(list))
	}

	writePost(t, dir, "b.md", "---\ntitle: B\ndate: 2025-02-01\n---\nb\n")
	list = nil
	get(t, srv.URL+"/api/posts", &list)
	if len(list) != 2 {
		t.Fatalf("после добавления файла len = %d, want 2", len(list))
	}

	if err := os.Remove(filepath.Join(dir, "a.md")); err != nil {
		t.Fatal(err)
	}
	list = nil
	get(t, srv.URL+"/api/posts", &list)
	if len(list) != 1 || list[0].Slug != "b" {
		t.Fatalf("после удаления файла list = %+v", list)
	}
}

func TestMarkdownExtensions(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{"таблица", "| a | b |\n|---|---|\n| 1 | 2 |\n", "<th>a</th>"},
		{"зачёркнутый", "~~было~~\n", "<del>было</del>"},
		{"task-лист", "- [x] готово\n- [ ] нет\n", `type="checkbox"`},
		{"автолинк", "смотри http://example.com\n", `<a href="http://example.com">`},
		{"сноска", "Текст[^1]\n\n[^1]: примечание\n", `class="footnotes"`},
		{"definition-лист", "Термин\n:   определение\n", "<dt>Термин</dt>"},
		{"типографика", `он сказал "привет" -- и ушёл...`, "&ldquo;привет&rdquo;"},
		{"подсветка кода", "```go\nfmt.Println(1)\n```\n", `<pre class="chroma">`},
		{"язык без подсветки", "```\nplain\n```\n", "<code>plain"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			post, err := parsePost("x", []byte(c.src))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(post.Content, c.want) {
				t.Errorf("content = %q, want to contain %q", post.Content, c.want)
			}
		})
	}

	t.Run("сырой HTML по-прежнему вырезан", func(t *testing.T) {
		post, err := parsePost("x", []byte("| a |\n|---|\n\n<div onclick=\"x\">текст</div>\n"))
		if err != nil {
			t.Fatal(err)
		}
		// Таблицы разрешены, но html.WithUnsafe() не включён: разметка из
		// markdown не должна становиться HTML-элементами страницы.
		if strings.Contains(post.Content, "<div") || strings.Contains(post.Content, "onclick") {
			t.Errorf("сырой HTML прошёл в content: %q", post.Content)
		}
		if !strings.Contains(post.Content, "raw HTML omitted") {
			t.Errorf("content = %q, want комментарий о вырезанном HTML", post.Content)
		}
	})
}

func TestParsePostFrontmatterExtras(t *testing.T) {
	t.Run("все поля", func(t *testing.T) {
		src := "---\ntitle: T\ndate: 2026-01-02\ncategory: Dev\nexcerpt: Коротко о посте\ntags:\n  - go\n  - blog\ndraft: true\n---\n\nтекст\n"
		post, err := parsePost("x", []byte(src))
		if err != nil {
			t.Fatal(err)
		}
		if post.Excerpt != "Коротко о посте" {
			t.Errorf("excerpt = %q", post.Excerpt)
		}
		if !reflect.DeepEqual(post.Tags, []string{"go", "blog"}) {
			t.Errorf("tags = %v", post.Tags)
		}
		if !post.Draft {
			t.Error("draft = false, want true")
		}
	})

	t.Run("без новых полей", func(t *testing.T) {
		post, err := parsePost("x", []byte("---\ntitle: T\n---\n\nтекст\n"))
		if err != nil {
			t.Fatal(err)
		}
		// omitempty должен убрать поля из JSON, поэтому nil и "".
		if post.Excerpt != "" || post.Tags != nil || post.Draft {
			t.Errorf("post = %+v", post)
		}
	})

	t.Run("draft не уходит в JSON", func(t *testing.T) {
		post, err := parsePost("x", []byte("---\ntitle: T\ndraft: true\n---\n\nтекст\n"))
		if err != nil {
			t.Fatal(err)
		}
		data, err := json.Marshal(post)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(data), "draft") {
			t.Errorf("JSON = %s, want без поля draft", data)
		}
	})
}

func TestDraftsAreHidden(t *testing.T) {
	dir := t.TempDir()
	writePost(t, dir, "published.md", "---\ntitle: Published\ndate: 2026-01-01\n---\nтекст\n")
	writePost(t, dir, "secret.md", "---\ntitle: Secret\ndate: 2026-02-01\ndraft: true\n---\nчерновик\n")
	srv := newTestServer(t, dir)

	var list []Post
	if code := get(t, srv.URL+"/api/posts", &list); code != http.StatusOK {
		t.Fatalf("status = %d", code)
	}
	if len(list) != 1 || list[0].Slug != "published" {
		t.Fatalf("list = %+v, want только published", list)
	}
	// Черновик недоступен и по прямому slug, а не только скрыт из списка.
	if code := get(t, srv.URL+"/api/posts/secret", nil); code != http.StatusNotFound {
		t.Errorf("draft по slug: status = %d, want 404", code)
	}

	// Публикация черновика не требует перезапуска: кэш перечитывает каталог.
	writePost(t, dir, "secret.md", "---\ntitle: Secret\ndate: 2026-02-01\ndraft: false\n---\nчерновик\n")
	list = nil
	get(t, srv.URL+"/api/posts", &list)
	if len(list) != 2 {
		t.Fatalf("после публикации list = %+v, want 2 поста", list)
	}
	var post Post
	if code := get(t, srv.URL+"/api/posts/secret", &post); code != http.StatusOK {
		t.Errorf("после публикации status = %d, want 200", code)
	}
}

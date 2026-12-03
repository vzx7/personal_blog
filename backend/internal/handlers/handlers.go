package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/gorilla/mux"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/extension"
	"gopkg.in/yaml.v3"
)

type Post struct {
	Slug     string   `json:"slug"`
	Title    string   `json:"title"`
	Date     string   `json:"date"`
	Category string   `json:"category"`
	Excerpt  string   `json:"excerpt,omitempty"`
	Tags     []string `json:"tags,omitempty"`
	// Draft наружу не отдаётся: черновик либо в списке, либо по slug — 404.
	Draft   bool   `json:"-"`
	Content string `json:"content,omitempty"`
}

const dateLayout = "2006-01-02"

// validSlug проверяет, что slug содержит только безопасные символы
var validSlug = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// md — конвертер markdown. НЕ включать html.WithUnsafe(): HTML постов
// выводится на фронтенде через dangerouslySetInnerHTML, и сырой HTML
// в markdown превратился бы в XSS. Расширения ниже его не включают: GFM,
// сноски и definition-листы дают разметку, но не пропускают сырой HTML.
// Подсветка — chroma в режиме классов, поэтому цвета задаёт CSS темы
// (frontend/src/styles/chroma.css), а не инлайновые style, которые
// заблокированы CSP без unsafe-inline.
var md = goldmark.New(
	goldmark.WithExtensions(
		extension.GFM,
		extension.Footnote,
		extension.DefinitionList,
		extension.Typographer,
		highlighting.NewHighlighting(
			highlighting.WithStyle("github"),
			highlighting.WithFormatOptions(chromahtml.WithClasses(true)),
		),
	),
)

// Store держит отрендеренные посты в памяти и перечитывает каталог,
// когда меняется состав файлов, их размер или время изменения.
type Store struct {
	dir string

	mu    sync.RWMutex
	sig   string
	posts map[string]Post // slug -> пост с Content
	list  []Post          // метаданные, отсортированы по дате (новые первыми)
}

func NewStore(dir string) *Store {
	return &Store{dir: dir}
}

func (s *Store) ListPosts(w http.ResponseWriter, r *http.Request) {
	list, _, err := s.snapshot()
	if err != nil {
		log.Printf("Error listing posts: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, list)
}

func (s *Store) GetPost(w http.ResponseWriter, r *http.Request) {
	slug := mux.Vars(r)["slug"]

	// Проверка на path traversal и недопустимые символы
	if !isValidSlug(slug) {
		http.Error(w, "Invalid post slug", http.StatusBadRequest)
		return
	}

	_, posts, err := s.snapshot()
	if err != nil {
		log.Printf("Error loading posts: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	post, ok := posts[slug]
	if !ok {
		http.Error(w, "Post not found", http.StatusNotFound)
		return
	}
	writeJSON(w, post)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("Error encoding response: %v", err)
	}
}

// snapshot возвращает актуальный кэш, перечитывая каталог при изменениях.
func (s *Store) snapshot() ([]Post, map[string]Post, error) {
	entries, sig, err := s.scan()
	if err != nil {
		return nil, nil, err
	}

	s.mu.RLock()
	if s.posts != nil && s.sig == sig {
		list, posts := s.list, s.posts
		s.mu.RUnlock()
		return list, posts, nil
	}
	s.mu.RUnlock()

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.posts != nil && s.sig == sig {
		return s.list, s.posts, nil
	}

	posts := make(map[string]Post, len(entries))
	list := make([]Post, 0, len(entries))
	for _, name := range entries {
		post, err := s.parseFile(name)
		if err != nil {
			log.Printf("Error parsing %s: %v", name, err)
			continue
		}
		// Черновик не кладём и в map: иначе его можно было бы прочитать
		// по прямому /api/posts/{slug}, минуя список.
		if post.Draft {
			continue
		}
		posts[post.Slug] = post
		meta := post
		meta.Content = ""
		list = append(list, meta)
	}

	// Посты с невалидной датой уже залогированы в parseFile; они уходят в конец.
	sort.SliceStable(list, func(i, j int) bool {
		ti, _ := time.Parse(dateLayout, list[i].Date)
		tj, _ := time.Parse(dateLayout, list[j].Date)
		return ti.After(tj)
	})

	s.sig, s.posts, s.list = sig, posts, list
	return list, posts, nil
}

// scan возвращает имена .md-файлов и сигнатуру их состояния.
func (s *Store) scan() ([]string, string, error) {
	dirEntries, err := os.ReadDir(s.dir)
	if err != nil {
		return nil, "", err
	}
	var names []string
	var sig strings.Builder
	for _, e := range dirEntries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		names = append(names, e.Name())
		fmt.Fprintf(&sig, "%s|%d|%d;", e.Name(), info.Size(), info.ModTime().UnixNano())
	}
	return names, sig.String(), nil
}

// isValidSlug проверяет slug на допустимые символы и отсутствие path traversal
func isValidSlug(slug string) bool {
	if len(slug) == 0 || len(slug) > 200 {
		return false
	}
	return validSlug.MatchString(slug)
}

type frontmatter struct {
	Title    string   `yaml:"title"`
	Date     string   `yaml:"date"`
	Category string   `yaml:"category"`
	Excerpt  string   `yaml:"excerpt"`
	Tags     []string `yaml:"tags"`
	Draft    bool     `yaml:"draft"`
}

func (s *Store) parseFile(filename string) (Post, error) {
	// Базовая валидация имени файла
	if filepath.Base(filename) != filename {
		return Post{}, &os.PathError{Op: "parse", Path: filename, Err: os.ErrInvalid}
	}

	data, err := os.ReadFile(filepath.Join(s.dir, filename))
	if err != nil {
		return Post{}, err
	}

	slug := strings.TrimSuffix(filename, ".md")
	post, err := parsePost(slug, data)
	if err != nil {
		return Post{}, err
	}
	if post.Title == "" {
		log.Printf("Warning: %s has no title", filename)
	}
	if _, err := time.Parse(dateLayout, post.Date); err != nil {
		log.Printf("Warning: %s has invalid date %q (want YYYY-MM-DD)", filename, post.Date)
	}
	return post, nil
}

func parsePost(slug string, data []byte) (Post, error) {
	front, body, err := splitFrontmatter(data)
	if err != nil {
		return Post{}, err
	}

	var html bytes.Buffer
	if err := md.Convert(body, &html); err != nil {
		return Post{}, err
	}

	return Post{
		Slug:     slug,
		Title:    front.Title,
		Date:     front.Date,
		Category: front.Category,
		Excerpt:  front.Excerpt,
		Tags:     front.Tags,
		Draft:    front.Draft,
		Content:  html.String(),
	}, nil
}

// splitFrontmatter отделяет YAML-блок (--- ... ---) в начале файла от тела.
// Файл без frontmatter — не ошибка: метаданные остаются пустыми.
func splitFrontmatter(data []byte) (frontmatter, []byte, error) {
	var front frontmatter
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	text = strings.TrimPrefix(text, "\xef\xbb\xbf")
	if !strings.HasPrefix(text, "---\n") {
		return front, []byte(text), nil
	}

	rest := text[len("---\n"):]
	var yamlPart string
	var body string
	switch {
	case strings.HasPrefix(rest, "---\n"): // пустой блок
		body = rest[len("---\n"):]
	default:
		idx := strings.Index(rest, "\n---\n")
		if idx < 0 {
			if !strings.HasSuffix(rest, "\n---") {
				return front, []byte(text), nil // закрывающей черты нет — это не frontmatter
			}
			yamlPart = strings.TrimSuffix(rest, "\n---")
		} else {
			yamlPart = rest[:idx]
			body = rest[idx+len("\n---\n"):]
		}
	}

	if err := yaml.Unmarshal([]byte(yamlPart), &front); err != nil {
		return frontmatter{}, nil, fmt.Errorf("invalid frontmatter: %w", err)
	}
	return front, []byte(strings.TrimLeft(body, "\n")), nil
}

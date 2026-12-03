package handlers

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/gorilla/mux"
)

// validMedia — allowlist имён медиафайлов: тот же принцип, что isValidSlug
// (строчные буквы, цифры, дефис), плюс жёсткий список расширений.
// .md в список не входит намеренно: иначе /api/media/welcome.md отдал бы
// исходник поста вместе с frontmatter и обошёл фильтр черновиков.
var validMedia = regexp.MustCompile(
	`^[a-z0-9]+(-[a-z0-9]+)*\.(png|jpe?g|gif|webp|avif|svg|mp4|webm|mp3|m4a|ogg)$`)

// mediaContentTypes задаёт тип ответа явно, а не по sniffing'у: расширение
// уже проверено allowlist'ом, поэтому определять тип по содержимому не нужно.
var mediaContentTypes = map[string]string{
	".png":  "image/png",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".gif":  "image/gif",
	".webp": "image/webp",
	".avif": "image/avif",
	".svg":  "image/svg+xml",
	".mp4":  "video/mp4",
	".webm": "video/webm",
	".mp3":  "audio/mpeg",
	".m4a":  "audio/mp4",
	".ogg":  "audio/ogg",
}

// Media отдаёт картинки, видео и аудио, лежащие рядом с постами.
type Media struct {
	dir string
}

func NewMedia(dir string) *Media {
	return &Media{dir: dir}
}

// isValidMediaName проверяет имя файла на допустимые символы и расширение.
func isValidMediaName(name string) bool {
	if len(name) == 0 || len(name) > 200 {
		return false
	}
	return validMedia.MatchString(name)
}

// ServeMedia отдаёт один медиафайл. ServeContent поддерживает Range, поэтому
// видео и аудио можно перематывать, и сам отвечает 304 на If-Modified-Since.
func (m *Media) ServeMedia(w http.ResponseWriter, r *http.Request) {
	name := mux.Vars(r)["name"]
	if !isValidMediaName(name) {
		http.Error(w, "Invalid media name", http.StatusBadRequest)
		return
	}

	path := filepath.Join(m.dir, name)
	f, err := os.Open(path)
	if err != nil {
		if !os.IsNotExist(err) {
			log.Printf("Error opening media %s: %v", name, err)
		}
		http.NotFound(w, r)
		return
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil || info.IsDir() {
		http.NotFound(w, r)
		return
	}

	ext := strings.ToLower(filepath.Ext(name))
	w.Header().Set("Content-Type", mediaContentTypes[ext])
	// Файлы не хэшируются, как ассеты SPA, поэтому immutable нельзя: после
	// замены картинки под тем же именем браузер должен её перечитать.
	w.Header().Set("Cache-Control", "no-cache")
	// SVG — единственный формат здесь, который браузер может открыть как
	// документ того же origin. Жёсткий CSP на ответе не даёт выполнить
	// скрипт внутри файла; на загрузку через <img> этот заголовок не влияет.
	if ext == ".svg" {
		w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
		w.Header().Set("Content-Disposition", "inline")
	}

	http.ServeContent(w, r, name, info.ModTime(), f)
}

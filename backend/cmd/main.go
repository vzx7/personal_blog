package main

import (
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"

	"blog/internal/handlers"

	"github.com/gorilla/mux"
)

// securityHeaders добавляет заголовки безопасности
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("X-XSS-Protection", "1; mode=block")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'")
		next.ServeHTTP(w, r)
	})
}

// spaHandler отдаёт статические файлы из dir, а для путей без файла
// (клиентские маршруты вроде /post/slug или /about) — index.html.
func spaHandler(dir string) http.Handler {
	fileServer := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clean := path.Clean("/" + r.URL.Path)
		info, err := os.Stat(filepath.Join(dir, filepath.FromSlash(clean)))
		if err != nil || info.IsDir() && clean != "/" {
			http.ServeFile(w, r, filepath.Join(dir, "index.html"))
			return
		}
		fileServer.ServeHTTP(w, r)
	})
}

func main() {
	r := mux.NewRouter()

	r.HandleFunc("/api/posts", handlers.ListPosts).Methods("GET")
	r.HandleFunc("/api/posts/{slug}", handlers.GetPost).Methods("GET")

	// Статические файлы с ограничением только для dist
	distPath := "../frontend/dist"
	r.PathPrefix("/api/").Handler(http.NotFoundHandler())
	r.PathPrefix("/").Handler(spaHandler(distPath))

	// Применяем заголовки безопасности
	handler := securityHeaders(r)

	log.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", handler))
}

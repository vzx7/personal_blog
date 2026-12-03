package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"blog/internal/handlers"

	"github.com/gorilla/mux"
)

// getenv возвращает значение переменной окружения или def, если она не задана.
func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// securityHeaders добавляет заголовки безопасности
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}

// spaHandler отдаёт статические файлы из dir, а для путей без файла
// (клиентские маршруты вроде /post/slug или /about) — index.html.
// Хэшированные файлы из /assets/ кэшируются надолго, index.html — не кэшируется.
func spaHandler(dir string) http.Handler {
	fileServer := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clean := path.Clean("/" + r.URL.Path)
		info, err := os.Stat(filepath.Join(dir, filepath.FromSlash(clean)))
		if err != nil || info.IsDir() && clean != "/" {
			w.Header().Set("Cache-Control", "no-cache")
			http.ServeFile(w, r, filepath.Join(dir, "index.html"))
			return
		}
		if strings.HasPrefix(clean, "/assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		fileServer.ServeHTTP(w, r)
	})
}

func main() {
	addr := getenv("BLOG_ADDR", "127.0.0.1:8080")
	postsDir := getenv("BLOG_POSTS_DIR", "./posts")
	distDir := getenv("BLOG_DIST_DIR", "../frontend/dist")

	store := handlers.NewStore(postsDir)
	// Медиа лежит рядом с постами: deploy-to-vps.sh копирует каталог posts
	// целиком, так что отдельной доставки картинок не требуется.
	media := handlers.NewMedia(postsDir)

	r := mux.NewRouter()
	r.HandleFunc("/api/posts", store.ListPosts).Methods("GET")
	r.HandleFunc("/api/posts/{slug}", store.GetPost).Methods("GET")
	r.HandleFunc("/api/media/{name}", media.ServeMedia).Methods("GET")
	r.PathPrefix("/api/").Handler(http.NotFoundHandler())
	r.PathPrefix("/").Handler(spaHandler(distDir))

	srv := &http.Server{
		Addr:              addr,
		Handler:           securityHeaders(r),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Printf("Shutdown error: %v", err)
		}
	}()

	log.Printf("Server starting on %s (posts=%s, dist=%s)", addr, postsDir, distDir)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
	log.Println("Server stopped")
}

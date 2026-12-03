# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

- Backend (Go, module `blog`): `cd backend && go run cmd/main.go` (serves 127.0.0.1:8080) — or `./run-backend.sh`. Config via env: `BLOG_ADDR`, `BLOG_POSTS_DIR` (default `./posts`), `BLOG_DIST_DIR` (default `../frontend/dist`)
- Frontend (Vite + React + TS): `cd frontend && npm install && npm run dev` (:5173, proxies `/api` → `localhost:8080`) — or `./run-frontend.sh`
- Frontend build / typecheck: `cd frontend && npm run build` (runs `tsc && vite build`; there is no separate lint script)
- Backend build for VPS: `cd backend && GOOS=linux GOARCH=amd64 go build -o blog ./cmd/main.go`
- Deploy: `./setup-vps.sh` (once, on a fresh Debian VPS as root), then `./deploy-to-vps.sh user@host`
- Backend tests and typecheck: `cd backend && go vet ./... && go test ./...` (Go is in `~/sdk/go/bin` on cvds). The frontend has no tests; CI (`.github/workflows/ci.yml`) runs gofmt, vet, test and `npm run build`.

## Architecture

Two independent halves joined by a small JSON API:

- **Backend** (`backend/cmd/main.go`, `backend/internal/handlers/handlers.go`): gorilla/mux router with `GET /api/posts` (metadata list, sorted by date desc), `GET /api/posts/{slug}` and `GET /api/media/{name}` (image/audio/video files from the posts directory, `handlers/media.go`). Any other path is served by `spaHandler` from `../frontend/dist` (falling back to `index.html` for client-side routes), so the Go binary serves the built SPA in production; unknown `/api/*` paths return 404. All responses get security headers (including a CSP) via the `securityHeaders` middleware.
- **Posts are files, not a DB**: `backend/posts/*.md`. The slug is the filename without `.md`. Frontmatter (`title`, `date` as `YYYY-MM-DD`, `category`, plus optional `excerpt`, `tags` and `draft`) is YAML parsed with yaml.v3; an invalid date is logged and the post sorts last. A `draft: true` post is skipped by the cache entirely, so it is missing from the list and 404s by slug. The frontmatter is stripped (`splitFrontmatter`) and the rest is rendered by goldmark into `content` with GFM/footnote/definition-list/typographer extensions and chroma code highlighting (class mode, theme in `frontend/src/styles/chroma.css`); raw HTML stays stripped. The title comes from frontmatter and is rendered by the frontend, so post bodies must not start with their own `# Title`.
- **Caching**: `handlers.Store` keeps rendered posts in memory and rebuilds the cache when the posts directory changes (file names/sizes/mtimes), so new posts need no restart. Defaults for the posts/dist paths are relative to the working directory, so start the backend from `backend/` or set the env vars.
- **Slug safety**: `isValidSlug` only allows `^[a-z0-9]+(-[a-z0-9]+)*$`, so post filenames must be lowercase-kebab-case or they can't be fetched.
- **Frontend** (`frontend/src`): react-router-dom routes in `App.tsx` (`/`, `/post/:slug`, `/about`) inside a shared `Layout`; styling is a single `styles/main.css`. API access goes through `api.ts` (`fetchJSON` throws `ApiError` with the HTTP status). The category list lives only in `categories.ts` (menu, About, and the filter on Home use it) and must match `category` in post frontmatter.

The README holds the DNS/nginx/systemd/Let's Encrypt deployment details. Code comments in the backend are in Russian.

# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

- Backend (Go, module `blog`): `cd backend && go run cmd/main.go` (serves :8080) — or `./run-backend.sh`
- Frontend (Vite + React + TS): `cd frontend && npm install && npm run dev` (:5173, proxies `/api` → `localhost:8080`) — or `./run-frontend.sh`
- Frontend build / typecheck: `cd frontend && npm run build` (runs `tsc && vite build`; there is no separate lint script)
- Backend build for VPS: `cd backend && GOOS=linux GOARCH=amd64 go build -o blog ./cmd/main.go`
- Deploy: `./setup-vps.sh` (once, on a fresh Debian VPS as root), then `./deploy-to-vps.sh user@host`
- There are no tests in the repo. Backend typecheck: `cd backend && go vet ./...`.

## Architecture

Two independent halves joined by a small JSON API:

- **Backend** (`backend/cmd/main.go`, `backend/internal/handlers/handlers.go`): gorilla/mux router with `GET /api/posts` (metadata list, sorted by date desc) and `GET /api/posts/{slug}`. Any other path is served by `spaHandler` from `../frontend/dist` (falling back to `index.html` for client-side routes), so the Go binary serves the built SPA in production; unknown `/api/*` paths return 404. All responses get security headers (including a CSP) via the `securityHeaders` middleware.
- **Posts are files, not a DB**: `backend/posts/*.md`. The slug is the filename without `.md`. Frontmatter (`title`, `date` as `YYYY-MM-DD`, `category`) is parsed by a hand-rolled line scanner (`extractFrontmatterField`), not a YAML library — only simple `key: value` lines work. The frontmatter is stripped (`stripFrontmatter`) and the rest is rendered by goldmark into `content`. The title comes from frontmatter and is rendered by the frontend, so post bodies must not start with their own `# Title`.
- **Paths are relative to the working directory**: `postsDir = "./posts"` and `distPath = "../frontend/dist"`, so the backend must be started from `backend/`.
- **Slug safety**: `isValidSlug` only allows `^[a-z0-9]+(-[a-z0-9]+)*$`, so post filenames must be lowercase-kebab-case or they can't be fetched.
- **Frontend** (`frontend/src`): react-router-dom routes in `App.tsx` (`/`, `/post/:slug`, `/about`) inside a shared `Layout`; styling is a single `styles/main.css`. Categories are `Personal`, `Religion`, `Dev`.

The README holds the DNS/nginx/systemd/Let's Encrypt deployment details. Code comments in the backend are in Russian.

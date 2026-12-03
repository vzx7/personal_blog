# QWEN.md

Instructional context for Qwen Code when working in this repository.

## Project Overview

A minimalist personal blog: two independent halves joined by a small JSON API.

- **Backend** — Go (module `blog`), `gorilla/mux` router, `goldmark` (GFM, footnotes, definition lists, typographer) plus `chroma` for code highlighting, `yaml.v3` for frontmatter. In production the same binary serves the built SPA and the media files that live next to the posts.
- **Frontend** — Vite + React 18 + TypeScript, `react-router-dom` v6, one hand-written stylesheet (`src/styles/main.css`), no UI framework, no state library.
- **Storage** — Markdown files on disk (`backend/posts/*.md`). There is no database, no admin panel, no auth. The layout is deliberately flat: `scan()` skips directories, so a nested post is silently invisible, and media file names share one namespace — prefix them with the owning post's slug (`welcome-hero.png`).

Deployment target is a single Debian VPS behind nginx, managed by `setup-vps.sh` (one-time) and `deploy-to-vps.sh` (per release). `TODO.md` tracks a completed review-remediation plan (P0–P3).

## Commands

Backend (Go):

```bash
cd backend && go run cmd/main.go      # serves 127.0.0.1:8080
cd backend && go vet ./... && go test ./...
cd backend && gofmt -l .              # must print nothing — CI fails otherwise
cd backend && GOOS=linux GOARCH=amd64 go build -o blog ./cmd/main.go
./run-backend.sh                      # wrapper: cd backend && go run cmd/main.go
```

Frontend:

```bash
cd frontend && npm install && npm run dev    # :5173, proxies /api → localhost:8080
cd frontend && npm run build                 # tsc && vite build → frontend/dist
cd frontend && npm run preview
./run-frontend.sh                            # wrapper: npm install && npm run dev
```

There is **no lint script and no frontend test suite**. `npm run build` is the only typecheck (`tsc` runs before `vite build`).

Toolchain on this machine: **`go` is not on `PATH`** — it lives in `~/sdk/go/bin` (`go1.27.4`, with `gofmt` alongside). Export `PATH="$HOME/sdk/go/bin:$PATH"` before running any Go command. `./run-backend.sh` prepends that directory itself when `go` is missing, so the wrapper works in a bare shell. `go.mod` declares `go 1.26.1`; CI reads the version from that file (`go-version-file`), so do not bump the directive casually.

Deploy:

```bash
./setup-vps.sh                  # once, on a fresh Debian VPS, as root
./deploy-to-vps.sh user@host    # from the local machine
```

Each deploy rsyncs a new build into `/home/blog/blog/releases/<timestamp>/` (`rsync --delete`), then atomically repoints the `/home/blog/blog/current` symlink and restarts the `blog` systemd unit. The last 5 releases are kept; rollback is repointing `current` at an older release. Deploying outward is a shared-infrastructure action — do it only on the owner's explicit command.

CI (`.github/workflows/ci.yml`) runs on push to `main` and on every PR: backend job = `gofmt` check, `go vet`, `go test`; frontend job = `npm ci`, `npm run build` (Node 22).

## Architecture

**Routing** (`backend/cmd/main.go`): `GET /api/posts` (metadata list, newest first), `GET /api/posts/{slug}` (metadata + rendered `content`), `GET /api/media/{name}` (an image/audio/video file from the posts directory, `handlers/media.go`). Any other `/api/*` path returns 404 via `http.NotFoundHandler()`. Everything else falls through to `spaHandler`, which serves files from `BLOG_DIST_DIR` and falls back to `index.html` for client-side routes. `/assets/*` gets `max-age=31536000, immutable`; `index.html` and other paths get `no-cache`.

**Configuration** is environment-only, via the `getenv` helper: `BLOG_ADDR` (default `127.0.0.1:8080` — loopback only, nginx terminates public traffic), `BLOG_POSTS_DIR` (default `./posts`), `BLOG_DIST_DIR` (default `../frontend/dist`). Defaults are **relative to the working directory**, so start the backend from `backend/` or set the env vars explicitly.

**Server hardening**: `http.Server` with `ReadHeaderTimeout` 5s, `ReadTimeout` 10s, `WriteTimeout` 30s, `IdleTimeout` 60s, plus graceful shutdown (10s) on SIGINT/SIGTERM. The `securityHeaders` middleware sets `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy`, and a CSP with no `unsafe-inline`.

**Post cache** (`backend/internal/handlers/handlers.go`): `Store` keeps rendered posts in memory behind a `sync.RWMutex` and re-reads the directory only when a signature of `name|size|mtimeNano` for all `.md` files changes. New or edited posts need no restart. `snapshot()` uses double-checked locking; `ListPosts` returns entries with `Content` emptied.

**Post parsing**: the slug is the filename minus `.md`. `splitFrontmatter` strips a leading `---…---` YAML block (normalizing CRLF and a UTF-8 BOM); a file with no frontmatter is valid and yields empty metadata. Frontmatter fields: `title`, `date`, `category`, `excerpt`, `tags` (list) and `draft` (bool). The body is rendered by goldmark into `content` with the GFM, footnote, definition-list and typographer extensions plus chroma highlighting in class mode (theme CSS is the generated `frontend/src/styles/chroma.css`); raw HTML stays stripped. Invalid dates are logged and the post sorts last (`sort.SliceStable`, newest first); a missing title only logs a warning. A post with `draft: true` is skipped in `snapshot()` entirely, so it is absent from the list **and** 404s on `GET /api/posts/{slug}`.

**Frontend**: `App.tsx` declares `/`, `/post/:slug`, `/about` nested under a shared `Layout`. `api.ts` exposes `PostMeta`/`PostFull`, `fetchJSON` (throws `ApiError` carrying the HTTP status so pages can distinguish 404 from a network/server failure) and `isAbortError`. Pages cancel in-flight fetches with `AbortController`. `Post.tsx` deliberately maps **400 (invalid slug) to the same "not found" UI as 404**, since a malformed slug is not the reader's error to debug. `hooks/useDocumentTitle.ts` keeps `document.title` in sync per page. `categories.ts` is the single source of truth for categories. `main.tsx` imports `styles/chroma.css` **before** `styles/main.css`, so the site theme overrides the generated highlight theme's code-block background.

## Invariants — do not break these

1. **Never enable `goldmark`'s `html.WithUnsafe()`.** Post HTML reaches the browser through `dangerouslySetInnerHTML`, so raw HTML in Markdown would become stored XSS. The `md` variable carries a comment saying exactly this.
2. **Keep `unsafe-inline` out of the CSP.** No inline `<script>`/`<style>` in frontend output, or the browser will block it. Vite's build is already compatible.
3. **`isValidSlug` is the path-traversal defense** (`^[a-z0-9]+(-[a-z0-9]+)*$`, max 200 chars). Consequence: post filenames must be lowercase kebab-case or the post is unreachable via the API.
4. **Categories live only in `frontend/src/categories.ts`** and must match the `category` value in post frontmatter (`Personal`, `Religion`, `Dev`). Do not hardcode the list elsewhere.
5. **Post bodies must not start with their own `# Title`** — the title comes from frontmatter and the frontend renders it as `<h1>`, so a body heading duplicates it.
6. **`go.sum` is committed** and `frontend/dist` is git-ignored (see `.gitignore`). Do not re-ignore `go.sum`.
7. **The media allowlist never includes `.md`** (`validMedia` in `handlers/media.go`): otherwise `/api/media/<slug>.md` would hand out a post's raw source — frontmatter and unpublished drafts included. SVG responses must keep their `default-src 'none'; sandbox` CSP override, because an SVG opened directly is a document on the site's own origin.

## Conventions

- **Language split**: backend comments, doc comments and Go subtest names are in **Russian**; user-facing site copy, the README and `CLAUDE.md` are in **English**. Match the language of the file you are editing.
- **Go**: standard library first; table-driven tests (`handlers_test.go`, `cmd/main_test.go`) using `httptest` for handlers and direct calls for pure functions. `gofmt`-clean is enforced by CI.
- **TypeScript**: function components with `export default` for pages and `Layout`; named exports for plain modules (`api.ts`, `categories.ts`, hooks). `as const` for fixed data, explicit interfaces for API shapes, and a discriminated-union `State` (`status: 'loading' | 'ready' | 'not-found' | 'error'`) instead of several parallel booleans. No semicolons, single quotes, 2-space indent — follow the existing files.
- **Comments**: explain *why*, not *what*. The existing backend comments justify non-obvious security and caching decisions; keep that pattern and do not reformat unrelated comments.
- **Change size**: this is a deliberately small, dependency-light project. Prefer stdlib and existing modules over new dependencies, and do not add abstractions for single use sites.

## Known gaps

- **No frontend tests and no linter**; regressions in the SPA are caught only by `tsc` during `npm run build`.
- `TODO.md` has two open items, both requiring the owner: a real `deploy-to-vps.sh` run on the VPS, and a browser pass over `/`, `/post/welcome`, `/about` (including reload on client routes and a clean CSP console).
- `backend/posts/` currently holds three sample posts: `welcome.md`, `go-react-blog.md`, `finding-peace.md`.

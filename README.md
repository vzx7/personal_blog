# Personal Blog

A minimalist full-stack personal blog built with Go (backend) and React + TypeScript (frontend).

## Features

- **Frontend**: Vite + React + TypeScript
  - Minimalist, text-focused design
  - Soft beige background (#FAF8F0)
  - Dark gray text (#222222)
  - Blue link accent (#2a6ebb)
  - Responsive layout (~700px column)
  - Markdown rendering

- **Backend**: Go REST API
  - List posts with metadata
  - Serve individual post content
  - Markdown parsing with [goldmark](https://github.com/yuin/goldmark): GFM tables,
    strikethrough, task lists, autolinks, footnotes, definition lists
  - Syntax highlighting with [chroma](https://github.com/alecthomas/chroma)
  - Serve images, audio and video stored next to the posts
  - Drafts, excerpts and tags in post frontmatter

- **Categories**: Personal, Religion, Dev

## Project Structure

```
blog/
├── frontend/
│   ├── src/
│   │   ├── components/
│   │   │   └── Layout.tsx
│   │   ├── hooks/
│   │   │   └── useDocumentTitle.ts
│   │   ├── pages/
│   │   │   ├── Home.tsx
│   │   │   ├── Post.tsx
│   │   │   └── About.tsx
│   │   ├── styles/
│   │   │   ├── main.css
│   │   │   └── chroma.css       # generated chroma theme for code blocks
│   │   ├── api.ts
│   │   ├── categories.ts
│   │   ├── App.tsx
│   │   └── main.tsx
│   ├── index.html
│   └── package.json
├── backend/
│   ├── cmd/
│   │   ├── main.go
│   │   └── main_test.go
│   ├── internal/
│   │   └── handlers/
│   │       ├── handlers.go
│   │       ├── handlers_test.go
│   │       ├── media.go
│   │       └── media_test.go
│   ├── posts/
│   │   └── *.md (posts; images and other media live here too)
│   ├── go.mod
│   └── go.sum
├── run-frontend.sh
├── run-backend.sh
├── setup-vps.sh       # VPS setup script (Debian)
├── deploy-to-vps.sh   # Deployment script
└── README.md
```

## Setup & Running

### Prerequisites

- Node.js 18+
- Go 1.26+

### Quick Start

1. **Install frontend dependencies**:
   ```bash
   cd frontend
   npm install
   ```

2. **Run the backend** (in one terminal):
   ```bash
   cd backend
   go run cmd/main.go
   ```
   Backend runs on http://localhost:8080

3. **Run the frontend** (in another terminal):
   ```bash
   cd frontend
   npm run dev
   ```
   Frontend runs on http://localhost:5173

### Using Run Scripts

Alternatively, use the provided scripts:

```bash
./run-backend.sh   # Starts Go server on :8080
./run-frontend.sh  # Starts Vite dev server on :5173
```

## Adding Posts

A post is a single Markdown file in `backend/posts/`. The filename without `.md` is the
slug and the URL: `backend/posts/my-first-post.md` is served at `/post/my-first-post`.

Slug rules are strict — `^[a-z0-9]+(-[a-z0-9]+)*$`, max 200 characters. Lowercase letters,
digits and single hyphens only: `My_Post.md` parses fine but is unreachable through the API.

All posts live **flat** in `backend/posts/`. Subdirectories are ignored by the backend
(it only reads `.md` files in the top level of the posts directory), so never nest a post:
it would silently stay unpublished.

### Frontmatter

```markdown
---
title: Your Post Title
date: 2026-01-15
category: Personal
excerpt: One or two sentences shown on the home page under the title.
tags:
  - go
  - markdown
draft: false
---

## First section

Write your post content in Markdown...
```

| Field | Required | Notes |
|-------|----------|-------|
| `title` | yes | Rendered as the page `<h1>`; do not repeat it as a heading in the body. |
| `date` | yes | `YYYY-MM-DD` exactly. An invalid date logs a warning and sorts the post last. |
| `category` | yes | One of `Personal`, `Religion`, `Dev` (see `frontend/src/categories.ts`). |
| `excerpt` | no | Preview text on the home page. |
| `tags` | no | YAML list, shown as badges on the post page. |
| `draft` | no | `true` hides the post from the list **and** from `/api/posts/{slug}`. |

No restart is needed: the backend re-reads the posts directory whenever a file is added,
removed or changed.

### Markdown

The renderer is [goldmark](https://github.com/yuin/goldmark) with the GFM, footnote and
definition-list extensions, plus [chroma](https://github.com/alecthomas/chroma) for code
highlighting. Supported: tables, `~~strikethrough~~`, `- [x]` task lists, bare-URL
autolinks, `[^1]` footnotes, definition lists, and fenced code blocks with a language tag
(` ```go `). A fenced block without a language tag renders as plain text. The typographer
converts `"quotes"`, `--` and `...` to their typographic forms.

Not supported, by design:

- **Raw HTML is stripped.** `<div>`, `<img>` and `<iframe>` in a post become an HTML
  comment, because post content reaches the browser through `dangerouslySetInnerHTML`
  and raw HTML would be stored XSS.
- Math, Mermaid diagrams and third-party embeds — iframes are blocked by the CSP.

### Images and media

Put files next to the posts and reference them as `/api/media/<name>`:

```
backend/posts/my-diagram.png   →   ![diagram](/api/media/my-diagram.png)
```

File names follow the same rule as slugs, plus an extension from the allowlist:
`png jpg jpeg gif webp avif svg mp4 webm mp3 m4a ogg`. The `.md` extension is deliberately
excluded so the raw source of a post — including unpublished drafts — can never be fetched.
SVG responses carry `Content-Security-Policy: default-src 'none'; sandbox`, because an SVG
opened directly would otherwise be a document on the site's own origin.

Media names are one namespace shared by every post, so prefix them with the owning post's
slug: `welcome-hero.png`, `go-react-blog-arch.png`. Two posts that both want `diagram.png`
would otherwise collide, and the prefix keeps `ls backend/posts/` readable once the blog
grows.

Supported categories: `Personal`, `Religion`, `Dev`

## Configuration

Environment variables (all optional): `BLOG_ADDR` (default `127.0.0.1:8080`), `BLOG_POSTS_DIR` (default `./posts`), `BLOG_DIST_DIR` (default `../frontend/dist`).

## API Endpoints

- `GET /api/posts` - List all posts (metadata only)
- `GET /api/posts/{slug}` - Get single post with content
- `GET /api/media/{name}` - Serve an image, audio or video file from `backend/posts/`

## Production Build

```bash
# Build frontend
cd frontend
npm run build

# The backend serves the built files from ../frontend/dist
cd ../backend
go build -o blog ./cmd/main.go
./blog
```

## Deployment on VPS

### DNS Configuration (Required)

Before deploying, configure your domain's DNS at your registrar:

1. **Log in to your domain registrar** (Namecheap, GoDaddy, Reg.ru, etc.)

2. **Add DNS records**:

   | Type | Name/Host | Value/Points to | TTL |
   |------|-----------|-----------------|-----|
   | A | `@` | Your VPS IP (e.g., `192.168.1.100`) | Auto |
   | A | `www` | Your VPS IP (e.g., `192.168.1.100`) | Auto |

3. **Wait for propagation** (5-30 minutes)

4. **Verify**: `ping your-domain.com` should show your VPS IP

### Quick Deploy (Automated)

The project includes scripts for automated deployment to a fresh Debian VPS.

#### Step 1: Run Setup Script on VPS

Copy `setup-vps.sh` to your VPS and run it as root:

```bash
# Copy script to VPS
scp setup-vps.sh root@your-vps-ip:/root/

# Connect to VPS and run
ssh root@your-vps-ip
./setup-vps.sh
```

This script will:
- Update system packages
- Install Go, Node.js, Nginx
- Create `blog` user and directory structure
- Configure firewall (UFW) - ports 22, 80, 443. If UFW is already active, the script prints the current rules and asks for confirmation before resetting them (`ASSUME_YES=1` skips the question for non-interactive runs)
- Create systemd service
- Enable automatic security updates

#### Step 2: Deploy Your Blog

From your local machine, run the deploy script:

```bash
./deploy-to-vps.sh user@your-vps-ip
```

Example: `./deploy-to-vps.sh root@192.168.1.100`

Each deploy builds a new release into `/home/blog/blog/releases/<timestamp>/` (via `rsync --delete`, so removed posts and old assets do not linger) and then atomically repoints the `/home/blog/blog/current` symlink and restarts the service. The last 5 releases are kept. To roll back, point `current` at an older release:

```bash
sudo ln -sfn /home/blog/blog/releases/<old> /home/blog/blog/current.new
sudo mv -T /home/blog/blog/current.new /home/blog/blog/current
sudo systemctl restart blog
```

On a VPS set up with an older version of `setup-vps.sh`, the deploy script stops and prints a one-line `sed` fix for `blog.service` (the service must run from `current/backend`).

#### Step 3: Setup SSL with Let's Encrypt

```bash
ssh user@your-vps-ip
sudo certbot --nginx -d your-domain.com -d www.your-domain.com
sudo systemctl restart nginx
```

---

### Manual Deploy

If you prefer manual deployment:

#### 1. Build Locally

```bash
cd blog/frontend
npm run build

cd ../backend
GOOS=linux GOARCH=amd64 go build -o blog ./cmd/main.go
```

#### 2. Upload to VPS

```bash
# Create directory on server
ssh user@vps 'mkdir -p ~/blog'

# Copy files
scp -r backend/posts backend/blog ~/blog/
scp -r frontend/dist ~/blog/
```

#### 3. Run on Server

```bash
ssh user@vps
cd ~/blog
./blog
```

#### 4. Setup systemd (Auto-start)

Create `/etc/systemd/system/blog.service`:

```ini
[Unit]
Description=Personal Blog
After=network.target

[Service]
Type=simple
User=www-data
WorkingDirectory=/home/user/blog
ExecStart=/home/user/blog/blog
Restart=always

[Install]
WantedBy=multi-user.target
```

```bash
sudo systemctl daemon-reload
sudo systemctl enable blog
sudo systemctl start blog
```

#### 5. Configure Nginx (Optional)

```nginx
server {
    listen 80;
    server_name your-domain.com;

    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}
```

#### 6. Add New Posts

```bash
scp new-post.md user@vps:~/blog/posts/
```

No service restart is needed: the post cache notices the new file on the next request.

#### 7. Setup SSL (Let's Encrypt)

```bash
sudo certbot --nginx -d your-domain.com -d www.your-domain.com
sudo systemctl restart nginx
```

## Security

### Implemented Security Measures

- ✅ Path traversal protection (slug validation)
- ✅ Input validation (alphanumeric slugs only)
- ✅ Security headers (XSS, clickjacking protection)
- ✅ Error message sanitization (no internal details leaked)

### Production Recommendations

> **Note:** The `setup-vps.sh` script automatically configures most of these settings.

1. **Enable HTTPS** (required for production):
   ```nginx
   server {
       listen 443 ssl http2;
       server_name your-domain.com;
       
       ssl_certificate /path/to/cert.pem;
       ssl_certificate_key /path/to/key.pem;
       ssl_protocols TLSv1.2 TLSv1.3;
   }
   ```

2. **Add rate limiting** (Nginx):
   > Already configured in `setup-vps.sh`
   ```nginx
   limit_req_zone $binary_remote_addr zone=api:10m rate=10r/s;
   
   location /api/ {
       limit_req zone=api burst=20 nodelay;
       proxy_pass http://localhost:8080;
   }
   ```

3. **Run as non-root user**:
   > Already configured - blog runs as `blog` user
   ```bash
   sudo useradd -r -s /bin/false blog
   sudo chown -R blog:blog /home/user/blog
   ```

4. **Configure firewall**:
   > Already configured by `setup-vps.sh`
   ```bash
   sudo ufw allow 80/tcp
   sudo ufw allow 443/tcp
   sudo ufw enable
   ```

5. **Enable automatic security updates**:
   > Already installed by `setup-vps.sh`
   ```bash
   sudo apt install unattended-upgrades
   ```

## License

MIT

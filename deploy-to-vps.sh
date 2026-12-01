#!/bin/bash
# Blog Deployment Script
# Run this after setup-vps.sh to deploy your blog

set -e

echo "=========================================="
echo "  Personal Blog - Deployment Script"
echo "=========================================="
echo ""

# Configuration
BLOG_USER="blog"
BLOG_DIR="/home/${BLOG_USER}/blog"
VPS_HOST="${1:-}"

if [ -z "${VPS_HOST}" ]; then
    echo "Usage: ./deploy-to-vps.sh <vps-host>"
    echo "Example: ./deploy-to-vps.sh user@192.168.1.100"
    exit 1
fi

echo "Deploying to: ${VPS_HOST}"
echo ""

# Get script directory
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

RELEASE="$(date +%Y%m%d-%H%M%S)"
KEEP_RELEASES=5
REL_DIR="${BLOG_DIR}/releases/${RELEASE}"

echo "[1/6] Building frontend..."
cd "${SCRIPT_DIR}/frontend"
npm ci
npm run build

echo "[2/6] Building backend..."
cd "${SCRIPT_DIR}/backend"
GOOS=linux GOARCH=amd64 go build -o blog ./cmd/main.go

# Собираем релиз локально в том виде, в каком он ляжет на сервер:
# backend/{blog,posts} + frontend/dist (относительные пути по умолчанию в main.go
# работают, если WorkingDirectory сервиса — <release>/backend).
echo "[3/6] Staging release ${RELEASE}..."
STAGE="$(mktemp -d)"
trap 'rm -rf "${STAGE}"' EXIT
mkdir -p "${STAGE}/backend" "${STAGE}/frontend"
cp "${SCRIPT_DIR}/backend/blog" "${STAGE}/backend/blog"
cp -r "${SCRIPT_DIR}/backend/posts" "${STAGE}/backend/posts"
cp -r "${SCRIPT_DIR}/frontend/dist" "${STAGE}/frontend/dist"

echo "[4/6] Checking the service unit on the VPS..."
if ! ssh "${VPS_HOST}" "grep -q '^WorkingDirectory=${BLOG_DIR}/current/backend' /etc/systemd/system/blog.service"; then
    echo "ERROR: blog.service on the VPS still uses the old layout."
    echo "Fix it once (no firewall changes), then re-run the deploy:"
    echo "  ssh ${VPS_HOST} \"sudo sed -i -e 's#^WorkingDirectory=.*#WorkingDirectory=${BLOG_DIR}/current/backend#' \\"
    echo "    -e 's#^ExecStart=.*#ExecStart=${BLOG_DIR}/current/backend/blog#' /etc/systemd/system/blog.service \\"
    echo "    && sudo systemctl daemon-reload\""
    exit 1
fi

echo "[5/6] Uploading to ${REL_DIR} (rsync --delete)..."
ssh "${VPS_HOST}" "sudo mkdir -p ${REL_DIR}"
rsync -az --delete --rsync-path="sudo rsync" "${STAGE}/" "${VPS_HOST}:${REL_DIR}/"

echo "[6/6] Switching 'current' atomically and restarting..."
# Переключение: создаём новую ссылку рядом и переименовываем поверх старой (rename атомарен).
ssh "${VPS_HOST}" sudo bash -s -- "${BLOG_USER}" "${BLOG_DIR}" "${RELEASE}" "${KEEP_RELEASES}" <<'REMOTE'
set -euo pipefail
user="$1"; dir="$2"; release="$3"; keep="$4"
chown -R "${user}:${user}" "${dir}/releases/${release}"
chmod +x "${dir}/releases/${release}/backend/blog"
ln -sfn "${dir}/releases/${release}" "${dir}/current.new"
mv -T "${dir}/current.new" "${dir}/current"
systemctl restart blog
# Оставляем последние $keep релизов (для отката), остальные удаляем.
ls -1dt "${dir}"/releases/*/ | tail -n +"$((keep + 1))" | xargs -r rm -rf
REMOTE

echo "Release ${RELEASE} is live."
echo "Rollback: ssh ${VPS_HOST} 'ls ${BLOG_DIR}/releases'  then point ${BLOG_DIR}/current at an older one:"
echo "  sudo ln -sfn ${BLOG_DIR}/releases/<old> ${BLOG_DIR}/current.new && sudo mv -T ${BLOG_DIR}/current.new ${BLOG_DIR}/current && sudo systemctl restart blog"

echo ""
echo "=========================================="
echo "  Deployment Complete!"
echo "=========================================="
echo ""
echo "Your blog is now running at:"
echo "  http://${VPS_HOST#*@}"
echo ""
echo "To check status:"
echo "  ssh ${VPS_HOST} 'sudo systemctl status blog'"
echo ""
echo "To view logs:"
echo "  ssh ${VPS_HOST} 'sudo journalctl -u blog -f'"
echo ""

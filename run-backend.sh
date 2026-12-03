#!/bin/bash
# Go may not be on PATH when installed as an SDK tarball (e.g. ~/sdk/go/bin).
if ! command -v go >/dev/null 2>&1 && [ -x "$HOME/sdk/go/bin/go" ]; then
    export PATH="$HOME/sdk/go/bin:$PATH"
fi

cd "$(dirname "$0")/backend"
go run cmd/main.go

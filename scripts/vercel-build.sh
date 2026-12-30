#!/bin/sh
set -eu
go build -trimpath -ldflags '-s -w' -o "${VERCEL_OUTPUT_FILE:-bin/server}" ./cmd/server
env -u GOOS -u GOARCH go run ./cmd/migrate -deploy

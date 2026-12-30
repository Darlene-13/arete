#!/bin/sh
set -eu
umask 077
: "${DATABASE_URL_UNPOOLED:?set it to the direct (not pooled) connection string}"
mkdir -p backups
file="backups/arete-$(date -u +%Y%m%dT%H%M%SZ).dump"
pg_dump --format=custom --no-owner --no-acl --file "$file" "$DATABASE_URL_UNPOOLED"
pg_restore --list "$file" >/dev/null
echo "Saved $file. It is not encrypted: keep it somewhere private."

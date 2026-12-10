#!/usr/bin/env bash
# Backup database produksi Kasirgesit (pg_dump format custom) dengan retensi.
# Pakai: ./scripts/backup.sh   (jalankan dari mana saja; butuh docker compose)
# Variabel: BACKUP_DIR (bawaan: <repo>/backups), KEEP_DAYS (bawaan: 14), COMPOSE_PROJECT (opsional, -p)
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BACKUP_DIR="${BACKUP_DIR:-$ROOT/backups}"
KEEP_DAYS="${KEEP_DAYS:-14}"
FILE="$BACKUP_DIR/kasirgesit-$(date +%Y%m%d-%H%M%S).dump"
COMPOSE=(docker compose -f "$ROOT/docker-compose.prod.yml")
[ -n "${COMPOSE_PROJECT:-}" ] && COMPOSE=(docker compose -p "$COMPOSE_PROJECT" -f "$ROOT/docker-compose.prod.yml")

mkdir -p "$BACKUP_DIR"
umask 077
TMP="$FILE.partial"
trap 'rm -f "$TMP"' EXIT

"${COMPOSE[@]}" exec -T db pg_dump -U kasirgesit -Fc kasirgesit > "$TMP"
[ -s "$TMP" ] || { echo "Backup gagal: berkas kosong." >&2; exit 1; }
mv "$TMP" "$FILE"
trap - EXIT

# Hapus backup yang lebih tua dari KEEP_DAYS hari.
find "$BACKUP_DIR" -maxdepth 1 -name 'kasirgesit-*.dump' -mtime +"$KEEP_DAYS" -delete

echo "Backup selesai: $FILE ($(du -h "$FILE" | cut -f1))"

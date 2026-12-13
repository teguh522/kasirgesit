#!/usr/bin/env bash
# Menulis konfigurasi nginx agar IP pengguna asli terbaca saat domain memakai Cloudflare.
# Pakai (di server, sebagai root):  sudo bash scripts/cloudflare-realip.sh && sudo nginx -t && sudo systemctl reload nginx
# Rincian: backend/doc/deployment.md (bagian Cloudflare).
#
# Variabel opsional (untuk uji): CF_IPS_BASE (bawaan https://www.cloudflare.com), OUT (bawaan /etc/nginx/conf.d/cloudflare-realip.conf).
set -euo pipefail

BASE="${CF_IPS_BASE:-https://www.cloudflare.com}"
OUT="${OUT:-/etc/nginx/conf.d/cloudflare-realip.conf}"
TMP="$(mktemp)"
trap 'rm -f "$TMP"' EXIT

fetch() { curl -fsS --max-time 20 "$BASE/$1"; }

{
  echo "# Dibuat scripts/cloudflare-realip.sh pada $(date -u +%Y-%m-%dT%H:%M:%SZ). Jangan disunting; jalankan ulang skripnya."
  echo "# IP pengguna dipercaya dari CF-Connecting-IP HANYA untuk sambungan dari rentang Cloudflare berikut."
  count=0
  for list in ips-v4 ips-v6; do
    body="$(fetch "$list")"
    while IFS= read -r cidr; do
      cidr="${cidr%$'\r'}"
      [ -z "$cidr" ] && continue
      if [[ ! "$cidr" =~ ^[0-9A-Fa-f:.]+/[0-9]{1,3}$ ]]; then
        echo "Baris tidak valid dari $BASE/$list: '$cidr'. Dibatalkan, berkas tidak diubah." >&2
        exit 1
      fi
      echo "set_real_ip_from $cidr;"
      count=$((count + 1))
    done <<<"$body"
  done
  if [ "$count" -lt 5 ]; then
    echo "Daftar rentang terlalu pendek ($count). Dibatalkan, berkas tidak diubah." >&2
    exit 1
  fi
  echo "real_ip_header CF-Connecting-IP;"
  echo "real_ip_recursive on;"
} >"$TMP"

install -m 0644 "$TMP" "$OUT"
echo "Menulis $OUT. Lanjutkan: sudo nginx -t && sudo systemctl reload nginx"

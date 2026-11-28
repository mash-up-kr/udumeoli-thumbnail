#!/usr/bin/env bash
set -euo pipefail

: "${SERVER_HOST:?SERVER_HOST is required}"
: "${SERVER_USERNAME:?SERVER_USERNAME is required}"
: "${SERVER_SSH_KEY:?SERVER_SSH_KEY is required}"

key_file="$(mktemp)"
trap 'rm -f "$key_file"' EXIT
printf '%s\n' "$SERVER_SSH_KEY" > "$key_file"
chmod 600 "$key_file"
chmod 755 thumbnailer

ssh_options=(
  -o BatchMode=yes
  -o StrictHostKeyChecking=accept-new
  -o ConnectTimeout=10
  -o ServerAliveInterval=5
  -o ServerAliveCountMax=3
  -i "$key_file"
)
destination="$SERVER_USERNAME@$SERVER_HOST"

# Upload before restarting so the old service stays available during transfer.
timeout 120s scp "${ssh_options[@]}" thumbnailer "$destination:/home/$SERVER_USERNAME/app/thumbnailer.new"
timeout 120s ssh "${ssh_options[@]}" "$destination" 'bash -s' <<'REMOTE'
set -euo pipefail

binary="$HOME/app/thumbnailer"
incoming="$binary.new"
previous="$binary.previous"
test -s "$incoming"
chmod 755 "$incoming"
cp -p "$binary" "$previous"
mv -f "$incoming" "$binary"

rollback() {
  cp -p "$previous" "$binary"
  timeout 45s sudo -n systemctl restart thumbnailer || true
  echo 'Thumbnailer deployment failed; restored previous binary' >&2
  exit 1
}

timeout 45s sudo -n systemctl restart thumbnailer || rollback
for attempt in {1..10}; do
  if curl --fail --silent --show-error --max-time 3 http://127.0.0.1:8080/health >/dev/null; then
    echo 'Thumbnailer is healthy'
    exit 0
  fi
  sleep 2
done
rollback
REMOTE

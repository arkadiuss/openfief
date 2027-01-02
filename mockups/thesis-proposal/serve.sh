#!/usr/bin/env bash
# Serves the mock pages on 127.0.0.1 with the UI's own stylesheet, script and design files.
# Usage: serve.sh            serve until interrupted, at http://127.0.0.1:18744/01-proposal.html and so on
#        serve.sh shots [P]  write screenshots of the pages whose name starts with P (all without P) to shots/
# PORT and SCALE may be set; they default to 18744 and 1.
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(cd "$here/../.." && pwd)"
out="$here/out"
port="${PORT:-18744}"

rm -rf "$out"
mkdir -p "$out/static"
ln -s "$repo/design" "$out/static/design"
ln -s "$repo/internal/views/ui/web/static/style.css" "$out/static/style.css"
ln -s "$repo/internal/views/ui/web/static/layout.js" "$out/static/layout.js"
ln -s "$here/../reviews/review.css" "$out/static/review.css"
ln -s "$here/proposal.css" "$out/static/proposal.css"
for page in "$here"/pages/*.html; do
  ln -s "$page" "$out/$(basename "$page")"
done

if [ "${1:-}" != shots ]; then
  cd "$out"
  exec python3 -m http.server "$port" --bind 127.0.0.1
fi

(cd "$out" && exec python3 -m http.server "$port" --bind 127.0.0.1 >/dev/null 2>&1) &
server=$!
trap 'kill "$server" 2>/dev/null || true' EXIT
sleep 1
mkdir -p "$here/shots"
PORT="$port" node "$here/shot.js" "$here/shots" "${SCALE:-1}" "${2:-}"

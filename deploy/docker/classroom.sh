#!/usr/bin/env bash
# Install a user-provided Desktop app file without baking it into the image.
set -eu
if [ "$#" -ne 1 ] || [ ! -s "$1" ]; then
  echo 'Укажи путь к JSON клиента Google Desktop app.' >&2
  exit 1
fi
python3 - "$1" <<'PY'
import json
import sys
try:
    with open(sys.argv[1], encoding="utf-8") as file:
        client = json.load(file)["installed"]
    for field in ("client_id", "client_secret"):
        if not isinstance(client[field], str) or not client[field].strip():
            raise ValueError
except (KeyError, TypeError, ValueError, OSError):
    sys.exit("Нужен JSON клиента Google типа Desktop app. Настройки не изменены.")
PY
docker compose exec -T study-flow sh -ec '
  umask 077
  mkdir -p /data/config
  cd /data/config
  if test -e credentials.json || test -e study-flow-google-token.json; then
    echo "Настройки Google уже существуют. Файлы не изменены." >&2
    exit 1
  fi
  tmp=$(mktemp .credentials-XXXXXX)
  trap "rm -f -- $tmp" EXIT
  cat > "$tmp"
  ln "$tmp" credentials.json
' < "$1"
docker compose restart study-flow

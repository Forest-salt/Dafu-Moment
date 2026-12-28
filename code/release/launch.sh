#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
umask 077
dc=(docker compose --env-file runtime.env -p dafu-release -f compose.yaml)
if [[ ${1:-start} == stop ]]; then "${dc[@]}" stop; exit; fi
if [[ ! -f runtime.env ]]; then
  if [[ -n "$(docker volume ls -q --filter label=com.docker.compose.project=dafu-release)" ]]; then
    echo "Restore the original runtime.env for existing volumes." >&2
    exit 1
  fi
  for key in DB_PASSWORD JWT_SECRET AI_ENC_KEY MINIO_PASSWORD FZU_CAS_INITIAL_PASSWORD; do
    printf '%s=%s\n' "$key" "$(openssl rand -hex 32)"
  done > runtime.env
fi
sha256sum -c SHA256SUMS
docker load -i services.tar
docker load -i app.tar
"${dc[@]}" up --no-build -d --wait --wait-timeout 420 mysql redis minio matting
if [[ ! -f .seeded ]]; then
  "${dc[@]}" run --rm --no-deps seed >/dev/null
  "${dc[@]}" run --rm --no-deps seed node enrich.cjs --apply
  touch .seeded
fi
"${dc[@]}" up --no-build -d --wait --wait-timeout 180
"${dc[@]}" ps
echo "http://127.0.0.1:${DAFU_PORT:-8095}/"

#!/usr/bin/env bash
# Deploys the latest main on the server: pull, rebuild, restart. Migrations run when the appserver starts.
# Usage (on the VM, from anywhere): ~/vighnax/deploy/deploy.sh
set -euo pipefail

cd "$(dirname "$0")/.."

if [ ! -f deploy/.env ]; then
  echo "deploy/.env is missing: cp deploy/env.prod.example deploy/.env and fill it in." >&2
  exit 1
fi

if grep -q '^APPLY_SUBMITENABLED=true' deploy/.env; then
  echo "Warning: APPLY_SUBMITENABLED=true, real submission is allowed on this server." >&2
fi

git pull --ff-only
docker compose build --pull
# the old worker must not pick up jobs the new release's migrations queue
docker compose stop worker
docker compose up -d --remove-orphans
docker image prune -f >/dev/null
# every build leaves layers behind (21 GB in 12 days): keep the newest few GB, which make the next build fast
docker builder prune -af --max-used-space "${BUILD_CACHE_KEEP:-4GB}" >/dev/null
docker compose ps
echo "Deployed $(git rev-parse --short HEAD). Logs: docker compose logs -f worker"

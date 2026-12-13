#!/bin/sh
# Updates the site to the latest commit of main on GitHub.
#
# Run by bzi-webhook (git.arnaudmorin.fr/arnaud/bzi-webhook) after each
# push to main, or by hand:
#   /root/ratelmenuiserie/deploy/deploy.sh
#
# If the build fails (for example a mistake in a YAML file), the running
# site is left untouched.
set -eu

cd "$(dirname "$0")/.."
BRANCH="${DEPLOY_BRANCH:-main}"

# One deployment at a time.
exec 9>/tmp/ratelmenuiserie-deploy.lock
flock 9

echo "== $(date -Is) deploying $BRANCH"
git fetch --quiet origin "$BRANCH"
# This checkout only mirrors GitHub: local changes are discarded.
git reset --quiet --hard "origin/$BRANCH"
echo "commit: $(git log -1 --format='%h %an: %s')"

docker compose build --pull
docker compose up -d --remove-orphans

# Wait for the new container to answer.
for i in 1 2 3 4 5 6 7 8 9 10; do
  if curl -fsS -o /dev/null http://127.0.0.1:8096/healthz; then
    # Remove the previous images of this site only.
    docker image prune -f --filter label=site=ratelmenuiserie >/dev/null
    echo "== deployed"
    exit 0
  fi
  sleep 1
done
echo "== the new container does not answer: see 'docker compose logs'" >&2
exit 1

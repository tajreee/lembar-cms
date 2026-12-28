#!/usr/bin/env bash
# Checks one built image: sign-in, publishing, the panel, backup, and data after a restart.
set -Eeuo pipefail
docker() { MSYS_NO_PATHCONV=1 command docker "$@"; } # keeps container paths intact in Git Bash

image=${1:?Usage: smoke-test.sh IMAGE}
name="lembar-smoke-$$"
password="smoke-$RANDOM$RANDOM"
work=$(mktemp -d)

finish() {
    status=$?
    [[ $status == 0 ]] || docker logs "$name" 2>&1 | tail -n 40 || true
    docker rm -f "$name" >/dev/null 2>&1 || true
    docker volume rm "$name" >/dev/null 2>&1 || true
    rm -rf -- "$work"
    exit "$status"
}
trap finish EXIT

wait_healthy() {
    for _ in $(seq 1 30); do
        [[ $(docker inspect --format '{{.State.Health.Status}}' "$name") == healthy ]] && return
        sleep 1
    done
    echo 'The container did not become healthy.' >&2
    return 1
}

docker volume create "$name" >/dev/null
CMS_OWNER_PASSWORD=$password docker run --rm --env CMS_OWNER_PASSWORD --volume "$name:/data" "$image" init-owner
docker run --detach --name "$name" --volume "$name:/data" --publish 127.0.0.1::8080 --env CMS_COOKIE_SECURE=false \
    --read-only --tmpfs /tmp --cap-drop ALL --security-opt no-new-privileges "$image" >/dev/null
wait_healthy
base="http://$(docker port "$name" 8080/tcp | head -n 1)"

grep -q '<div id="app">' <<< "$(curl -fsS "$base/")"
[[ $(curl -s -o /dev/null -w '%{http_code}' "$base/api/owner/articles") == 401 ]]
curl -fsS -c "$work/jar" -H 'Content-Type: application/json' -d "{\"password\":\"$password\"}" "$base/api/owner/session"
curl -fsS -b "$work/jar" -H 'Content-Type: application/json' \
    -d '{"title":"Smoke test","body_md":"Body","status":"publish"}' "$base/api/owner/articles" >/dev/null
grep -q '"body_md":"Body"' <<< "$(curl -fsS "$base/api/articles/smoke-test")"
docker exec "$name" cms backup

docker restart "$name" >/dev/null
wait_healthy
base="http://$(docker port "$name" 8080/tcp | head -n 1)"
grep -q '"body_md":"Body"' <<< "$(curl -fsS "$base/api/articles/smoke-test")"
echo "Smoke test passed: $image"

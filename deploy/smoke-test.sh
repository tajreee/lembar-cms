#!/usr/bin/env bash
# Checks one built image with the real compose.yaml: a new database, sign-in,
# publishing, the panel, AI access, data after a restart, and restoring a backup.
set -Eeuo pipefail

image=${1:?Usage: smoke-test.sh IMAGE}
source=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd -P)
name="lembar-smoke-$$"
password="smoke-$RANDOM$RANDOM"
work=$(mktemp -d)
export COMPOSE_PROJECT_NAME=$name # replaces the name in compose.yaml, also inside backup.sh

compose() {
    docker compose --project-directory "$work" --env-file "$work/db.env" --env-file "$work/current.env" \
        -f "$work/compose.yaml" -f "$work/smoke.yaml" "$@"
}

finish() {
    status=$?
    [[ $status == 0 ]] || compose logs --tail 40 2>&1 || true
    compose down --timeout 2 >/dev/null 2>&1 || true
    docker volume rm "$name" >/dev/null 2>&1 || true
    rm -rf -- "$work"
    exit "$status"
}
trap finish EXIT

# The same files as on the server, with a separate volume and a free port.
cp -- "$source/compose.yaml" "$source/deploy/backup.sh" "$work/"
printf 'IMAGE_REF=%s\nBIND_ADDRESS=127.0.0.1\nHTTP_PORT=0\n' "$image" > "$work/current.env"
printf 'POSTGRES_PASSWORD=%s\n' "smoke$RANDOM$RANDOM" > "$work/db.env"
printf 'services:\n  cms:\n    environment:\n      CMS_COOKIE_SECURE: "false"\nvolumes:\n  db:\n    name: %s\n' "$name" > "$work/smoke.yaml"

start() {
    compose up --detach --wait --wait-timeout 90 --pull missing --quiet-pull 2>&1 | tail -n 5
    base="http://$(compose port cms 8080)"
}
login() {
    curl -s -o /dev/null -w '%{http_code}' -c "$work/jar" -H 'Content-Type: application/json' \
        -d "{\"password\":\"$password\"}" "$base/api/owner/session"
}
published() { grep -q '"body_md":"Body"' <<< "$(curl -fsS "$base/api/articles/smoke-test")"; }

docker volume create "$name" >/dev/null
start
grep -q '<div id="app">' <<< "$(curl -fsS "$base/")"
[[ $(login) == 401 ]] # nobody can sign in before the owner exists
CMS_OWNER_PASSWORD=$password docker exec --env CMS_OWNER_PASSWORD "$name-cms-1" cms init-owner
[[ $(curl -s -o /dev/null -w '%{http_code}' "$base/api/owner/articles") == 401 ]]
[[ $(login) == 204 ]]
curl -fsS -b "$work/jar" -H 'Content-Type: application/json' \
    -d '{"title":"Smoke test","body_md":"Body","status":"publish"}' "$base/api/owner/articles" >/dev/null
published

# An API token can write a draft and nothing else opens /mcp.
mcp() {
    curl -s "$@" -H 'Content-Type: application/json' -H 'Accept: application/json, text/event-stream' "$base/mcp" -d \
        '{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"create_draft","arguments":{"title":"From AI","body_md":"Draft","summary":""}}}'
}
token=$(curl -fsS -b "$work/jar" -H 'Content-Type: application/json' -d '{"name":"Smoke"}' "$base/api/owner/tokens" | sed 's/.*"token":"\([^"]*\)".*/\1/')
[[ $(mcp -b "$work/jar" -o /dev/null -w '%{http_code}') == 401 ]]
grep -q '"status":"draft"' <<< "$(mcp -H "Authorization: Bearer $token")"
[[ $(curl -s -o /dev/null -w '%{http_code}' "$base/api/articles/from-ai") == 404 ]]

# Dump, delete the article, then bring it back from the dump.
bash "$work/backup.sh"
curl -fsS -b "$work/jar" -X DELETE "$base/api/owner/articles/1"
[[ $(curl -s -o /dev/null -w '%{http_code}' "$base/api/articles/smoke-test") == 404 ]]
compose stop cms 2>/dev/null
compose exec -T db pg_restore -U cms -d cms --clean --if-exists --single-transaction < "$(ls "$work"/backups/cms-*.dump)"

# New containers on the same volume, as after an update.
compose down --timeout 10 2>/dev/null
start
published
echo "Smoke test passed: $image"

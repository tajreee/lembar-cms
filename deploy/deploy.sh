#!/usr/bin/env bash
# Runs on the server. Backs up the articles, starts the new image, and returns
# to the previous one when the new image does not become healthy. The first run
# also creates the database volume and its password.
set -Eeuo pipefail
umask 077

die() { printf 'Deploy error: %s\n' "$*" >&2; exit 1; }

[[ $# == 3 ]] || die 'Usage: deploy.sh IMAGE@sha256:DIGEST BIND_ADDRESS HTTP_PORT'
image_ref=$1 bind_address=$2 http_port=$3
[[ $image_ref =~ ^[a-z0-9.-]+(:[0-9]+)?(/[a-z0-9._-]+)+@sha256:[0-9a-f]{64}$ ]] || die 'The image must be pinned to a sha256 digest.'
[[ $bind_address =~ ^[0-9]{1,3}(\.[0-9]{1,3}){3}$ ]] || die 'The bind address must be IPv4.'
if [[ ! $http_port =~ ^[1-9][0-9]{0,4}$ ]] || (( http_port > 65535 )); then die 'The port must be between 1 and 65535.'; fi

root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)
cd -- "$root"
[[ -f incoming-compose.yaml ]] || die 'incoming-compose.yaml is missing.'
exec 9>.deploy.lock
flock -w 300 9 || die 'Another deployment is still running.'
docker info >/dev/null 2>&1 || die "The user $(id -un) cannot use Docker. See docs/DEPLOYMENT.md."

# The password works only with the volume it was created with, so a missing half
# is an accident to repair, not a reason to start again with an empty database.
volume=lembar-cms-db
if docker volume inspect "$volume" >/dev/null 2>&1; then
    [[ -f db.env ]] || die "The volume $volume exists, but $root/db.env with its password is missing."
else
    [[ ! -f current.env ]] || die "The volume $volume is missing on a server that was already deployed. See docs/DEPLOYMENT.md."
    if [[ ! -f db.env ]]; then
        printf 'POSTGRES_PASSWORD=%s\n' "$(od -An -N24 -tx1 /dev/urandom | tr -d ' \n')" > db.env
    fi
    docker volume create "$volume" >/dev/null
fi

compose() {
    local env_file=$1 file=$2
    shift 2
    env -u IMAGE_REF -u BIND_ADDRESS -u HTTP_PORT -u POSTGRES_PASSWORD \
        docker compose --project-directory "$root" --env-file db.env --env-file "$env_file" -f "$file" "$@"
}

printf 'IMAGE_REF=%s\nBIND_ADDRESS=%s\nHTTP_PORT=%s\n' "$image_ref" "$bind_address" "$http_port" > incoming.env
compose incoming.env incoming-compose.yaml config --quiet
compose incoming.env incoming-compose.yaml pull

had_current=false
if [[ -f current.env && -f compose.yaml ]]; then
    had_current=true
    bash backup.sh || die 'Backup failed. Nothing was changed.'
fi

if ! compose incoming.env incoming-compose.yaml up -d --pull never --wait --wait-timeout 120; then
    compose incoming.env incoming-compose.yaml logs --tail 40 >&2 || true
    if [[ $had_current == true ]]; then
        compose current.env compose.yaml up -d --wait --wait-timeout 120 || die 'The new image failed and so did the rollback.'
        die 'The new image failed. The previous image is running again.'
    fi
    compose incoming.env incoming-compose.yaml down || true
    die 'The first deployment failed.'
fi

if [[ $had_current == true ]]; then
    cp -- current.env previous.env
    cp -- compose.yaml previous-compose.yaml
fi
mv -f -- incoming.env current.env
mv -f -- incoming-compose.yaml compose.yaml
printf 'Deployed: %s\n' "$image_ref"

#!/usr/bin/env bash
# Writes a dump of the running database to backups/ and keeps the ten newest.
set -Eeuo pipefail
umask 077

root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)
cd -- "$root"
db() {
    env -u IMAGE_REF -u BIND_ADDRESS -u HTTP_PORT -u POSTGRES_PASSWORD \
        docker compose --project-directory "$root" --env-file db.env --env-file current.env -f compose.yaml exec -T db "$@"
}

mkdir -p backups
file="backups/cms-$(date -u +%Y%m%dT%H%M%SZ).dump"
trap 'rm -f -- "$file.part"' EXIT
db pg_dump -U cms -d cms --format=custom > "$file.part"
db pg_restore --list < "$file.part" > /dev/null # the dump must be readable
mv -- "$file.part" "$file"

dumps=(backups/cms-*.dump) # sorted by name, so the oldest comes first
for (( i = 0; i < ${#dumps[@]} - 10; i++ )); do rm -- "${dumps[i]}"; done
printf 'Backup: %s/%s\n' "$root" "$file"

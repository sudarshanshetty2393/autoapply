#!/usr/bin/env bash
# Nightly database backup, checked end to end: dump the database, store the dump in B2, fetch it back, and restore
# it into a scratch database to prove it restores. A failure exits non-zero and is reported to Sentry.
# Runs from the jobstride-backup systemd timer (deploy/systemd/); run it by hand any time: ~/vighnax/deploy/backup.sh
set -euo pipefail

cd "$(dirname "$0")/.."

DIR=${BACKUP_DIR:-/var/backups/jobstride} # local copies, kept KEEP_LOCAL_DAYS days
KEEP_LOCAL_DAYS=${KEEP_LOCAL_DAYS:-3}
SCRATCH=restore_check
stamp=$(date -u +%F-%H%M)
dump="$DIR/$stamp.dump"
check="$DIR/check.dump"

# the app image runs as its own user: run it as the owner of DIR so it can read and write the dumps
app() { docker compose run --rm --no-deps -T --user "$(id -u):$(id -g)" -v "$DIR:/backups" appserver "$@"; }
psql_in() { docker compose exec -T db sh -c "psql -v ON_ERROR_STOP=1 -U \"\$DB_DBUSER\" -d $1 -Atc \"$2\""; }
fail() {
  echo "backup failed: $1" >&2
  app backup fail "$1" >/dev/null 2>&1 || true
  exit 1
}

mkdir -p "$DIR"

# 1. dump (custom format: compressed, restorable table by table)
docker compose exec -T db sh -c 'pg_dump -Fc -U "$DB_DBUSER" "$DB_DBNAME"' >"$dump" || fail "pg_dump failed"

# 2. store it in B2 (the command reports its own failures)
app backup save "/backups/$stamp.dump" || exit 1

# 3. fetch the latest back from B2: it must be byte for byte what was dumped
app backup fetch latest /backups/check.dump || exit 1
cmp -s "$dump" "$check" || fail "the dump fetched from B2 differs from the one stored"

# 4. restore it into a scratch database and compare it with the live one
docker compose exec -T db sh -c "dropdb --if-exists -U \"\$DB_DBUSER\" $SCRATCH && createdb -U \"\$DB_DBUSER\" $SCRATCH" ||
  fail "could not create the scratch database"
docker compose exec -T db sh -c "pg_restore --no-owner --exit-on-error -U \"\$DB_DBUSER\" -d $SCRATCH" <"$check" ||
  fail "pg_restore failed"

tables="select count(*) from information_schema.tables where table_schema = 'public'"
live_tables=$(psql_in '"$DB_DBNAME"' "$tables")
restored_tables=$(psql_in $SCRATCH "$tables")
[ "$live_tables" = "$restored_tables" ] || fail "restored $restored_tables tables, the live database has $live_tables"

summary=""
for t in users companies jobs migrations; do
  live=$(psql_in '"$DB_DBNAME"' "select count(*) from $t")
  restored=$(psql_in $SCRATCH "select count(*) from $t")
  # rows can arrive between the dump and now; a restore that lost a table's rows is a failure
  if [ "$live" -gt 0 ] && [ "$restored" -eq 0 ]; then fail "table $t came back empty ($live rows live)"; fi
  summary="$summary $t=$restored"
done

# 5. tidy up: the scratch database and local copies older than KEEP_LOCAL_DAYS (B2 keeps its own, see docs/deploy.md)
docker compose exec -T db sh -c "dropdb -U \"\$DB_DBUSER\" $SCRATCH"
rm -f "$check"
find "$DIR" -name '*.dump' -mtime +"$KEEP_LOCAL_DAYS" -delete

echo "backup ok: $stamp.dump ($(du -h "$dump" | cut -f1)), restored $restored_tables tables:$summary"

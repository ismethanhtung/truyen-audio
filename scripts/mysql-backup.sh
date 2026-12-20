#!/bin/sh
set -eu
umask 077
mkdir -p /backups/mysql
export MYSQL_PWD="$DB_PASSWORD"
backup() {
  file="/backups/mysql/$1-$(date -u +%Y%m%d-%H%M%S).sql.gz"
  set -o pipefail
  mysqldump -h db -u "$DB_USER" --single-transaction --quick --hex-blob --no-tablespaces --set-gtid-purged=OFF --max-allowed-packet=128M "$DB_NAME" | gzip -1 > "$file.tmp"
  gzip -t "$file.tmp"
  mv "$file.tmp" "$file"
  echo "$file"
}
if [ "${1:-}" = manual ]; then backup manual; exit; fi
while :; do
  backup auto
  ls -1t /backups/mysql/auto-*.sql.gz | tail -n +17 | while read -r old; do rm -f "$old"; done
  sleep 10800
done

#!/usr/bin/env bash
set -euo pipefail

# Langkah 10 butir 10: Prosedur pencadangan basis data harian dengan retensi 7 hari
BACKUP_DIR="/var/backups/pemweb2"
TANGGAL=$(date +"%Y%m%d_%H%M%S")
DB_USER="${DB_USER:-pemweb2_user}"

mkdir -p "$BACKUP_DIR"

for DB_NAME in prakpemweb2 pemweb2_fiber; do
  FILE_OUT="$BACKUP_DIR/${DB_NAME}_${TANGGAL}.sql.gz"
  mysqldump --single-transaction --routines --triggers -u "$DB_USER" "$DB_NAME" | gzip > "$FILE_OUT"
  echo "Backup selesai: $FILE_OUT"
done

# Hapus cadangan lebih lama dari 7 hari
find "$BACKUP_DIR" -type f -name "*.sql.gz" -mtime +7 -delete

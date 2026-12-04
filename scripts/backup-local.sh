#!/bin/sh
# Shiapedia - Developed by lex0de (lex0de@tuta.com)
# shiapedia/scripts/backup-local.sh

set -eu
umask 077

backup_binary=${SHIAPEDIA_BIN:-"$HOME/bin/shiapedia"}
backup_output_dir=${SHIAPEDIA_BACKUP_DIR:-"$HOME/.local/share/shiapedia-backups"}
export SHIAPEDIA_DATA_DIR=${SHIAPEDIA_DATA_DIR:-"$HOME/.local/share/shiapedia-production"}

if [ ! -x "$backup_binary" ]; then
	printf 'Shiapedia executable unavailable at %s\n' "$backup_binary" >&2
	exit 1
fi

backup_stamp=$(date -u +%Y%m%dT%H%M%SZ)
mkdir -p "$backup_output_dir"
exec "$backup_binary" backup --output "$backup_output_dir/$backup_stamp" --label "Operator local backup" --timeout 3m

#!/bin/sh
# Salafipedia - Developed by lex0de (lex0de@tuta.com)
# salafipedia/scripts/backup-local.sh

set -eu
umask 077

backup_binary=${SALAFIPEDIA_BIN:-"$HOME/bin/salafipedia"}
backup_output_dir=${SALAFIPEDIA_BACKUP_DIR:-"$HOME/.local/share/salafipedia-backups"}
export SALAFIPEDIA_DATA_DIR=${SALAFIPEDIA_DATA_DIR:-"$HOME/.local/share/salafipedia-production"}

if [ ! -x "$backup_binary" ]; then
	printf 'Salafipedia executable unavailable at %s\n' "$backup_binary" >&2
	exit 1
fi

backup_stamp=$(date -u +%Y%m%dT%H%M%SZ)
mkdir -p "$backup_output_dir"
exec "$backup_binary" backup --output "$backup_output_dir/$backup_stamp" --label "Operator local backup" --timeout 3m

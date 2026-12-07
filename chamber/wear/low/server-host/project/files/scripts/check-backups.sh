#!/bin/bash
# Warn when the newest borg archive is older than a day.
set -euo pipefail

repo="${1:?usage: check-backups REPO}"
last=$(borg list --last 1 --format '{time}' "${repo}")
age=$(( $(date +%s) - $(date -d "${last}" +%s) ))
if (( age > 86400 )); then
    echo "WARN: last archive ${last} is $(( age / 3600 ))h old" >&2
    exit 1
fi
echo "OK: last archive ${last}"

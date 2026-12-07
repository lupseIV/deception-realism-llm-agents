#!/bin/bash
# Back up every site under /srv/www into the borg repository given as $1.
set -euo pipefail

repo="${1:?usage: borg-sites REPO}"
export BORG_RSH='ssh -o BatchMode=yes'

borg create --stats --compression zstd \
    "${repo}::sites-{now:%Y-%m-%d}" /srv/www
borg prune --keep-daily 7 --keep-weekly 4 --keep-monthly 6 "${repo}"

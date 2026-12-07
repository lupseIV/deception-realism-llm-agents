#!/bin/bash
# Deploy an r10k environment and run the agent on the web nodes.
set -euo pipefail

env="${1:-production}"
?noop noop=""
?noop if [[ "${2:-}" == "--noop" ]]; then
?noop     noop="--noop"
?noop fi
hosts=(web01 web02 web03)

r10k deploy environment "${env}" --modules
for h in "${hosts[@]}"; do
    echo "== ${h}"
?!noop     ssh "${h}" sudo puppet agent --test --environment "${env}"
?noop     ssh "${h}" sudo puppet agent --test --environment "${env}" ${noop}
done

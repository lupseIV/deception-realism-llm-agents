# puppet-control

Puppet control repository for the hosting fleet, deployed with r10k.

- `manifests/site.pp`: node classification
?web - `site/profile/manifests/web.pp`: nginx and the shared vhost
?deploy - `scripts/deploy.sh`: deploy an environment and run the agent on the web nodes
?deploy
?deploy Run `make check` before pushing.
?noop Run `scripts/deploy.sh production --noop` first to see what changes.
?restore
?restore Restoring a site from borg: see `restore-site.md` in the runbooks.

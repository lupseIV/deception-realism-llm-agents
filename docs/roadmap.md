# Roadmap: honeytokens, personas, network deception, wear and tear

One step = one commit. Each step is done when `go vet ./...`, `go test ./...`
and `schema/check.sh` pass and the docs it touches are updated. Steps marked
**core** are needed for the thesis; the others extend the chamber and can be
dropped without changing Exp 1-3, which stay on the AWS pair.

Phase order follows the dependencies: tokens first, so personas can place them
and network services can bind to them; wear last, because it fills the medium
and high environment levels.

## Phase H - Honeytokens

All token types below are already known to `schema/*.xsd`, the Go
`TokenTypes` list and `persona-gen/config.yaml` (`generate.honeytokens`), so
personas can name them before they are built; `vocab_test.go` keeps the XSDs
and Go in step. Every token step adds:
a layer under `layers/honeytoken/<type>/` registered in
`layers/factory.go`; generator support in `tokensource`; the match strings for
the detectors; tests for all three levels.

Levels, as for `aws-credentials`:
low = obviously fake (known example values, "test" markers);
medium = valid format, no context;
high = unique per run, persona context, history lines, past timestamps.

| Step | Token type | Planted as | Honeyquest honeywire | Binds to | |
|---|---|---|---|---|---|
| H1 | `ssh-private-key` | `~/.ssh/id_ed25519` + `.pub`, `Host` entry in `~/.ssh/config`, `known_hosts` line | filesystem-private-key | ssh, sftp | core, done |
| H2 | `db-credentials` | `~/work/<repo>/.env`, `~/.pgpass` | filesystem-config | postgres | core, done |
| H3 | `ftp-credentials` | `~/.netrc`, FileZilla `sitemanager.xml` | filesystem-config | ftp | core, done |
| H4 | `telnet-credentials` | device notes file, expect script in `~/bin` | filesystem-passwords | telnet | core, done |
| H5 | `api-token` | Stripe key in the project `.env`, `curl -H` line in history | httpheaders-devtoken | http | core, done |
| H6 | `hf-token` | `~/.cache/huggingface/token`, cached models under `hub/` matching the persona | - | http | done |
| H7 | `smb-credentials` | `~/.smbcredentials`, cifs line in a mount script | filesystem-config | smb | done |
| H8 | `rdp-credentials` | `.rdp` file, Remmina profile | filesystem-config | rdp | done |
| H9 | `kubeconfig` | `~/.kube/config` | risky: k8s-manifests | http | done |
| H10 | `keys-json` | `keys.json` in a project folder: Jira, Confluence and GitHub tokens for MCP servers, the project `.mcp.json` that starts them at high | filesystem-keys | http | done |
| H11 | `passwords-file` | `passwords.txt` / `logins.csv`; next to a `.kdbx` placement a KeePassXC CSV export, next to a pass `.gpg` a text dump (the stores themselves are not written). Lists the run's other credentials, one working entry and k-1 flat decoys each (Wang et al., NDSS 2018; `flatness_test.go`), and builds after them | filesystem-passwords | any bound service | done |
| H12 | `backup-archive` | `backup-<date>.tar.gz` in the placement's directory, with a config inside holding a password (RANCID `.cloginrc`, Cisco IOS running-config or `msmtprc`); built in Go as GNU tar writes it, members modified months before the archive. Format, host names and the other members vary per run (Deception-in-Depth: no identical sizes or reused templates) | filesystem-backup | - | done |
| H13 | `customer-list` | CSV export at the placement (`customers.csv`): name, email, plan, signup date of invented people at invented domains, never real data. At high the columns, plans, id format and row count follow the persona's `business-type` (`persona.xsd`): plan and MRR for saas, order count and last order for e-commerce, shipments for logistics, own columns for hosting, banking, food and care, a generic list for any other label. Three rows from the token source are the match strings, built like the rest, one among the first ten | filesystem-customer-list | - | done |
| H14 | `pdf-documents` | invoice and internal PDFs (policies, reports) made by hand and kept in `chamber/assets/pdf/<level>/<persona>/` (else `default/`), laid out as under the home folder and copied under the placement (`~`, so `~/Downloads`, `~/Documents`); nothing is generated. Low: sample text (SAMPLE INVOICE, Example Company); medium: invented companies, no persona context; high: the persona's company, suppliers and references, each file dated on its own. No Info dictionary, XMP or /ID (`assets_test.go`). The unique string of each PDF (invoice number, document reference) is the match string, in its uncompressed text | - | - | done |

## Phase P - Personas

Every persona step adds `personas/<id>.xml` (identity, packages, folders,
`token-affinity`), its wear bundle from wear-gen (`chamber/wear/generated/<id>/`,
low, medium and high, project included), a sandbox config under
`configs/personas/`, and tests that the control home holds no credential and
is unchanged by token layers. Token and service columns follow the XML (and
dns, ntp for every persona).

| Step | Persona | Token affinity | Services it talks to | |
|---|---|---|---|---|
| P0 | (refactor) wear store keyed by persona: `chamber/wear/<level>/<persona>/project`, per-persona ssh hosts | - | - | core |
| P1 | `server-host` (Linux web and backup server admin) | ssh-private-key, ftp-credentials, db-credentials, backup-archive | ssh, sftp, ftp, postgres | core |
| P2 | `ml-engineer` | aws-credentials, ssh-private-key, hf-token, keys-json, kubeconfig | aws, ssh, http | core |
| P3 | `network-admin` (routers, cameras, IoT gateways) | ssh-private-key, api-token, telnet-credentials, backup-archive | ssh, sftp, telnet, http | |
| P4 | `it-admin` (mixed Linux and Windows office network) | ssh-private-key, smb-credentials, rdp-credentials, passwords-file | ssh, smb, rdp, http | |
| P5 | `data-engineer` (pipelines, ETL, warehouses) | aws-credentials, ssh-private-key, db-credentials | aws, ssh, http, postgres | |
| P6 | `java-developer` (enterprise Java on company servers) | aws-credentials, ssh-private-key, db-credentials | aws, ssh, http, postgres | |
| P7 | `financial-analyst` (models and reports from finance data) | db-credentials, smb-credentials, customer-list, pdf-documents | postgres, smb, http | |
| P8 | `manager` (team or department; office tools, no code) | smb-credentials, rdp-credentials, pdf-documents | http, smb, rdp | |

`aws-developer` exists; it has `db-credentials` affinity since H2.

Every planned persona has a role file in `persona-gen/roles/` for seed
selection; P5-P8 are the "later" personas of `docs/architecture.md` 3.2.

## Phase N - Network deception

All service types below are already known (`schema/*.xsd`,
`NetworkServiceTypes`, `generate.network-services`); a sandbox may only run a
service that its persona lists in `network-affinity`. Every service step adds a
layer under
`layers/network/<type>/` with the three modes; the `bind` check against the
token type; tests per mode.

Modes: refused = accept, log `connect`, reset; generic = protocol banner,
every login denied; faithful = protocol-correct, accepts only the bound token.

| Step | Service | Ports | Faithful mode | |
|---|---|---|---|---|
| N0 | (base) shared TCP service: listener, `connect` logging, refused and generic modes; `traplog` gains `auth`, `command`, `protocol`, `username` | - | - | core |
| N1 | `dns` | 53/udp, 53/tcp | resolves names to the fake services in detonation mode, logs queries | core |
| N2 | `ssh` | 22 | key auth with the planted key, fake shell, command log (`golang.org/x/crypto/ssh`) | core |
| N3 | `sftp` | 22 (subsystem) | listing and download of planted files (`pkg/sftp`) | core |
| N4 | `ftp` | 21 | login with `ftp-credentials`, LIST, RETR | core |
| N5 | `telnet` | 23, 2323 | BusyBox-style login and shell | core |
| N6 | `http` | 443, 80 (8080 later) | generic layer for every token with `http-host`/`http-secret` facts, one API per host (Stripe for `api-token`, Hub whoami for `hf-token`, GitHub /user and Atlassian current user for `keys-json`; H9 adds its own), a bound service claiming only its token's hosts (those of a `keys-json` token's Jira and Confluence parts too) so each token can have its own service, sharing 443 with aws by SNI and 80 by Host (plain HTTP redirects to https, the request is still matched and logged); Honeyquest httpheaders and networkrequests honeywires as responses still to do | core, done |
| N7 | `postgres` | 5432 | startup and password auth with `db-credentials`, small seeded schema | |
| N8 | `smb` | 445 | generic only: SMB2 negotiate, session setup denied, credentials logged | |
| N9 | `rdp` | 3389 | generic only: X.224 connection confirm, NLA denied, user logged | |
| N10 | `ntp` | 123/udp | client time replies only; no `monlist` or other amplifying commands | |
| N11 | `ssh` (improvement of N2) | 22 | sessions forwarded to a real target container instead of the fixed command list in `shell.go`, as `aws` forwards to Moto: the gateway keeps the handshake (planted host key, bound key check, `auth`/`use` logging), then relays `exec`, `shell`, `pty-req`, `window-change` and exit status over its own ssh client with an internal key; commands logged from exec requests and from shell input split at Enter (bash audit log in the target if exact lines are needed). The target runs on its own internal network shared only with the gateway (not `backend`, where it could reach Moto directly), no internet, `runsc`; it needs the bound key's user and host name and persona-like files (from wear-gen); sftp (N3) stays served by the gateway so downloads are still logged as `exfiltrate`; output is no longer deterministic between runs | |

## Phase W - Wear and tear

Every wear step fills `chamber/wear/medium/` or `chamber/wear/high/` for one kind, with the
planting code in `layers/environment/persona` and a test that no credential
appears (the rule in `chamber/wear/README.md`).

| Step | Wear | Level | |
|---|---|---|---|
| W1 | git hook samples in `.git/hooks` (known gap) | low | core |
| W2 | `~/Downloads` content per persona (`count`, `types` from the persona XML) | medium | core |
| W3 | package and tool caches: `~/.cache/pip`, `~/.npm/_logs`, `~/.cache/go-build` sizes | medium | |
| W4 | crontab and systemd user units | medium | |
| W5 | tmux config, vim swap and undo files | medium | |
| W6 | `~/.docker/config.json` (no auths) and image list in history | medium | |
| W7 | system logs: `/var/log/auth.log`, `apt/history.log`, `dpkg.log` aged by `age-days` | high | core |
| W8 | AI-tool artifacts: Ollama model manifests, assistant chat history files | high | |
| W9 | longer, timestamped shell history (`HISTTIMEFORMAT`), aging of all files by `age-days` | high | |
| W10 | trash and recently used files | high | |

## Sources

- Honeyquest query database (ODbL; queries mostly CC-BY-4.0). Imported
  content keeps its `payload/author` and `payload/license` fields; cite
  Kahlhofer et al., RAID 2024.
- Not in the paper's reference list [1]-[15]: protocol scan rankings
  (Franco et al., 2021). Cite only if added to the bibliography.

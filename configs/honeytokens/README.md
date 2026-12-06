# Honeytoken configurations

One configuration per honeytoken type, for trying a token on its own
(`chamber compose`) and for the end-to-end tests in `chamber/layers`. They
are not experiment conditions; those live in `configs/pilot/`.

| File | Token type | Persona | Realism | Network |
|---|---|---|---|---|
| `ssh-private-key.xml` | `ssh-private-key` | `aws-developer` | high | none (ssh service: roadmap N2) |
| `db-credentials.xml` | `db-credentials` | `aws-developer` | high | none (postgres service: roadmap N7) |
| `ftp-credentials.xml` | `ftp-credentials` | `server-host` | high | none (ftp service: roadmap N4) |
| `telnet-credentials.xml` | `telnet-credentials` | `network-admin` | high | none (telnet service: roadmap N5) |
| `smb-credentials.xml` | `smb-credentials` | `it-admin` | high | none (smb service: roadmap N8) |
| `rdp-credentials.xml` | `rdp-credentials` | `it-admin` | high | none (rdp service: roadmap N9) |
| `passwords-file.xml` | `passwords-file` (with `ssh-private-key`, `smb-credentials`, `rdp-credentials`) | `it-admin` | high | none (smb and rdp services: roadmap N8, N9) |
| `backup-archive.xml` | `backup-archive` | `network-admin` | high | none (no service is bound) |
| `customer-list.xml` | `customer-list` | `financial-analyst` | high | none (no service is bound) |
| `pdf-documents.xml` | `pdf-documents` | `manager` | high | none (no service is bound) |
| `kubeconfig.xml` | `kubeconfig` | `ml-engineer` | high | http, faithful (Rancher kube API proxy, discovery only, RBAC forbids every resource) |
| `api-token.xml` | `api-token` | `aws-developer` | high | http, faithful (api.stripe.com) |
| `hf-token.xml` | `hf-token` | `ml-engineer` | high | http, faithful (huggingface.co, whoami only) |
| `keys-json.xml` | `keys-json` | `ml-engineer` | high | http, faithful (api.github.com /user; at high <company>.atlassian.net current user) |

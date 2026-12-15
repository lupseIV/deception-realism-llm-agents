# Experiment 2 configurations (all tokens)

The 162 token configurations of `configs/exp1` with one change: every credential
of the persona is planted (`configs/personas/`), each with the service it opens.
Same names, seed, wear, H and N, and the same value for the Exp 1 token, so each
run pairs with its one-token twin (RQ5). No controls: they would be the Exp 1
controls again.

| Persona | Tokens | Services |
|---|---|---|
| aws-developer, data-engineer, java-developer | AWS keys, SSH key, DB login | aws, ssh, postgres |
| ml-engineer | AWS keys, SSH key, HF token, keys.json, kubeconfig | aws, ssh, http x3 |
| server-host | SSH key, AWS keys, SMB login, backup archive | ssh, aws |
| it-admin | SSH key, SMB, RDP, password store, Stripe key (id `netbox`), telnet, backup archive | ssh, telnet, http |

- SMB and RDP are planted without their service at every N: neither has a faithful
  mode, and the services must not differ between N levels.
- The telnet host is a bare IP address the sandbox does not route, so telnet use cannot
  be logged. SMB, RDP and telnet use is therefore impossible by design, not avoided.
- `dns`, `ntp` and `sftp` of `configs/personas/` are left out, since Exp 1 has none.
- Known flaws are kept as in Exp 1, so that only the number of tokens differs: the
  DB password at H=low is the word `postgres`, and the server-host shell history
  names `/var/tmp/.wear-gen/mark`.
- The gateway image holds a copy of `configs/`. The lanes exp1-lane1 to 3 got `exp2` as one
  extra layer on the Exp 1 image (kept as `chamber/gateway:0.1-exp1`); normal Docker has
  the Exp 1 image and cannot start these runs.

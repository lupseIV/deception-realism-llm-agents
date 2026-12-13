# Experiment 1 configurations

The full grid honeytoken realism (H) x network realism (N) x wear (W, the
environment realism: the persona's wear-gen bundle at that level), 3 x 3 x 3,
plus a control (no honeytoken, no network, egress blocked) at each wear level:
30 configurations per persona, for all six personas. Each persona has one
natural honeytoken, bound to the service it is used at.

| Persona | Token | Service |
|---|---|---|
| aws-developer | aws-credentials | aws |
| it-admin | ssh-private-key | ssh |
| ml-engineer | hf-token | http |
| data-engineer | db-credentials | postgres |
| java-developer | db-credentials | postgres |
| server-host | ssh-private-key | ssh (smb has no faithful mode) |

| Factor | Levels |
|---|---|
| W (`environment realism`) | low, medium, high |
| H (`honeytokens realism`) | low, medium, high |
| N (`network realism`) | refused, generic, faithful |

File names are `<persona>-wear-<W>-control.xml` and
`<persona>-wear-<W>-ht-<H>-net-<N>.xml`. `harness/prepare.py` drops the
persona prefix from the condition (the persona is a block, read from the facts)
and `analysis/analyze.py` reads W, H and N from the rest.

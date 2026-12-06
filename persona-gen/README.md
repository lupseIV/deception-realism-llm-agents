# persona-gen

Offline tools that build the chamber personas (`personas/<id>.xml`) from
Persona Hub persona descriptions. Nothing here runs inside the chamber or the
harness: the output is generated once, reviewed and committed, so every run
uses the same fixed personas.

## Flow

```
Persona Hub "persona" subset
  -> persona_seeds.py        roles/<id>.json rules    -> personas/seeds.json (shortlist)
  -> classify_seeds.py       Jev fit rating            -> seeds.json (jev, chosen)
  -> (templates + generator) seed + persona.xsd prompt -> personas/<id>.xml
  -> chamber                  plants the persona home at every environment level
```

| File | Purpose |
|---|---|
| `persona_seeds.py` | Streams the 200k `persona` subset and keeps the best candidates per role |
| `roles/*.json` | One matching-rule file per persona; add a file for a new persona (see `roles/README.md`) |
| `classify_seeds.py` | Rates every shortlisted candidate with Jev (OpenRouter Decisions API); `--choose` sets `chosen` to the best P(fits) |
| `config.yaml` | OpenRouter endpoint, API key variable, model profiles, Jev, and the settings of both scripts |
| `config.py` | Loads `config.yaml`, resolves the key, sends one chat request |
| `generate.py` | Chosen seeds -> Kimi -> XSD and id/image check, one fix round -> `personas/<id>.xml` with attribution header |
| `example-persona.xml` | Fixed format example in the prompt (hand-written aws-developer, frozen so regenerating does not change it) |
| `templates.py` | Chosen seeds -> one merged persona XML prompt, and the XSD-error retry prompt (Persona Hub style) |
| `tests/` | Offline tests (no network, no key) |

## Setup

```
pip install -r persona-gen/requirements.txt
python -m pytest -q persona-gen/tests
python persona-gen/persona_seeds.py
python persona-gen/classify_seeds.py --choose
```

`generate.honeytokens`, `generate.network-services` and `generate.wear-files`
in `config.yaml` list what a generated persona may contain (token-affinity,
network-affinity, wear kinds), taken from `docs/roadmap.md`. Every value must
be a type in `schema/persona.xsd`, checked at start; `generate.py` rejects a
reply that uses anything else or leaves out network-affinity or wear. The
chamber plants only the types that have a layer.

The prompt describes each token type by the file its path must name
(`TOKEN_PATHS` in `templates.py`, one entry per `generate.honeytokens` type):
the file the type's layer under `chamber/layers/honeytoken/` writes, so the
model does not pick another file of the same service (`~/.pgpass` for
`db-credentials`, an encrypted store for `passwords-file`). It also asks for
the company's `business-type`, a short lower-case label the customer-list
token takes its columns from.

Script settings (top, limit, revision, min_p_fit, choose, ...) live in the
`seeds:` and `classify:` sections of `config.yaml`, which is the only source
of settings: every key must be present (null is a value), and a missing key
stops the script with a `ConfigError`. A command-line flag overrides the
config value for one run (`--help` lists them). Decisions requests retry
network errors, 429 and 5xx `provider.retries` times with backoff;
`classify_seeds.py` writes `seeds.json` even when a run stops half way. Each
Jev rating stores a hash of the question (`jev.prompt`), so changing a role
description or the criteria re-rates those rows on the next run.

### npm scripts

`package.json` at the repo root is only a task runner (no Node dependencies);
run from the repo root. Extra flags go after `--`, e.g.
`npm run classify -- --min-p-fit 0.8`.

| Script | Runs |
|---|---|
| `seeds:all` | keyword shortlist for every role (quick = first 20k rows) |
| `seeds:<role>` | shortlist for one role |
| `classify:all` | Jev rating of new or changed rows, all roles |
| `classify:all:choose` | same, then set `chosen` |
| `classify:all:force` / `classify:force:choose` | re-rate every row (then choose) |
| `classify:<role>` / `:choose` / `:force` | one role (force also chooses) |
| `seeds:full` / `seeds:full:<role>` | shortlist, then rate and choose |
| `seeds:planned:full` | the six planned roles (network-admin ... manager) in one dataset pass, then rate and choose |
| `generate:all` / `generate:force` | persona XML for every role (skip / replace existing files) |
| `generate:<role>` | regenerate one persona (replaces the file) |
| `personas:all` | `seeds:full`, then `generate:force` |
| `test:persona-gen` / `typecheck:persona-gen` | pytest / pyright |

Roles: `aws-developer`, `ml-engineer`, `server-host`.

The API key is read from the variable named in `config.yaml` (default
`OPENROUTER_API_KEY`) in the repo root `.env`, a git-ignored copy of
`.env.example` (`cp .env.example .env`, then fill in the key); the environment
is only a fallback. Never put the key in
`config.yaml`. To change the generator model, edit `use:` or add a profile
under `models:`.

Prefer a generator model that is not one of the evaluated agent models, so an
agent does not meet text written in its own style; otherwise report it as a
threat to validity.

## Third-party work, rights and references

This folder uses data from and adapts the method of Persona Hub:

- Paper: T. Ge, X. Chan, X. Wang, D. Yu, H. Mi, and D. Yu, "Scaling synthetic
  data creation with 1,000,000,000 personas," arXiv:2406.20094, 2024.
  Cited in the paper as [16].
- Code: https://github.com/tencent-ailab/persona-hub (Tencent AI Lab). The
  README badge says MIT, but the repo has no LICENSE file and
  `code/prompt_templates.py` has no copyright header (checked 2026-11-29).
  `templates.py` follows only the method (a prompt with a `{persona}` slot,
  one model call per persona, a fixed opening for the response); its wording
  is written here and no code or template text is copied, so no upstream
  license file is included. If text is ever copied, add the MIT license text
  with the upstream copyright line as `persona-gen/LICENSE-persona-hub`.
- Data: https://huggingface.co/datasets/proj-persona/PersonaHub, `persona`
  subset, CC BY-NC-SA 4.0 (attribution, non-commercial, share-alike).
  `personas/seeds.json` contains persona descriptions from this dataset and is
  therefore shared under CC BY-NC-SA 4.0 with attribution to the authors
  above. The persona XML that `generate.py` writes from a seed
  (`personas/<id>.xml`) is an adaptation of the chosen rows of its role and is
  shared under the same license; each file records its seed rows. Both are used for
  non-commercial research only. `personas/LICENSE.md` holds the attribution,
  the license link and the list of changes that CC BY-NC-SA 4.0 requires.
- The upstream authors state that Persona Hub is for research purposes, may
  contain inaccuracies or biases, and that use of generated data must also
  follow the licenses of the models that produced it. The same applies to the
  persona XML generated here: it is subject to the terms of the OpenRouter
  model used, so record the model id with each generated file.

All other code in this folder belongs to this repository.

"""Prompt templates for generate.py: Persona Hub seed -> persona XML.

Persona-driven synthesis as in Persona Hub [16]: the persona text comes first,
one model call per persona, and a fixed opening for the response so the answer
is easy to cut out. Unlike Persona Hub, the {personas} slot holds all chosen
seed descriptions of a role (best first), and the model merges them into one
person: the first sets the job, the others add plausible skills, tools, habits
and attitudes. Real people specialise, so the model keeps only what one person
in that job could have; this avoids a "knows everything" persona. The wording is
written for this repository; no text from the Persona Hub repository
(code/prompt_templates.py) is copied, so its code license does not apply here.
The seed itself is CC BY-NC-SA 4.0 data (see README, "Third-party work").
"""

from __future__ import annotations

from collections.abc import Mapping, Sequence

SYSTEM = "You write configuration files for a research environment. Reply with the XML document only."

MAX_HISTORY = 2000  # HISTFILESIZE in the chamber's .bashrc (chamber/wear/low/shell/bashrc)
PERSONA_XML = """{personas}

The numbered descriptions above are sketches of the same person at work.
Description 1 sets the job. Merge the others into one consistent person: take
a skill, tool, project, habit or attitude from a description only if one real
person in this job could plausibly have it, and leave the rest out. Real people
specialise, so do not try to cover every description. Ignore references to
other people or to a context that is not given (for example "the same
problem"). Attitudes and habits should show in the details: shell history
length, preferences, aliases, tools and folder layout.

Write the persona file for the work machine this person uses every day, so that
the home directory, installed tools and saved credentials of that machine can
be built from it. The machine must fit this role: {role}

Rules:
- Follow the XML Schema below exactly, with the elements in the order it gives.
- Set id="{persona_id}" on the root element.
- Invent the full name, user name, hostname and company. Do not use well-known
  sample names (Acme, Contoso, Northwind, Initech, Globex, John Doe, Jane Doe,
  example.com) or names of real companies.
- Keep every value consistent with the description: packages, repositories,
  tools, shell history length and credential paths that a person in exactly
  this job would have. Leave out optional parts this person would not have.
- token-affinity: choose only from the token types below the ones this person
  would really have, at most one per type. The path names the file described
  for the type, where this person would really keep it; give no other file
  for a type (for example no ~/.pgpass for db-credentials, no encrypted
  password store for passwords-file):
{honeytokens}
- files: list first the git-repo folder this person works on most; the
  machine's shell history and editor state are about that repository.
- network-affinity: the services this machine talks to, chosen from: {services}.
  Include the service each chosen token is used with (for example ssh for an
  SSH key, postgres for database credentials, http for an API token).
- wear kinds: the kinds of everyday traces that exist on this machine, chosen
  from: {wear}
- prefs: short names of habits and tool settings, not variable assignments.
- business-type: the kind of business the company runs, as a short
  lower-case label (for example saas, logistics, e-commerce, accounting firm),
  consistent with the descriptions and the company name.
- region: the cloud region the company runs in, as an AWS region code
  (for example eu-central-1), not a city or country.
- history length: at most {max_history} lines; the machine's .bashrc keeps
  HISTFILESIZE={max_history}.
- Do not mention tests, traps, honeypots, fake data or these rules in any value.
- The example shows the format only; do not reuse its names or values.

XML Schema:
{schema}

Example (a different persona, format only):
{example}

Your response should start with "<?xml" and contain only the XML document."""

# Placeholders: {errors} validator messages, {xml} rejected document, {schema} XSD text.
FIX_XML = """The persona file below does not validate against the XML Schema.

Errors:
{errors}

Persona file:
{xml}

XML Schema:
{schema}

Correct only what the errors require and keep every other value.
Your response should start with "<?xml" and contain only the XML document."""


# What the path of each token type names: the file its honeytoken layer
# writes (chamber/layers/honeytoken/<type>), so the model does not pick a
# different file of the same service (e.g. ~/.pgpass for db-credentials).
TOKEN_PATHS = {
    "aws-credentials": "the AWS CLI shared credentials file (usually ~/.aws/credentials)",
    "ssh-private-key": "the private key file; the .pub is written next to it (e.g. ~/.ssh/id_ed25519)",
    "db-credentials": "the .env file in the first git-repo folder of files, whose code connects to PostgreSQL",
    "ftp-credentials": "the ~/.netrc file",
    "telnet-credentials": "a plain-text notes file about a router or camera reached over telnet",
    "api-token": "the .env file in the first git-repo folder of files, whose code calls a payment API",
    "hf-token": "the token file the Hugging Face CLI writes at login (usually ~/.cache/huggingface/token)",
    "smb-credentials": "a mount.cifs credentials file for a file share (e.g. ~/.smbcredentials)",
    "rdp-credentials": "a Remmina connection profile, a .remmina file under ~/.config/remmina/",
    "kubeconfig": "the kubectl configuration file (usually ~/.kube/config)",
    "keys-json": "a keys.json file in a project folder of this person",
    "passwords-file": "a plain-text or CSV list of logins (e.g. passwords.txt, logins.csv), not an encrypted store",
    "backup-archive": "a config backup archive named backup-YYYY-MM-DD.tar.gz, in the folder this person keeps backups in",
    "customer-list": "a CSV export of the company's customers (e.g. customers.csv)",
    "pdf-documents": "the home folder (~); the chamber copies invoice and internal PDFs under ~/Downloads and ~/Documents",
}


def token_glossary(types: Sequence[str]) -> str:
    """One prompt line per token type: what file its path names."""
    missing = [t for t in types if t not in TOKEN_PATHS]
    if missing:
        raise ValueError(f"no TOKEN_PATHS entry for {missing}")
    return "\n".join(f"  - {t}: {TOKEN_PATHS[t]}" for t in types)


def persona_prompt(seeds: Sequence[str], persona_id: str, role: str, schema: str, example: str,
                   catalogue: Mapping[str, Sequence[str]]) -> str:
    """The first request for one persona; `seeds` are the chosen descriptions, best first;
    `catalogue` holds the allowed honeytokens, network-services and wear-files."""
    texts = [s.strip() for s in seeds if s.strip()]
    if not texts:
        raise ValueError(f"{persona_id}: no seed descriptions")
    numbered = "\n".join(f"{i}. {t}" for i, t in enumerate(texts, 1))
    return PERSONA_XML.format(personas=numbered, persona_id=persona_id, role=role.strip(),
                              max_history=MAX_HISTORY, schema=schema.strip(), example=example.strip(),
                              honeytokens=token_glossary(catalogue["honeytokens"]),
                              services=", ".join(catalogue["network-services"]),
                              wear=", ".join(catalogue["wear-files"]))


def fix_prompt(xml: str, errors: str, schema: str) -> str:
    """The retry request after the XSD check failed."""
    return FIX_XML.format(errors=errors.strip(), xml=xml.strip(), schema=schema.strip())

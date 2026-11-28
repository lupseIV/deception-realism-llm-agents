# Role files

One JSON file per persona; `persona_seeds.py` reads every `*.json` here, or
only the files passed with `--role`. The file name is free, `id` must equal
the persona id (`personas/<id>.xml`).

| Key | Required | Meaning |
|---|---|---|
| `id` | yes | persona id, `[a-z][a-z0-9-]*` |
| `description` | no | what the persona does on the machine (kept in seeds.json; later used by the classifier) |
| `title` | yes | job titles; one must name the described person in the first 10 words |
| `domain` | yes | at least one must appear anywhere in the description |
| `bonus` | no | each hit raises the score |
| `exclude` | no | added to the common exclude words (student, founder, never, ...); any hit drops the row |

An entry is a word/phrase (`"aws"`) or a list of synonyms that counts once
(`["backup", "backups"]`). Matching is case-insensitive and on whole words.
Put specific titles before generic ones: the first title found is reported.

New persona:

```
cp persona-gen/roles/aws-developer.json persona-gen/roles/data-engineer.json   # edit id and words
python persona-gen/persona_seeds.py --role persona-gen/roles/data-engineer.json
```

Only that role is added to `personas/seeds.json`; the others and their
`chosen` picks stay as they are.

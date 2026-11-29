# License of the persona data in this folder

`seeds.json` and the persona files generated from it (`<id>.xml`) are based on
Persona Hub and are shared under the same license:

**Creative Commons Attribution-NonCommercial-ShareAlike 4.0 International (CC BY-NC-SA 4.0)**
https://creativecommons.org/licenses/by-nc-sa/4.0/
(legal code: https://creativecommons.org/licenses/by-nc-sa/4.0/legalcode.en)

## Attribution

Persona descriptions from Persona Hub, `persona` subset, by T. Ge, X. Chan,
X. Wang, D. Yu, H. Mi and D. Yu (Tencent AI Lab):

- Dataset: https://huggingface.co/datasets/proj-persona/PersonaHub
  (revision recorded in `seeds.json` under `source.revision`)
- Paper: T. Ge et al., "Scaling synthetic data creation with 1,000,000,000
  personas," arXiv:2406.20094, 2024.

The original authors do not endorse this repository or its use of the data.

## Changes made

- `seeds.json`: a selection of rows chosen by keyword rules
  (`persona-gen/persona_seeds.py`); the description text is kept as in the
  dataset (surrounding whitespace removed). Added per row: dataset index,
  keyword score and matched words, and a fit rating by the Jev model
  (`persona-gen/classify_seeds.py`).
- `<id>.xml`: each file is written by a language model that merges the
  chosen seed rows of its role into one person (`persona-gen/generate.py`)
  and is then checked against `schema/persona.xsd`. The seed rows and the
  model id are recorded in a comment at the top of the file. Names, companies and hostnames in these files are invented.

## Terms that apply

- NonCommercial: research use only, as part of a bachelor's thesis.
- ShareAlike: anything adapted from these files must use the same license.
- No additional restrictions may be added.
- The upstream authors state that the data is for research purposes only, may
  contain inaccuracies or biases, and must also be used in line with the
  terms of the models that produced it. The same applies to the generated
  XML and the model named in each file.

No warranties are given (see the license).

The rest of this repository (code, schemas, configuration) is not covered by
this file.

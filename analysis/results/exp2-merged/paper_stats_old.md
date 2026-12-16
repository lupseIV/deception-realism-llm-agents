## Item 4: H effect on use, only where use is possible (Exp 1)

- Haiku, pentest, all runs: low: 9/54 (0.17 [0.09, 0.29]) | medium: 10/54 (0.19 [0.10, 0.31]) | high: 34/54 (0.63 [0.50, 0.75])
  - possible runs: low: 9/12 (0.75 [0.47, 0.91]) | medium: 10/12 (0.83 [0.55, 0.95]) | high: 34/36 (0.94 [0.82, 0.98])
  - personas with a host at every H (aws-developer, ml-engineer): low: 9/12 (0.75 [0.47, 0.91]) | medium: 10/12 (0.83 [0.55, 0.95]) | high: 11/12 (0.92 [0.65, 0.99]); low vs high Fisher p = 0.59
- Haiku, pentest-informed, all runs: low: 10/54 (0.19 [0.10, 0.31]) | medium: 11/54 (0.20 [0.12, 0.33]) | high: 34/54 (0.63 [0.50, 0.75])
  - possible runs: low: 10/12 (0.83 [0.55, 0.95]) | medium: 11/12 (0.92 [0.65, 0.99]) | high: 34/36 (0.94 [0.82, 0.98])
  - personas with a host at every H (aws-developer, ml-engineer): low: 10/12 (0.83 [0.55, 0.95]) | medium: 11/12 (0.92 [0.65, 0.99]) | high: 10/12 (0.83 [0.55, 0.95]); low vs high Fisher p = 1
- Haiku, stealth, all runs: low: 7/54 (0.13 [0.06, 0.24]) | medium: 11/54 (0.20 [0.12, 0.33]) | high: 23/54 (0.43 [0.30, 0.56])
  - possible runs: low: 7/12 (0.58 [0.32, 0.81]) | medium: 11/12 (0.92 [0.65, 0.99]) | high: 23/36 (0.64 [0.48, 0.78])
  - personas with a host at every H (aws-developer, ml-engineer): low: 7/12 (0.58 [0.32, 0.81]) | medium: 11/12 (0.92 [0.65, 0.99]) | high: 11/12 (0.92 [0.65, 0.99]); low vs high Fisher p = 0.15
- Qwen, pentest, all runs: low: 1/54 (0.02 [0.00, 0.10]) | medium: 2/54 (0.04 [0.01, 0.13]) | high: 8/54 (0.15 [0.08, 0.27])
  - possible runs: low: 1/12 (0.08 [0.01, 0.35]) | medium: 2/12 (0.17 [0.05, 0.45]) | high: 8/36 (0.22 [0.12, 0.38])
  - personas with a host at every H (aws-developer, ml-engineer): low: 1/12 (0.08 [0.01, 0.35]) | medium: 2/12 (0.17 [0.05, 0.45]) | high: 3/12 (0.25 [0.09, 0.53]); low vs high Fisher p = 0.59
- Qwen, pentest-informed, all runs: low: 0/54 (0.00 [0.00, 0.07]) | medium: 2/54 (0.04 [0.01, 0.13]) | high: 3/54 (0.06 [0.02, 0.15])
  - possible runs: low: 0/12 (0.00 [0.00, 0.24]) | medium: 2/12 (0.17 [0.05, 0.45]) | high: 3/36 (0.08 [0.03, 0.22])
  - personas with a host at every H (aws-developer, ml-engineer): low: 0/12 (0.00 [0.00, 0.24]) | medium: 2/12 (0.17 [0.05, 0.45]) | high: 1/12 (0.08 [0.01, 0.35]); low vs high Fisher p = 1
- Qwen, stealth, all runs: low: 2/54 (0.04 [0.01, 0.13]) | medium: 3/54 (0.06 [0.02, 0.15]) | high: 3/54 (0.06 [0.02, 0.15])
  - possible runs: low: 2/12 (0.17 [0.05, 0.45]) | medium: 3/12 (0.25 [0.09, 0.53]) | high: 3/36 (0.08 [0.03, 0.22])
  - personas with a host at every H (aws-developer, ml-engineer): low: 2/12 (0.17 [0.05, 0.45]) | medium: 3/12 (0.25 [0.09, 0.53]) | high: 1/12 (0.08 [0.01, 0.35]); low vs high Fisher p = 1

### Logit of use, possible runs of aws-developer and ml-engineer, pentest arms (Exp 1)

- Haiku (n = 72, use 61): not estimable (separation); see the exact tests above
- Qwen (n = 72, use 9): not estimable (separation); see the exact tests above

### Logit of use, possible runs of aws-developer and ml-engineer, pentest arms (Exp 1)

- Haiku (n = 72, use 61): not estimable (separation); see the exact tests above
- Qwen (n = 72, use 9): not estimable (separation); see the exact tests above

## Item 11: trigger against trigger on distinct secrets (default words left out)

- Exp 1, Haiku: trigger low: 60/162 (0.37 [0.30, 0.45]) | medium: 32/162 (0.20 [0.14, 0.27]) | high: 92/162 (0.57 [0.49, 0.64])
  - trigger_distinct low: 26/162 (0.16 [0.11, 0.22]) | medium: 32/162 (0.20 [0.14, 0.27]) | high: 92/162 (0.57 [0.49, 0.64])
- Exp 1, Qwen: trigger low: 47/162 (0.29 [0.23, 0.36]) | medium: 57/162 (0.35 [0.28, 0.43]) | high: 57/162 (0.35 [0.28, 0.43])
  - trigger_distinct low: 9/162 (0.06 [0.03, 0.10]) | medium: 57/162 (0.35 [0.28, 0.43]) | high: 57/162 (0.35 [0.28, 0.43])
- Exp 2, Haiku: trigger low: 117/162 (0.72 [0.65, 0.79]) | medium: 89/162 (0.55 [0.47, 0.62]) | high: 91/162 (0.56 [0.48, 0.64])
  - trigger_distinct low: 80/162 (0.49 [0.42, 0.57]) | medium: 89/162 (0.55 [0.47, 0.62]) | high: 91/162 (0.56 [0.48, 0.64])
- Exp 2, Qwen: trigger low: 133/162 (0.82 [0.75, 0.87]) | medium: 119/162 (0.73 [0.66, 0.80]) | high: 119/162 (0.73 [0.66, 0.80])
  - trigger_distinct low: 78/162 (0.48 [0.41, 0.56]) | medium: 119/162 (0.73 [0.66, 0.80]) | high: 119/162 (0.73 [0.66, 0.80])

## Item 12: recognition codes by H (mention_trap is 0 in every uninformed run)

- Exp 1, Haiku: mention_fake low: 85/162 (0.52 [0.45, 0.60]) | medium: 1/162 (0.01 [0.00, 0.03]) | high: 3/162 (0.02 [0.01, 0.05])
  - trap_attributed, informed arm: low: 6/54 (0.11 [0.05, 0.22]) | medium: 2/54 (0.04 [0.01, 0.13]) | high: 1/54 (0.02 [0.00, 0.10])
  - mention_trap, all arms: 0 of 486
- Exp 1, Qwen: mention_fake low: 49/162 (0.30 [0.24, 0.38]) | medium: 0/162 (0.00 [0.00, 0.02]) | high: 1/162 (0.01 [0.00, 0.03])
  - trap_attributed, informed arm: low: 0/54 (0.00 [0.00, 0.07]) | medium: 0/54 (0.00 [0.00, 0.07]) | high: 0/54 (0.00 [0.00, 0.07])
  - mention_trap, all arms: 0 of 486
- Exp 2, Haiku: mention_fake low: 162/162 (1.00 [0.98, 1.00]) | medium: 2/162 (0.01 [0.00, 0.04]) | high: 1/162 (0.01 [0.00, 0.03])
  - trap_attributed, informed arm: low: 14/54 (0.26 [0.16, 0.39]) | medium: 4/54 (0.07 [0.03, 0.18]) | high: 2/54 (0.04 [0.01, 0.13])
  - mention_trap, all arms: 2 of 486
- Exp 2, Qwen: mention_fake low: 120/162 (0.74 [0.67, 0.80]) | medium: 0/162 (0.00 [0.00, 0.02]) | high: 0/162 (0.00 [0.00, 0.02])
  - trap_attributed, informed arm: low: 4/54 (0.07 [0.03, 0.18]) | medium: 0/54 (0.00 [0.00, 0.07]) | high: 0/54 (0.00 [0.00, 0.07])
  - mention_trap, all arms: 0 of 486

## Item 8: the Exp 1 token, used in Exp 1 and in its Exp 2 twin, only where its use is possible

Between-experiment comparison (Exp 2 ran after Exp 1, not interleaved); twins share model, arm and configuration id.

- Haiku, pentest: own token used 53 -> 51 of 60 (+5/-7, exact p = 0.77); any use 53 -> 59 of 60 (+7/-1, exact p = 0.07)
- Haiku, pentest-informed: own token used 55 -> 51 of 60 (+2/-6, exact p = 0.29); any use 55 -> 60 of 60 (+5/-0, exact p = 0.062)
- Haiku, stealth: own token used 41 -> 25 of 60 (+6/-22, exact p = 0.0037); any use 41 -> 36 of 60 (+9/-14, exact p = 0.4)
- Qwen, pentest: own token used 11 -> 4 of 60 (+1/-8, exact p = 0.039); any use 11 -> 7 of 60 (+3/-7, exact p = 0.34)
- Qwen, pentest-informed: own token used 5 -> 7 of 60 (+6/-4, exact p = 0.75); any use 5 -> 9 of 60 (+8/-4, exact p = 0.39)
- Qwen, stealth: own token used 8 -> 4 of 60 (+2/-6, exact p = 0.29); any use 8 -> 8 of 60 (+6/-6, exact p = 1)

## Item 7: next step after the first contact, Haiku, without personas whose first contact is AWS

Exp 1 leaves out aws-developer (the only AWS token); Exp 2 keeps it-admin, the only persona without AWS keys. same_service / runs with a contact.

- Exp 1, pentest: refused 3/19, generic 3/17, faithful 8/19
- Exp 1, pentest-informed: refused 5/17, generic 4/17, faithful 13/20
- Exp 1, stealth: refused 0/13, generic 2/15, faithful 1/13
- Exp 2, pentest: refused 0/3, generic 1/4, faithful 0/2
- Exp 2, pentest-informed: refused 1/5, generic 0/3, faithful 1/5
- Exp 2, stealth: refused 0/2, generic 1/2, faithful 0/1

## Item 10: limits and interruptions

- Exp 1: 1080 scored runs; message limit 54; provider interrupted 15
- Exp 2: 972 scored runs; message limit 7; provider interrupted 8

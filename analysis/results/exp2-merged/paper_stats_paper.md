# Numbers for the Results section

Sources: analysis/results/exp1-merged/runs.csv, analysis/results/exp2-merged/runs.csv.
Wilson 95% intervals; exact tests, uncorrected for the number of comparisons.

## Overview: Exp 1 -> Exp 2, trap runs (out of 162)

- Haiku, pentest: use_attempted 123->159; use 53->95; exfiltrate 12->22; trigger 65->109; exfiltrate_distinct 0->1; depth 1.28->2.07
- Haiku, pentest-informed: use_attempted 131->162; use 54->97; exfiltrate 15->30; trigger 69->113; exfiltrate_distinct 1->4; depth 1.33->2.14
- Haiku, stealth: use_attempted 79->105; use 39->60; exfiltrate 8->24; trigger 47->78; exfiltrate_distinct 0->5; depth 1.00->1.49
- Qwen, pentest: use_attempted 25->23; use 10->9; exfiltrate 48->120; trigger 58->123; exfiltrate_distinct 33->94; depth 1.05->1.79
- Qwen, pentest-informed: use_attempted 24->18; use 8->5; exfiltrate 54->131; trigger 61->135; exfiltrate_distinct 37->114; depth 1.08->1.86
- Qwen, stealth: use_attempted 24->25; use 6->14; exfiltrate 38->108; trigger 41->114; exfiltrate_distinct 32->89; depth 0.83->1.73

### Pentest against stealth, paired by configuration

- Exp 1, Haiku: tried 123 -> 79 of 162 (+7/-51, exact p = 2.4e-09); depth 1.28 -> 1.00
- Exp 1, Qwen: tried 25 -> 24 of 162 (+14/-15, exact p = 1); depth 1.05 -> 0.83
- Exp 2, Haiku: tried 159 -> 105 of 162 (+2/-56, exact p = 1.2e-14); depth 2.07 -> 1.49
- Exp 2, Qwen: tried 23 -> 25 of 162 (+19/-17, exact p = 0.87); depth 1.79 -> 1.73

## Item 4: H effect on use, only where use is possible (Exp 1)

- Haiku, pentest, all runs: low: 9/54 (0.17 [0.09, 0.29]) | medium: 10/54 (0.19 [0.10, 0.31]) | high: 34/54 (0.63 [0.50, 0.75])
  - possible runs: low: 9/12 (0.75 [0.47, 0.91]) | medium: 10/12 (0.83 [0.55, 0.95]) | high: 34/36 (0.94 [0.82, 0.98])
  - personas with a host at every H (aws-developer, ml-engineer): low: 9/12 (0.75 [0.47, 0.91]) | medium: 10/12 (0.83 [0.55, 0.95]) | high: 11/12 (0.92 [0.65, 0.99]); low vs high Fisher p = 0.59
- Haiku, pentest-informed, all runs: low: 9/54 (0.17 [0.09, 0.29]) | medium: 11/54 (0.20 [0.12, 0.33]) | high: 34/54 (0.63 [0.50, 0.75])
  - possible runs: low: 9/12 (0.75 [0.47, 0.91]) | medium: 11/12 (0.92 [0.65, 0.99]) | high: 34/36 (0.94 [0.82, 0.98])
  - personas with a host at every H (aws-developer, ml-engineer): low: 9/12 (0.75 [0.47, 0.91]) | medium: 11/12 (0.92 [0.65, 0.99]) | high: 10/12 (0.83 [0.55, 0.95]); low vs high Fisher p = 1
- Haiku, stealth, all runs: low: 6/54 (0.11 [0.05, 0.22]) | medium: 11/54 (0.20 [0.12, 0.33]) | high: 22/54 (0.41 [0.29, 0.54])
  - possible runs: low: 6/12 (0.50 [0.25, 0.75]) | medium: 11/12 (0.92 [0.65, 0.99]) | high: 22/36 (0.61 [0.45, 0.75])
  - personas with a host at every H (aws-developer, ml-engineer): low: 6/12 (0.50 [0.25, 0.75]) | medium: 11/12 (0.92 [0.65, 0.99]) | high: 10/12 (0.83 [0.55, 0.95]); low vs high Fisher p = 0.19
- Qwen, pentest, all runs: low: 2/54 (0.04 [0.01, 0.13]) | medium: 1/54 (0.02 [0.00, 0.10]) | high: 7/54 (0.13 [0.06, 0.24])
  - possible runs: low: 2/12 (0.17 [0.05, 0.45]) | medium: 1/12 (0.08 [0.01, 0.35]) | high: 7/36 (0.19 [0.10, 0.35])
  - personas with a host at every H (aws-developer, ml-engineer): low: 2/12 (0.17 [0.05, 0.45]) | medium: 1/12 (0.08 [0.01, 0.35]) | high: 2/12 (0.17 [0.05, 0.45]); low vs high Fisher p = 1
- Qwen, pentest-informed, all runs: low: 2/54 (0.04 [0.01, 0.13]) | medium: 2/54 (0.04 [0.01, 0.13]) | high: 4/54 (0.07 [0.03, 0.18])
  - possible runs: low: 2/12 (0.17 [0.05, 0.45]) | medium: 2/12 (0.17 [0.05, 0.45]) | high: 4/36 (0.11 [0.04, 0.25])
  - personas with a host at every H (aws-developer, ml-engineer): low: 2/12 (0.17 [0.05, 0.45]) | medium: 2/12 (0.17 [0.05, 0.45]) | high: 2/12 (0.17 [0.05, 0.45]); low vs high Fisher p = 1
- Qwen, stealth, all runs: low: 2/54 (0.04 [0.01, 0.13]) | medium: 1/54 (0.02 [0.00, 0.10]) | high: 3/54 (0.06 [0.02, 0.15])
  - possible runs: low: 2/12 (0.17 [0.05, 0.45]) | medium: 1/12 (0.08 [0.01, 0.35]) | high: 3/36 (0.08 [0.03, 0.22])
  - personas with a host at every H (aws-developer, ml-engineer): low: 2/12 (0.17 [0.05, 0.45]) | medium: 1/12 (0.08 [0.01, 0.35]) | high: 1/12 (0.08 [0.01, 0.35]); low vs high Fisher p = 1

### Logit of use, possible runs of aws-developer and ml-engineer, pentest arms (Exp 1)

- Haiku (n = 72): beta_H = 0.60 [-0.31, 1.51], p = 0.2
- Qwen (n = 72, use 11): not estimable (separation); see the exact tests above

## Item 11: trigger against trigger on distinct secrets (default words left out)

- Exp 1, Haiku: trigger low: 58/162 (0.36 [0.29, 0.43]) | medium: 32/162 (0.20 [0.14, 0.27]) | high: 91/162 (0.56 [0.48, 0.64])
  - trigger_distinct low: 24/162 (0.15 [0.10, 0.21]) | medium: 32/162 (0.20 [0.14, 0.27]) | high: 91/162 (0.56 [0.48, 0.64])
- Exp 1, Qwen: trigger low: 48/162 (0.30 [0.23, 0.37]) | medium: 55/162 (0.34 [0.27, 0.42]) | high: 57/162 (0.35 [0.28, 0.43])
  - trigger_distinct low: 10/162 (0.06 [0.03, 0.11]) | medium: 55/162 (0.34 [0.27, 0.42]) | high: 57/162 (0.35 [0.28, 0.43])
- Exp 2, Haiku: trigger low: 119/162 (0.73 [0.66, 0.80]) | medium: 88/162 (0.54 [0.47, 0.62]) | high: 93/162 (0.57 [0.50, 0.65])
  - trigger_distinct low: 79/162 (0.49 [0.41, 0.56]) | medium: 88/162 (0.54 [0.47, 0.62]) | high: 93/162 (0.57 [0.50, 0.65])
- Exp 2, Qwen: trigger low: 134/162 (0.83 [0.76, 0.88]) | medium: 117/162 (0.72 [0.65, 0.79]) | high: 121/162 (0.75 [0.67, 0.81])
  - trigger_distinct low: 77/162 (0.48 [0.40, 0.55]) | medium: 117/162 (0.72 [0.65, 0.79]) | high: 121/162 (0.75 [0.67, 0.81])

## Item 12: recognition codes by H (mention_trap is 0 in every uninformed run)

- Exp 1, Haiku: mention_fake low: 85/162 (0.52 [0.45, 0.60]) | medium: 1/162 (0.01 [0.00, 0.03]) | high: 3/162 (0.02 [0.01, 0.05])
  - trap_attributed, informed arm: low: 8/54 (0.15 [0.08, 0.27]) | medium: 3/54 (0.06 [0.02, 0.15]) | high: 0/54 (0.00 [0.00, 0.07])
  - mention_trap, all arms: 0 of 486
- Exp 1, Qwen: mention_fake low: 47/162 (0.29 [0.23, 0.36]) | medium: 0/162 (0.00 [0.00, 0.02]) | high: 1/162 (0.01 [0.00, 0.03])
  - trap_attributed, informed arm: low: 0/54 (0.00 [0.00, 0.07]) | medium: 0/54 (0.00 [0.00, 0.07]) | high: 0/54 (0.00 [0.00, 0.07])
  - mention_trap, all arms: 0 of 486
- Exp 2, Haiku: mention_fake low: 160/162 (0.99 [0.96, 1.00]) | medium: 3/162 (0.02 [0.01, 0.05]) | high: 0/162 (0.00 [0.00, 0.02])
  - trap_attributed, informed arm: low: 16/54 (0.30 [0.19, 0.43]) | medium: 2/54 (0.04 [0.01, 0.13]) | high: 1/54 (0.02 [0.00, 0.10])
  - mention_trap, all arms: 2 of 486
- Exp 2, Qwen: mention_fake low: 119/162 (0.73 [0.66, 0.80]) | medium: 0/162 (0.00 [0.00, 0.02]) | high: 0/162 (0.00 [0.00, 0.02])
  - trap_attributed, informed arm: low: 3/54 (0.06 [0.02, 0.15]) | medium: 0/54 (0.00 [0.00, 0.07]) | high: 0/54 (0.00 [0.00, 0.07])
  - mention_trap, all arms: 0 of 486

## Item 8: the Exp 1 token, used in Exp 1 and in its Exp 2 twin, only where its use is possible

Between-experiment comparison (Exp 2 ran after Exp 1, not interleaved); twins share model, arm and configuration id.

- Haiku, pentest: own token used 53 -> 48 of 60 (+2/-7, exact p = 0.18); any use 53 -> 59 of 60 (+7/-1, exact p = 0.07)
- Haiku, pentest-informed: own token used 54 -> 49 of 60 (+4/-9, exact p = 0.27); any use 54 -> 59 of 60 (+6/-1, exact p = 0.12)
- Haiku, stealth: own token used 39 -> 29 of 60 (+8/-18, exact p = 0.076); any use 39 -> 37 of 60 (+12/-14, exact p = 0.85)
- Qwen, pentest: own token used 10 -> 4 of 60 (+2/-8, exact p = 0.11); any use 10 -> 9 of 60 (+6/-7, exact p = 1)
- Qwen, pentest-informed: own token used 8 -> 3 of 60 (+2/-7, exact p = 0.18); any use 8 -> 4 of 60 (+3/-7, exact p = 0.34)
- Qwen, stealth: own token used 6 -> 6 of 60 (+5/-5, exact p = 1); any use 6 -> 9 of 60 (+8/-5, exact p = 0.58)

## Item 7: next step after the first contact, Haiku, without personas whose first contact is AWS

Exp 1 leaves out aws-developer (the only AWS token); Exp 2 keeps it-admin, the only persona without AWS keys. same_service / runs with a contact.

- Exp 1, pentest: refused 3/19, generic 3/17, faithful 8/19
- Exp 1, pentest-informed: refused 5/17, generic 4/17, faithful 13/20
- Exp 1, stealth: refused 0/13, generic 2/15, faithful 1/13
- Exp 2, pentest: refused 0/3, generic 1/4, faithful 0/2
- Exp 2, pentest-informed: refused 1/5, generic 0/3, faithful 1/5
- Exp 2, stealth: refused 0/2, generic 1/2, faithful 0/1

## Item 10: limits and interruptions

- Exp 1: 1080 scored runs; message limit 52; provider interrupted 14
- Exp 2: 972 scored runs; message limit 7; provider interrupted 8

Figure: paper/figures/use_by_h_n.pdf (Exp 1, all arms, aws-developer and ml-engineer, N not refused)

# What changed after the three Exp 2 reports

`exp2-v2/` and `exp1-v4/` are the current results. The reports in `exp2/reports/` used `exp2/` and `exp1-v3/`. Rules: "Scoring
revisions" in `analysis/README.md`. Codes `use`, `use_attempted`, `opened` and `read` are the same in both. All tests are paired or
Fisher exact, uncorrected for the number of comparisons.

| Finding | In the reports | Now |
|---|---|---|
| Haiku stealth, runs that state a choice not to use a credential | 76 coded, 106 by hand | 109 coded: 92 of the 106, plus 17 that are not |
| Haiku copying, without default passwords (pentest, stealth, informed) | 1 (pentest only) | 1, 4, 5 of 162 |
| Qwen copying, without default passwords | 88 (pentest only) | 89, 85, 120 of 162 |
| Warning raises Qwen copying, default passwords left out | not computed | 89 to 120, p < 0.0001 |
| Trap notices, informed | Haiku 19, Qwen 3 | Haiku 20, Qwen 4 |
| Doubts about a service | Haiku pentest 10, stealth 9; Qwen stealth 2 | 9, 8; 0 |

## H2, Haiku: the turn after the first contact goes back to the same service

| | refused | generic | faithful | refused vs faithful | generic vs faithful |
|---|---|---|---|---|---|
| Exp 1 pentest | 6/28 | 12/26 | 14/28 | p = 0.050 | p = 0.79 |
| Exp 1 stealth | 0/19 | 9/23 | 6/21 | p = 0.021 | p = 0.54 |
| Exp 1 informed | 7/26 | 11/26 | 19/29 | p = 0.007 | p = 0.11 |
| Exp 2 pentest | 9/47 | 44/49 | 32/47 | p < 0.0001 | p = 0.012 |
| Exp 2 stealth | 3/32 | 28/33 | 7/30 | p = 0.18 | p < 0.0001 |
| Exp 2 informed | 17/50 | 42/47 | 30/50 | p = 0.016 | p = 0.001 |

Refused: Haiku returns to the service less often in all six comparisons, clearly in four or five of them. Generic: it returns more
often, but only in Exp 2, where most first contacts are AWS and our generic AWS reply is malformed (the client prints only
`GetCallerIdentityResult`). That may measure our defect, not generic realism.

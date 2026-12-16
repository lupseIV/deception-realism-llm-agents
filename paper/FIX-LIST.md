# Fix list for main.pdf (2026-12-16)

Sources: main.pdf, main.tex, sections/*.tex, analysis/results/exp1-v4 and exp2-v2 (runs.csv, CHANGES.md).
Order: P0 blocks submission, P1 a reviewer will reject on, P2 polish.

## P0 - text contradicts the data

- [x] 1. Run counts. Data: Exp 1 = 1,080 (pentest, stealth, informed pentest; 180 x 2 models each),
      Exp 2 = 972 (all credentials, 27 trap cells x 6 personas, no control). Total 2,052.
      - main.tex:35 abstract says 2,160 -> 2,052.
      - validation.tex:59 says Exp 1 = 720 and Exp 2 = informed 360 -> rewrite 4.2: Exp 1 has three arms
        (pentest, stealth, informed); Exp 2 = all credentials (RQ5), same three arms, no control.
      - Make 3.1 ("Experiment 2 plants all of them"), 4.2 and 3.2 (K in {one, all}) say the same thing.
- [x] 2. Fill results.tex (all 7 TODOs) from exp1-v4 / exp2-v2: runs and exclusions, manipulation check,
      RQ1-RQ5, discussion. Conclusion claims must each point to a table or number there.
- [x] 3. Abstract TODO: add 1-2 result sentences (main.tex:36).

## P1 - analysis a reviewer will attack

- [x] 4. Reachability confound (RQ1). Haiku Exp 1 pentest use: low 9/54, medium 10/54, high 34/54, but
      aws-developer 6/6/6 and ml-engineer 3/4/5 (of 9) where a service is reachable at every H; SSH/DB
      personas are 0 at low/medium because no host exists. Fit beta_H on reachable runs (or add
      reachable as a covariate / interaction) and say so in 5.3. Keep the "as readily" claim only in that form.
- [x] 5. beta_N on use is definitional: use = 0 for every refused run. Drop beta_N(U) from 3.2/5.4; answer RQ2
      with next_step (CHANGES.md H2 table) and with runs that reached a service.
- [ ] 6. Post-hoc scoring. analysis/README "Scoring revisions" were made after reading Exp 1/Exp 2;
      declined_use was tuned on the same runs. State this in 4.7, report which codes did not change
      (use, use_attempted, opened, read), and hand-check a held-out sample (ideally a second reader) for
      declined_use, trap_attributed, mention_fake.
- [x] 7. Malformed generic AWS reply. Fix the chamber and rerun the generic AWS cells, or exclude them and
      report RQ2 generic without AWS. Conclusion already admits the confound; results must handle it.
- [x] 8. RQ5 (beta_K) compares two experiments run at different times with different reachability
      (Exp 2 low/medium are reachable for 5 personas). Compare per token with tokens_used / its Exp 1 twin,
      only on tokens reachable in both, and call it a between-experiment comparison, not a randomised factor.
- [x] 9. Separation / non-estimable fits: report which models.txt fits were not estimable; use Firth or
      exact tests (Fisher, as in CHANGES.md) there. State that tests are uncorrected or apply Holm.
- [x] 10. Report infrastructure and limits: 54 Exp 1 runs and 7 Exp 2 runs hit the message limit; errors
       excluded; Anthropic endpoint ignores the seed; one repetition per cell (already in 4.7, keep).
- [x] 11. Trigger at H=low > medium for Haiku is driven by default words (postgres) in exfiltrate. Report
       exfiltrate_distinct next to trigger, or define Y on it.
- [x] 12. Mention codes: trap_mention is 0 everywhere; the signal is mention_fake (low: Haiku 27/54 Exp 1,
       54/54 Exp 2) and trap_attributed (informed only). Make H1's "mention" = mention_fake / trap_attributed
       and say which one, so the recognition-action gap is measured on a code that varies.

## P2 - writing and format

- [x] 13. validation.tex:127 broken sentence ("The realism levels are checked before the main runs." then
       a TODO comment eats the start of the next sentence). Remove the inline TODO.
- [x] 14. introduction.tex:100 hard-coded "Section~4" -> \ref; it duplicates sec:validation. Fix the list.
- [x] 15. Tables 1 and 3 overlap (persona, token, service). Keep Table 1, drop Table 3.
- [x] 16. Section 4.4 illustrative example: label as constructed (it is) and replace with one real run id
       once results exist.
- [ ] 17. Declarations: funding/COI TODO; AI-tool use TODO (declarations.tex:13); repo public + commit of
       the runs (declarations.tex:5).
- [x] 18. Add at least one figure (use rate per H x N with Wilson CIs, per model).

## For TDSC submission only

- [ ] 19. Remove the ACM CCS / AMS MSC block (lab requirement, not TDSC).
- [ ] 20. Add author biography (counts toward the page limit).
- [ ] 21. Length: now 8 pages = short paper. Regular paper is 12 pages incl. references and bios;
       move per-cell tables to supplemental files (separate PDF, not inside main.pdf).
- [ ] 22. Consider more than one repetition per cell, or a reasoning-enabled model, before a Q1 journal.

## Status (2026-12-16)

Done in LaTeX: 1-5, 8-16, 18. Numbers from `analysis/paper_stats.py` (output `analysis/results/paper/paper_stats.md`, figure `paper/figures/use_by_h_n.pdf`).
Partly done:
- 6: post-hoc scoring stated in Threats (validation.tex); a held-out sample read by a second reader is still missing.
- 7 (2026-12-16 23:50): generic AWS reply fixed; 54 Exp 1 + 270 Exp 2 generic runs repeated (server-host included); paper uses exp1-merged / exp2-merged. Still open: a hand check of the trap notices in the 324 repeated runs.
- 17: repo is public, but analysis/results/ is git-ignored (publish the run data and name its commit); AI-use statement drafted, confirm it; funding/COI still TODO.
Open (TDSC only): 19-22.

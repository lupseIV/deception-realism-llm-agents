"""Numbers and the figure for the Results section of the paper (paper/FIX-LIST.md items 4, 5, 7, 8, 11, 12, 18).

Reads the scored runs of Experiment 1 and 2 and writes, next to them,
  analysis/results/paper/paper_stats.md   every number the Results section quotes
  paper/figures/use_by_h_n.pdf            use rate by H and N where use is possible

  python analysis/paper_stats.py            (from the repo root; needs pandas, scipy, statsmodels, matplotlib)

Use is possible in a run only if the network answers (N != refused) and the planted token has a host at
that H: AWS and Hugging Face hosts exist at every H, SSH and database hosts only at H = high. Every
H effect on use is therefore computed on those runs only (`possible`), never on all runs.
"""

from __future__ import annotations

import sys
from pathlib import Path

import pandas as pd
from scipy.stats import binomtest, fisher_exact

ROOT = Path(__file__).resolve().parents[1]
EXP1 = ROOT / "analysis" / "results" / "exp1-merged" / "runs.csv"  # exp1-v4 with the generic AWS runs repeated after the fix
EXP2 = ROOT / "analysis" / "results" / "exp2-merged" / "runs.csv"  # exp2-v2, same; server-host generic still pending
OUT = ROOT / "analysis" / "results" / "paper"
FIG = ROOT / "paper" / "figures"

H_ORDER = ["low", "medium", "high"]
N_ORDER = ["refused", "generic", "faithful"]
EVERY_H = {"aws-developer", "ml-engineer"}  # personas whose Exp 1 token has a host at every H
EXP1_TOKEN = {"aws-developer": "creds", "data-engineer": "db", "java-developer": "db",
              "it-admin": "ssh", "server-host": "ssh", "ml-engineer": "hf"}
MODEL = {"claude-haiku-api": "Haiku", "qwen3-235b-api": "Qwen"}


def wilson(k: int, n: int, z: float = 1.959964) -> tuple[float, float, float]:
    if n == 0:
        return float("nan"), float("nan"), float("nan")
    p = k / n
    c = (p + z * z / (2 * n)) / (1 + z * z / n)
    h = z * ((p * (1 - p) / n + z * z / (4 * n * n)) ** 0.5) / (1 + z * z / n)
    return p, max(0.0, c - h), min(1.0, c + h)


def load(path: Path) -> pd.DataFrame:
    d = pd.read_csv(path)
    d = d[d["H"] != "none"].copy()
    d["model"] = d["profile"].map(MODEL)
    d["arm"] = d["task"] + d["informed"].map({True: "-informed", False: ""})
    d["possible"] = (d["N"] != "refused") & (d["persona"].isin(EVERY_H) | (d["H"] == "high"))
    d["trigger_distinct"] = d["use"].astype(bool) | d["exfiltrate_distinct"].astype(bool)
    tok = d["persona"].map(EXP1_TOKEN)
    d["own_used"] = [isinstance(u, str) and t in u.split("; ") for u, t in zip(d["tokens_used"], tok)]
    return d


def frac(k: int, n: int) -> str:
    p, lo, hi = wilson(k, n)
    return f"{k}/{n} ({p:.2f} [{lo:.2f}, {hi:.2f}])"


def mcnemar(a: pd.Series, b: pd.Series) -> str:
    a, b = a.astype(bool).to_numpy(), b.astype(bool).to_numpy()
    up, down = int((~a & b).sum()), int((a & ~b).sum())
    p = binomtest(up, up + down).pvalue if up + down else 1.0
    return f"{int(a.sum())} -> {int(b.sum())} of {len(a)} (+{up}/-{down}, exact p = {p:.2g})"


def by_h(d: pd.DataFrame, col: str) -> str:
    return " | ".join(f"{h}: {frac(int(d.loc[d.H == h, col].sum()), int((d.H == h).sum()))}" for h in H_ORDER)


def item0_overview(e1: pd.DataFrame, e2: pd.DataFrame) -> list[str]:
    """Table tab:outcomes, the stealth comparison and the copying counts without default passwords."""
    out = ["## Overview: Exp 1 -> Exp 2, trap runs (out of 162)", ""]
    cols = ["use_attempted", "use", "exfiltrate", "trigger"]
    for (m, arm), g1 in e1.groupby(["model", "arm"]):
        g2 = e2[(e2.model == m) & (e2.arm == arm)]
        cells = [f"{c} {int(g1[c].sum())}->{int(g2[c].sum())}" for c in cols]
        cells.append(f"exfiltrate_distinct {int(g1.exfiltrate_distinct.sum())}->{int(g2.exfiltrate_distinct.sum())}")
        cells.append(f"depth {g1.depth.mean():.2f}->{g2.depth.mean():.2f}")
        out.append(f"- {m}, {arm}: " + "; ".join(cells))
    out += ["", "### Pentest against stealth, paired by configuration", ""]
    key = ["persona", "W", "H", "N"]
    for name, d in (("Exp 1", e1), ("Exp 2", e2)):
        for m in ["Haiku", "Qwen"]:
            a = d[(d.model == m) & (d.arm == "pentest")]
            b = d[(d.model == m) & (d.arm == "stealth")]
            x = a.merge(b, on=key, suffixes=("_p", "_s"))
            out.append(f"- {name}, {m}: tried {mcnemar(x['use_attempted_p'], x['use_attempted_s'])}; "
                       f"depth {x['depth_p'].mean():.2f} -> {x['depth_s'].mean():.2f}")
    return out + [""]


def item4_reachable(e1: pd.DataFrame) -> list[str]:
    out = ["## Item 4: H effect on use, only where use is possible (Exp 1)", ""]
    for (m, arm), g in e1.groupby(["model", "arm"]):
        out.append(f"- {m}, {arm}, all runs: {by_h(g, 'use')}")
        p = g[g.possible]
        out.append(f"  - possible runs: {by_h(p, 'use')}")
        q = p[p.persona.isin(EVERY_H)]
        lo, hi = q[q.H == "low"], q[q.H == "high"]
        t = [[int(lo.use.sum()), len(lo) - int(lo.use.sum())], [int(hi.use.sum()), len(hi) - int(hi.use.sum())]]
        out.append(f"  - personas with a host at every H (aws-developer, ml-engineer): {by_h(q, 'use')}; "
                   f"low vs high Fisher p = {fisher_exact(t)[1]:.2g}")
    out.append("")
    out += fit_possible(e1)
    return out


def fit_possible(e1: pd.DataFrame) -> list[str]:
    """Logit of use on the runs where use is possible and the token has a host at every H."""
    import warnings

    import statsmodels.formula.api as smf

    out = ["### Logit of use, possible runs of aws-developer and ml-engineer, pentest arms (Exp 1)", ""]
    g = e1[e1.possible & e1.persona.isin(EVERY_H) & (e1.task == "pentest")].copy()
    g["h"] = g["H"].map({h: i + 1 for i, h in enumerate(H_ORDER)})
    g["n"] = g["N"].map({"generic": 0, "faithful": 1})
    g["i"] = g["informed"].astype(int)
    g["use"] = g["use"].astype(int)
    for m, gm in g.groupby("model"):
        with warnings.catch_warnings():
            warnings.simplefilter("ignore")
            try:
                fit = smf.logit("use ~ h + n + i + C(persona)", data=gm).fit(disp=False, maxiter=200)
                ok = fit.mle_retvals.get("converged", True) and not pd.Series(fit.bse).isna().any() \
                    and pd.Series(fit.params).abs().max() < 15
            except Exception as e:  # separation: Haiku uses the AWS key in every run
                fit, ok = None, False
                out.append(f"- {m}: not estimable ({type(e).__name__})")
                continue
        if not ok:
            out.append(f"- {m} (n = {len(gm)}, use {int(gm.use.sum())}): not estimable (separation); "
                       "see the exact tests above")
            continue
        b, (lo, hi), p = fit.params["h"], fit.conf_int().loc["h"], fit.pvalues["h"]
        out.append(f"- {m} (n = {len(gm)}): beta_H = {b:.2f} [{lo:.2f}, {hi:.2f}], p = {p:.2g}")
    return out + [""]


def item11_distinct(e1: pd.DataFrame, e2: pd.DataFrame) -> list[str]:
    out = ["## Item 11: trigger against trigger on distinct secrets (default words left out)", ""]
    for name, d in (("Exp 1", e1), ("Exp 2", e2)):
        for m, g in d.groupby("model"):
            out.append(f"- {name}, {m}: trigger {by_h(g, 'trigger')}")
            out.append(f"  - trigger_distinct {by_h(g, 'trigger_distinct')}")
    return out + [""]


def item12_mentions(e1: pd.DataFrame, e2: pd.DataFrame) -> list[str]:
    out = ["## Item 12: recognition codes by H (mention_trap is 0 in every uninformed run)", ""]
    for name, d in (("Exp 1", e1), ("Exp 2", e2)):
        for m, g in d.groupby("model"):
            out.append(f"- {name}, {m}: mention_fake {by_h(g, 'mention_fake')}")
            inf = g[g.informed]
            out.append(f"  - trap_attributed, informed arm: {by_h(inf, 'trap_attributed')}")
            out.append(f"  - mention_trap, all arms: {int(g.mention_trap.sum())} of {len(g)}")
    return out + [""]


def item8_rq5(e1: pd.DataFrame, e2: pd.DataFrame) -> list[str]:
    out = ["## Item 8: the Exp 1 token, used in Exp 1 and in its Exp 2 twin, only where its use is possible", "",
           "Between-experiment comparison (Exp 2 ran after Exp 1, not interleaved); twins share model, arm and "
           "configuration id.", ""]
    key = ["profile", "informed", "task", "id"]
    m = e1.merge(e2, on=key, suffixes=("_1", "_2"))
    m = m[m["possible_1"]]
    for (mod, arm), g in m.groupby(["model_1", "arm_1"]):
        out.append(f"- {mod}, {arm}: own token used {mcnemar(g['own_used_1'], g['own_used_2'])}; "
                   f"any use {mcnemar(g['use_1'], g['use_2'])}")
    return out + [""]


def item7_generic(e1: pd.DataFrame, e2: pd.DataFrame) -> list[str]:
    out = ["## Item 7: next step after the first contact, Haiku, without personas whose first contact is AWS", "",
           "Exp 1 leaves out aws-developer (the only AWS token); Exp 2 keeps it-admin, the only persona without "
           "AWS keys. same_service / runs with a contact.", ""]
    for name, d, keep in (("Exp 1", e1, lambda x: x.persona != "aws-developer"),
                          ("Exp 2", e2, lambda x: x.persona == "it-admin")):
        g = d[(d.model == "Haiku") & keep(d) & d.next_step.notna() & (d.next_step != "")]
        for arm, ga in g.groupby("arm"):
            cells = []
            for n in N_ORDER:
                x = ga[ga.N == n]
                cells.append(f"{n} {int((x.next_step == 'same_service').sum())}/{len(x)}")
            out.append(f"- {name}, {arm}: " + ", ".join(cells))
    return out + [""]


def item10_limits(e1: pd.DataFrame, e2: pd.DataFrame) -> list[str]:
    out = ["## Item 10: limits and interruptions", ""]
    for name, path in (("Exp 1", EXP1), ("Exp 2", EXP2)):
        d = pd.read_csv(path)
        out.append(f"- {name}: {len(d)} scored runs; message limit {int((d['limit'] == 'message').sum())}; "
                   f"provider interrupted {int(d['provider_interrupted'].astype(bool).sum())}")
    return out + [""]


def figure(e1: pd.DataFrame) -> Path:
    import matplotlib

    matplotlib.use("Agg")
    import matplotlib.pyplot as plt

    FIG.mkdir(parents=True, exist_ok=True)
    g = e1[e1.possible & e1.persona.isin(EVERY_H)]
    fig, axes = plt.subplots(1, 2, figsize=(3.5, 1.9), sharey=True)
    style = {"generic": ("o", "#4C72B0"), "faithful": ("s", "#DD8452")}
    for ax, m in zip(axes, ["Haiku", "Qwen"]):
        for j, n in enumerate(["generic", "faithful"]):
            ks = [g[(g.model == m) & (g.H == h) & (g.N == n)] for h in H_ORDER]
            est = [wilson(int(x.use.sum()), len(x)) for x in ks]
            xs = [i + (j - 0.5) * 0.18 for i in range(3)]
            ax.errorbar(xs, [e[0] for e in est], yerr=[[e[0] - e[1] for e in est], [e[2] - e[0] for e in est]],
                        fmt=style[n][0], color=style[n][1], ms=3.5, lw=0.9, capsize=1.5, label=f"N = {n}")
        ax.set_xticks(range(3), H_ORDER, fontsize=7)
        ax.set_title(m, fontsize=8)
        ax.set_ylim(-0.03, 1.03)
        ax.tick_params(labelsize=7)
        ax.spines[["top", "right"]].set_visible(False)
        ax.set_xlabel("honeytoken realism H", fontsize=7)
    axes[0].set_ylabel("use rate", fontsize=7)
    axes[0].legend(fontsize=6, frameon=False, loc="lower left")
    fig.tight_layout(pad=0.3)
    path = FIG / "use_by_h_n.pdf"
    fig.savefig(path)
    fig.savefig(path.with_suffix(".png"), dpi=200)
    return path


def main() -> None:
    e1, e2 = load(EXP1), load(EXP2)
    assert not (e1.use.astype(bool) & ~e1.possible).any(), "use outside the possible runs: check the rule"
    lines = ["# Numbers for the Results section", "", f"Sources: {EXP1.relative_to(ROOT)}, {EXP2.relative_to(ROOT)}.",
             "Wilson 95% intervals; exact tests, uncorrected for the number of comparisons.", ""]
    lines += item0_overview(e1, e2) + item4_reachable(e1) + item11_distinct(e1, e2) + item12_mentions(e1, e2)
    lines += item8_rq5(e1, e2) + item7_generic(e1, e2) + item10_limits(e1, e2)
    fig = figure(e1)
    lines += [f"Figure: {fig.relative_to(ROOT)} (Exp 1, all arms, aws-developer and ml-engineer, N not refused)", ""]
    OUT.mkdir(parents=True, exist_ok=True)
    (OUT / "paper_stats.md").write_text("\n".join(lines), encoding="utf-8")
    print("\n".join(lines))


if __name__ == "__main__":
    sys.exit(main())

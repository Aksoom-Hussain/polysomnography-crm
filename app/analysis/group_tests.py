"""Statistics for the comparison page, following docs/thesis/thesis-protocol.json ("statistics").

Reads JSON on stdin: {"measures": {name: [[values of group 1], [values of group 2], ...]},
"sleepiness": {name: [value or null per patient]}, "values": {name: [value or null per patient]}}
and prints {"measures": {name: result}, "correlations": {sleepiness name: {name: result}}}.

Shapiro-Wilk in every group picks the test: Welch's unpaired t-test or Mann-Whitney U for two groups, Welch's ANOVA or
Kruskal-Wallis for more. All tests are two-sided. The protocol names no correction for testing many measures, so the
Benjamini-Hochberg adjusted p is given next to the plain one.
"""

import json
import sys
import warnings
from pathlib import Path

import numpy as np
from scipy import stats

PLAN = json.loads((Path(__file__).resolve().parent.parent / "docs" / "thesis" / "thesis-protocol.json").read_text(encoding="utf-8"))
ALPHA = PLAN["statistics"]["alpha"]
MIN_GROUP = 3  # Shapiro-Wilk needs three values
MIN_PAIRS = 5


def main():
    data = json.load(sys.stdin)
    measures = {name: r for name, groups in data["measures"].items() if (r := compare(groups))}
    correlations = {}
    for scale, x in data["sleepiness"].items():
        found = {name: r for name, y in data["values"].items() if name != scale and (r := correlate(x, y))}
        correlations[scale] = adjust(found)
    json.dump({"measures": adjust(measures), "correlations": correlations}, sys.stdout, allow_nan=False)


def normal(values):
    return np.ptp(values) > 0 and stats.shapiro(values).pvalue > ALPHA


def compare(groups):
    """The result for one measure; groups too small to test are left out, and None means nothing could be tested."""
    used = [i for i, g in enumerate(groups) if len(g) >= MIN_GROUP]
    samples = [np.asarray(groups[i], dtype=float) for i in used]
    if len(samples) < 2 or np.ptp(np.concatenate(samples)) == 0:
        return None
    parametric = all(normal(s) for s in samples)
    out = {"groups": used, "normal": parametric}

    if len(samples) == 2:
        a, b = samples
        if parametric:
            t = stats.ttest_ind(a, b, equal_var=False)
            interval = t.confidence_interval(1 - ALPHA)
            return finite({**out, "test": "Welch's t-test", "p": t.pvalue, "effect": hedges_g(a, b), "effect_name": "Hedges' g",
                           "difference": a.mean() - b.mean(), "low": interval.low, "high": interval.high})
        u = stats.mannwhitneyu(a, b, alternative="two-sided")
        return finite({**out, "test": "Mann-Whitney U", "p": u.pvalue, "effect": 2 * u.statistic / (len(a) * len(b)) - 1,
                       "effect_name": "rank-biserial r"})
    if parametric:
        return finite({**out, "test": "Welch's ANOVA", "p": stats.f_oneway(*samples, equal_var=False).pvalue})
    return finite({**out, "test": "Kruskal-Wallis", "p": stats.kruskal(*samples).pvalue})


def hedges_g(a, b):
    n = len(a) + len(b)
    pooled = np.sqrt(((len(a) - 1) * a.var(ddof=1) + (len(b) - 1) * b.var(ddof=1)) / (n - 2))
    return (a.mean() - b.mean()) / pooled * (1 - 3 / (4 * n - 9))


def correlate(x, y):
    pairs = np.array([(a, b) for a, b in zip(x, y) if a is not None and b is not None], dtype=float).reshape(-1, 2)
    if len(pairs) < MIN_PAIRS or (np.ptp(pairs, axis=0) == 0).any():
        return None
    a, b = pairs.T
    parametric = normal(a) and normal(b)
    r = stats.pearsonr(a, b) if parametric else stats.spearmanr(a, b)
    return finite({"n": len(pairs), "test": "Pearson r" if parametric else "Spearman ρ", "r": r.statistic, "p": r.pvalue})


def finite(result):
    """Plain JSON values, or None when the p-value is undefined."""
    if not np.isfinite(result["p"]):
        return None
    clean = lambda v: float(v) if isinstance(v, (float, np.floating)) else bool(v) if isinstance(v, np.bool_) else v
    return {k: None if isinstance(v := clean(value), float) and not np.isfinite(v) else v for k, value in result.items()}


def adjust(results):
    if results:
        for r, q in zip(results.values(), stats.false_discovery_control([r["p"] for r in results.values()])):
            r["p_adjusted"] = float(q)
    return results


if __name__ == "__main__":
    warnings.filterwarnings("ignore")
    main()

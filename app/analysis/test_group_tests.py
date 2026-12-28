"""Checks for group_tests.py. Run: python test_group_tests.py"""

import json
import subprocess
import sys
from pathlib import Path

import numpy as np

import group_tests as gt

NORMAL_A = [4.1, 5.0, 5.2, 5.9, 6.3, 6.8, 7.4]
NORMAL_B = [7.0, 7.9, 8.1, 8.8, 9.2, 9.6, 10.5]
SKEWED = [1, 1, 1, 1, 2, 2, 60]


def test_normal_groups_get_welch_with_an_interval():
    r = gt.compare([NORMAL_A, NORMAL_B])
    assert r["test"] == "Welch's t-test" and r["normal"] is True
    # by hand: means 5.8143 and 8.7286, SDs 1.1335 and 1.1586, SE 0.6126, t = -4.757 on 11.99 df
    assert abs(r["difference"] + 2.9143) < 1e-3
    assert abs(r["p"] - 0.00047) < 2e-5, r
    assert abs(r["low"] + 4.249) < 0.01 and abs(r["high"] + 1.579) < 0.01, r
    assert -2.5 < r["effect"] < -2.3


def test_skewed_groups_get_mann_whitney():
    r = gt.compare([SKEWED, [70, 71, 72, 73, 74, 75, 76]])
    assert r["test"] == "Mann-Whitney U" and r["normal"] is False
    assert r["effect"] == -1.0 and r["p"] < 0.01  # every value of the first group is lower


def test_small_or_constant_data_is_not_tested():
    assert gt.compare([[1, 2], NORMAL_B]) is None
    assert gt.compare([[3, 3, 3], [3, 3, 3]]) is None
    r = gt.compare([[1.0], NORMAL_A, NORMAL_B])
    assert r["groups"] == [1, 2] and r["test"] == "Welch's t-test"
    assert gt.compare([NORMAL_A, NORMAL_B, [1.0, 2.1, 2.9, 4.2]])["test"] == "Welch's ANOVA"
    assert gt.compare([NORMAL_A, NORMAL_B, SKEWED])["test"] == "Kruskal-Wallis"


def test_correlation_uses_only_complete_pairs():
    x = [1, 2, 3, 4, 5, 6, None]
    r = gt.correlate(x, [2.1, 3.9, 6.2, 7.8, 10.1, None, 9])
    assert r["n"] == 5 and r["test"] == "Pearson r" and r["r"] > 0.99
    assert gt.correlate(x, [1, 1, 1, 1, 1, 1, 1]) is None
    assert gt.correlate([1, 2, 3, 4], [1, 2, 3, 4]) is None
    assert gt.correlate(list(range(7)), [1, 2, 3, 4, 5, 6, 900])["test"] == "Spearman ρ"


def test_false_discovery_adjustment():
    r = gt.adjust({"a": {"p": 0.01}, "b": {"p": 0.04}, "c": {"p": 0.03}, "d": {"p": 0.5}})
    assert np.allclose([r[k]["p_adjusted"] for k in "abcd"], [0.04, 0.16 / 3, 0.16 / 3, 0.5])
    assert gt.adjust({}) == {}


def test_the_script_prints_json():
    sent = {"measures": {"ahi": [NORMAL_A, NORMAL_B], "few": [[1], [2]]},
            "sleepiness": {"ess_total": NORMAL_A}, "values": {"ahi": NORMAL_B, "ess_total": NORMAL_A}}
    run = subprocess.run([sys.executable, "-B", str(Path(gt.__file__))], input=json.dumps(sent), capture_output=True,
                         text=True, encoding="utf-8", env={**__import__("os").environ, "PYTHONIOENCODING": "utf-8"})
    out = json.loads(run.stdout)
    assert list(out["measures"]) == ["ahi"] and list(out["correlations"]["ess_total"]) == ["ahi"], run.stderr


if __name__ == "__main__":
    tests = [f for name, f in sorted(globals().items()) if name.startswith("test_")]
    for t in tests:
        t()
        print("ok", t.__name__)
    print(f"{len(tests)} checks passed")

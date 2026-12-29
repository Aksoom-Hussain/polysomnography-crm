"""Score one PSG recording against the AASM Scoring Manual v3 and print JSON on stdout.

Usage: analyze.py RECORDING.edf [--age YEARS] [--lights-out SECONDS] [--lights-on SECONDS]
                  [--study-type diagnostic|titration|split_night|hsat|mslt|mwt] [--supplemental-o2]

Thresholds come from docs/aasm/aasm-v3.json; rule IDs in comments and output cite that manual
(see docs/aasm/README.md). Staging and microstructure come from YASA. Arousals, respiratory events,
desaturations, leg movements and heart rate events are scored here with signal heuristics that follow
the manual's definitions; they are an automatic first pass for a clinician to review.

Each part after staging runs on its own: a missing or broken channel produces a warning and leaves that
part out instead of failing the whole analysis.
"""

import argparse
import json
import sys
import warnings
from pathlib import Path

import mne
import numpy as np
import pandas as pd
import yasa
from scipy.integrate import simpson
from scipy.signal import butter, find_peaks, hilbert, sosfiltfilt, spectrogram, welch

warnings.filterwarnings("ignore")
mne.set_log_level("ERROR")

KB = json.loads((Path(__file__).resolve().parent.parent / "docs" / "aasm" / "aasm-v3.json").read_text())
EPOCH = KB["epoch_seconds"]
APNEA = KB["respiratory"]["adult"]["apnea"]
HYPOPNEA_1A = KB["respiratory"]["adult"]["hypopnea_1A"]
HYPOPNEA_1B = KB["respiratory"]["adult"]["hypopnea_1B"]
CSB = KB["respiratory"]["adult"]["cheyne_stokes"]
AROUSAL = KB["arousal"]
OXIMETER_AVERAGING_S = KB["technical"]["oximeter_max_averaging_s"]
DESAT_MIN_S = 2
LM = KB["movement"]["leg_movement"]
PLMS = KB["movement"]["plms_series"]
CARDIAC = KB["cardiac"]
ADULT_FROM = KB["age_bands"]["child_respiratory_rules"]["age_years_max_exclusive"]

STAGES = ["WAKE", "N1", "N2", "N3", "REM"]
SLEEP = (1, 2, 3, 4)
REM = 4

EEG = ["C4:M1", "C3:M2", "C4-M1", "C3-M2", "C4-A1", "C3-A2", "EEG C4-A1", "EEG C3-A2", "C4", "C3"]
FRONTAL = ["F4:M1", "F3:M2", "F4-M1", "F3-M2", "F4-A1", "F3-A2"]
OCCIPITAL = ["O2:M1", "O1:M2", "O2-M1", "O1-M2", "O2-A1", "O1-A2"]
EOG = ["E1:M2", "E1-M2", "LOC-A2", "LOC1-A2", "LOC", "EOG LOC-A2", "E1"]
EOG_RIGHT = ["E2:M2", "E2-M2", "E2:M1", "ROC-A2", "ROC1-A2", "ROC", "EOG ROC-A1", "E2"]
EMG = ["Chin 1", "Chin 2", "Chin", "EMG Chin", "Chin1-Chin2", "EMG1-EMG2"]
ECG = ["ECG", "EKG", "ECG II", "ECG1-ECG2"]
SPO2 = ["SPO2", "SpO2", "SaO2", "SAO2"]
PULSE = ["Pulse", "Pulse Rate", "HR", "PR"]
THERMAL = ["Flow Th", "Thermistor", "Thermal", "Oronasal Thermal", "Airflow"]
PRESSURE = ["Pressure Flow", "Nasal Pressure", "Flow", "PFlow", "Nasal"]
EFFORT = ["Sum RIPs", "RIPsum", "RIP Thorax", "Thorax", "RIP Abdomen", "Abdomen"]
LEGS = [["PLM l", "Leg L", "LAT", "Leg 1"], ["PLM r", "Leg R", "RAT", "Leg 2"]]


def main(argv=None):
    args = parse_args(argv)
    warn = []
    rec = Recording(args.edf, warn)

    eeg = rec.pick(EEG)
    if eeg is None:
        raise SystemExit("No usable central EEG channel; tried " + ", ".join(EEG))
    eog, emg = rec.pick(EOG), rec.pick(EMG)
    frontal, occipital, roc = rec.pick(FRONTAL), rec.pick(OCCIPITAL), rec.pick(EOG_RIGHT)
    if emg is None:
        warn.append("No usable chin EMG: staging is less reliable and REM arousals (V.A.1) are not scored.")

    edits = read_edits(args.edits)
    raw = rec.raw([c for c in dict.fromkeys([eeg, eog, emg, frontal, occipital, roc]) if c])
    section(warn, "EEG amplitude", check_amplitude, raw, eeg, warn)
    if edits["auto"]:
        auto, confidence = edits["auto"]["hypnogram"], edits["auto"]["confidence"]
    else:
        hyp = yasa.SleepStaging(raw, eeg, eog_name=eog, emg_name=emg).predict()
        auto, confidence = hyp.hypno.astype(str).tolist(), hyp.proba.max(axis=1).round(2).tolist()
    imported = edits["imported"]
    base = fit_stages(imported["stages"], len(auto)) if imported else auto
    labels, edited_epochs = apply_epoch_edits(base, edits["epochs"])
    hypno = np.array([STAGES.index(s) if s in STAGES else -1 for s in labels])

    e0, e1 = lights_window(len(hypno), args.lights_out, args.lights_on)
    stats = sleep_stats(hypno, e0, e1)
    stage = second_stages(hypno, e0, e1)
    tst_h = stats["TST"] / 60

    population = "unknown" if args.age is None else "adult" if args.age >= ADULT_FROM else "pediatric"
    if population == "unknown":
        warn.append("Age unknown: adult rules applied and severity graded as adult.")
    if population == "pediatric":
        warn.append(
            f"Patient is {args.age:.0f}: pediatric respiratory rules (VIII.2) are not implemented. "
            "Adult thresholds were applied and severity is not graded."
        )

    if args.study_type in STUDY_TYPE_WARNINGS:
        warn.append(STUDY_TYPE_WARNINGS[args.study_type])
    if args.supplemental_o2:
        warn.append("Supplemental O2 was used: desaturation-based hypopneas and ODI may be undercounted (VIII.1.D.N3, II.1.F.N1).")

    result = {
        "engine": f"yasa {yasa.__version__} + aasm-v{KB['source']['version']} rules",
        "manual": f"{KB['source']['title']}, v{KB['source']['version']} ({KB['source']['year']})",
        "epoch_seconds": EPOCH,
        "patient": {"age": args.age, "population": population},
        "study": {"type": args.study_type, "supplemental_o2": args.supplemental_o2},
        "lights": {
            "out": e0 * EPOCH,
            "on": e1 * EPOCH,
            "source": "clinician" if args.lights_out is not None or args.lights_on is not None else "recording",
        },
        "channels": {"eeg": eeg, "eog": eog, "emg": emg},
        "hypnogram": labels,
        "auto_hypnogram": auto,
        "confidence": confidence,
        "scoring": {
            "edited_epochs": edited_epochs,
            "imported": imported and {"format": imported["format"], "epochs": sum(s in STAGES for s in base)},
            "added_events": len(edits["added"]),
            "deleted_events": len(edits["deleted"]),
        },
        "stats": stats,
        "rules": {"stats": "II.1.B", "staging": ("IV.1 (manual, imported)" if imported else "IV.1 (automatic, YASA)")
                  + (" with manual edits" if edited_epochs else "")},
        "events": [],
        "warnings": warn,
    }
    if imported:
        result["agreement"] = agreement(labels[e0:e1], auto[e0:e1])
        if unscored := sum(s not in STAGES for s in labels[e0:e1]):
            warn.append(f"The imported staging leaves {unscored} epochs between lights out and lights on unscored; "
                        "they count as neither sleep nor wake.")
    if stats["TRT"] < 120:
        warn.append("Less than 2 h between lights out and on: indices are unreliable.")

    lit = hypno.copy()
    lit[:e0], lit[e1:] = -1, -1
    result["signal_loss"] = section(warn, "Signal loss", signal_loss, raw, eeg, stage, warn)
    lists, compared = edits["lists"], {}

    def listed(group, automatic):
        """The imported list of this group, compared with the automatic events; else the automatic events."""
        if group not in lists:
            return automatic, 0
        events, in_wake = place_imported(lists[group], stage)
        compared[group] = event_agreement(events, automatic, tst_h)
        return events, in_wake

    arousals, _ = listed("arousal", section(warn, "Arousals", score_arousals, raw, eeg, occipital, emg, stage) or [])
    arousals = apply_event_edits(arousals, {"arousal"}, edits, stage)
    result["rules"]["arousal"] = AROUSAL["rule"]

    leads = [c for c in dict.fromkeys([frontal, eeg, occipital]) if c]
    result["microstructure"] = section(
        warn, "Microstructure", microstructure, raw, lit, leads, eeg, frontal or eeg, eog, roc, arousals)
    result["bandpower"] = section(warn, "Band power", bandpower, raw, eeg, lit, arousals)
    result["spectral"] = section(warn, "Spectral power", spectral, raw, eeg, frontal or eeg, lit, arousals)
    result["aperiodic"] = section(warn, "Aperiodic slope", aperiodic, raw, eeg, lit, arousals)

    spo2 = section(warn, "SpO2", rec.oximetry_series, rec.pick(SPO2), len(stage))
    if spo2 is not None:
        result["channels"]["spo2"] = rec.last
        desats = section(warn, "Desaturations", detect_desaturations, spo2, stage)
        if desats is not None:
            desats, _ = listed("desaturation", desats)
            measure_desaturations(desats, spo2)
            desats = apply_event_edits(desats, {"desaturation"}, edits, stage)
            result["spo2"] = oximetry_summary(spo2, stage, tst_h, desats, warn)
            result["events"] += desats

    pressure, thermal, effort = rec.pick(PRESSURE), rec.pick(THERMAL), rec.pick(EFFORT)
    respiratory_events = []
    if pressure or thermal or "respiratory" in lists:
        if not (pressure or thermal):
            warn.append("No airflow channel: the imported respiratory events have no automatic scoring to compare with.")
        elif thermal is None:
            warn.append("No oronasal thermal channel: apneas scored on nasal pressure (VIII.1.A.2, recommended alternative).")
        if effort is None and (pressure or thermal):
            warn.append("No effort belt: apneas are not split into obstructive, central and mixed (VIII.1.C.2-4).")
        res = section(
            warn, "Respiratory", detect_respiratory,
            rec.envelope(pressure, len(stage)) if pressure else None,
            rec.envelope(thermal, len(stage)) if thermal else None,
            rec.envelope(effort, len(stage)) if effort else None,
            spo2, stage, arousals,
        ) if pressure or thermal else ([], 0)
        if res:
            respiratory_events, skipped_wake = res
            if "respiratory" in lists:
                respiratory_events, skipped_wake = listed("respiratory", respiratory_events if pressure or thermal else None)
                qualify_hypopneas(respiratory_events, spo2, arousals)
            respiratory_events = apply_event_edits(respiratory_events, RESPIRATORY_TYPES, edits, stage)
            result["respiratory"] = respiratory_summary(respiratory_events, stats, population, skipped_wake)
            result["respiratory"].update(pressure_channel=pressure, thermal_channel=thermal, effort_channel=effort)
            if spo2 is not None:
                result["respiratory"]["hypoxic_burden"] = section(
                    warn, "Hypoxic burden", hypoxic_burden, spo2, stage, respiratory_events, tst_h)
            result["events"] += respiratory_events
            result["rules"].update(apnea=APNEA["rule"], hypopnea=HYPOPNEA_1A["rule"], hypopnea_4=HYPOPNEA_1B["rule"])
    else:
        warn.append("No airflow channel: respiratory events (VIII.1) are not scored.")

    if pulse := rec.pick(PULSE):
        result["channels"]["pulse"] = pulse
        hr = section(warn, "Pulse", rec.second_means, pulse, len(stage))
        res = section(warn, "Heart rate", score_heart_rate, hr, stage, args.age) if hr is not None else None
        if res:
            result["pulse"], cardiac_events = res
            result["events"] += cardiac_events
            result["rules"].update(tachycardia=CARDIAC["sinus_tachycardia"]["rule"],
                                   bradycardia=CARDIAC["sinus_bradycardia"]["rule"])

    if ecg := rec.pick(ECG):
        res = section(warn, "ECG", score_ecg, *rec.signal(ecg), stage, args.age)
        if res:
            result["channels"]["ecg"] = ecg
            result["ecg"], pauses = res
            result["events"] += pauses
            result["rules"]["asystole"] = CARDIAC["asystole"]["rule"]
            if pauses:
                warn.append(f"{len(pauses)} possible cardiac pause(s) over {CARDIAC['asystole']['pause_gt_s']} s "
                            "(VI.B.3): check each on the ECG trace.")

    legs = [(name, *rec.signal(name)) for name in (rec.pick(names) for names in LEGS) if name]
    plm_events = []
    if legs:
        res = section(warn, "Leg movements", score_leg_movements, legs, stage, respiratory_events, warn)
        if res:
            plm_events, movement = res
            plm_events, _ = listed("plm", plm_events)
            plm_events = apply_event_edits(plm_events, {"plm"}, edits, stage)
            result["plm"] = plm_summary(movement, plm_events, arousals, tst_h)
            result["events"] += plm_events
            result["rules"]["plms"] = f"{LM['rule']}, {PLMS['rule']}"

    if compared:
        result["event_agreement"] = compared
        result["rules"]["imported_events"] = ", ".join(compared)
    if unused := [g for g in lists if g not in compared]:
        warn.append(f"Imported {', '.join(unused)} events were not used: this recording has no usable channel for them.")
    if "respiratory" in compared:
        warn.append("Apneas and hypopneas are the imported ones. The AHI follows the rule they were scored by: DOMINO's "
                    "default Adult profile needs a 4% desaturation and ignores arousals (as VIII.1.D.1B); its Adult AASM "
                    "profile takes 3% or an arousal (VIII.1.D.1A). Check which one was used before comparing nights.")
    if "desaturation" in compared:
        warn.append("Desaturations are the imported ones. DOMINO's default Adult profile lists only falls of 4% or more, "
                    "which makes the ODI 3% too low.")
    if "plm" in compared:
        warn.append("Periodic leg movements are the imported ones; the count of all leg movements in sleep is still automatic.")
    result["arousals"] = summarize_arousals(arousals, respiratory_events, plm_events, tst_h)
    result["events"] += [{"type": "arousal", **a} for a in arousals]
    result["events"].sort(key=lambda e: e["start"])
    json.dump(clean(result), sys.stdout, allow_nan=False)


def parse_args(argv):
    p = argparse.ArgumentParser(description="Score a PSG recording (AASM v3).")
    p.add_argument("edf")
    p.add_argument("--age", type=float)
    p.add_argument("--lights-out", type=float, help="seconds from recording start")
    p.add_argument("--lights-on", type=float, help="seconds from recording start")
    p.add_argument("--study-type", default="diagnostic")
    p.add_argument("--supplemental-o2", action="store_true")
    p.add_argument("--edits", help="JSON with manual scoring edits, or - to read it from stdin")
    return p.parse_args(argv)


RESPIRATORY_TYPES = {"obstructive_apnea", "central_apnea", "mixed_apnea", "apnea", "hypopnea"}
EDITABLE_TYPES = RESPIRATORY_TYPES | {"arousal", "desaturation", "plm"}


def read_edits(source):
    """Manual scoring edits (III.A.5): an imported hypnogram, imported event lists by group, epoch stages,
    added events, deleted events, and the automatic hypnogram to apply them to (so YASA does not re-stage the night)."""
    empty = {"auto": None, "imported": None, "lists": {}, "epochs": {}, "added": [], "deleted": []}
    if not source:
        return empty
    data = json.load(sys.stdin if source == "-" else open(source))
    out = {**empty, **{k: v for k, v in data.items() if v is not None}}
    for key in ("added", "deleted"):
        out[key] = [e for e in out[key] if e.get("type") in EDITABLE_TYPES]
    return out


def apply_epoch_edits(auto, epochs):
    labels, edited = list(auto), []
    for key, stage in epochs.items():
        i = int(key)
        if 0 <= i < len(labels) and stage in STAGES and labels[i] != stage:
            labels[i] = stage
            edited.append(i)
    return labels, sorted(edited)


def fit_stages(stages, n):
    """The imported hypnogram on the recording's epochs; what it does not stage is UNS, never the automatic stage."""
    known = [s if s in STAGES else "UNS" for s in stages[:n]]
    return known + ["UNS"] * (n - len(known))


def agreement(manual, auto):
    """Epoch-by-epoch agreement of automatic with manual staging: percent, Cohen's kappa, and per stage the share of
    manual epochs found (sensitivity) and of automatic epochs confirmed (precision). Rows of the matrix are manual."""
    pairs = [(STAGES.index(m), STAGES.index(a)) for m, a in zip(manual, auto) if m in STAGES and a in STAGES]
    if not pairs:
        return None
    matrix = np.zeros((len(STAGES), len(STAGES)), dtype=int)
    for m, a in pairs:
        matrix[m, a] += 1
    n, hits = matrix.sum(), np.diag(matrix)
    of_manual, of_auto = matrix.sum(axis=1), matrix.sum(axis=0)
    observed, expected = hits.sum() / n, (of_manual * of_auto).sum() / n**2
    share = lambda k, total: float(k / total) if total else None
    return {
        "epochs": int(n),
        "percent": round(float(observed) * 100, 1),
        "kappa": float((observed - expected) / (1 - expected)) if expected < 1 else None,
        "stages": {name: {"manual": int(of_manual[i]), "auto": int(of_auto[i]),
                          "sensitivity": share(hits[i], of_manual[i]), "precision": share(hits[i], of_auto[i])}
                   for i, name in enumerate(STAGES)},
        "matrix": matrix.tolist(),
    }


def place_imported(events, stage):
    """Imported events that touch sleep, on whole seconds like the automatic ones, and how many lie in wake."""
    placed = []
    for e in events:
        start, duration = int(e["start"]), max(int(round(e["duration"])), 1)
        # An arousal ends sleep, so the second before it counts too.
        if in_sleep(stage, max(start - 1, 0) if e["type"] == "arousal" else start, start + duration):
            placed.append({"type": e["type"], "start": start, "duration": duration,
                           "stage": event_stage(stage, start, start + duration), "source": "imported"})
    return sorted(placed, key=lambda e: e["start"]), len(events) - len(placed)


def event_agreement(manual, auto, tst_h):
    """Events both scorings have, of any type in the group: overlapping, each used once, in order of time.
    auto is None when the recording has no channel to score automatically."""
    index = lambda events: round(len(events) / tst_h, 1) if tst_h else None
    if auto is None:
        return {"manual": len(manual), "auto": None, "found": None, "manual_index": index(manual),
                "auto_index": None, "sensitivity": None, "precision": None}
    used, found = set(), 0
    for m in manual:
        hit = next((i for i, a in enumerate(auto) if i not in used and overlaps(m, a)), None)
        if hit is not None:
            used.add(hit)
            found += 1
    return {
        "manual": len(manual), "auto": len(auto), "found": found,
        "manual_index": index(manual), "auto_index": index(auto),
        "sensitivity": found / len(manual) if manual else None,
        "precision": found / len(auto) if auto else None,
    }


def qualify_hypopneas(events, spo2, arousals):
    """An imported hypopnea keeps its scorer's judgement (1A); the SpO2 fall measured here decides 1B."""
    for e in events:
        if e["type"] != "hypopnea" or e.get("source") != "imported":
            continue
        a, b = e["start"], e["start"] + e["duration"]
        drop = desat_drop(spo2, a, b)
        e.update(desat=drop, arousal=any(a <= x["start"] <= b + 5 for x in arousals),
                 rules=["1A", "1B"] if drop is not None and drop >= HYPOPNEA_1B["desat_pct"] else ["1A"])


def measure_desaturations(events, spo2):
    """An event list holds times only, so the depth of an imported desaturation is read from the SpO2 signal."""
    for e in events:
        if e.get("source") != "imported":
            continue
        a, b = e["start"], e["start"] + e["duration"]
        dip, before = spo2[a:b], spo2[max(a - 30, 0):b]
        if not np.isnan(dip).all():
            nadir = float(np.nanmin(dip))
            e.update(nadir=round(nadir, 1), drop=round(float(np.nanmax(before)) - nadir, 1))


def overlaps(a, b):
    return a["start"] < b["start"] + b["duration"] and b["start"] < a["start"] + a["duration"]


def apply_event_edits(events, types, edits, stage):
    """Drop automatic events a scorer deleted (same type, overlapping) and add the scorer's own."""
    deleted = [d for d in edits["deleted"] if d["type"] in types]
    kept = [e for e in events if not any(e["type"] == d["type"] and overlaps(e, d) for d in deleted)]
    added = []
    for a in edits["added"]:
        if a["type"] not in types:
            continue
        start, duration = int(a["start"]), max(int(round(a["duration"])), 1)
        event = {"type": a["type"], "start": start, "duration": duration,
                 "stage": event_stage(stage, start, start + duration), "source": "manual"}
        if a["type"] == "hypopnea":
            drop = a.get("drop")
            event.update(desat=drop, arousal=False,
                         rules=["1A", "1B"] if drop is not None and drop >= HYPOPNEA_1B["desat_pct"] else ["1A"])
        if a["type"] == "desaturation" and a.get("drop") is not None:
            event["drop"] = a["drop"]
        added.append(event)
    return sorted(kept + added, key=lambda e: e["start"])


STUDY_TYPE_WARNINGS = {
    "titration": "PAP titration: events should be scored on PAP device flow (VIII.1.A.5); this used the recorded airflow channels.",
    "split_night": "Split night: the diagnostic and titration parts are scored together; set lights to the diagnostic part for a diagnostic AHI.",
    "hsat": "HSAT: report REI over monitoring time (IX.1.B.7); AHI here uses EEG-based total sleep time.",
    "mslt": "MSLT: nap-by-nap latencies (II.2.C-D) are not produced; values cover the whole recording.",
    "mwt": "MWT: trial-by-trial latencies (II.2.C, E) are not produced; values cover the whole recording.",
}


def section(warn, name, fn, *args):
    try:
        return fn(*args)
    except Exception as e:  # one broken channel must not lose the rest of the night
        warn.append(f"{name} not scored: {type(e).__name__}: {e}")
        return None


class Recording:
    """Reads channels on demand and skips ones that are flat or disconnected. A derivation the file lacks, such as
    C4-M1, is made from its two electrodes when both were recorded."""

    def __init__(self, path, warn):
        self.path, self.warn = path, warn
        header = mne.io.read_raw_edf(path, preload=False, encoding="latin1")
        self.labels, self.units = header.ch_names, dict(header._orig_units)
        self.derived = {}
        for name in EEG + FRONTAL + OCCIPITAL + EOG + EOG_RIGHT + EMG + ECG:
            pair = tuple(name.split("-"))
            if name not in self.labels and len(pair) == 2 and all(p in self.labels for p in pair):
                self.derived[name] = pair
        self.labels = self.labels + list(self.derived)
        self.cache, self.rejected, self.last = {}, set(), None

    def pick(self, names):
        for name in names:
            if name not in self.labels or name in self.rejected:
                continue
            x, sf = self.signal(name)
            if is_flat(x, sf):
                self.rejected.add(name)
                self.warn.append(f"{name} looks flat or disconnected and was skipped.")
                continue
            self.last = name
            return name
        return None

    def raw(self, names):
        files = dict.fromkeys(p for name in names for p in self.derived.get(name, (name,)))
        raw = mne.io.read_raw_edf(self.path, include=list(files), preload=True, encoding="latin1")
        made = [name for name in names if name in self.derived]
        if made:
            data = np.array([np.subtract(*raw.get_data(picks=list(self.derived[name]))) for name in made])
            raw.add_channels([mne.io.RawArray(data, mne.create_info(made, raw.info["sfreq"], "eeg"))], force_update_info=True)
        return raw.pick(names)

    def signal(self, name):
        if name not in self.cache:
            raw = self.raw([name])
            unit = self.units.get(self.derived.get(name, (name,))[0])
            micro = unit in ("µV", "uV")  # MNE types every EDF channel as EEG
            self.cache[name] = (raw.get_data(units="uV" if micro else None)[0], raw.info["sfreq"])
        return self.cache[name]

    def second_means(self, name, n):
        x, sf = self.signal(name)
        return fit(per_second(x, sf), n, np.nan)

    def oximetry_series(self, name, n):
        if name is None:
            raise ValueError("no usable SpO2 channel")
        spo2 = self.second_means(name, n)
        spo2[(spo2 < 50) | (spo2 > 100)] = np.nan
        spo2 = pd.Series(spo2).interpolate(limit=10, limit_area="inside")
        # III: oximeter averaging <=3 s, so single-sample peaks do not set the desaturation baseline
        return spo2.rolling(OXIMETER_AVERAGING_S, center=True, min_periods=1).mean().to_numpy()

    def envelope(self, name, n):
        x, sf = self.signal(name)
        return fit(envelope(x, sf), n, np.nan)


PLAUSIBLE_EEG_UV = (2, 150)  # typical SD of a 30 s epoch of scalp EEG, with a wide margin


def check_amplitude(raw, channel, warn):
    """N3 and slow waves are scored on absolute µV (IV.5), so a file with the wrong scaling must not pass silently."""
    x, n = raw.get_data(picks=[channel], units="uV")[0], int(EPOCH * raw.info["sfreq"])
    if len(x) < n:
        return
    sd = float(np.median(x[: len(x) // n * n].reshape(-1, n).std(axis=1)))
    if not PLAUSIBLE_EEG_UV[0] <= sd <= PLAUSIBLE_EEG_UV[1]:
        warn.append(f"{channel} has an implausible EEG amplitude (typical SD {sd:.3g} µV): check the units and scaling of "
                    "the export. Staging, slow waves and power depend on them.")


def lost_samples(x, sf, min_s):
    """Samples in stretches of at least min_s where the signal does not change at all, as when a wireless headbox
    loses its connection or a lead comes off. A recorded signal always carries some noise."""
    lost = np.zeros(len(x), dtype=bool)
    for a, b in runs(np.abs(np.diff(x)) < 1e-9):
        if b - a >= min_s * sf:
            lost[a:b + 1] = True
    return lost


def signal_loss(raw, channel, stage, warn):
    sf = raw.info["sfreq"]
    lost = lost_samples(raw.get_data(picks=[channel], units="uV")[0], sf, 1)
    lit = np.repeat(stage >= 0, int(round(sf)))
    k = min(len(lit), len(lost))
    out = {"channel": channel, "minutes": round(float((lost[:k] & lit[:k]).sum() / sf / 60), 1),
           "episodes": sum(bool(lit[min(a, k - 1)]) for a, _ in runs(lost[:k]))}
    if out["minutes"] >= 1:
        warn.append(f"The signal was lost {out['episodes']} times between lights out and on, {out['minutes']} min in all "
                    f"({channel} completely flat): staging and events there are unreliable.")
    return out


def is_flat(x, sf=None, window_s=300):
    """Flat or stuck at a rail for most of the night (a slow channel may hold one value for a while)."""
    if len(x) == 0 or np.nanstd(x) == 0:
        return True
    w = int((sf or 1) * window_s)
    k = len(x) // w
    if k == 0:
        return False
    return float(np.mean(np.ptp(x[: k * w].reshape(k, w), axis=1) < 1e-6)) > 0.8


def per_second(x, sf):
    step = max(int(round(sf)), 1)
    return x[: len(x) // step * step].reshape(-1, step).mean(axis=1)


def fit(x, n, fill):
    return x[:n] if len(x) >= n else np.concatenate([x, np.full(n - len(x), fill)])


def runs(mask):
    edges = np.diff(np.concatenate([[0], np.asarray(mask, dtype=np.int8), [0]]))
    return list(zip(np.flatnonzero(edges == 1), np.flatnonzero(edges == -1)))


def merge_runs(spans, gap):
    merged = []
    for a, b in spans:
        if merged and a - merged[-1][1] < gap:
            merged[-1] = (merged[-1][0], b)
        else:
            merged.append((a, b))
    return merged


def lights_window(n_epochs, lights_out, lights_on):
    e0 = 0 if lights_out is None else int(round(lights_out / EPOCH))
    e1 = n_epochs if lights_on is None else int(round(lights_on / EPOCH))
    e0 = min(max(e0, 0), n_epochs)
    return e0, min(max(e1, e0 + 1), n_epochs)


def second_stages(hypno, e0, e1):
    """Stage per second; -1 outside lights out-lights on, so nothing there counts."""
    stage = np.repeat(hypno, EPOCH).astype(int)
    stage[: e0 * EPOCH] = -1
    stage[e1 * EPOCH:] = -1
    return stage


def in_sleep(stage, a, b):
    """VIII.1.C.N3: an event counts if it starts or ends in a sleep epoch."""
    return stage[min(a, len(stage) - 1)] in SLEEP or stage[min(max(b - 1, 0), len(stage) - 1)] in SLEEP


def event_stage(stage, a, b):
    s = stage[min(a, len(stage) - 1)]
    return STAGES[s if s in SLEEP else stage[min(b - 1, len(stage) - 1)]]


def sleep_stats(hypno, e0, e1):
    """II.1.B with TRT = lights out to lights on, R latency from sleep onset, WASO = TRT - SL - TST."""
    h = hypno[e0:e1]
    m = EPOCH / 60
    asleep = np.isin(h, SLEEP)
    out = {"TRT": len(h) * m, "TIB": len(hypno) * m, "TST": asleep.sum() * m, "WAKE": (h == 0).sum() * m}
    onset = int(np.argmax(asleep)) if asleep.any() else None
    rem = np.flatnonzero(h == REM)
    out["SOL"] = None if onset is None else onset * m
    out["Lat_REM"] = None if onset is None or rem.size == 0 else (rem[0] - onset) * m
    out["WASO"] = None if onset is None else out["TRT"] - out["SOL"] - out["TST"]
    out["SE"] = out["TST"] / out["TRT"] * 100 if out["TRT"] else None
    out["SPT"] = None if onset is None else (len(h) - int(np.argmax(asleep[::-1])) - onset) * m
    for code, name in enumerate(STAGES[1:], start=1):
        out[name] = (h == code).sum() * m
        out["%" + name] = out[name] / out["TST"] * 100 if out["TST"] else None
    return out


NREM_STAGES = (2, 3)
# Per-event YASA columns averaged per channel and stage. Spindle "Frequency" is each spindle's median
# instantaneous frequency; slow-wave "Frequency" is 1 / Duration and "Slope" runs negative peak to mid-crossing.
SPINDLE_FEATURES = {"duration_s": "Duration", "frequency_hz": "Frequency", "amplitude_uv": "Amplitude",
                    "oscillations": "Oscillations"}
SLOW_WAVE_FEATURES = {"duration_s": "Duration", "frequency_hz": "Frequency", "slope_uv_s": "Slope",
                      "ptp_uv": "PTP", "neg_peak_uv": "ValNegPeak"}


SPINDLE_BAND = (11, 16)
FAST_SPINDLE_HZ = 13
COUPLING_SIGMA = (12, 16)
DELTA = (0.5, 4)


def clean_hypno(raw, hypno, channel, arousals):
    """Hypnogram at the data's sampling rate with every scored arousal blanked (-1), so detectors and band
    power skip arousal time and stage minutes shrink to match."""
    sf = raw.info["sfreq"]
    up = yasa.hypno_upsample_to_data(hypno, 1 / EPOCH, raw.get_data(picks=[channel])[0], sf).copy()
    for a in arousals:
        up[int(a["start"] * sf):int((a["start"] + a["duration"]) * sf)] = -1
    return up, sf


def microstructure(raw, hypno, channels, spindle_channel, slow_wave_channel, loc, roc, arousals):
    """Spindles and slow waves from YASA's detectors, split by N2 and N3 for each EEG channel, outside arousals.
    The headline figures come from the AASM regions: spindles central, slow waves frontal (IV.1.A.N3)."""
    up, sf = clean_hypno(raw, hypno, channels[0], arousals)
    full, _ = clean_hypno(raw, hypno, channels[0], [])
    minutes = {code: (up == code).sum() / sf / 60 for code in NREM_STAGES}
    excluded = round(float((np.isin(full, NREM_STAGES) & (up == -1)).sum() / sf / 60), 1)
    out = {"excluded_nrem_minutes": excluded}

    sp = yasa.spindles_detect(raw.copy().pick(channels), hypno=up, include=NREM_STAGES, freq_sp=SPINDLE_BAND)
    out["spindles"] = event_metrics(sp, SPINDLE_FEATURES, channels, spindle_channel, minutes)
    out["spindles"]["detector"] = "yasa.spindles_detect (11-16 Hz, 0.5-2 s), arousals excluded"
    rows = primary_rows(sp, spindle_channel)
    out["spindles"]["subtypes"] = {
        "slow": stage_metrics(None if rows is None else rows[rows["Frequency"] < FAST_SPINDLE_HZ],
                              SPINDLE_FEATURES, minutes),
        "fast": stage_metrics(None if rows is None else rows[rows["Frequency"] >= FAST_SPINDLE_HZ],
                              SPINDLE_FEATURES, minutes),
    }

    sw = yasa.sw_detect(raw.copy().pick(channels), hypno=up, include=NREM_STAGES, coupling=True,
                        coupling_params={"freq_sp": COUPLING_SIGMA})
    out["slow_waves"] = event_metrics(sw, SLOW_WAVE_FEATURES, channels, slow_wave_channel, minutes)
    out["slow_waves"]["detector"] = "yasa.sw_detect (defaults: 0.3-1.5 Hz, 75-350 µV peak-to-peak), arousals excluded"
    out["coupling"] = {
        "channel": spindle_channel,
        "sigma_hz": list(COUPLING_SIGMA),
        "phase_convention": "0° = slow-wave up-state (positive peak), ±180° = down-state",
        "stages": coupling(primary_rows(sw, spindle_channel)),
    }

    if loc and roc:
        data = raw.get_data(picks=[loc, roc], units="uV")
        rem = yasa.rem_detect(data[0], data[1], sf, hypno=up, include=REM)
        n = 0 if rem is None else len(rem.summary())
        rem_min = (up == REM).sum() / sf / 60
        out["rems"] = {"count": n, "density": round(n / rem_min, 2) if rem_min else None}

    return out


def primary_rows(detection, channel):
    if detection is None:
        return None
    events = detection.summary()
    return events[events["Channel"] == channel]


def stage_metrics(rows, features, minutes):
    """Count, density (/min of that stage) and mean features for N2 and N3."""
    out = {}
    for code in NREM_STAGES:
        sel = rows[rows["Stage"] == code] if rows is not None else []
        m = minutes[code]
        out[STAGES[code]] = {
            "count": len(sel),
            "minutes": round(float(m), 1),
            "density": round(len(sel) / m, 2) if m else None,
            **{key: round(float(sel[col].mean()), 2) if len(sel) else None for key, col in features.items()},
        }
    return out


def event_metrics(detection, features, channels, primary, minutes):
    """stage_metrics per channel, plus N2+N3 pooled; the headline is the primary channel."""
    events = None if detection is None else detection.summary()
    total = sum(minutes.values())
    by_channel = {}
    for ch in channels:
        rows = events[events["Channel"] == ch] if events is not None else None
        n = 0 if rows is None else len(rows)
        by_channel[ch] = {
            "count": n,
            "density": round(n / total, 2) if total else None,
            "stages": stage_metrics(rows, features, minutes),
        }

    return {"channel": primary, **by_channel[primary], "channels": by_channel}


def coupling(rows):
    """SO-sigma coupling per stage (Vallat 2021): circular mean phase of the slow wave at the sigma peak,
    its vector length (0 = scattered, 1 = always the same phase) and the mean ndPAC."""
    out = {}
    for code in NREM_STAGES:
        sel = rows[(rows["Stage"] == code) & rows["PhaseAtSigmaPeak"].notna()] if rows is not None else []
        if not len(sel):
            out[STAGES[code]] = {"count": 0, "phase_deg": None, "vector_length": None, "ndpac": None}
            continue
        vector = np.exp(1j * sel["PhaseAtSigmaPeak"].to_numpy()).mean()
        out[STAGES[code]] = {
            "count": len(sel),
            "phase_deg": round(float(np.degrees(np.angle(vector))), 1),
            "vector_length": round(float(np.abs(vector)), 3),
            "ndpac": round(float(sel["ndPAC"].mean()), 3),
        }
    return out


def bandpower(raw, eeg, hypno, arousals=()):
    up, sf = clean_hypno(raw, hypno, eeg, arousals)
    data = raw.get_data(picks=[eeg], units="uV")[0]
    out = {}
    for code, name in enumerate(STAGES):
        if (up == code).sum() < 4 * EPOCH * sf:
            continue
        row = yasa.bandpower(data, sf, hypno=up, include=(code,), relative=True).iloc[0]
        out[name] = {b: round(float(row[b]), 3) for b in ["Delta", "Theta", "Alpha", "Sigma", "Beta"]}
    return out


def spectral(raw, eeg, frontal, hypno, arousals):
    """Absolute band power (µV², area under the Welch PSD) per stage outside arousals, and slow-wave activity
    dissipation: mean delta power of clean N2/N3 epochs in the first NREM period (sleep onset to first REM)
    against the last (after the last REM)."""
    up, sf = clean_hypno(raw, hypno, eeg, arousals)
    data = raw.get_data(picks=[eeg], units="uV")[0]
    absolute = {}
    for code in NREM_STAGES + (REM,):
        if (up == code).sum() < 4 * EPOCH * sf:
            continue
        row = yasa.bandpower(data, sf, hypno=up, include=(code,), relative=False).iloc[0]
        absolute[STAGES[code]] = {b: round(float(row[b]), 1) for b in ["Delta", "Sigma"]}

    return {"channel": eeg, "absolute_uv2": absolute,
            "swa_dissipation": swa_dissipation(raw, frontal, hypno, arousals)}


APERIODIC_BAND = (1, 30)


def aperiodic(raw, eeg, hypno, arousals):
    """Exponent of the 1/f background of the EEG spectrum per stage outside arousals, by IRASA, which separates it
    from oscillations such as spindles. A larger exponent is a steeper spectrum (deeper sleep)."""
    low = raw.copy().pick([eeg]).resample(128)  # IRASA stretches the band by up to 1.95, which still fits below 64 Hz
    up, sf = clean_hypno(low, hypno, eeg, arousals)
    x = low.get_data(units="uV")[0]
    out = {}
    for code, name in enumerate(STAGES):
        if (up == code).sum() < 4 * EPOCH * sf:
            continue
        fit_params = yasa.irasa(x[up == code], sf=sf, ch_names=[eeg], band=APERIODIC_BAND, return_fit=True)[-1].iloc[0]
        out[name] = {"exponent": -float(fit_params["Slope"]), "r2": float(fit_params["R^2"])}
    return {"channel": eeg, "band_hz": list(APERIODIC_BAND), "method": "yasa.irasa", "stages": out}


def swa_dissipation(raw, channel, hypno, arousals):
    sf = raw.info["sfreq"]
    x = raw.get_data(picks=[channel], units="uV")[0]
    n = int(EPOCH * sf)
    k = min(len(hypno), len(x) // n)
    f, psd = welch(x[:k * n].reshape(k, n), sf, nperseg=int(4 * sf))
    band = (f >= DELTA[0]) & (f <= DELTA[1])
    delta = simpson(psd[:, band], x=f[band])

    clean = np.isin(hypno[:k], NREM_STAGES)
    for a in arousals:
        clean[int(a["start"] // EPOCH):int((a["start"] + a["duration"]) // EPOCH) + 1] = False
    rem = np.flatnonzero(hypno[:k] == REM)
    base = {"channel": channel, "band_hz": list(DELTA), "method": "first NREM period (sleep onset to first REM) vs last (after last REM)"}
    if not len(rem):
        return {**base, "first": None, "last": None, "ratio": None, "drop_pct": None, "note": "no REM sleep"}

    first = delta[:rem[0]][clean[:rem[0]]]
    last = delta[rem[-1] + 1:][clean[rem[-1] + 1:]]
    if len(first) < 10 or len(last) < 10:
        return {**base, "first": None, "last": None, "ratio": None, "drop_pct": None,
                "note": "fewer than 10 clean N2/N3 epochs in the first or last NREM period"}
    a, b = float(first.mean()), float(last.mean())
    return {**base, "first": round(a, 1), "last": round(b, 1), "ratio": round(a / b, 2) if b else None,
            "drop_pct": round((1 - b / a) * 100, 1) if a else None, "epochs": [len(first), len(last)]}


def score_arousals(raw, eeg, occipital, emg, stage):
    sf = raw.info["sfreq"]
    picks = [c for c in (eeg, occipital) if c]
    rel = np.mean([fast_power(raw.get_data(picks=[c], units="uV")[0], sf) for c in picks], axis=0)
    chin = None
    if emg:
        chin = chin_rms(raw.get_data(picks=[emg], units="uV")[0], sf)
    return detect_arousals(rel, fit(stage, len(rel), -1), chin)


def fast_power(x, sf):
    """Per-second share of 0.5-30 Hz power in alpha (8-12 Hz) and beta (16-30 Hz).

    Sigma (12-16 Hz) is left out so spindles do not read as arousals (V.A.1)."""
    f, _, s = spectrogram(x, fs=sf, nperseg=int(2 * sf), noverlap=int(sf))
    band = lambda lo, hi: s[(f >= lo) & (f < hi)].sum(axis=0)
    return (band(8, 12) + band(16, 30)) / np.maximum(band(0.5, 30), 1e-12)


def chin_rms(x, sf):
    sos = butter(4, 10, btype="high", fs=sf, output="sos")
    return np.sqrt(per_second(sosfiltfilt(sos, x) ** 2, sf))


def detect_arousals(rel, stage, chin=None):
    """V.A.1: abrupt EEG shift lasting >=3 s after >=10 s of stable sleep; in R also a chin EMG rise >=1 s.

    rel is the per-second fast-power share; stage the per-second stage (-1 outside lights out-on)."""
    # ponytail: "abrupt shift" = fast-power share above 2x its trailing 60 s sleep median; tune against manual scoring
    asleep = np.isin(stage, SLEEP)
    background = pd.Series(np.where(asleep, rel, np.nan)).rolling(60, min_periods=10).median().shift(1)
    background = background.bfill().fillna(np.nanmedian(rel)).to_numpy()
    chin_bg = None
    if chin is not None:
        chin = fit(chin, len(rel), np.nan)
        chin_bg = pd.Series(chin).rolling(30, min_periods=5).median().shift(1).bfill().to_numpy()

    need, prior = AROUSAL["min_duration_s"], AROUSAL["min_prior_stable_sleep_s"]
    arousals, last_end = [], -np.inf
    for a, b in runs(rel > 2 * background):
        if b - a < need or a < prior or a - last_end < prior or not asleep[a - prior:a].all():
            continue
        if stage[a - 1] == REM:
            if chin is None or (chin[a:b] > 2 * chin_bg[a]).sum() < AROUSAL["rem_requires_chin_emg_increase_s"]:
                continue
        arousals.append({"type": "arousal", "start": int(a), "duration": int(b - a), "stage": STAGES[stage[a - 1]]})
        last_end = b
    return arousals


def summarize_arousals(arousals, respiratory_events, plm_events, tst_h):
    """II.1.C plus V.A.N4 cause labels: respiratory, plm or spontaneous."""
    for a in arousals:
        s = a["start"]
        if any(e["start"] <= s <= e["start"] + e["duration"] + 5 for e in respiratory_events):
            a["cause"] = "respiratory"
        elif any(touches(a, e, 0.5) for e in plm_events):
            a["cause"] = "plm"
        else:
            a["cause"] = "spontaneous"
    count = lambda cause: sum(a["cause"] == cause for a in arousals)
    return {
        "count": len(arousals),
        "index": round(len(arousals) / tst_h, 1) if tst_h else None,
        "respiratory": count("respiratory"),
        "plm": count("plm"),
        "spontaneous": count("spontaneous"),
        "rule": AROUSAL["rule"],
    }


def touches(a, b, gap):
    return a["start"] < b["start"] + b["duration"] + gap and b["start"] < a["start"] + a["duration"] + gap


def detect_desaturations(spo2, stage):
    baseline = pd.Series(spo2).rolling(120, min_periods=30).max().shift(1).to_numpy()
    events = []
    for a, b in desaturations(spo2, stage, 3):
        nadir = float(np.nanmin(spo2[a:b]))
        events.append({"type": "desaturation", "start": int(a), "duration": int(b - a), "nadir": round(nadir, 1),
                       "drop": round(float(np.nanmax(baseline[a:b])) - nadir, 1)})
    return events


def oximetry_summary(spo2, stage, tst_h, events, warn, threshold=90):
    sleep = np.isin(stage, SLEEP)
    valid = sleep & ~np.isnan(spo2)
    if sleep.any() and valid.sum() / sleep.sum() < 0.8:
        warn.append(f"SpO2 is missing or out of range for {100 - valid.sum() / sleep.sum() * 100:.0f}% of sleep.")
    vals = spo2[valid]
    d3 = len(events)
    d4 = sum(e.get("drop") is not None and e["drop"] >= 4 for e in events)
    return {
        "mean": round(float(np.mean(vals)), 1) if len(vals) else None,
        "min": round(float(np.min(vals)), 1) if len(vals) else None,
        "threshold": threshold,
        "t90_minutes": round(float((vals < threshold).sum() / 60), 1),
        "t90_percent": round(float((vals < threshold).mean() * 100), 1) if len(vals) else None,
        "desaturations_3": d3,
        "desaturations_4": d4,
        "odi3": round(d3 / tst_h, 1) if tst_h else None,
        "odi4": round(d4 / tst_h, 1) if tst_h else None,
        "rules": "II.1.F.17-21",
        "smoothing_s": OXIMETER_AVERAGING_S,
        "min_desaturation_s": DESAT_MIN_S,
    }


def desaturations(spo2, stage, drop):
    """Falls of >= drop % below the highest value of the previous 2 min, counted when they touch sleep.

    The manual sets no minimum length (KB gap 10); DESAT_MIN_S drops single-sample noise, and dips less
    than 10 s apart are one event."""
    baseline = pd.Series(spo2).rolling(120, min_periods=30).max().shift(1).to_numpy()
    below = np.nan_to_num(baseline - spo2) >= drop
    spans = merge_runs(runs(below), 10)
    return [(a, b) for a, b in spans if b - a >= DESAT_MIN_S and in_sleep(stage, a, b)]


def envelope(x, sf, band=(0.1, 1.0)):
    sos = butter(2, band, btype="band", fs=sf, output="sos")
    return per_second(np.abs(hilbert(sosfiltfilt(sos, x))), sf)


def amplitude_ratio(env):
    """Amplitude against the pre-event baseline (VIII.1.B: stable breathing over the prior 2 min)."""
    # ponytail: trailing 2 min 75th percentile stands in for "mean of stable breaths"; breath-by-breath if review shows drift
    base = pd.Series(env).rolling(120, min_periods=30).quantile(0.75).shift(1).bfill().to_numpy()
    return np.nan_to_num(env / np.maximum(base, 1e-9), nan=1.0)


def detect_respiratory(pressure, thermal, effort, spo2, stage, arousals):
    """VIII.1 adult rules: apneas from the thermal sensor, hypopneas from nasal pressure."""
    hyp_ratio = amplitude_ratio(pressure if pressure is not None else thermal)
    apnea_ratio = amplitude_ratio(thermal if thermal is not None else pressure)
    effort_ratio = amplitude_ratio(effort) if effort is not None else None
    apnea_cut = 1 - APNEA["drop_pct"] / 100
    hyp_cut = 1 - HYPOPNEA_1A["drop_pct"] / 100
    min_s = APNEA["min_duration_s"]
    arousal_onsets = np.array([a["start"] for a in arousals])

    events, skipped_wake = [], 0
    for a, b in runs((hyp_ratio <= hyp_cut) | (apnea_ratio <= apnea_cut)):
        if b - a < min_s:
            continue
        if not in_sleep(stage, a, b):
            skipped_wake += 1
            continue
        base = {"start": int(a), "duration": int(b - a), "stage": event_stage(stage, a, b)}
        if any(d - c >= min_s for c, d in runs(apnea_ratio[a:b] <= apnea_cut)):
            kind = classify_apnea(effort_ratio[a:b]) if effort_ratio is not None else "apnea"
            events.append({"type": kind, **base})
            continue
        drop = desat_drop(spo2, a, b)
        arousal = bool(((arousal_onsets >= a) & (arousal_onsets <= b + 5)).any())
        meets_1a = (drop is not None and drop >= HYPOPNEA_1A["desat_pct"]) or arousal
        meets_1b = drop is not None and drop >= HYPOPNEA_1B["desat_pct"]
        if meets_1a or meets_1b:
            events.append({"type": "hypopnea", **base, "desat": drop, "arousal": arousal,
                           "rules": [r for r, ok in (("1A", meets_1a), ("1B", meets_1b)) if ok]})
    return events, skipped_wake


def respiratory_summary(events, stats, population, skipped_wake):
    tst_h = stats["TST"] / 60
    rem_h = stats["REM"] / 60
    nrem_h = (stats["N1"] + stats["N2"] + stats["N3"]) / 60
    apneas = [e for e in events if e["type"] != "hypopnea"]
    hyp_1a = [e for e in events if e["type"] == "hypopnea" and "1A" in e["rules"]]
    hyp_1b = [e for e in events if e["type"] == "hypopnea" and "1B" in e["rules"]]
    per_h = lambda n, h: round(n / h, 1) if h else None
    of = lambda kind: sum(e["type"] == kind for e in apneas)
    in_rem = lambda evs: sum(e["stage"] == "REM" for e in evs)
    ahi = per_h(len(apneas) + len(hyp_1a), tst_h)
    centrals = [e for e in apneas if e["type"] == "central_apnea"]
    return {
        "obstructive_apneas": of("obstructive_apnea"),
        "central_apneas": of("central_apnea"),
        "mixed_apneas": of("mixed_apnea"),
        "unclassified_apneas": of("apnea"),
        "hypopneas": len(hyp_1a),
        "hypopneas_4": len(hyp_1b),
        "ai": per_h(len(apneas), tst_h),
        "hi": per_h(len(hyp_1a), tst_h),
        "cai": per_h(len(centrals), tst_h),
        "ahi": ahi,
        "ahi_4": per_h(len(apneas) + len(hyp_1b), tst_h),
        "ahi_rem": per_h(in_rem(apneas) + in_rem(hyp_1a), rem_h),
        "ahi_nrem": per_h(len(apneas) + len(hyp_1a) - in_rem(apneas) - in_rem(hyp_1a), nrem_h),
        "events_in_wake": skipped_wake,
        "hypopnea_rule": f"{HYPOPNEA_1A['rule']} (>=3% desaturation or arousal); "
                         f"ahi_4 uses {HYPOPNEA_1B['rule']} (>=4% desaturation)",
        "severity": severity(ahi) if population != "pediatric" else None,
        "severity_source": "ICSD-3 adult AHI bands 5/15/30 (not part of the scoring manual)",
        "cheyne_stokes": cheyne_stokes(centrals, tst_h, stats["TRT"] / 60),
    }


def hypoxic_burden(spo2, stage, events, tst_h):
    """Azarbarzin et al., Eur Heart J 2019: area of the SpO2 fall linked to apneas and hypopneas, per hour of sleep.

    The window is the same for every event: between the peaks on either side of the dip in the average SpO2 curve
    around the event ends. The baseline is each event's highest SpO2 in the 100 s before its end. A second shared by
    two windows counts once."""
    if not tst_h:
        return None
    before, after = 100, 100
    padded = np.concatenate([np.full(before, np.nan), spo2, np.full(after + 1, np.nan)])
    ends = [min(int(e["start"] + e["duration"]), len(spo2)) for e in events]
    curves = np.array([padded[end:end + before + after + 1] for end in ends]).reshape(-1, before + after + 1)
    curves = curves[~np.isnan(curves).all(axis=1)]
    out = {"unit": "%·min/h", "events": len(curves), "method": "Azarbarzin 2019"}
    if not len(curves):
        return {**out, "value": 0.0 if not events else None, "window_s": None}
    average = np.nan_to_num(np.nanmean(curves, axis=0), nan=np.nanmax(curves))
    nadir = before + int(np.argmin(average[before:before + 61]))
    first = nadir - 90 + int(np.argmax(average[nadir - 90:nadir + 1])) if nadir >= 90 else int(np.argmax(average[:nadir + 1]))
    last = nadir + int(np.argmax(average[nadir:]))

    area, counted = 0.0, set()
    for end in ends:
        pre = padded[end:end + before + 1]
        if np.isnan(pre).all():
            continue
        baseline = np.nanmax(pre)
        for t in range(end + first - before, end + last - before + 1):
            if 0 <= t < len(spo2) and t not in counted and not np.isnan(spo2[t]):
                counted.add(t)
                area += max(baseline - spo2[t], 0)
    return {**out, "value": round(float(area / 60 / tst_h), 1), "window_s": [first - before, last - before]}


def classify_apnea(effort):
    """VIII.1.C.2-4: obstructive if effort persists, central if absent throughout, mixed if absent then present."""
    absent = effort < 0.25  # ponytail: "absent effort" = belt amplitude <25% of its own baseline
    if absent.mean() >= 0.9:
        return "central_apnea"
    lead = int(np.argmin(absent)) if not absent.all() else len(absent)
    if lead >= 3 and absent[lead:].mean() < 0.5:
        return "mixed_apnea"
    return "obstructive_apnea"


def desat_drop(spo2, a, b):
    if spo2 is None:
        return None
    pre = spo2[max(a - 30, 0):a]
    post = spo2[a:min(b + 30, len(spo2))]
    if np.isnan(pre).all() or np.isnan(post).all():
        return None
    return round(float(np.nanmax(pre) - np.nanmin(post)), 1)


def severity(ahi):
    if ahi is None:
        return None
    return "normal" if ahi < 5 else "mild" if ahi < 15 else "moderate" if ahi < 30 else "severe"


def cheyne_stokes(centrals, tst_h, monitoring_h):
    """VIII.1.G.1: >=3 consecutive central events with cycle >=40 s, >=5/h of sleep, over >=2 h of monitoring."""
    starts = sorted(e["start"] for e in centrals)
    in_runs, run = 0, starts[:1]
    for prev, cur in zip(starts, starts[1:]):
        if CSB["cycle_min_s"] <= cur - prev <= 120:  # ponytail: cycles over 2 min end a run
            run.append(cur)
            continue
        in_runs += len(run) if len(run) >= CSB["min_consecutive_central_events"] else 0
        run = [cur]
    in_runs += len(run) if len(run) >= CSB["min_consecutive_central_events"] else 0
    present = bool(tst_h and monitoring_h >= CSB["min_monitoring_h"] and in_runs / tst_h >= CSB["min_events_per_hour"])
    return {"present": present, "events": in_runs, "rule": CSB["rule"]}


def score_heart_rate(hr, stage, age):
    """II.1.D.1-3 from the oximeter pulse, with VI.B.1-2 rate rules (>30 s sustained)."""
    hr = np.where((hr >= 30) & (hr <= 200), hr, np.nan)  # outside this range is probe-off or artifact
    hr = pd.Series(hr).interpolate(limit=5, limit_area="inside").to_numpy()
    ok = ~np.isnan(hr)
    sleep = ok & np.isin(stage, SLEEP)
    out = {"source": "oximeter pulse (not ECG)"}
    for code, name in enumerate(STAGES):
        sel = ok & (stage == code)
        if sel.any():
            out[name] = round(float(hr[sel].mean()), 1)
    if sleep.any():
        out.update(mean=round(float(hr[sleep].mean()), 1), min=round(float(hr[sleep].min()), 1),
                   max=round(float(hr[sleep].max()), 1))
    if ok.any():
        steady = pd.Series(hr).rolling(5, center=True, min_periods=5).median()  # drop probe-off spikes
        out.update(recording_min=round(float(steady.min()), 1), recording_max=round(float(steady.max()), 1))

    tachy, brady = CARDIAC["sinus_tachycardia"], CARDIAC["sinus_bradycardia"]
    rules = [("tachycardia", hr > tachy["hr_gt"], tachy["sustained_gt_s"], age is None or age >= ADULT_FROM, np.nanmax),
             ("bradycardia", hr < brady["hr_lt"], brady["sustained_gt_s"], age is None or age >= brady["min_age_years"], np.nanmin)]
    events = []
    for name, mask, sustained, applies, extreme in rules:
        if not applies:
            continue
        spans = [(a, b) for a, b in runs(mask) if b - a > sustained and sleep[a:b].mean() > 0.5]
        events += [{"type": name, "start": int(a), "duration": int(b - a)} for a, b in spans]
        out[name] = {"episodes": len(spans),
                     "extreme": round(float(extreme(hr[np.concatenate([np.arange(a, b) for a, b in spans])])), 1) if spans else None}
    return out, events


def r_peaks(x, sf):
    """Sample index of each heartbeat: peaks of the smoothed squared slope of the 5-25 Hz ECG that reach 30% of the
    typical beat within 5 s."""
    sos = butter(3, (5, 25), btype="band", fs=sf, output="sos")
    window = max(int(0.12 * sf), 1)
    energy = np.convolve(np.gradient(sosfiltfilt(sos, x)) ** 2, np.ones(window) / window, "same")
    step = int(round(sf))
    peak = pd.Series(energy[: len(energy) // step * step].reshape(-1, step).max(axis=1))
    level = np.repeat(peak.rolling(11, center=True, min_periods=1).median().to_numpy(), step)
    level = fit(level, len(energy), level[-1])
    found, _ = find_peaks(energy, distance=max(int(0.3 * sf), 1))
    return found[energy[found] > 0.3 * level[found]]


def score_ecg(x, sf, stage, age):
    """Heart rate from the ECG, and pauses between beats that meet asystole (VI.B.3). Rhythm is not classified."""
    rule = CARDIAC["asystole"]
    beats = r_peaks(x, sf) / sf
    if len(beats) < 2:
        raise ValueError("no heartbeats found")
    rr, at = np.diff(beats), np.minimum(beats[1:].astype(int), len(stage) - 1)
    normal = (rr >= 0.3) & (rr <= 2)
    asleep = normal & np.isin(stage[at], SLEEP)
    out = {"beats": int(np.isin(stage[at], SLEEP).sum()), "mean": round(float(60 / rr[asleep].mean()), 1) if asleep.any() else None}
    for code, name in enumerate(STAGES):
        sel = normal & (stage[at] == code)
        if sel.sum() >= 60:
            out[name] = round(float(60 / rr[sel].mean()), 1)

    lost = lost_samples(x, sf, 0.2)  # flat or at the amplifier's limit: no signal, so no telling what the heart did
    lit = [(a, a + d) for a, d in zip(beats, rr)
           if in_sleep(stage, int(a), int(a + d)) and not lost[int(a * sf):int((a + d) * sf) + 1].any()]
    out["longest_pause_s"] = round(float(max((b - a for a, b in lit), default=0)), 1)
    if age is not None and age < rule["min_age_years"]:
        return out, []
    pauses = [{"type": "asystole", "start": int(a), "duration": round(float(b - a), 1), "stage": event_stage(stage, int(a), int(b))}
              for a, b in lit if b - a > rule["pause_gt_s"]]
    out["pauses"] = len(pauses)
    return out, pauses


def leg_activity(x, sf):
    """Candidate LMs on one leg (VII.B.1): onset 8 uV over rest, end at >=0.5 s within 2 uV of rest."""
    sos = butter(4, (10, min(100, sf * 0.45)), btype="band", fs=sf, output="sos")
    rect = np.abs(sosfiltfilt(sos, x))
    win = max(int(sf / 10), 1)
    env = rect[: len(rect) // win * win].reshape(-1, win).mean(axis=1)  # 10 Hz
    rest = float(np.percentile(env, 20))  # ponytail: night-wide 20th percentile as the relaxed baseline
    onsets = np.flatnonzero(env > rest + LM["onset_uv_above_rest"])
    quiet_need = int(LM["offset_min_duration_s"] * 10)
    quiet = np.array([a for a, b in runs(env <= rest + LM["offset_uv_above_rest_max"]) if b - a >= quiet_need])
    lms, i = [], 0
    while i < len(onsets):
        start = onsets[i]
        k = np.searchsorted(quiet, start, side="right")
        end = quiet[k] if k < len(quiet) else len(env)
        if LM["min_duration_s"] <= (end - start) / 10 <= LM["max_duration_s"]:
            lms.append((start / 10, end / 10))
        i = np.searchsorted(onsets, end, side="left")
    return lms, rest


def score_leg_movements(legs, stage, respiratory_events, warn):
    tagged, rests = [], {}
    for name, x, sf in legs:
        lms, rest = leg_activity(x, sf)
        rests[name] = round(rest, 1)
        if rest > LM["resting_emg_max_uv"]:
            warn.append(f"{name} resting EMG is {rest:.0f} uV (manual expects <=10 uV, VII.B.N1): check leg leads.")
        tagged += [(s, e, name) for s, e in lms]
    tagged.sort()

    merged = []  # VII.B.2: onsets <5 s apart in the two legs are one LM, timed from the first
    for s, e, leg in tagged:
        if merged and leg != merged[-1][2] and s - merged[-1][0] < PLMS["bilateral_merge_lt_s"]:
            merged[-1] = (merged[-1][0], max(merged[-1][1], e), merged[-1][2])
        else:
            merged.append((s, e, leg))

    pad = KB["movement"]["plm_exclusion_around_respiratory_event_s"]
    lm_events = [{"start": s, "duration": e - s} for s, e, _ in merged]
    excluded = [lm for lm in lm_events if any(touches(lm, r, pad) for r in respiratory_events)]
    candidates = [lm for lm in lm_events if lm not in excluded]
    sleeping = [lm for lm in candidates
                if (stage[int(lm["start"]):int(np.ceil(lm["start"] + lm["duration"])) + 1] > 0).any()]

    events = [{"type": "plm", "start": int(p["start"]), "duration": max(int(round(p["duration"])), 1)}
              for p in plm_series(sleeping)]
    movement = {
        "channels": [name for name, _, _ in legs],
        "resting_uv": rests,
        "leg_movements": len(sleeping),
        "excluded_respiratory": len(excluded),
    }
    return events, movement


def plm_summary(movement, plm, arousals, tst_h):
    """II.1.E.1-4; an arousal is associated with at most one PLM (VII.B.N2)."""
    used, with_arousal = set(), 0
    for p in plm:
        hit = next((i for i, a in enumerate(arousals) if i not in used and touches(p, a, 0.5)), None)
        if hit is not None:
            used.add(hit)
            with_arousal += 1
    return {
        **movement,
        "plm": len(plm),
        "plmi": round(len(plm) / tst_h, 1) if tst_h else None,
        "plm_arousals": with_arousal,
        "plmsari": round(with_arousal / tst_h, 1) if tst_h else None,
    }


def plm_series(lms):
    """VII.B.2: runs of >=4 LMs with onset-to-onset periods of 5-90 s."""
    out, series = [], []
    for lm in lms:
        if series and not PLMS["period_min_s"] <= lm["start"] - series[-1]["start"] <= PLMS["period_max_s"]:
            out += series if len(series) >= PLMS["min_lms"] else []
            series = []
        series.append(lm)
    return out + (series if len(series) >= PLMS["min_lms"] else [])


def clean(v):
    if isinstance(v, dict):
        return {k: clean(x) for k, x in v.items()}
    if isinstance(v, (list, tuple)):
        return [clean(x) for x in v]
    if isinstance(v, (np.floating, float)):
        return None if np.isnan(v) or np.isinf(v) else round(float(v), 2)
    if isinstance(v, np.integer):
        return int(v)
    if isinstance(v, np.bool_):
        return bool(v)
    return v


if __name__ == "__main__":
    main()

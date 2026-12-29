"""Synthetic-signal checks for the AASM scoring rules in analyze.py.

Run: .venv/bin/python test_analyze.py
"""

import numpy as np

import analyze as az

W, N1, N2, N3, R = 0, 1, 2, 3, 4


def test_sleep_stats_follow_ii_1_b():
    # 2 epochs wake, 4 N2, 2 REM, 2 wake at the end; lights out after epoch 1
    hypno = np.array([W, W, N2, N2, N2, N2, R, R, W, W])
    s = az.sleep_stats(hypno, 1, 10)
    assert s["TRT"] == 4.5 and s["TST"] == 3.0
    assert s["SOL"] == 0.5  # one wake epoch after lights out
    assert s["Lat_REM"] == 2.0  # from sleep onset, not from lights out (II.1.B.6)
    assert s["WASO"] == 1.0  # includes wake after the final awakening (II.1.B.7)
    assert round(s["SE"], 1) == 66.7


def test_events_count_when_they_start_or_end_in_sleep():
    stage = np.array([W] * 30 + [N2] * 30)
    assert az.in_sleep(stage, 20, 35)  # ends in sleep
    assert not az.in_sleep(stage, 0, 25)
    stage[:5] = -1  # outside lights out-on never counts
    assert not az.in_sleep(stage, 0, 3)


def test_apnea_types():
    present, absent = np.ones(20), np.zeros(20)
    assert az.classify_apnea(present) == "obstructive_apnea"
    assert az.classify_apnea(absent) == "central_apnea"
    assert az.classify_apnea(np.r_[absent[:8], present[:12]]) == "mixed_apnea"


def breathing(seconds, amp):
    """1 Hz flow envelope: amp per second."""
    return np.asarray(amp, dtype=float) * np.ones(seconds)


def test_respiratory_rules():
    n = 600
    stage = np.full(n, N2)
    flow = np.ones(n)
    flow[200:215] = 0.05  # 15 s apnea on both sensors
    flow[300:320] = 0.5  # 20 s, 50% drop: hypopnea if a desaturation follows
    flow[400:420] = 0.5  # same drop, no desaturation, but an arousal right after
    flow[500:505] = 0.05  # too short to score
    spo2 = np.full(n, 97.0)
    spo2[315:330] = 93.0  # 4% fall
    effort = np.ones(n)
    arousals = [{"start": 421, "duration": 4}]
    stats = {"TST": 10.0, "TRT": 10.0, "REM": 0.0, "N1": 0.0, "N2": 10.0, "N3": 0.0}

    events, skipped = az.detect_respiratory(flow, flow, effort, spo2, stage, arousals)
    s = az.respiratory_summary(events, stats, "adult", skipped)
    kinds = [(e["type"], e["start"]) for e in events]
    assert ("obstructive_apnea", 200) in kinds
    assert ("hypopnea", 300) in kinds and ("hypopnea", 400) in kinds
    assert len(events) == 3
    assert s["hypopneas"] == 2 and s["hypopneas_4"] == 1  # arousal counts for 1A only
    assert s["ahi"] == 18.0 and s["ahi_4"] == 12.0  # per hour of the 10 min TST

    no_arousal = az.detect_respiratory(flow, flow, effort, spo2, stage, [])[0]
    assert [e["start"] for e in no_arousal if e["type"] == "hypopnea"] == [300]  # deleting the arousal drops 1A

    stage[:] = W
    events, skipped = az.detect_respiratory(flow, flow, effort, spo2, stage, arousals)
    assert events == [] and skipped == 3


def test_arousals_need_prior_sleep_and_rem_chin():
    n = 200
    rel = np.full(n, 0.1)
    rel[100:105] = 0.5  # 5 s shift
    rel[150:152] = 0.5  # 2 s: too short
    stage = np.full(n, N2)
    got = az.detect_arousals(rel, stage)
    assert [a["start"] for a in got] == [100]

    stage[:] = R
    assert az.detect_arousals(rel, stage) == []  # REM without chin EMG
    chin = np.full(n, 5.0)
    chin[101:103] = 20.0
    assert [a["start"] for a in az.detect_arousals(rel, stage, chin)] == [100]

    stage[:] = N2
    stage[95:100] = W  # less than 10 s of sleep before it
    assert az.detect_arousals(rel, stage) == []


def test_desaturations_have_no_long_minimum():
    spo2 = np.full(400, 96.0)
    spo2[200:203] = 92.0  # 3 s, 4% fall
    stage = np.full(400, N2)
    assert az.desaturations(spo2, stage, 3) == [(200, 203)]
    assert az.desaturations(spo2, stage, 4) == [(200, 203)]


def test_leg_movement_onset_and_offset():
    sf = 200
    rng = np.random.default_rng(0)
    x = rng.normal(0, 2, sf * 60)
    t = np.arange(len(x)) / sf
    burst = (t >= 10) & (t < 12)
    x[burst] += 60 * np.sin(2 * np.pi * 40 * t[burst])
    lms, rest = az.leg_activity(x, sf)
    assert len(lms) == 1
    start, end = lms[0]
    assert abs(start - 10) < 0.3 and abs(end - 12) < 0.5
    assert rest < 10


def test_plm_series_and_respiratory_exclusion():
    lms = [{"start": s, "duration": 1.0} for s in (0, 20, 40, 60, 200, 300)]
    assert [p["start"] for p in az.plm_series(lms)] == [0, 20, 40, 60]
    assert az.plm_series(lms[:3]) == []

    stage = np.full(400, N2)
    legs_events = []
    sf = 200
    t = np.arange(sf * 400) / sf
    x = np.random.default_rng(1).normal(0, 2, len(t))
    for s in (100, 120, 140, 160):
        burst = (t >= s) & (t < s + 1)
        x[burst] += 60 * np.sin(2 * np.pi * 40 * t[burst])
    events, movement = az.score_leg_movements([("PLM l", x, sf)], stage, legs_events, [])
    s = az.plm_summary(movement, events, [{"start": 120, "duration": 3}], 1.0)
    assert s["plm"] == 4 and s["plmi"] == 4.0 and s["plm_arousals"] == 1
    resp = [{"start": 139, "duration": 3}]
    events, movement = az.score_leg_movements([("PLM l", x, sf)], stage, resp, [])
    assert movement["excluded_respiratory"] == 1 and events == []  # the gap breaks the series


def test_flat_channels():
    assert az.is_flat(np.zeros(4 * 3600), 4)
    railed = np.full(32 * 3600, 999.97)
    railed[:1000] = np.sin(np.arange(1000))
    assert az.is_flat(railed, 32)
    slow = np.repeat(np.tile([97.0, 96.0, 98.0], 40), 4 * 60)  # SpO2 holding a value for a minute at a time
    assert not az.is_flat(slow, 4)


def test_epoch_edits_override_the_automatic_stage():
    labels, edited = az.apply_epoch_edits(["WAKE", "N1", "N2"], {"0": "N2", "1": "N1", "9": "REM", "2": "BAD"})
    assert labels == ["N2", "N1", "N2"] and edited == [0]  # no-op, out of range and unknown stages ignored


def test_event_edits_delete_overlapping_and_add_manual():
    stage = np.full(600, N2)
    stage[300:330] = R
    auto = [
        {"type": "hypopnea", "start": 100, "duration": 15, "stage": "N2", "rules": ["1A"]},
        {"type": "obstructive_apnea", "start": 200, "duration": 12, "stage": "N2"},
    ]
    edits = {
        "deleted": [{"type": "hypopnea", "start": 104, "duration": 15}, {"type": "hypopnea", "start": 200, "duration": 12}],
        "added": [{"type": "hypopnea", "start": 305, "duration": 14.6, "drop": 4}, {"type": "plm", "start": 1, "duration": 2}],
    }
    out = az.apply_event_edits(auto, az.RESPIRATORY_TYPES, edits, stage)
    assert [(e["type"], e["start"]) for e in out] == [("obstructive_apnea", 200), ("hypopnea", 305)]  # same type only
    manual = out[1]
    assert manual["source"] == "manual" and manual["stage"] == "REM" and manual["duration"] == 15
    assert manual["rules"] == ["1A", "1B"]
    stats = {"TST": 60.0, "TRT": 60.0, "REM": 30.0, "N1": 0.0, "N2": 30.0, "N3": 0.0}
    s = az.respiratory_summary(out, stats, "adult", 0)
    assert s["ahi"] == 2.0 and s["ahi_rem"] == 2.0 and s["ahi_nrem"] == 2.0


def test_cheyne_stokes():
    centrals = [{"start": s} for s in range(0, 60 * 60, 60)]  # one central event per minute
    assert az.cheyne_stokes(centrals, 1.0, 3.0)["present"]
    assert not az.cheyne_stokes(centrals, 1.0, 1.5)["present"]  # needs >=2 h of monitoring


def test_heart_rate_rules():
    hr = np.full(300, 60.0)
    hr[100:140] = 100.0  # 40 s above 90
    hr[200:220] = 35.0  # 20 s below 40: not sustained
    stage = np.full(300, N2)
    out, events = az.score_heart_rate(hr, stage, 50)
    assert out["tachycardia"] == {"episodes": 1, "extreme": 100.0}
    assert out["bradycardia"]["episodes"] == 0
    assert out["recording_min"] == 35.0 and out["recording_max"] == 100.0
    out, _ = az.score_heart_rate(hr, stage, 10)
    assert "tachycardia" not in out  # adult-only rule


def test_microstructure_splits_n2_and_n3():
    import mne

    sf, rng = 256, np.random.default_rng(0)
    hypno = np.array([N2] * 10 + [N3] * 10 + [-1] * 2)  # last minute is outside lights out-on
    t = np.arange(len(hypno) * az.EPOCH * sf) / sf
    eeg = rng.normal(0, 4, t.size)
    n2 = t < 300
    for i, start in enumerate(np.arange(5, 300, 15)):  # a 1 s spindle every 15 s in N2, 12 and 14.5 Hz in turn
        burst = (t >= start) & (t < start + 1)
        hz = 12 if i % 2 else 14.5
        eeg[burst] += 30 * np.sin(2 * np.pi * hz * t[burst]) * np.hanning(burst.sum())
    n3 = (t >= 300) & (t < 600)
    eeg[n3] += 80 * np.sin(2 * np.pi * 0.8 * t[n3])  # 160 µV peak-to-peak slow waves
    raw = mne.io.RawArray(np.vstack([eeg, eeg]) * 1e-6, mne.create_info(["F4-M1", "C4-M1"], sf, "eeg"), verbose=False)

    out = az.microstructure(raw, hypno, ["F4-M1", "C4-M1"], "C4-M1", "F4-M1", None, None, [])
    sp, sw = out["spindles"], out["slow_waves"]
    assert sp["channel"] == "C4-M1" and set(sp["channels"]) == {"F4-M1", "C4-M1"}
    assert sp["stages"]["N2"]["count"] >= 15 and sp["stages"]["N3"]["count"] <= 2
    assert sp["stages"]["N2"]["minutes"] == 5.0
    assert sp["stages"]["N2"]["density"] == round(sp["stages"]["N2"]["count"] / 5, 2)
    assert 12 <= sp["stages"]["N2"]["frequency_hz"] <= 14.5
    assert 0.5 <= sp["stages"]["N2"]["duration_s"] <= 2
    assert sw["channel"] == "F4-M1"
    assert sw["stages"]["N3"]["count"] > 100 and sw["stages"]["N2"]["count"] == 0
    assert abs(sw["stages"]["N3"]["frequency_hz"] - 0.8) < 0.2
    assert sw["stages"]["N3"]["slope_uv_s"] > 0 and sw["stages"]["N2"]["slope_uv_s"] is None
    assert sp["count"] == sp["stages"]["N2"]["count"] + sp["stages"]["N3"]["count"]
    slow, fast = sp["subtypes"]["slow"]["N2"], sp["subtypes"]["fast"]["N2"]
    assert slow["count"] >= 7 and fast["count"] >= 7
    assert slow["count"] + fast["count"] == sp["stages"]["N2"]["count"]
    assert slow["frequency_hz"] < 13 <= fast["frequency_hz"]
    assert out["excluded_nrem_minutes"] == 0

    # an arousal over the first half of N2 removes its time and its spindles
    cut = az.microstructure(raw, hypno, ["F4-M1", "C4-M1"], "C4-M1", "F4-M1", None, None,
                            [{"start": 0, "duration": 150}])
    assert cut["excluded_nrem_minutes"] == 2.5
    assert cut["spindles"]["stages"]["N2"]["minutes"] == 2.5
    assert cut["spindles"]["stages"]["N2"]["count"] <= sp["stages"]["N2"]["count"] // 2 + 1


def test_coupling_finds_spindles_on_the_up_state():
    import mne

    sf = 256
    hypno = np.array([N3] * 10)
    t = np.arange(len(hypno) * az.EPOCH * sf) / sf
    eeg = np.random.default_rng(1).normal(0, 3, t.size) + 80 * np.cos(2 * np.pi * 0.8 * t)
    for peak in np.arange(1.25, t[-1] - 1, 1 / 0.8):  # a 14 Hz burst on every positive peak
        burst = np.abs(t - peak) < 0.25
        eeg[burst] += 20 * np.sin(2 * np.pi * 14 * t[burst]) * np.hanning(burst.sum())
    raw = mne.io.RawArray(eeg[None] * 1e-6, mne.create_info(["C4-M1"], sf, "eeg"), verbose=False)

    out = az.microstructure(raw, hypno, ["C4-M1"], "C4-M1", "C4-M1", None, None, [])
    c = out["coupling"]["stages"]["N3"]
    assert c["count"] > 100
    assert abs(c["phase_deg"]) < 45, c
    assert c["vector_length"] > 0.5, c


def test_swa_dissipation_compares_first_and_last_nrem_period():
    import mne

    sf = 128
    hypno = np.array([N3] * 20 + [4] * 4 + [N3] * 20)
    t = np.arange(len(hypno) * az.EPOCH * sf) / sf
    amp = np.where(t < 20 * az.EPOCH, 100, 50)  # delta halves in amplitude: power drops to a quarter
    eeg = amp * np.sin(2 * np.pi * 1.5 * t) + np.random.default_rng(2).normal(0, 2, t.size)
    raw = mne.io.RawArray(eeg[None] * 1e-6, mne.create_info(["F4-M1"], sf, "eeg"), verbose=False)

    out = az.swa_dissipation(raw, "F4-M1", hypno, [])
    assert 3.5 < out["ratio"] < 4.5 and 70 < out["drop_pct"] < 80, out
    assert out["epochs"] == [20, 20]
    assert az.swa_dissipation(raw, "F4-M1", np.array([N3] * 44), [])["ratio"] is None


def test_imported_staging_replaces_automatic_and_is_compared_with_it():
    assert az.fit_stages(["N2", "ARTIFACT", "REM", "N1"], 3) == ["N2", "UNS", "REM"]
    assert az.fit_stages(["N2"], 3) == ["N2", "UNS", "UNS"]  # never filled with automatic stages

    manual = ["WAKE", "WAKE", "N2", "N2", "N2", "N2", "REM", "REM", "UNS"]
    auto = ["WAKE", "N1", "N2", "N2", "N2", "N3", "REM", "REM", "REM"]
    a = az.agreement(manual, auto)
    assert a["epochs"] == 8 and a["percent"] == 75.0  # the unscored epoch is left out
    assert abs(a["kappa"] - (0.75 - 18 / 64) / (1 - 18 / 64)) < 1e-9
    assert a["stages"]["N2"] == {"manual": 4, "auto": 3, "sensitivity": 0.75, "precision": 1.0}
    assert a["stages"]["N1"]["sensitivity"] is None  # no manual N1 to find
    assert a["matrix"][2] == [0, 0, 3, 1, 0]
    assert az.agreement(["UNS"], ["N2"]) is None


def test_imported_events_replace_the_automatic_ones_and_are_compared():
    stage = np.full(3600, N2)
    stage[:600] = W
    spo2 = np.full(3600, 96.0)
    spo2[1010:1020], spo2[2010:2020] = 91.0, 93.0
    listed = [{"type": "hypopnea", "start": 2000.4, "duration": 12.2}, {"type": "hypopnea", "start": 1000, "duration": 15},
              {"type": "obstructive_apnea", "start": 100, "duration": 20}, {"type": "central_apnea", "start": 3000, "duration": 20}]
    events, in_wake = az.place_imported(listed, stage)
    assert in_wake == 1 and [e["start"] for e in events] == [1000, 2000, 3000]

    az.qualify_hypopneas(events, spo2, [{"start": 2014}])
    assert events[0]["rules"] == ["1A", "1B"] and events[0]["desat"] == 5.0 and not events[0]["arousal"]
    assert events[1]["rules"] == ["1A"] and events[1]["arousal"]  # 3% only, still the scorer's hypopnea
    assert "rules" not in events[2]
    stats = {"TST": 60.0, "TRT": 60.0, "REM": 0.0, "N1": 0.0, "N2": 60.0, "N3": 0.0}
    s = az.respiratory_summary(events, stats, "adult", in_wake)
    assert s["ahi"] == 3.0 and s["ahi_4"] == 2.0 and s["events_in_wake"] == 1

    auto = [{"start": 1005, "duration": 10}, {"start": 1012, "duration": 10}, {"start": 1500, "duration": 10}]
    a = az.event_agreement(events, auto, 1.0)
    assert (a["manual"], a["auto"], a["found"]) == (3, 3, 1)  # one manual event can't confirm two automatic ones
    assert az.event_agreement([], [], 1.0)["sensitivity"] is None
    assert az.event_agreement(events, None, 1.0)["sensitivity"] is None  # nothing to compare is not 0% found

    dips = [{"type": "desaturation", "start": 1008, "duration": 12, "source": "imported"}]
    az.measure_desaturations(dips, spo2)
    assert dips[0]["drop"] == 5.0 and dips[0]["nadir"] == 91.0

    woken = np.array([N2] * 30 + [W] * 30)
    assert len(az.place_imported([{"type": "arousal", "start": 30, "duration": 5}], woken)[0]) == 1


def test_hypoxic_burden_is_the_area_of_event_linked_falls():
    n = 3600
    stage, spo2 = np.full(n, N2), np.full(n, 96.0)
    events = []
    for end in range(300, 3300, 300):  # 10 events, each followed by 20 s at 90%
        events.append({"type": "hypopnea", "start": end - 20, "duration": 20})
        spo2[end + 10:end + 30] = 90.0
    spo2[150:170] = 80.0  # a fall with no event does not count
    out = az.hypoxic_burden(spo2, stage, events, 1.0)
    assert out["value"] == 20.0, out  # 10 events x 6% x 20 s = 20 %·min in one hour
    assert out["window_s"][0] <= 10 and out["window_s"][1] >= 29
    assert az.hypoxic_burden(spo2, stage, [], 1.0)["value"] == 0.0
    assert az.hypoxic_burden(np.full(n, np.nan), stage, events, 1.0)["value"] is None


def test_aperiodic_exponent_ignores_the_spindle_peak():
    import mne

    sf, rng = 256, np.random.default_rng(3)
    n = 20 * az.EPOCH * sf
    f = np.fft.rfftfreq(n, 1 / sf)
    white = np.fft.rfft(rng.normal(0, 1, n))
    background = np.fft.irfft(white / np.maximum(f, 0.1), n)  # amplitude 1/f is power 1/f^2
    eeg = background / background.std() * 20 + 5 * np.sin(2 * np.pi * 13 * np.arange(n) / sf)
    raw = mne.io.RawArray(eeg[None] * 1e-6, mne.create_info(["C4-M1"], sf, "eeg"), verbose=False)
    out = az.aperiodic(raw, "C4-M1", np.full(20, N2), [])
    assert abs(out["stages"]["N2"]["exponent"] - 2) < 0.15, out
    assert set(out["stages"]) == {"N2"}


def ecg_trace(beats, seconds, sf):
    x = np.random.default_rng(4).normal(0, 10, seconds * sf)
    for b in beats:
        i = int(b * sf)
        x[i - 5:i + 6] += 1000 * np.hanning(11)
    return x


def test_ecg_rate_and_pauses():
    sf, stage = 256, np.full(600, N2)
    beats = [b for b in np.arange(1, 599, 1.0) if b not in (301, 302, 303)]  # 60 bpm with a 4 s pause
    out, pauses = az.score_ecg(ecg_trace(beats, 600, sf), sf, stage, 50)
    assert abs(out["mean"] - 60) < 0.5 and abs(out["N2"] - 60) < 0.5
    assert out["pauses"] == 1 and abs(pauses[0]["duration"] - 4) < 0.1 and pauses[0]["start"] in (299, 300)

    for level in (0, 2400):  # connection lost, or a loose lead at the amplifier's limit: not a pause
        lost = ecg_trace(beats, 600, sf)
        lost[301 * sf:303 * sf] = level
        out, pauses = az.score_ecg(lost, sf, stage, 50)
        assert pauses == [] and out["longest_pause_s"] < 1.5
    assert az.score_ecg(ecg_trace(beats, 600, sf), sf, np.zeros(600, int), 50)[1] == []  # awake
    assert "pauses" not in az.score_ecg(ecg_trace(beats, 600, sf), sf, stage, 4)[0]  # rule starts at 6 years


def test_signal_loss_counts_flat_stretches_between_lights():
    import mne

    sf, stage = 128, np.r_[np.full(60, -1), np.full(540, N2)]
    x = np.random.default_rng(6).normal(0, 20e-6, sf * 600)
    for start, seconds in ((10, 20), (100, 30), (200, 60), (400, 0.5)):  # before lights out, two losses, too short
        x[start * sf:int((start + seconds) * sf)] = 0
    raw, warn = mne.io.RawArray(x[None], mne.create_info(["C4-M1"], sf, "eeg"), verbose=False), []
    out = az.signal_loss(raw, "C4-M1", stage, warn)
    assert out["episodes"] == 2 and out["minutes"] == 1.5 and len(warn) == 1, out


def test_amplitude_warning():
    import mne

    noise = np.random.default_rng(5).normal(0, 20e-6, (1, 128 * 300))
    for scale, warned in ((1, 0), (1000, 1), (0.001, 1)):
        raw, warn = mne.io.RawArray(noise * scale, mne.create_info(["C4-M1"], 128, "eeg"), verbose=False), []
        az.check_amplitude(raw, "C4-M1", warn)
        assert len(warn) == warned, (scale, warn)


def write_edf(path, signals, sf):
    """Minimal EDF: 1 s records, 0.1 µV steps."""
    names, n = list(signals), len(next(iter(signals.values()))) // sf
    f = lambda v, w: str(v).ljust(w).encode()
    head = f(0, 8) + f("X", 80) + f("X", 80) + f("01.01.85", 8) + f("22.00.00", 8) + f(256 * (len(names) + 1), 8)
    head += f("", 44) + f(n, 8) + f(1, 8) + f(len(names), 4) + b"".join(f(x, 16) for x in names)
    for value, width in (("", 80), ("uV", 8), (-3276.8, 8), (3276.7, 8), (-32768, 8), (32767, 8), ("", 80), (sf, 8), ("", 32)):
        head += f(value, width) * len(names)
    data = np.array([np.round(np.asarray(signals[x][: n * sf]) * 10) for x in names]).astype("<i2")
    path.write_bytes(head + data.reshape(len(names), n, sf).transpose(1, 0, 2).tobytes())


def test_missing_derivation_is_made_from_its_electrodes():
    import tempfile
    from pathlib import Path

    t = np.arange(128 * 60) / 128
    with tempfile.TemporaryDirectory() as folder:
        path = Path(folder) / "night.edf"
        write_edf(path, {"C4": 50 * np.sin(t), "A1": 20 * np.sin(t), "O2": 5 * np.sin(t)}, 128)
        rec = az.Recording(str(path), [])
        assert rec.pick(az.EEG) == "C4-A1"  # before the bare electrode C4
        assert rec.pick(az.OCCIPITAL) == "O2-A1" and rec.pick(az.FRONTAL) is None
        x, sf = rec.signal("C4-A1")
        assert sf == 128 and np.abs(x - 30 * np.sin(t)).max() < 0.2
        assert rec.raw(["O2-A1", "C4-A1"]).ch_names == ["O2-A1", "C4-A1"]


if __name__ == "__main__":
    tests = [f for name, f in sorted(globals().items()) if name.startswith("test_")]
    for t in tests:
        t()
        print("ok", t.__name__)
    print(f"{len(tests)} checks passed")

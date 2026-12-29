"""Checks for domino_to_edf.py on made-up recordings. Run: python test_domino_to_edf.py"""

import tempfile
from pathlib import Path

import mne
import numpy as np

import domino_to_edf as d

mne.set_log_level("ERROR")


def recording(folder, layout, live=40, dead=0):
    """A recording whose every word is its own position, so a channel read from the wrong place shows."""
    head = bytearray(layout["header"])
    for at, text in ((0x09, b"Doe"), (0x1E, b"Jane"), (0x33, b"02012026\x0003041980"), (0x4D, b"F"), (0xE6, b"T01")):
        head[at:at + len(text)] = text
    head[0x480:0x480 + len(layout["montage"])] = layout["montage"]
    frame = np.arange(layout["words"], dtype=">i2")
    frame[layout["status"]] = 61 << 8 | 97
    folder.mkdir(parents=True)
    (folder / "rec.dt2").write_bytes(bytes(head) + frame.tobytes() * live + bytes(layout["words"] * 2 * dead))
    day = 46024 + 22 / 24  # 02.01.2026 22:00:00
    rows = [(1, 0.5, ""), (6, 3, ""), (32, 5, "Sleep onset"), (7, 9, "")]
    lines = "".join(f"{k};{day + s / 86400:.10f};0;0;{text}\r\n" for k, s, text in rows)
    (folder / "rec.olm").write_text("\r\n" + lines, encoding="utf-16", newline="")
    return folder


def convert(layout, **kwargs):
    with tempfile.TemporaryDirectory() as tmp:
        out = Path(tmp) / "out.edf"
        seconds = d.convert(recording(Path(tmp) / "rec", layout, **kwargs), out)
        raw = mne.io.read_raw_edf(out, preload=True)
        header = out.open("rb").read(192)
        size = int(header[184:192])
        digital = np.fromfile(out, "<i2", offset=size).reshape(seconds, -1)
    return seconds, raw, header, digital


def test_channels_come_from_their_own_words():
    for layout, late in ((d.NIGHT, 1427), (d.DAY, 937)):
        _, raw, _, digital = convert(layout)
        at = 0
        for name in d.REFERENCED + list(layout["chan"]):
            words = layout["chan"][name.split(":")[0]]
            one = digital[1, at:at + 8 * len(words)]  # the first quarter of a second that holds signal throughout
            at += 32 * len(words)
            expected = np.array([s * layout["sub"] + w + (s == 7 and w >= layout["shift"]) for s in range(8) for w in words])
            if ":" in name:
                other = layout["chan"][name.split(":")[1]]
                expected = np.array([s * layout["sub"] + w for s in range(8) for w in other]) - expected
            elif name in d.INVERTED:
                expected = -1 - expected
            elif name.startswith("Pleth"):
                expected[-1] = late
                expected = expected - 32768
            assert np.array_equal(one, expected), name


def test_oximeter_identity_start_and_markers():
    seconds, raw, header, _ = convert(d.NIGHT)
    assert header[8:88].split() == [b"T01", b"F", b"03-APR-1980", b"Doe_Jane"]
    assert header[168:184] == b"02.01.2622.00.00"
    assert seconds == 11  # 10 s of signal after half a second of padding
    at = int(5 * raw.info["sfreq"])
    assert round(raw.get_data("SPO2")[0, at]) == 97 and round(raw.get_data("Pulse")[0, at]) == 61
    assert [(round(a["onset"]), a["description"]) for a in raw.annotations] == [
        (3, "Lights Off"), (5, "Sleep onset"), (9, "Lights On")]


def test_empty_end_is_dropped():
    assert convert(d.DAY, live=40, dead=5000)[0] == 11


def test_unknown_montage_is_refused():
    with tempfile.TemporaryDirectory() as tmp:
        folder = recording(Path(tmp) / "rec", {**d.NIGHT, "montage": b"Other"})
        try:
            d.convert(folder, Path(tmp) / "out.edf")
        except SystemExit as e:
            assert "Unknown DOMINO montage" in str(e)
        else:
            raise AssertionError("converted an unknown montage")


if __name__ == "__main__":
    tests = [f for name, f in sorted(globals().items()) if name.startswith("test_")]
    for t in tests:
        t()
        print("ok", t.__name__)
    print(f"{len(tests)} checks passed")

"""Convert a native SOMNOmedics DOMINO recording (.dt2) to EDF+, the format the app imports.

Usage: domino_to_edf.py RECORDING_FOLDER OUT.edf [--code ID] [--no-birthdate]

RECORDING_FOLDER is DOMINO's folder for one recording (patient/date/number). The .dt2 layout is not published: it
was worked out from recordings that also had a DOMINO EDF export, and the channels written here equal that export
sample for sample (the clock can differ from it by up to half a second). Only the two montages checked this way are accepted. The RIP belts are left out, because their
encoding could not be checked, so apneas from these files are not split into obstructive and central.
"""

import argparse
import datetime as dt
import os
import re
import sys
from pathlib import Path

import numpy as np

# A frame is a quarter second: eight sub-blocks of interleaved big-endian 16-bit words, then a few status words.
# Channel -> first words of its samples within a sub-block. In the last sub-block, words from `shift` on sit one later, and the last
# pleth sample comes after the status words.
NIGHT = {
    "header": 445038, "words": 1429, "sub": 178, "shift": 170, "montage": b"Flow Th", "status": 1426, "last_pleth": 1427,
    "chan": {
        "Chin 1": [0, 8, 21, 29, 44, 52, 65, 73, 88, 96, 109, 117, 132, 140, 153, 161],
        "Chin 2": [1, 13, 22, 34, 45, 57, 66, 78, 89, 101, 110, 122, 133, 145, 154, 166],
        "ECG": [2, 14, 23, 35, 46, 58, 67, 79, 90, 102, 111, 123, 134, 146, 155, 167],
        "Snore": [3, 19, 24, 41, 47, 63, 68, 85, 91, 107, 112, 129, 135, 151, 156, 174],
        "M2": [4, 25, 48, 69, 92, 113, 136, 157], "C4": [5, 26, 49, 70, 93, 114, 137, 158],
        "M1": [6, 27, 50, 71, 94, 115, 138, 159], "C3": [7, 28, 51, 72, 95, 116, 139, 160],
        "F4": [9, 30, 53, 74, 97, 118, 141, 162], "O2": [10, 31, 54, 75, 98, 119, 142, 163],
        "F3": [11, 32, 55, 76, 99, 120, 143, 164], "O1": [12, 33, 56, 77, 100, 121, 144, 165],
        "E1": [15, 36, 59, 80, 103, 124, 147, 168], "E2": [16, 37, 60, 81, 104, 125, 148, 169],
        "Pressure Flow": [17, 38, 61, 82, 105, 126, 149, 171],
        "PLM r": [18, 40, 62, 84, 106, 128, 150, 173], "PLM l": [20, 42, 64, 86, 108, 130, 152, 175],
        "Pleth": [43, 87, 131, 176], "Flow Th": [170],
    },
}
DAY = {
    "header": 334454, "words": 939, "sub": 117, "shift": 116, "montage": b"PlethHi", "status": 936, "last_pleth": 937,
    "chan": {
        "ECG": [0, 11, 14, 25, 29, 40, 43, 54, 58, 69, 72, 83, 87, 98, 101, 112],
        "M2": [1, 15, 30, 44, 59, 73, 88, 102], "C4": [2, 16, 31, 45, 60, 74, 89, 103],
        "M1": [3, 17, 32, 46, 61, 75, 90, 104], "C3": [4, 18, 33, 47, 62, 76, 91, 105],
        "Chin 1": [5, 19, 34, 48, 63, 77, 92, 106], "F4": [6, 20, 35, 49, 64, 78, 93, 107],
        "O2": [7, 21, 36, 50, 65, 79, 94, 108], "F3": [8, 22, 37, 51, 66, 80, 95, 109],
        "O1": [9, 23, 38, 52, 67, 81, 96, 110], "Chin 2": [10, 24, 39, 53, 68, 82, 97, 111],
        "E1": [12, 26, 41, 55, 70, 84, 99, 113], "E2": [13, 27, 42, 56, 71, 85, 100, 114],
        "PlethHi": [28, 57, 86, 115],
    },
}
REFERENCED = ["E1:M2", "E2:M2", "F4:M1", "F3:M2", "C4:M1", "C3:M2", "O2:M1", "O1:M2"]
INVERTED = {"E1", "E2", "F3", "F4", "C3", "C4", "O1", "O2", "M1", "M2", "Pressure Flow"}
# Physical unit and range, as DOMINO writes them.
RANGE = {"ECG": ("uV", 2400), "PLM l": ("uV", 1200), "PLM r": ("uV", 1200), "Snore": ("", 1000),
         "Pressure Flow": ("", 1000), "Flow Th": ("", 1000)}
MARKERS = {"5": "Recording End", "6": "Lights Off", "7": "Lights On"}
FRAMES_PER_BLOCK = 4 * 600
ANNOTATION_BYTES = 240


def main(argv=None):
    p = argparse.ArgumentParser(description="Convert a DOMINO recording folder to EDF+.")
    p.add_argument("folder", type=Path)
    p.add_argument("out", type=Path)
    p.add_argument("--code", help="patient ID to write instead of the one in the recording")
    p.add_argument("--no-birthdate", action="store_true", help="leave the birthdate out when it was entered wrongly")
    args = p.parse_args(argv)
    seconds = convert(args.folder, args.out, args.code, args.no_birthdate)
    print(f"{args.out.name}: {seconds} s")


def convert(folder, out, code=None, no_birthdate=False):
    files = sorted(folder.glob("*.dt2"))
    if len(files) != 1:
        raise SystemExit(f"Expected one .dt2 file in the folder, found {len(files)}.")
    header = files[0].open("rb").read(0x620)
    layout = next((m for m in (NIGHT, DAY) if m["montage"] in header), None)
    frame = layout and layout["words"] * 2
    size = files[0].stat().st_size - (layout["header"] if layout else 0)
    if not layout or size <= 0 or size % frame:
        raise SystemExit("Unknown DOMINO montage or damaged file: export this recording as EDF from DOMINO instead.")

    raw = np.memmap(files[0], np.uint8, "r", layout["header"], shape=(size // frame, frame))
    markers = read_markers(folder)
    if not markers:
        raise SystemExit("No markers in the recording, so its start time is unknown.")
    begin = markers[0][0]  # the "start" marker, to the millisecond
    start = begin.replace(microsecond=0)
    pad = round((begin - start).total_seconds() * 4)  # EDF starts on a whole second
    frames = last_live_frame(raw, layout) + 1
    seconds = -(-(frames + pad) // 4)

    events = [((t - start).total_seconds(), text) for t, text in markers if text]
    names = REFERENCED + list(layout["chan"]) + ["SPO2", "Pulse"]
    per_second = {n: 4 if n in ("SPO2", "Pulse") else 32 * len(layout["chan"][n.split(":")[0]]) for n in names}
    tmp = out.with_name(out.name + ".part")
    try:
        with tmp.open("xb") as f:
            f.write(edf_header(identity(header, code, no_birthdate), start, seconds, names, per_second))
            for first in range(0, seconds * 4, FRAMES_PER_BLOCK):
                count = min(FRAMES_PER_BLOCK, seconds * 4 - first)
                f.write(records(raw, layout, names, first - pad, count, frames, events, first // 4))
        os.replace(tmp, out)
    finally:
        tmp.unlink(missing_ok=True)
    return seconds


def last_live_frame(raw, layout):
    """DOMINO reserves space for the planned night: after a recorder stops early, the rest of the file is zeros."""
    for end in range(len(raw), 0, -FRAMES_PER_BLOCK):
        block = np.asarray(raw[max(end - FRAMES_PER_BLOCK, 0):end, :layout["sub"] * 2])
        live = np.flatnonzero(block.any(axis=1))
        if len(live):
            return max(end - FRAMES_PER_BLOCK, 0) + int(live[-1])
    raise SystemExit("The recording holds no signal.")


def records(raw, layout, names, first, count, frames, events, second):
    lo, hi = max(first, 0), min(first + count, frames)
    block = np.zeros((count, layout["words"]), ">i2")
    block[lo - first:hi - first] = np.asarray(raw[lo:hi]).copy().view(">i2")
    signals = {}
    for name, words in layout["chan"].items():
        columns = [s * layout["sub"] + w + (s == 7 and w >= layout["shift"]) for s in range(8) for w in words]
        x = block[:, columns].astype(np.int32)
        if name in INVERTED:
            x = -1 - x
        elif name.startswith("Pleth"):
            x[:, -1] = block[:, layout["last_pleth"]]
            x = (x & 0xFFFF) - 32768
        signals[name] = x
    for name in REFERENCED:
        a, b = name.split(":")
        signals[name] = np.clip(signals[a] - signals[b], -32768, 32767)
    status = block[:, [layout["status"]]].astype(np.int32) & 0xFFFF
    signals["Pulse"], signals["SPO2"] = status >> 8, status & 0xFF

    n = count // 4
    data = np.concatenate([signals[name].reshape(n, -1) for name in names], axis=1).astype("<i2")
    notes = np.frombuffer(b"".join(annotation(second + i, events) for i in range(n)), "<i2").reshape(n, -1)
    return np.concatenate([data, notes], axis=1).tobytes()


def annotation(second, events):
    out = f"+{second}\x14\x14\x00".encode()
    for t, text in events:
        if int(t) == second:
            tal = f"+{t:.3f}\x14{text}\x14\x00".encode()
            if len(out) + len(tal) <= ANNOTATION_BYTES:
                out += tal
    return out.ljust(ANNOTATION_BYTES, b"\x00")


def read_markers(folder):
    """Markers as (time, text), oldest first; the edited list wins over the one written while recording."""
    edited = folder / "0" / "UserMarkers" / "UserMarkers.mas"
    files = [edited] if edited.exists() else sorted(folder.glob("*.olm"))
    out = []
    for f in files:
        for line in f.read_text("utf-16").splitlines():
            parts = line.split(";", 4)
            if len(parts) == 5:
                when = dt.datetime(1899, 12, 30) + dt.timedelta(days=float(parts[1]))
                text = re.sub(r"[\x00-\x1f]", " ", parts[4]).strip() if parts[0] == "32" else MARKERS.get(parts[0], "")
                out.append((when, text))
    return sorted(out)


def identity(header, code, no_birthdate):
    text = lambda a, b: header[a:b].split(b"\x00")[0].decode("latin-1").strip()
    last, first = text(0x09, 0x1E), text(0x1E, 0x33)
    d, m, y = (int(v) for v in re.fullmatch(r"(\d\d)(\d\d)(\d{4})", text(0x3C, 0x45)).groups())
    own = text(0xE6, 0x100)
    return {
        "code": code or own, "own": own, "name": f"{last} {first}".strip(),
        "birthdate": None if no_birthdate else dt.date(y, m, d),
        "sex": text(0x4D, 0x4F),
    }


def edf_header(who, start, seconds, names, per_second):
    months = "JAN FEB MAR APR MAY JUN JUL AUG SEP OCT NOV DEC".split()
    day = lambda d: f"{d.day:02d}-{months[d.month - 1]}-{d.year}" if d else "X"
    word = lambda s: re.sub(r"\s+", "_", s) or "X"
    field = lambda v, n: str(v).encode("ascii", "replace")[:n].ljust(n)
    sex = who["sex"] if who["sex"] in ("M", "F") else "X"
    ns = len(names) + 1
    h = field("0", 8)
    h += field(f"{word(who['code'])} {sex} {day(who['birthdate'])} {word(who['name'])}", 80)
    h += field(f"Startdate {day(start)} {word(who['own'])} X DOMINO_dt2", 80)
    h += field(start.strftime("%d.%m.%y"), 8) + field(start.strftime("%H.%M.%S"), 8)
    h += field(256 * (ns + 1), 8) + field("EDF+C", 44) + field(seconds, 8) + field(1, 8) + field(ns, 4)

    rows = []
    for name in names:
        if name in ("SPO2", "Pulse"):
            rows.append((name, "%" if name == "SPO2" else "bpm", 0, 255, 0, 255, per_second[name]))
        elif name.startswith("Pleth"):
            rows.append((name, "", 0, 5000, -32768, 32767, per_second[name]))
        else:
            unit, top = RANGE.get(name, ("uV", 800))
            rows.append((name, unit, -top, top, -32768, 32767, per_second[name]))
    rows.append(("EDF Annotations", "", -1, 1, -32768, 32767, ANNOTATION_BYTES // 2))
    column = lambda i, n: b"".join(field(r[i], n) for r in rows)
    blank = lambda n: b" " * (n * ns)
    return (h + column(0, 16) + blank(80) + column(1, 8) + column(2, 8) + column(3, 8) + column(4, 8) + column(5, 8)
            + blank(80) + column(6, 8) + blank(32))


if __name__ == "__main__":
    main(sys.argv[1:])

import { useEffect, useRef, useState } from 'react';

import Icon from './Icon';
import { EVENT_COLORS, eventLabel } from './scoring';
import { useThemeShown } from './theme';
import type { ScoredEvent, Signal, Stage } from '../types';

type Window = {
    from: number;
    seconds: number;
    label: string;
    unit: string;
    min: number[] | null;
    max: number[] | null;
};

const EPOCHS = [30, 60, 300, 1800];
const POINTS = 1200;
const LABEL_WIDTH = 136; // trace label column (w-32) plus its gap
const STAGE_KEYS: Record<string, Stage> = {
    '0': 'WAKE',
    w: 'WAKE',
    '1': 'N1',
    '2': 'N2',
    '3': 'N3',
    '5': 'REM',
    r: 'REM',
};
const STAGE_BUTTONS: [Stage, string][] = [
    ['WAKE', 'W'],
    ['N1', 'N1'],
    ['N2', 'N2'],
    ['N3', 'N3'],
    ['REM', 'R'],
];

export type Scoring = {
    events: ScoredEvent[];
    stageAt: (epoch: number) => { stage: Stage; edited: boolean } | undefined;
    editable: boolean;
    onStage: (epoch: number, stage: Stage) => void;
    onRange: (start: number, end: number) => void;
    onEvent: (event: ScoredEvent) => void;
};

export default function SignalViewer({
    studyId,
    signals,
    duration,
    jump,
    active,
    onMove,
    scoring,
}: {
    studyId: number;
    signals: Signal[];
    duration: number;
    jump?: { at: number };
    /** False while the viewer is hidden: its keys must not stage epochs nobody can see. */
    active: boolean;
    onMove: (window: { from: number; seconds: number }) => void;
    scoring?: Scoring;
}) {
    const channels = signals.map((s, i) => ({ ...s, index: i })).filter((s) => s.label !== 'EDF Annotations');
    const [selected, setSelected] = useState(() => channels.slice(0, 6).map((c) => c.index));
    const [seconds, setSeconds] = useState(30);
    const [from, setFrom] = useState(0);
    const [windows, setWindows] = useState<Record<number, Window>>({});
    const [error, setError] = useState<string | null>(null);

    const epoch = Math.floor(from / seconds) + 1;
    const epochs = Math.ceil(duration / seconds);
    const scoringEpoch = seconds === 30 ? Math.floor(from / 30) : null;
    const current = scoringEpoch != null ? scoring?.stageAt(scoringEpoch) : undefined;
    const canStage = !!scoring?.editable && scoringEpoch != null;
    const last = Math.max(0, duration - seconds);

    useEffect(() => {
        const abort = new AbortController();
        setError(null);

        Promise.all(
            selected.map((channel) =>
                fetch(
                    `/studies/${studyId}/signal?channel=${channel}&from=${from}&seconds=${seconds}&points=${POINTS}`,
                    {
                        signal: abort.signal,
                        headers: { Accept: 'application/json' },
                    },
                ).then((r) => (r.ok ? (r.json() as Promise<Window>) : Promise.reject(new Error(`HTTP ${r.status}`)))),
            ),
        )
            .then((list) => setWindows(Object.fromEntries(list.map((w, i) => [selected[i], w]))))
            .catch((e: Error) => e.name !== 'AbortError' && setError(e.message));

        return () => abort.abort();
    }, [studyId, selected, from, seconds]);

    useEffect(() => {
        if (jump) setFrom(Math.min(Math.floor(jump.at / seconds) * seconds, last));
    }, [jump]);

    useEffect(() => onMove({ from, seconds }), [from, seconds]);

    const stage = (s: Stage) => {
        if (!canStage || scoringEpoch == null) return;
        scoring!.onStage(scoringEpoch, s);
        setFrom((f) => Math.min(f + 30, last));
    };

    useEffect(() => {
        const onKey = (e: KeyboardEvent) => {
            if (
                !active ||
                e.target instanceof HTMLInputElement ||
                e.target instanceof HTMLSelectElement ||
                e.target instanceof HTMLTextAreaElement ||
                e.metaKey ||
                e.ctrlKey ||
                e.altKey
            )
                return;
            if (e.key === 'ArrowRight') setFrom((f) => Math.min(f + seconds, last));
            if (e.key === 'ArrowLeft') setFrom((f) => Math.max(0, f - seconds));
            const s = STAGE_KEYS[e.key.toLowerCase()];
            if (s && canStage) {
                e.preventDefault();
                stage(s);
            }
        };
        window.addEventListener('keydown', onKey);
        return () => window.removeEventListener('keydown', onKey);
    });

    const toggle = (index: number) =>
        setSelected((s) => (s.includes(index) ? s.filter((i) => i !== index) : [...s, index].sort((a, b) => a - b)));

    return (
        <div className="grid gap-4 xl:grid-cols-[220px_minmax(0,1fr)]">
            <aside className="card max-h-40 overflow-y-auto p-3 text-xs xl:max-h-[75vh]">
                <h2 className="mb-2 text-sm font-semibold">Channels</h2>
                {channels.map((c) => (
                    <label key={c.index} className="flex items-center gap-2 rounded px-1 py-1 hover:bg-slate-50">
                        <input type="checkbox" checked={selected.includes(c.index)} onChange={() => toggle(c.index)} />
                        <span className="truncate">{c.label}</span>
                        <span className="ml-auto text-slate-500">{c.sample_rate}Hz</span>
                    </label>
                ))}
            </aside>
            <section className="card p-3">
                <div className="mb-3 flex flex-wrap items-center gap-2 text-sm">
                    <button
                        onClick={() => setFrom((f) => Math.max(0, f - seconds))}
                        aria-label="Previous epoch"
                        className="btn px-2"
                    >
                        <Icon name="back" className="size-4" />
                    </button>
                    <button
                        onClick={() => setFrom((f) => Math.min(f + seconds, last))}
                        aria-label="Next epoch"
                        className="btn px-2"
                    >
                        <Icon name="next" className="size-4" />
                    </button>
                    <span className="tabular-nums">
                        Epoch <strong>{epoch}</strong> of {epochs}, {clock(from)}
                    </span>
                    {current && (
                        <span
                            className={`rounded px-1.5 py-0.5 text-xs font-semibold ${current.edited ? 'bg-violet-100 text-violet-900' : 'bg-slate-100 text-slate-700'}`}
                            title={current.edited ? 'Stage set by a scorer' : 'Automatic stage'}
                        >
                            {current.stage === 'WAKE' ? 'W' : current.stage === 'REM' ? 'R' : current.stage}
                            {current.edited ? ' · edited' : ' · auto'}
                        </span>
                    )}
                    {canStage && (
                        <span className="flex gap-1">
                            {STAGE_BUTTONS.map(([s, label]) => (
                                <button
                                    key={s}
                                    onClick={() => stage(s)}
                                    className={`min-h-9 min-w-9 rounded-md border px-2 text-sm font-medium ${current?.stage === s ? 'border-violet-700 bg-violet-700 text-white' : 'border-slate-300 bg-surface hover:bg-violet-50'}`}
                                >
                                    {label}
                                </button>
                            ))}
                        </span>
                    )}
                    <input
                        type="range"
                        min={0}
                        max={last}
                        step={seconds}
                        value={from}
                        onChange={(e) => setFrom(Number(e.target.value))}
                        aria-label="Position in the recording"
                        className="min-w-24 grow accent-brand-500"
                    />
                    <select
                        value={seconds}
                        onChange={(e) => {
                            const s = Number(e.target.value);
                            setSeconds(s);
                            setFrom((f) => Math.floor(f / s) * s);
                        }}
                        className="input"
                    >
                        {EPOCHS.map((s) => (
                            <option key={s} value={s}>
                                {s >= 60 ? `${s / 60} min` : `${s} s`}
                            </option>
                        ))}
                    </select>
                </div>
                {error && <p className="mb-2 text-sm text-red-600">Could not load signal: {error}</p>}
                <div className="relative">
                    <div className="divide-y divide-slate-100">
                        {selected.map((i) => (
                            <Trace key={i} window={windows[i]} label={signals[i].label} />
                        ))}
                    </div>
                    {scoring && selected.length > 0 && <EventOverlay from={from} seconds={seconds} scoring={scoring} />}
                </div>
                <p className="mt-2 text-xs text-slate-600">
                    ← → page epochs. Each trace is auto-scaled to its window.
                    {scoring?.editable &&
                        ' At 30 s: W/0, 1, 2, 3, R/5 stage the epoch and move on. Drag across the traces to add an event; click an event to delete it.'}
                </p>
            </section>
        </div>
    );
}

function EventOverlay({ from, seconds, scoring }: { from: number; seconds: number; scoring: Scoring }) {
    const box = useRef<HTMLDivElement>(null);
    const [drag, setDrag] = useState<{ a: number; b: number } | null>(null);
    const visible = scoring.events.filter((e) => e.start < from + seconds && e.start + e.duration > from);
    const pct = (t: number) => `${((Math.min(Math.max(t, from), from + seconds) - from) / seconds) * 100}%`;
    const at = (clientX: number) => {
        const r = box.current!.getBoundingClientRect();
        return from + Math.min(Math.max((clientX - r.left) / r.width, 0), 1) * seconds;
    };

    const finish = () => {
        if (drag && Math.abs(drag.b - drag.a) >= 0.5) {
            scoring.onRange(Math.min(drag.a, drag.b), Math.max(drag.a, drag.b));
        }
        setDrag(null);
    };

    return (
        <div
            ref={box}
            className={`absolute top-0 right-0 bottom-0 ${scoring.editable ? 'cursor-crosshair' : 'pointer-events-none'}`}
            style={{ left: LABEL_WIDTH }}
            onMouseDown={(e) => {
                if (!scoring.editable || e.button !== 0) return;
                const t = at(e.clientX);
                setDrag({ a: t, b: t });
            }}
            onMouseMove={(e) => drag && setDrag({ ...drag, b: at(e.clientX) })}
            onMouseUp={finish}
            onMouseLeave={finish}
        >
            {visible.map((e, i) => (
                <button
                    key={`${e.type}-${e.start}-${i}`}
                    type="button"
                    title={`${eventLabel(e)}${scoring.editable ? ' · click to delete' : ''}`}
                    onMouseDown={(ev) => ev.stopPropagation()}
                    onClick={() => scoring.editable && scoring.onEvent(e)}
                    className={`pointer-events-auto absolute top-0 bottom-0 border-x text-left text-[10px] leading-tight ${e.source === 'manual' ? 'border-dashed' : ''}`}
                    style={{
                        left: pct(e.start),
                        width: `calc(${pct(e.start + e.duration)} - ${pct(e.start)})`,
                        background: `color-mix(in srgb, ${EVENT_COLORS[e.type] ?? 'var(--color-slate-500)'} 14%, transparent)`,
                        borderColor: EVENT_COLORS[e.type] ?? 'var(--color-slate-500)',
                        top: 0,
                    }}
                >
                    <span
                        className="block truncate px-0.5"
                        style={{ color: EVENT_COLORS[e.type] ?? 'var(--color-slate-700)' }}
                    >
                        {e.type.replace('_', ' ')}
                        {e.pending ? ' *' : ''}
                    </span>
                </button>
            ))}
            {drag && (
                <div
                    className="absolute top-0 bottom-0 border border-violet-500 bg-violet-200/40"
                    style={{
                        left: pct(Math.min(drag.a, drag.b)),
                        width: `calc(${pct(Math.max(drag.a, drag.b))} - ${pct(Math.min(drag.a, drag.b))})`,
                    }}
                />
            )}
        </div>
    );
}

function Trace({ window: w, label }: { window?: Window; label: string }) {
    const canvas = useRef<HTMLCanvasElement>(null);
    const [size, setWidth] = useState(0);
    const theme = useThemeShown();

    // The canvas has no size while its tab is hidden, and a stretched one blurs, so redraw whenever it resizes.
    useEffect(() => {
        const observer = new ResizeObserver(([entry]) => setWidth(entry.contentRect.width));
        observer.observe(canvas.current!);
        return () => observer.disconnect();
    }, []);

    useEffect(() => {
        const el = canvas.current;
        const ctx = el?.getContext('2d');
        if (!el || !ctx || el.clientWidth === 0) return;

        const ratio = globalThis.devicePixelRatio || 1;
        el.width = el.clientWidth * ratio;
        el.height = el.clientHeight * ratio;
        ctx.scale(ratio, ratio);
        ctx.clearRect(0, 0, el.clientWidth, el.clientHeight);
        if (!w?.min || !w.max || w.min.length === 0) return;

        const lo = Math.min(...w.min);
        const hi = Math.max(...w.max);
        const span = hi - lo || 1;
        const width = el.clientWidth;
        const height = el.clientHeight - 4;
        const y = (v: number) => 2 + height - ((v - lo) / span) * height;

        ctx.strokeStyle = getComputedStyle(el).color;
        ctx.lineWidth = 1;
        ctx.beginPath();
        w.min.forEach((min, i) => {
            const x = (i / w.min!.length) * width;
            ctx.moveTo(x, y(w.max![i]));
            ctx.lineTo(x, y(min) + 0.5);
            if (i + 1 < w.min!.length) ctx.lineTo(((i + 1) / w.min!.length) * width, y(w.min![i + 1]));
        });
        ctx.stroke();
    }, [w, size, theme]);

    return (
        <div className="flex items-center gap-2 py-1">
            <div className="w-32 shrink-0 text-xs">
                <p className="truncate font-medium">{label}</p>
                {w?.min && w.min.length > 0 && (
                    <p className="text-slate-500">
                        {fmt(Math.min(...w.min))}…{fmt(Math.max(...w.max!))} {w.unit}
                    </p>
                )}
            </div>
            <canvas ref={canvas} className="h-16 w-full min-w-0 text-trace" />
        </div>
    );
}

function clock(seconds: number) {
    const h = Math.floor(seconds / 3600);
    const m = Math.floor((seconds % 3600) / 60);
    const s = Math.floor(seconds % 60);
    return [h, m, s].map((n) => String(n).padStart(2, '0')).join(':');
}

function fmt(n: number) {
    return Math.abs(n) >= 100 ? n.toFixed(0) : n.toFixed(1);
}

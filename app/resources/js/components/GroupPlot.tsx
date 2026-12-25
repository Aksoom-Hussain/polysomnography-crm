import { router } from '@inertiajs/react';
import { useState } from 'react';

import { figure, metricTitle, type Metric, type MetricValues } from '../types';

export type Group = { key: string; label: string; n: number };
export type Stats = Record<'mean' | 'sd' | 'median' | 'q1' | 'q3', number | null> & { n: number };
export type ComparedPatient = {
    patient_id: number;
    code: string;
    study_id: number;
    group: string;
    values: MetricValues;
};

const WIDTH = 1200;
const LEFT = 170;
const RIGHT = 24;
const ROW = 64;

/** One row per group and one dot per patient. The row names the group, so every dot wears the same colour. */
export default function GroupPlot({
    metric,
    groups,
    stats,
    patients,
}: {
    metric: Metric;
    groups: Group[];
    stats: Stats[];
    patients: ComparedPatient[];
}) {
    const [active, setActive] = useState<{ x: number; y: number; code: string; value: number } | null>(null);
    const points = patients.flatMap((p) => {
        const value = p.values[metric.name];
        return value == null ? [] : [{ ...p, value }];
    });
    if (points.length === 0) {
        return <p className="text-sm text-slate-500">No patient has a value for {metric.label} yet.</p>;
    }

    const ticks = niceTicks(Math.min(...points.map((p) => p.value)), Math.max(...points.map((p) => p.value)));
    const [low, high] = [ticks[0], ticks[ticks.length - 1]];
    const x = (v: number) => LEFT + ((v - low) / (high - low)) * (WIDTH - LEFT - RIGHT);
    const bottom = groups.length * ROW;

    return (
        <figure>
            <div className="relative">
                <svg
                    viewBox={`0 0 ${WIDTH} ${bottom + 28}`}
                    className="w-full"
                    role="group"
                    aria-label={`${metricTitle(metric)}, one dot per patient in each group`}
                >
                    {ticks.map((t) => (
                        <g key={t}>
                            <line x1={x(t)} x2={x(t)} y1={0} y2={bottom} className="stroke-slate-200" />
                            <text
                                x={x(t)}
                                y={bottom + 18}
                                textAnchor="middle"
                                className="fill-slate-500 text-xs tabular-nums"
                            >
                                {t.toLocaleString('en', { maximumFractionDigits: 6 })}
                            </text>
                        </g>
                    ))}
                    {groups.map((g, i) => {
                        const y = i * ROW + ROW / 2;
                        const s = stats[i];
                        const inGroup = points.filter((p) => p.group === g.key);
                        return (
                            <g key={g.key}>
                                <text x={0} y={y - 2} className="fill-slate-900 text-sm">
                                    {g.label}
                                </text>
                                <text x={0} y={y + 15} className="fill-slate-500 text-xs">
                                    n = {s.n}
                                </text>
                                {s.median != null && s.q1 != null && s.q3 != null && (
                                    <>
                                        <rect
                                            x={x(s.q1)}
                                            y={y - 20}
                                            width={Math.max(x(s.q3) - x(s.q1), 1)}
                                            height={40}
                                            rx={4}
                                            className="fill-slate-100"
                                        />
                                        <line
                                            x1={x(s.median)}
                                            x2={x(s.median)}
                                            y1={y - 20}
                                            y2={y + 20}
                                            strokeWidth={2}
                                            className="stroke-slate-500"
                                        />
                                    </>
                                )}
                                {inGroup.map((p, k) => {
                                    // Spread the dots over three lanes so equal values stay visible.
                                    const at = { x: x(p.value), y: y + ((k % 3) - 1) * 11 };
                                    const show = () => setActive({ ...at, code: p.code, value: p.value });
                                    return (
                                        <a
                                            key={p.patient_id}
                                            href={`/patients/${p.patient_id}`}
                                            aria-label={`${p.code}: ${figure(p.value)} ${metric.unit}`}
                                            onClick={(e) => {
                                                if (e.ctrlKey || e.metaKey || e.shiftKey) return;
                                                e.preventDefault();
                                                router.visit(`/patients/${p.patient_id}`);
                                            }}
                                            onPointerEnter={show}
                                            onPointerLeave={() => setActive(null)}
                                            onFocus={show}
                                            onBlur={() => setActive(null)}
                                        >
                                            <circle cx={at.x} cy={at.y} r={12} fill="transparent" />
                                            <circle
                                                cx={at.x}
                                                cy={at.y}
                                                r={active?.code === p.code ? 7 : 5}
                                                fill="var(--color-brand-500)"
                                                stroke="var(--color-surface)"
                                                strokeWidth={2}
                                            />
                                        </a>
                                    );
                                })}
                            </g>
                        );
                    })}
                </svg>
                {active && (
                    <div
                        className="pointer-events-none absolute -translate-x-1/2 -translate-y-full rounded border border-slate-200 bg-surface px-2 py-1 text-xs whitespace-nowrap shadow-sm"
                        style={{
                            left: `${(active.x / WIDTH) * 100}%`,
                            top: `calc(${(active.y / (bottom + 28)) * 100}% - 12px)`,
                        }}
                    >
                        <strong className="text-sm">
                            {figure(active.value)} {metric.unit}
                        </strong>
                        <span className="ml-2 font-mono text-slate-500">{active.code}</span>
                    </div>
                )}
            </div>
            <figcaption className="mt-1 text-xs text-slate-600">
                Each dot is one patient. The line is the group median and the shaded box spans the middle half (Q1 to
                Q3).
            </figcaption>
        </figure>
    );
}

/** Round tick values that enclose the data; a single value gets room on both sides. */
function niceTicks(min: number, max: number) {
    if (min === max) {
        const pad = Math.abs(min) * 0.1 || 1;
        min -= pad;
        max += pad;
    }
    const rough = (max - min) / 5;
    const power = 10 ** Math.floor(Math.log10(rough));
    const step = power * ([1, 2, 5, 10].find((m) => m * power >= rough) ?? 10);
    const first = Math.floor(min / step);
    const last = Math.ceil(max / step);

    return Array.from({ length: last - first + 1 }, (_, i) => Number(((first + i) * step).toPrecision(12)));
}

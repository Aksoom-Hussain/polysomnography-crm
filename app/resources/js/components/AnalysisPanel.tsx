import type { ReactNode } from 'react';

import { minutes, type Analysis, type Microstructure, type ScoredEvent, type Stage } from '../types';

const ROWS: Stage[] = ['WAKE', 'REM', 'N1', 'N2', 'N3'];
const EVENT_TRACKS: { label: string; types: ScoredEvent['type'][]; color: string }[] = [
    {
        label: 'Apnea',
        types: ['obstructive_apnea', 'central_apnea', 'mixed_apnea', 'apnea'],
        color: 'var(--event-red)',
    },
    { label: 'Hypopnea', types: ['hypopnea'], color: 'var(--event-orange)' },
    { label: 'Desat ≥3%', types: ['desaturation'], color: 'var(--event-violet)' },
    { label: 'Arousal', types: ['arousal'], color: 'var(--event-cyan)' },
    { label: 'PLM', types: ['plm'], color: 'var(--event-green)' },
    { label: 'HR', types: ['tachycardia', 'bradycardia'], color: 'var(--event-pink)' },
    { label: 'Pause', types: ['asystole'], color: 'var(--event-red)' },
];
const GROUPS = [
    ['respiratory', 'Apnea, hypopnea'],
    ['desaturation', 'Desat'],
    ['arousal', 'Arousal'],
    ['plm', 'PLM'],
] as const;
const SEVERITY: Record<string, string> = {
    normal: 'bg-emerald-100 text-emerald-800',
    mild: 'bg-yellow-100 text-yellow-900',
    moderate: 'bg-orange-100 text-orange-900',
    severe: 'bg-red-100 text-red-800',
};

export function Hypnogram({
    analysis,
    onSelect,
    edited,
    window: shown,
}: {
    analysis: Analysis;
    onSelect?: (seconds: number) => void;
    edited?: Set<number>;
    /** The stretch open in the signal viewer. */
    window?: { from: number; seconds: number };
}) {
    const { hypnogram, epoch_seconds: epoch, events, lights } = analysis;
    const total = hypnogram.length * epoch;
    const rowH = 18;
    const trackH = 12;
    const height = ROWS.length * rowH;
    const tracks = EVENT_TRACKS.filter((t) => events.some((e) => t.types.includes(e.type)));
    const full = height + tracks.length * trackH;
    const x = (seconds: number) => (seconds / total) * 1000;

    const path = hypnogram
        .map((stage, i) => {
            const row = ROWS.indexOf(stage);
            if (row < 0) return ''; // an epoch nobody staged is a gap, not wake
            const y = row * rowH + rowH / 2;
            return `${ROWS.includes(hypnogram[i - 1]) ? 'L' : 'M'}${x(i * epoch)},${y} L${x((i + 1) * epoch)},${y}`;
        })
        .join(' ');

    const click = (e: React.MouseEvent<SVGSVGElement>) => {
        if (!onSelect) return;
        const box = e.currentTarget.getBoundingClientRect();
        onSelect(((e.clientX - box.left) / box.width) * total);
    };

    return (
        <div className="grid grid-cols-[72px_1fr] gap-x-2 text-[11px]">
            <div className="text-right text-slate-500">
                {ROWS.map((r) => (
                    <div key={r} style={{ height: rowH, lineHeight: `${rowH}px` }}>
                        {r === 'WAKE' ? 'Wake' : r}
                    </div>
                ))}
                {tracks.map((t) => (
                    <div key={t.label} style={{ height: trackH, lineHeight: `${trackH}px` }}>
                        {t.label}
                    </div>
                ))}
            </div>
            <svg
                viewBox={`0 0 1000 ${full}`}
                preserveAspectRatio="none"
                className={`w-full ${onSelect ? 'cursor-crosshair' : ''}`}
                style={{ height: full }}
                onClick={click}
            >
                {ROWS.map((r, i) => (
                    <rect
                        key={r}
                        x={0}
                        y={i * rowH}
                        width={1000}
                        height={rowH}
                        fill={i % 2 ? 'var(--color-slate-50)' : 'var(--color-surface)'}
                    />
                ))}
                {hypnogram.map((stage, i) =>
                    stage === 'REM' ? (
                        <rect
                            key={i}
                            x={x(i * epoch)}
                            y={rowH}
                            width={x(epoch)}
                            height={rowH}
                            fill="var(--event-red)"
                            opacity={0.35}
                        />
                    ) : null,
                )}
                {[...(edited ?? analysis.scoring?.edited_epochs ?? [])].map((i) => (
                    <rect
                        key={`ed${i}`}
                        x={x(i * epoch)}
                        y={0}
                        width={Math.max(x(epoch), 1)}
                        height={3}
                        fill="var(--event-violet)"
                    >
                        <title>Epoch {i + 1} staged by a scorer</title>
                    </rect>
                ))}
                <path
                    d={path}
                    fill="none"
                    stroke="var(--color-slate-900)"
                    strokeWidth={1.2}
                    vectorEffect="non-scaling-stroke"
                />
                {lights.out > 0 && (
                    <rect
                        x={0}
                        y={0}
                        width={x(lights.out)}
                        height={full}
                        fill="var(--color-slate-400)"
                        opacity={0.35}
                    />
                )}
                {lights.on < total && (
                    <rect
                        x={x(lights.on)}
                        y={0}
                        width={x(total - lights.on)}
                        height={full}
                        fill="var(--color-slate-400)"
                        opacity={0.35}
                    />
                )}
                {shown && (
                    <rect
                        x={x(shown.from)}
                        y={0}
                        width={Math.max(x(shown.seconds), 3)}
                        height={full}
                        fill="var(--color-brand-500)"
                        opacity={0.6}
                    />
                )}
                {tracks.map((t, ti) =>
                    events
                        .filter((e) => t.types.includes(e.type))
                        .map((e, i) => (
                            <rect
                                key={`${ti}-${i}`}
                                x={x(e.start)}
                                y={height + ti * trackH + 2}
                                width={Math.max(x(e.duration), 1.5)}
                                height={trackH - 4}
                                fill={t.color}
                            >
                                <title>{describe(e)}</title>
                            </rect>
                        )),
                )}
            </svg>
            <div />
            <div className="flex justify-between text-slate-500">
                {Array.from({ length: Math.floor(total / 3600) + 1 }, (_, h) => (
                    <span key={h}>{h}h</span>
                ))}
            </div>
        </div>
    );
}

export function Warnings({ analysis }: { analysis: Analysis }) {
    if (analysis.warnings.length === 0) return null;
    return (
        <div className="rounded-lg border border-amber-200 bg-amber-50 px-4 py-2 text-sm text-amber-900">
            <p className="font-semibold">Check before reporting</p>
            <ul className="list-disc pl-5">
                {analysis.warnings.map((w) => (
                    <li key={w}>{w}</li>
                ))}
            </ul>
        </div>
    );
}

export function AnalysisSummary({ analysis }: { analysis: Analysis }) {
    const {
        stats,
        respiratory: resp,
        spo2,
        pulse,
        ecg,
        plm,
        arousals,
        microstructure: micro,
        agreement,
        event_agreement: events,
    } = analysis;
    const burden = resp?.hypoxic_burden;

    return (
        <div className="space-y-4">
            <div className="grid grid-cols-2 gap-3 sm:grid-cols-4 lg:grid-cols-6">
                <Metric label="Total sleep time" value={minutes(stats.TST)} />
                <Metric label="Sleep efficiency" value={pct(stats.SE)} />
                <Metric label="Sleep latency" value={min(stats.SOL)} />
                <Metric label="WASO" value={min(stats.WASO)} />
                <Metric label="REM latency" value={min(stats.Lat_REM)} />
                <Metric label="Arousal index" value={perHour(arousals.index)} />
                {resp ? (
                    <Metric
                        label={events?.respiratory ? 'AHI (imported scoring)' : 'AHI (3% or arousal)'}
                        value={perHour(resp.ahi)}
                        badge={
                            resp.severity && (
                                <span
                                    className={`rounded-full px-2 py-0.5 text-xs font-medium ${SEVERITY[resp.severity]}`}
                                >
                                    {resp.severity}
                                </span>
                            )
                        }
                    />
                ) : (
                    <Metric label="AHI" value="no airflow" />
                )}
                {resp && <Metric label="AHI (4%)" value={perHour(resp.ahi_4)} />}
                {spo2 && <Metric label="ODI 3%" value={perHour(spo2.odi3)} />}
                {spo2 && <Metric label="Min SpO₂" value={spo2.min != null ? `${spo2.min}%` : '—'} />}
                {spo2 && <Metric label={`Time < ${spo2.threshold}%`} value={`${spo2.t90_minutes} min`} />}
                {plm && <Metric label="PLMS index" value={perHour(plm.plmi)} />}
            </div>

            <div className="gap-4 md:columns-2 xl:columns-3 print:columns-2">
                <Table
                    title="Sleep architecture"
                    rule="II.1.B"
                    head={['Stage', 'Minutes', '% TST']}
                    rows={(['N1', 'N2', 'N3', 'REM'] as const).map((s) => [s, num(stats[s]), pct(stats[`%${s}`])])}
                    foot={[
                        ['Time in bed (lights out–on)', min(stats.TRT)],
                        ['Sleep period', min(stats.SPT)],
                        ['Wake after lights out', min(stats.WAKE)],
                        ['Lights from', analysis.lights.source === 'clinician' ? 'clinician entry' : 'whole recording'],
                        ...(analysis.signal_loss?.episodes
                            ? ([
                                  [
                                      `Signal lost · ${analysis.signal_loss.channel}`,
                                      `${analysis.signal_loss.minutes} min in ${analysis.signal_loss.episodes} ${analysis.signal_loss.episodes === 1 ? 'gap' : 'gaps'}`,
                                  ],
                              ] as [string, string][])
                            : []),
                    ]}
                />
                {agreement && (
                    <Table
                        title="Automatic against manual staging"
                        head={['Stage', 'Manual epochs', 'Found', 'Confirmed']}
                        rows={(['WAKE', 'N1', 'N2', 'N3', 'REM'] as const).map((s) => [
                            s === 'WAKE' ? 'Wake' : s,
                            agreement.stages[s].manual,
                            share(agreement.stages[s].sensitivity),
                            share(agreement.stages[s].precision),
                        ])}
                        foot={[
                            ['Agreement', `${agreement.percent}% of ${agreement.epochs} epochs`],
                            ["Cohen's κ", agreement.kappa != null ? agreement.kappa.toFixed(2) : '—'],
                            ['Found', 'manual epochs the automatic staging also gave this stage'],
                            ['Confirmed', 'automatic epochs of this stage the scorer agreed with'],
                        ]}
                    />
                )}
                {events && (
                    <Table
                        title="Automatic against imported events"
                        head={['Events', 'Manual / auto', 'Found', 'Confirmed']}
                        rows={GROUPS.flatMap(([key, label]) => {
                            const g = events[key];
                            return g
                                ? [
                                      [
                                          label,
                                          `${g.manual_index ?? '—'} / ${g.auto_index ?? '—'}`,
                                          share(g.sensitivity),
                                          share(g.precision),
                                      ],
                                  ]
                                : [];
                        })}
                        foot={[
                            ['Manual / auto', 'events per hour of sleep'],
                            ['Found', 'manual events the automatic scoring also has'],
                            ['Confirmed', 'automatic events the scorer agreed with'],
                        ]}
                    />
                )}
                {resp ? (
                    <Table
                        title="Respiratory"
                        rule="VIII.1, II.1.F"
                        head={['Event', 'Count', 'Index']}
                        rows={[
                            ['Obstructive apnea', resp.obstructive_apneas, ''],
                            ['Mixed apnea', resp.mixed_apneas, ''],
                            ['Central apnea', resp.central_apneas, perHour(resp.cai)],
                            ...(resp.unclassified_apneas
                                ? [['Apnea, type unknown', resp.unclassified_apneas, ''] as const]
                                : []),
                            ['All apneas', '', perHour(resp.ai)],
                            [
                                events?.respiratory ? 'Hypopnea (as imported)' : 'Hypopnea (1A: 3% or arousal)',
                                resp.hypopneas,
                                perHour(resp.hi),
                            ],
                            ['Hypopnea (1B: 4%)', resp.hypopneas_4, ''],
                        ]}
                        foot={[
                            [
                                events?.respiratory ? 'AHI as imported / 1B' : 'AHI 1A / 1B',
                                `${resp.ahi ?? '—'} / ${resp.ahi_4 ?? '—'} /h`,
                            ],
                            ['AHI REM / NREM', `${resp.ahi_rem ?? '—'} / ${resp.ahi_nrem ?? '—'} /h`],
                            [
                                'Cheyne-Stokes',
                                resp.cheyne_stokes.present ? `present (${resp.cheyne_stokes.events})` : 'not seen',
                            ],
                            ['Events in wake (not counted)', String(resp.events_in_wake)],
                            [
                                'Thermal / pressure / effort',
                                [resp.thermal_channel, resp.pressure_channel, resp.effort_channel]
                                    .map((c) => c ?? '—')
                                    .join(' / '),
                            ],
                        ]}
                    />
                ) : (
                    <p className="card mb-4 break-inside-avoid p-3 text-sm text-slate-600">
                        No airflow channel in this recording, so respiratory events were not scored.
                    </p>
                )}
                <Table
                    title="Arousals"
                    rule={arousals.rule}
                    head={['Cause', 'Count']}
                    rows={[
                        ['Respiratory', arousals.respiratory],
                        ['Leg movement', arousals.plm],
                        ['Spontaneous', arousals.spontaneous],
                    ]}
                    foot={[
                        ['Total', String(arousals.count)],
                        ['Arousal index', perHour(arousals.index)],
                    ]}
                />
                {spo2 && (
                    <Table
                        title="Oximetry"
                        rule="II.1.F.17–21"
                        head={['Measure', 'Value']}
                        rows={[
                            ['Mean SpO₂ in sleep', `${spo2.mean ?? '—'}%`],
                            ['Minimum SpO₂ in sleep', `${spo2.min ?? '—'}%`],
                            [`Time < ${spo2.threshold}%`, `${spo2.t90_minutes} min (${spo2.t90_percent ?? '—'}%)`],
                            ['Desaturations ≥3% / ≥4%', `${spo2.desaturations_3} / ${spo2.desaturations_4}`],
                            ['ODI 3% / 4%', `${spo2.odi3 ?? '—'} / ${spo2.odi4 ?? '—'} /h`],
                            ...(burden ? [['Hypoxic burden', `${burden.value ?? '—'} ${burden.unit}`]] : []),
                        ]}
                        foot={[
                            ['Smoothing / min dip', `${spo2.smoothing_s} s / ${spo2.min_desaturation_s} s`],
                            ...(burden
                                ? ([['Hypoxic burden', `${burden.method}, ${burden.events} events`]] as [
                                      string,
                                      string,
                                  ][])
                                : []),
                        ]}
                    />
                )}
                {pulse && (
                    <Table
                        title="Heart rate"
                        rule="II.1.D, VI.B"
                        head={['Measure', 'bpm']}
                        rows={[
                            ['Mean in sleep', pulse.mean],
                            ['Lowest / highest in sleep', `${pulse.min ?? '—'} / ${pulse.max ?? '—'}`],
                            [
                                'Lowest / highest, whole recording',
                                `${pulse.recording_min ?? '—'} / ${pulse.recording_max ?? '—'}`,
                            ],
                            ...(['WAKE', 'N1', 'N2', 'N3', 'REM'] as const)
                                .filter((s) => pulse[s] != null)
                                .map((s) => [`Mean in ${s}`, pulse[s]]),
                        ]}
                        foot={[
                            ['Tachycardia >90 for >30 s', episodes(pulse.tachycardia, 'highest')],
                            ['Bradycardia <40 for >30 s', episodes(pulse.bradycardia, 'lowest')],
                            ['Source', pulse.source],
                        ]}
                    />
                )}
                {ecg && (
                    <Table
                        title={`ECG · ${analysis.channels.ecg ?? 'ECG'}`}
                        rule="VI.B.3"
                        head={['Measure', 'Value']}
                        rows={[
                            ['Mean heart rate in sleep', ecg.mean != null ? `${ecg.mean} bpm` : '—'],
                            ...(['WAKE', 'N1', 'N2', 'N3', 'REM'] as const)
                                .filter((s) => ecg[s] != null)
                                .map((s) => [`Mean in ${s}`, `${ecg[s]} bpm`]),
                            ['Longest gap between beats in sleep', `${ecg.longest_pause_s} s`],
                        ]}
                        foot={[
                            [
                                'Pauses >3 s (asystole)',
                                ecg.pauses == null
                                    ? 'not applied at this age'
                                    : ecg.pauses
                                      ? `${ecg.pauses}, check on the trace`
                                      : 'none',
                            ],
                            ['Rhythm', 'not classified; read the trace'],
                        ]}
                    />
                )}
                {plm && (
                    <Table
                        title="Leg movements"
                        rule="VII.B, II.1.E"
                        head={['Measure', 'Value']}
                        rows={[
                            ['Leg movements in sleep', plm.leg_movements],
                            ['Periodic (PLMS)', plm.plm],
                            ['PLMS index', perHour(plm.plmi)],
                            ['PLMS with arousal', plm.plm_arousals],
                            ['PLMS arousal index', perHour(plm.plmsari)],
                        ]}
                        foot={[
                            ['Excluded near respiratory events', String(plm.excluded_respiratory)],
                            [
                                'Resting EMG',
                                Object.entries(plm.resting_uv)
                                    .map(([k, v]) => `${k} ${v} µV`)
                                    .join(', '),
                            ],
                        ]}
                    />
                )}
                {micro?.spindles && (
                    <EventTable
                        title="Sleep spindles"
                        events={micro.spindles}
                        excluded={micro.excluded_nrem_minutes}
                        columns={[
                            ['Dur s', 'duration_s'],
                            ['Freq Hz', 'frequency_hz'],
                            ['Amp µV', 'amplitude_uv'],
                        ]}
                    />
                )}
                {micro?.slow_waves && (
                    <EventTable
                        title="Slow waves"
                        events={micro.slow_waves}
                        excluded={micro.excluded_nrem_minutes}
                        columns={[
                            ['Freq Hz', 'frequency_hz'],
                            ['Slope µV/s', 'slope_uv_s'],
                            ['PTP µV', 'ptp_uv'],
                        ]}
                    />
                )}
                {micro?.coupling && (
                    <Table
                        title={`SO–spindle coupling · ${micro.coupling.channel}`}
                        head={['Stage', 'n SW', 'Phase °', 'Consistency', 'ndPAC']}
                        rows={Object.entries(micro.coupling.stages).map(([stage, c]) => [
                            stage,
                            c.count,
                            c.phase_deg ?? '—',
                            c.vector_length ?? '—',
                            c.ndpac ?? '—',
                        ])}
                        foot={[
                            ['Phase', micro.coupling.phase_convention],
                            ['Sigma band', `${micro.coupling.sigma_hz.join('–')} Hz (yasa.sw_detect coupling)`],
                        ]}
                    />
                )}
                {analysis.spectral && (
                    <Table
                        title={`Absolute power · ${analysis.spectral.channel}`}
                        head={['Stage', 'δ 0.5–4 Hz µV²', 'σ 12–16 Hz µV²']}
                        rows={Object.entries(analysis.spectral.absolute_uv2).map(([s, b]) => [s, b?.Delta, b?.Sigma])}
                        foot={(() => {
                            const d = analysis.spectral.swa_dissipation;
                            return [
                                [
                                    `SWA decline · ${d.channel}`,
                                    d.ratio != null
                                        ? `first NREM ${d.first} µV², last ${d.last} µV², ratio ${d.ratio} (${d.drop_pct}% drop)`
                                        : (d.note ?? '—'),
                                ],
                            ] as [string, string][];
                        })()}
                    />
                )}
                {analysis.aperiodic && Object.keys(analysis.aperiodic.stages).length > 0 && (
                    <Table
                        title={`1/f background · ${analysis.aperiodic.channel}`}
                        head={['Stage', 'Exponent', 'Fit R²']}
                        rows={Object.entries(analysis.aperiodic.stages).map(([s, a]) => [
                            s,
                            a?.exponent?.toFixed(2),
                            a?.r2?.toFixed(3),
                        ])}
                        foot={[
                            [
                                'Method',
                                `IRASA, ${analysis.aperiodic.band_hz.join('–')} Hz (${analysis.aperiodic.method})`,
                            ],
                            ['Reading', 'higher = steeper spectrum, as in deeper sleep'],
                        ]}
                    />
                )}
                {micro?.rems && (
                    <Table
                        title="Rapid eye movements"
                        head={['Stage', 'n', '/min']}
                        rows={[['REM', micro.rems.count, micro.rems.density ?? '—']]}
                    />
                )}
                {analysis.bandpower && (
                    <Table
                        title="Relative EEG band power"
                        head={['Stage', 'δ', 'θ', 'α', 'σ', 'β']}
                        rows={Object.entries(analysis.bandpower).map(([s, b]) => [
                            s,
                            ...['Delta', 'Theta', 'Alpha', 'Sigma', 'Beta'].map(
                                (k) => `${Math.round((b?.[k] ?? 0) * 100)}%`,
                            ),
                        ])}
                    />
                )}
            </div>
            <p className="text-xs text-slate-600">
                {analysis.scoring?.imported && `Stages imported (${analysis.scoring.imported.format}). `}
                Automatic scoring: {analysis.engine}, staging on {analysis.channels.eeg}
                {analysis.channels.eog ? ` / ${analysis.channels.eog}` : ''}
                {analysis.channels.emg ? ` / ${analysis.channels.emg}` : ''}. Rules from {analysis.manual}:{' '}
                {Object.entries(analysis.rules)
                    .map(([k, v]) => `${k.replace('_', ' ')} ${v}`)
                    .join('; ')}
                .{resp?.severity ? ` Severity: ${resp.severity_source}.` : ''} Review before reporting.
            </p>
        </div>
    );
}

function Metric({ label, value, badge }: { label: string; value: string; badge?: ReactNode }) {
    return (
        <div className="card px-3 py-2">
            <p className="text-xs text-slate-600">{label}</p>
            <p className="flex flex-wrap items-center gap-x-2 text-xl font-semibold">
                {value} {badge}
            </p>
        </div>
    );
}

function EventTable({
    title,
    events,
    columns,
    excluded,
}: {
    title: string;
    events: Microstructure;
    columns: [string, string][];
    excluded?: number;
}) {
    const stages = Object.entries(events.stages ?? {});
    return (
        <Table
            title={`${title} · ${events.channel ?? '—'}`}
            head={['Stage', 'n', '/min', ...columns.map(([h]) => h)]}
            rows={[
                ...stages.map(([stage, e]) => [
                    stage,
                    e.count,
                    e.density ?? '—',
                    ...columns.map(([, k]) => e[k] ?? '—'),
                ]),
                ...Object.entries(events.subtypes ?? {}).flatMap(([kind, byStage]) =>
                    Object.entries(byStage).map(([stage, e]) => [
                        `${stage} ${kind === 'slow' ? 'slow <13 Hz' : 'fast ≥13 Hz'}`,
                        e.count,
                        e.density ?? '—',
                        ...columns.map(([, k]) => e[k] ?? '—'),
                    ]),
                ),
                [stages.length ? 'N2+N3' : 'NREM', events.count, events.density ?? '—'],
            ]}
            foot={[
                ...(events.detector ? ([['Detector', events.detector]] as [string, string][]) : []),
                ...(excluded != null
                    ? ([['Arousal time left out', `${excluded} min of N2/N3`]] as [string, string][])
                    : []),
            ]}
        />
    );
}

function Table({
    title,
    rule,
    head,
    rows,
    foot = [],
}: {
    title: string;
    rule?: string;
    head: string[];
    rows: ReadonlyArray<ReadonlyArray<string | number | undefined>>;
    foot?: [string, string][];
}) {
    return (
        <div className="card mb-4 break-inside-avoid overflow-x-auto text-sm">
            <h3 className="flex items-baseline gap-2 px-3 pt-2.5 pb-1 text-sm font-semibold">
                {title}
                {rule && <span className="ml-auto text-xs font-normal text-slate-500">AASM {rule}</span>}
            </h3>
            <table className="w-full">
                <thead className="text-left text-xs text-slate-600">
                    <tr>
                        {head.map((h) => (
                            <th key={h} className="px-3 py-1 font-medium">
                                {h}
                            </th>
                        ))}
                    </tr>
                </thead>
                <tbody>
                    {rows.map((r, i) => (
                        <tr key={i} className="border-t border-slate-100">
                            {r.map((c, j) => (
                                <td key={j} className="px-3 py-1 tabular-nums">
                                    {c ?? '—'}
                                </td>
                            ))}
                        </tr>
                    ))}
                    {foot.map(([k, v]) => (
                        <tr key={k} className="border-t border-slate-100 text-slate-600">
                            <td className="px-3 py-1">{k}</td>
                            <td className="px-3 py-1" colSpan={head.length - 1}>
                                {v}
                            </td>
                        </tr>
                    ))}
                </tbody>
            </table>
        </div>
    );
}

function describe(e: ScoredEvent) {
    const parts = [`${e.type.replace('_', ' ')} at ${clock(e.start)} (${e.duration}s)`];
    if (e.cause) parts.push(e.cause);
    if (e.nadir != null) parts.push(`nadir ${e.nadir}%`);
    if (e.desat != null) parts.push(`desat ${e.desat}%`);
    if (e.arousal) parts.push('with arousal');
    if (e.rules) parts.push(`rule ${e.rules.join('+')}`);
    return parts.join(', ');
}

function episodes(rule: { episodes: number; extreme: number | null } | undefined, word: string) {
    if (!rule) return 'not applied at this age';
    return rule.episodes ? `${rule.episodes} (${word} ${rule.extreme})` : 'none';
}

const num = (v: number | null | undefined) => (v == null ? '—' : String(Math.round(v * 10) / 10));
const min = (v: number | null | undefined) => (v == null ? '—' : `${num(v)} min`);
const pct = (v: number | null | undefined) => (v == null ? '—' : `${num(v)}%`);
const share = (v: number | null) => (v == null ? '—' : `${Math.round(v * 100)}%`);
const perHour = (v: number | null | undefined) => (v == null ? '—' : `${v} /h`);

function clock(seconds: number) {
    return [seconds / 3600, (seconds % 3600) / 60, seconds % 60]
        .map((n) => String(Math.floor(n)).padStart(2, '0'))
        .join(':');
}

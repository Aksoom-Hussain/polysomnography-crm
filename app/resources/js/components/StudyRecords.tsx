import { Link, router, useForm } from '@inertiajs/react';

import {
    STUDY_TYPES,
    type Attachment,
    type BiomarkerKey,
    type Biomarkers,
    type LinkedStudy,
    type MsltNap,
    type MsltSummary,
    type Questionnaire,
    type StudyLinks,
} from '../types';

const MARKERS: [BiomarkerKey, string, string][] = [
    ['il6', 'IL-6', 'pg/mL'],
    ['il8', 'IL-8', 'pg/mL'],
    ['tnf_alpha', 'TNF-α', 'pg/mL'],
    ['fasting_glucose', 'Fasting glucose', 'mg/dL'],
    ['total_cholesterol', 'Total cholesterol', 'mg/dL'],
    ['triglycerides', 'Triglycerides', 'mg/dL'],
    ['hdl', 'HDL', 'mg/dL'],
    ['ldl', 'LDL', 'mg/dL'],
    ['vldl', 'VLDL', 'mg/dL'],
];

const KINDS: Record<string, string> = {
    stop_bang: 'STOP-Bang',
    ess: 'Epworth (ESS)',
    fss: 'Fatigue (FSS)',
    consent: 'Consent form',
    other: 'Other',
};

export function BiomarkerPanel({
    studyId,
    biomarkers,
    canEdit,
}: {
    studyId: number;
    biomarkers: Biomarkers | null;
    canEdit: boolean;
}) {
    const form = useForm<Record<string, string>>(
        Object.fromEntries(
            ['collected_on', ...MARKERS.map(([k]) => k)].map((k) => [
                k,
                String(biomarkers?.[k as keyof Biomarkers] ?? ''),
            ]),
        ),
    );

    const submit = (e: React.FormEvent) => {
        e.preventDefault();
        form.transform((d) =>
            Object.fromEntries(
                Object.entries(d).map(([k, v]) => [k, v === '' ? null : k === 'collected_on' ? v : Number(v)]),
            ),
        );
        form.put(`/studies/${studyId}/biomarkers`, { preserveScroll: true });
    };

    return (
        <section id="blood" className="scroll-mt-4 border-t border-slate-200 mt-8 pt-6 break-inside-avoid text-sm">
            <h3 className="mb-2 text-lg font-semibold">
                Blood results{biomarkers?.collected_on ? ` · collected ${biomarkers.collected_on}` : ''}
            </h3>
            <table className={`w-full ${canEdit ? 'hidden print:table' : ''}`}>
                <tbody>
                    {MARKERS.map(([k, label, unit]) => (
                        <tr key={k} className="border-t border-slate-100">
                            <td className="py-1.5">{label}</td>
                            <td className="py-1.5 text-right">
                                {biomarkers?.[k] != null ? `${biomarkers[k]} ${unit}` : '—'}
                            </td>
                        </tr>
                    ))}
                </tbody>
            </table>
            {canEdit && (
                <form onSubmit={submit} className="entry grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-5">
                    <Input
                        label="Collected on"
                        type="date"
                        value={form.data.collected_on}
                        error={form.errors.collected_on}
                        onChange={(v) => form.setData('collected_on', v)}
                    />
                    {MARKERS.map(([k, label, unit]) => (
                        <Input
                            key={k}
                            label={`${label} (${unit})`}
                            type="number"
                            value={form.data[k]}
                            error={form.errors[k]}
                            onChange={(v) => form.setData(k, v)}
                        />
                    ))}
                    <button disabled={form.processing} className="self-end btn btn-primary">
                        Save blood results
                    </button>
                </form>
            )}
        </section>
    );
}

export function MeasurementPanel({
    studyId,
    heightCm,
    weightKg,
    neckCm,
    canEdit,
}: {
    studyId: number;
    heightCm: number | null;
    weightKg: number | null;
    neckCm: number | null;
    canEdit: boolean;
}) {
    const form = useForm({
        height_cm: String(heightCm ?? ''),
        weight_kg: String(weightKg ?? ''),
        neck_cm: String(neckCm ?? ''),
    });
    const bmi = heightCm && weightKg ? weightKg / (heightCm / 100) ** 2 : null;

    const submit = (e: React.FormEvent) => {
        e.preventDefault();
        form.transform((d) => Object.fromEntries(Object.entries(d).map(([k, v]) => [k, v === '' ? null : Number(v)])));
        form.put(`/studies/${studyId}/measurements`, { preserveScroll: true });
    };

    return (
        <section
            id="measurements"
            className="scroll-mt-4 border-t border-slate-200 mt-8 pt-6 break-inside-avoid text-sm"
        >
            <h3 className="mb-2 text-lg font-semibold">Body measurements</h3>
            {canEdit && (
                <p className="mb-1 text-xs text-slate-600 print:hidden">
                    All optional. Height and weight give BMI; BMI and neck fill STOP-Bang B and N.
                </p>
            )}
            <p>
                Height {heightCm ?? '—'} cm · weight {weightKg ?? '—'} kg · neck {neckCm ?? '—'} cm · BMI{' '}
                <span className="font-semibold">{bmi ? bmi.toFixed(1) : '—'}</span> kg/m²
                {bmi && bmi > 30 ? (
                    <span className="ml-2 text-red-700">above 30: excluded from the thesis (obesity criterion)</span>
                ) : null}
            </p>
            {canEdit && (
                <form onSubmit={submit} className="entry mt-3 flex flex-wrap items-end gap-3">
                    <Input
                        label="Height (cm)"
                        type="number"
                        value={form.data.height_cm}
                        error={form.errors.height_cm}
                        onChange={(v) => form.setData('height_cm', v)}
                    />
                    <Input
                        label="Weight (kg)"
                        type="number"
                        value={form.data.weight_kg}
                        error={form.errors.weight_kg}
                        onChange={(v) => form.setData('weight_kg', v)}
                    />
                    <Input
                        label="Neck (cm)"
                        type="number"
                        value={form.data.neck_cm}
                        error={form.errors.neck_cm}
                        onChange={(v) => form.setData('neck_cm', v)}
                    />
                    <button disabled={form.processing} className="btn btn-primary">
                        Save measurements
                    </button>
                </form>
            )}
        </section>
    );
}

export function AttachmentPanel({ studyId, attachments }: { studyId: number; attachments: Attachment[] }) {
    const form = useForm<{ kind: string; file: File | null }>({ kind: 'stop_bang', file: null });
    const url = (a: Attachment) => `/studies/${studyId}/attachments/${a.id}`;

    const submit = (e: React.FormEvent) => {
        e.preventDefault();
        form.post(`/studies/${studyId}/attachments`, {
            preserveScroll: true,
            onSuccess: () => form.reset('file'),
        });
    };

    return (
        <section id="forms" className="scroll-mt-4 border-t border-slate-200 mt-8 pt-6 text-sm">
            <h3 className="mb-2 text-lg font-semibold">Scanned forms</h3>
            <ul className="mb-3 space-y-1 print:hidden">
                {attachments.length === 0 && <li className="text-slate-500">None attached.</li>}
                {attachments.map((a) => (
                    <li key={a.id} className="flex items-center gap-3">
                        <a href={url(a)} target="_blank" rel="noreferrer" className="link">
                            {KINDS[a.kind] ?? a.kind}
                        </a>
                        <span className="text-xs text-slate-600">
                            {a.content_type} · {Math.ceil(a.size / 1024)} KB ·{' '}
                            {new Date(a.created_at).toLocaleDateString()}
                        </span>
                        <button
                            type="button"
                            onClick={() =>
                                confirm('Remove this attachment?') && router.delete(url(a), { preserveScroll: true })
                            }
                            className="ml-auto text-sm text-red-700 hover:underline"
                        >
                            Remove
                        </button>
                    </li>
                ))}
            </ul>
            <form onSubmit={submit} className="entry flex flex-wrap items-end gap-3">
                <label className="flex flex-col gap-1 text-xs text-slate-600">
                    Form
                    <select
                        value={form.data.kind}
                        onChange={(e) => form.setData('kind', e.target.value)}
                        className="input"
                    >
                        {Object.entries(KINDS).map(([k, label]) => (
                            <option key={k} value={k}>
                                {label}
                            </option>
                        ))}
                    </select>
                </label>
                <label className="flex flex-col gap-1 text-xs text-slate-600">
                    Scan (PDF or image, up to 10 MB)
                    <input
                        key={form.data.file ? 'set' : 'empty'}
                        type="file"
                        accept="application/pdf,image/jpeg,image/png,image/webp"
                        onChange={(e) => form.setData('file', e.target.files?.[0] ?? null)}
                        className="text-sm text-slate-900"
                    />
                </label>
                <button disabled={!form.data.file || form.processing} className="btn btn-primary">
                    Attach
                </button>
                {(form.errors.file || form.errors.kind) && (
                    <p className="w-full text-xs text-red-700">{form.errors.file ?? form.errors.kind}</p>
                )}
            </form>
            {attachments
                .filter((a) => a.content_type.startsWith('image/'))
                .map((a) => (
                    <figure key={a.id} className="hidden break-before-page print:block">
                        <figcaption className="mb-2 font-semibold">{KINDS[a.kind] ?? a.kind}</figcaption>
                        <img
                            src={url(a)}
                            alt={KINDS[a.kind] ?? a.kind}
                            className="max-h-[90vh] w-full object-contain"
                        />
                    </figure>
                ))}
            {attachments.some((a) => !a.content_type.startsWith('image/')) && (
                <p className="hidden text-xs text-slate-600 print:block">
                    PDF forms on file:{' '}
                    {attachments
                        .filter((a) => !a.content_type.startsWith('image/'))
                        .map((a) => KINDS[a.kind] ?? a.kind)
                        .join(', ')}
                </p>
            )}
        </section>
    );
}

// Item wording stays on the paper form; ESS and FSS are licensed for paper only (docs/thesis/instruments.md).
const INSTRUMENTS: Record<
    Questionnaire['instrument'],
    { label: string; items: string[]; scale: number[]; band: (total: number) => string }
> = {
    stop_bang: {
        label: 'STOP-Bang',
        items: [
            'S Snoring',
            'T Tired',
            'O Observed',
            'P Pressure',
            'B BMI >35',
            'A Age >50',
            'N Neck ≥40 cm',
            'G Male',
        ],
        scale: [0, 1],
        band: (t) => `${t <= 2 ? 'low' : t <= 4 ? 'intermediate' : 'high'} OSA risk (developer's bands)`,
    },
    ess: {
        label: 'Epworth Sleepiness Scale',
        items: Array.from({ length: 8 }, (_, i) => `Item ${i + 1}`),
        scale: [0, 1, 2, 3],
        band: (t) => (t > 10 ? 'excessive daytime sleepiness (>10)' : 'not excessive (≤10)'),
    },
    fss: {
        label: 'Fatigue Severity Scale',
        items: Array.from({ length: 9 }, (_, i) => `Item ${i + 1}`),
        scale: [1, 2, 3, 4, 5, 6, 7],
        band: (t) => (t >= 36 ? 'fatigue, needs evaluation (≥36)' : 'below fatigue threshold (<36)'),
    },
};

// Item positions on the STOP-Bang form for the answers the study's EDF header already gives.
const STOP_BANG_FACTS = { bmi_gt_35: 4, age_gt_50: 5, neck_gte_40cm: 6, male: 7 } as const;

export type StopBangFacts = Partial<Record<keyof typeof STOP_BANG_FACTS, number>>;

export function QuestionnairePanel({
    studyId,
    questionnaires,
    canEdit,
    stopBangFacts = {},
}: {
    studyId: number;
    questionnaires: Questionnaire[];
    canEdit: boolean;
    stopBangFacts?: StopBangFacts;
}) {
    const form = useForm({
        instrument: 'ess' as Questionnaire['instrument'],
        language: 'en',
        administered_on: '',
        items: Array<string>(8).fill(''),
    });
    const spec = INSTRUMENTS[form.data.instrument];

    const prefilled = (key: keyof typeof STOP_BANG_FACTS) =>
        form.data.instrument === 'stop_bang' && stopBangFacts[key] !== undefined;

    const blank = (instrument: Questionnaire['instrument']) => {
        const items = Array<string>(INSTRUMENTS[instrument].items.length).fill('');
        if (instrument === 'stop_bang') {
            for (const [key, i] of Object.entries(STOP_BANG_FACTS)) {
                const v = stopBangFacts[key as keyof typeof STOP_BANG_FACTS];
                if (v !== undefined) items[i] = String(v);
            }
        }
        return items;
    };

    const pick = (instrument: Questionnaire['instrument']) => {
        const saved = questionnaires.find((q) => q.instrument === instrument);
        form.clearErrors();
        form.setData({
            instrument,
            language: saved?.language ?? 'en',
            administered_on: saved?.administered_on ?? '',
            items: saved ? saved.items.map(String) : blank(instrument),
        });
    };

    const submit = (e: React.FormEvent) => {
        e.preventDefault();
        form.transform((d) => ({ ...d, items: d.items.map((v) => (v === '' ? null : Number(v))) }));
        form.post(`/studies/${studyId}/questionnaires`, { preserveScroll: true });
    };

    const errors = form.errors as Record<string, string | undefined>;

    return (
        <section
            id="questionnaires"
            className="scroll-mt-4 border-t border-slate-200 mt-8 pt-6 break-inside-avoid text-sm"
        >
            <h3 className="mb-2 text-lg font-semibold">Questionnaires</h3>
            <div className="mb-1 overflow-x-auto">
                <table className="w-full">
                    <tbody>
                        {questionnaires.length === 0 && (
                            <tr>
                                <td className="text-slate-600">No scores entered.</td>
                            </tr>
                        )}
                        {questionnaires.map((q) => (
                            <tr key={q.id} className="border-t border-slate-100">
                                <td className="py-1.5">{INSTRUMENTS[q.instrument].label}</td>
                                <td className="py-1.5 font-semibold">{q.total}</td>
                                <td className="py-1.5">{INSTRUMENTS[q.instrument].band(q.total)}</td>
                                <td className="py-1.5 text-right text-xs text-slate-600">
                                    {q.language === 'hi' ? 'Hindi' : 'English'} · {q.administered_on} · items{' '}
                                    {q.items.join(' ')}
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
            {questionnaires.some((q) => q.instrument === 'ess') && (
                <p className="text-xs text-slate-600">ESS © MW Johns 1990-1997. Used under License.</p>
            )}
            {canEdit && (
                <form onSubmit={submit} className="entry mt-3 space-y-3">
                    <p className="text-xs text-slate-600">
                        Copy the scores from the completed paper form. Every item is required; the total is calculated
                        on save. Saving again replaces that instrument&apos;s entry.
                    </p>
                    <div className="flex flex-wrap items-end gap-3">
                        <label className="flex flex-col gap-1 text-xs text-slate-600">
                            Instrument
                            <select
                                value={form.data.instrument}
                                onChange={(e) => pick(e.target.value as Questionnaire['instrument'])}
                                className="input"
                            >
                                {Object.entries(INSTRUMENTS).map(([k, v]) => (
                                    <option key={k} value={k}>
                                        {v.label}
                                    </option>
                                ))}
                            </select>
                        </label>
                        <label className="flex flex-col gap-1 text-xs text-slate-600">
                            Form language
                            <select
                                value={form.data.language}
                                onChange={(e) => form.setData('language', e.target.value)}
                                className="input"
                            >
                                <option value="en">English</option>
                                <option value="hi">Hindi</option>
                            </select>
                        </label>
                        <Input
                            label="Completed on"
                            type="date"
                            value={form.data.administered_on}
                            error={form.errors.administered_on}
                            onChange={(v) => form.setData('administered_on', v)}
                        />
                    </div>
                    <div className="grid grid-cols-3 gap-2 sm:grid-cols-5 lg:grid-cols-9">
                        {spec.items.map((label, i) => (
                            <label key={label} className="flex flex-col gap-1 text-xs text-slate-600">
                                {label}
                                <select
                                    value={form.data.items[i] ?? ''}
                                    onChange={(e) =>
                                        form.setData(
                                            'items',
                                            form.data.items.map((v, j) => (j === i ? e.target.value : v)),
                                        )
                                    }
                                    className={`input ${errors[`items.${i}`] ? 'border-red-600' : ''}`}
                                >
                                    <option value="">–</option>
                                    {spec.scale.map((n) => (
                                        <option key={n} value={n}>
                                            {form.data.instrument === 'stop_bang' ? (n ? 'Yes' : 'No') : n}
                                        </option>
                                    ))}
                                </select>
                                {Object.entries(STOP_BANG_FACTS).some(
                                    ([key, j]) => j === i && prefilled(key as keyof typeof STOP_BANG_FACTS),
                                ) && <span className="text-xs text-slate-500">from study</span>}
                            </label>
                        ))}
                    </div>
                    {(form.errors.items || Object.keys(errors).some((k) => k.startsWith('items.'))) && (
                        <p className="text-xs text-red-700">{form.errors.items ?? 'Answer every item.'}</p>
                    )}
                    <button disabled={form.processing} className="btn btn-primary">
                        Save {spec.label} scores
                    </button>
                </form>
            )}
        </section>
    );
}

const NAP_TIMES = ['09:00', '11:00', '13:00', '15:00', '17:00'];
const NAP_MINUTES: [keyof MsltNap, string][] = [
    ['tst_min', 'TST'],
    ['n1_min', 'N1'],
    ['n2_min', 'N2'],
    ['n3_min', 'N3'],
    ['rem_min', 'R'],
];

export function MsltPanel({
    studyId,
    naps,
    summary,
    psgTst,
    canEdit,
}: {
    studyId: number;
    naps: MsltNap[];
    summary: MsltSummary;
    psgTst: number | null | undefined;
    canEdit: boolean;
}) {
    const empty = (nap: number) => ({
        nap: String(nap),
        no_sleep: false,
        lights_out: NAP_TIMES[nap - 1] ?? '',
        lights_on: '',
        sleep_latency_min: '',
        rem_latency_min: '',
        tst_min: '',
        n1_min: '',
        n2_min: '',
        n3_min: '',
        rem_min: '',
    });
    const fill = (nap: number) => {
        const saved = naps.find((n) => n.nap === nap);
        if (!saved) return empty(nap);
        return {
            ...Object.fromEntries(Object.entries(saved).map(([k, v]) => [k, v == null ? '' : String(v)])),
            nap: String(nap),
            no_sleep: saved.sleep_latency_min == null,
        } as ReturnType<typeof empty>;
    };
    const next = [1, 2, 3, 4, 5].find((n) => !naps.some((s) => s.nap === n)) ?? 1;
    const form = useForm(fill(next));
    const saved = naps.some((n) => n.nap === Number(form.data.nap));

    const submit = (e: React.FormEvent) => {
        e.preventDefault();
        form.transform((d) => {
            const num = (v: string) => (v === '' ? null : Number(v));
            return {
                nap: Number(d.nap),
                no_sleep: d.no_sleep,
                lights_out: d.lights_out || null,
                lights_on: d.lights_on || null,
                sleep_latency_min: d.no_sleep ? null : num(d.sleep_latency_min),
                rem_latency_min: d.no_sleep ? null : num(d.rem_latency_min),
                ...Object.fromEntries(NAP_MINUTES.map(([k]) => [k, num(d[k as keyof typeof d] as string)])),
            };
        });
        form.post(`/studies/${studyId}/mslt-naps`, { preserveScroll: true });
    };

    const narcolepsyLike =
        summary.mean_sleep_latency != null && summary.mean_sleep_latency <= 8 && summary.soremps >= 2;
    const fmt = (v: number | null) => (v == null ? '—' : v);

    return (
        <section id="mslt" className="scroll-mt-4 border-t border-slate-200 mt-8 pt-6 break-inside-avoid text-sm">
            <h3 className="mb-2 text-lg font-semibold">MSLT (AASM II.2)</h3>
            <p className="mb-2">
                {summary.naps} of 5 naps · mean sleep latency{' '}
                <span className="font-semibold">{fmt(summary.mean_sleep_latency)}</span> min · SOREMPs{' '}
                <span className="font-semibold">{summary.naps ? summary.soremps : '—'}</span>
                {' · '}
                {summary.group === 'sleepy_osa'
                    ? 'Sleepy OSA (MSL ≤8 min)'
                    : summary.group === 'non_sleepy_osa'
                      ? 'Non-sleepy OSA (MSL >8 min)'
                      : 'group set once all 5 naps are entered'}
            </p>
            {psgTst != null && psgTst < 360 && (
                <p className="mb-1 text-xs text-amber-800">
                    PSG TST {Math.round(psgTst)} min is under the 360 min the protocol requires before an MSLT.
                </p>
            )}
            {narcolepsyLike && (
                <p className="mb-1 text-xs text-amber-800">
                    MSL ≤8 min with ≥2 SOREMPs looks like a narcolepsy MSLT; the protocol does not say whether to keep
                    or exclude this patient.
                </p>
            )}
            {naps.length > 0 && (
                <div className="mb-3 overflow-x-auto">
                    <table className="w-full whitespace-nowrap">
                        <thead className="text-left text-xs text-slate-600">
                            <tr>
                                {[
                                    'Nap',
                                    'Lights out',
                                    'Lights on',
                                    'Sleep latency',
                                    'REM latency',
                                    'TST',
                                    'N1',
                                    'N2',
                                    'N3',
                                    'R',
                                ].map((h) => (
                                    <th key={h} className="py-1.5 font-medium">
                                        {h}
                                    </th>
                                ))}
                                {canEdit && <th className="print:hidden" />}
                            </tr>
                        </thead>
                        <tbody>
                            {naps.map((n) => (
                                <tr key={n.nap} className="border-t border-slate-100">
                                    <td className="py-1.5">{n.nap}</td>
                                    <td>{n.lights_out ?? '—'}</td>
                                    <td>{n.lights_on ?? '—'}</td>
                                    <td>{n.sleep_latency_min == null ? 'no sleep (20)' : n.sleep_latency_min}</td>
                                    <td>{n.rem_latency_min == null ? '—' : `${n.rem_latency_min} (SOREMP)`}</td>
                                    {NAP_MINUTES.map(([k]) => (
                                        <td key={k}>{fmt(n[k] as number | null)}</td>
                                    ))}
                                    {canEdit && (
                                        <td className="text-right print:hidden">
                                            <button
                                                type="button"
                                                onClick={() =>
                                                    confirm(`Remove nap ${n.nap}?`) &&
                                                    router.delete(`/studies/${studyId}/mslt-naps/${n.nap}`, {
                                                        preserveScroll: true,
                                                    })
                                                }
                                                className="text-sm text-red-700 hover:underline"
                                            >
                                                Remove
                                            </button>
                                        </td>
                                    )}
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}
            {canEdit && (
                <form onSubmit={submit} className="entry space-y-3">
                    <p className="text-xs text-slate-600">
                        Copy each nap from the scored MSLT report, latencies in minutes from lights out (REM latency
                        from sleep onset). Only the latencies are needed for the MSL and SOREMP count; the rest is
                        optional. Saving a nap again replaces it.
                    </p>
                    <div className="flex flex-wrap items-end gap-3">
                        <label className="flex flex-col gap-1 text-xs text-slate-600">
                            Nap
                            <select
                                value={form.data.nap}
                                onChange={(e) => {
                                    form.clearErrors();
                                    form.setData(fill(Number(e.target.value)));
                                }}
                                className="input"
                            >
                                {[1, 2, 3, 4, 5].map((n) => (
                                    <option key={n} value={n}>
                                        {n} ({NAP_TIMES[n - 1]}){naps.some((s) => s.nap === n) ? ' ✓' : ''}
                                    </option>
                                ))}
                            </select>
                        </label>
                        <Input
                            label="Lights out"
                            type="time"
                            value={form.data.lights_out}
                            error={form.errors.lights_out}
                            onChange={(v) => form.setData('lights_out', v)}
                        />
                        <Input
                            label="Lights on"
                            type="time"
                            value={form.data.lights_on}
                            error={form.errors.lights_on}
                            onChange={(v) => form.setData('lights_on', v)}
                        />
                        <label className="flex items-center gap-2 pb-1 text-xs text-slate-600">
                            <input
                                type="checkbox"
                                checked={form.data.no_sleep}
                                onChange={(e) => form.setData('no_sleep', e.target.checked)}
                            />
                            No sleep (counts as 20 min)
                        </label>
                        {!form.data.no_sleep && (
                            <>
                                <Input
                                    label="Sleep latency (min, 0–20)"
                                    type="number"
                                    value={form.data.sleep_latency_min}
                                    error={form.errors.sleep_latency_min}
                                    onChange={(v) => form.setData('sleep_latency_min', v)}
                                />
                                <Input
                                    label="REM latency (min, blank if none)"
                                    type="number"
                                    value={form.data.rem_latency_min}
                                    error={form.errors.rem_latency_min}
                                    onChange={(v) => form.setData('rem_latency_min', v)}
                                />
                            </>
                        )}
                    </div>
                    <div className="flex flex-wrap items-end gap-3">
                        {NAP_MINUTES.map(([k, label]) => (
                            <Input
                                key={k}
                                label={`${label} (min)`}
                                type="number"
                                value={form.data[k as keyof typeof form.data] as string}
                                error={(form.errors as Record<string, string | undefined>)[k]}
                                onChange={(v) => form.setData(k as 'tst_min', v)}
                            />
                        ))}
                        <button disabled={form.processing} className="btn btn-primary">
                            {saved ? `Update nap ${form.data.nap}` : `Save nap ${form.data.nap}`}
                        </button>
                    </div>
                </form>
            )}
        </section>
    );
}

const describe = (s: LinkedStudy) =>
    `${s.subject_code} · ${STUDY_TYPES[s.study_type] ?? s.study_type} · ${s.recorded_on || 'date unknown'}`;

// A nap study (MSLT, MWT) picks its overnight PSG; an overnight study lists the nap studies that point at it.
export function StudyLinkPanel({ studyId, links }: { studyId: number; links: StudyLinks }) {
    const form = useForm({ overnight_study_id: String(links.overnightStudy?.id ?? '') });

    if (links.napStudies) {
        if (links.napStudies.length === 0) return null;
        return (
            <p className="mb-4 text-sm">
                Daytime tests:{' '}
                {links.napStudies.map((s, i) => (
                    <span key={s.id}>
                        {i > 0 && ', '}
                        <Link href={`/studies/${s.id}`} className="link">
                            {describe(s)}
                        </Link>
                    </span>
                ))}
            </p>
        );
    }
    if (!links.overnightCandidates) return null;

    const submit = (e: React.FormEvent) => {
        e.preventDefault();
        form.transform((d) => ({ overnight_study_id: d.overnight_study_id ? Number(d.overnight_study_id) : null }));
        form.put(`/studies/${studyId}/overnight-study`, { preserveScroll: true });
    };

    return (
        <div className="mb-4 card px-4 py-3 text-sm">
            {links.overnightStudy ? (
                <p className="mb-2">
                    Follows overnight study{' '}
                    <Link href={`/studies/${links.overnightStudy.id}`} className="link">
                        {describe(links.overnightStudy)}
                    </Link>
                    . Enter MSLT naps on its{' '}
                    <Link href={`/studies/${links.overnightStudy.id}/report`} className="link">
                        report
                    </Link>
                    ; this recording is left out of the thesis export.
                </p>
            ) : (
                <p className="mb-2 text-amber-800">Not linked to the overnight PSG it follows.</p>
            )}
            {links.overnightCandidates.length === 0 ? (
                <p className="text-xs text-slate-600 print:hidden">
                    No overnight study of this patient found (matched on the EDF patient code, else the name).
                </p>
            ) : (
                <form onSubmit={submit} className="flex flex-wrap items-end gap-3 print:hidden">
                    <label className="flex flex-col gap-1 text-xs text-slate-600">
                        Overnight study of this patient
                        <select
                            value={form.data.overnight_study_id}
                            onChange={(e) => form.setData('overnight_study_id', e.target.value)}
                            className="input"
                        >
                            <option value="">Not linked</option>
                            {links.overnightCandidates.map((s) => (
                                <option key={s.id} value={s.id}>
                                    {describe(s)}
                                </option>
                            ))}
                        </select>
                    </label>
                    <button disabled={form.processing} className="btn btn-primary">
                        Save link
                    </button>
                    {form.errors.overnight_study_id && (
                        <p className="w-full text-xs text-red-700">{form.errors.overnight_study_id}</p>
                    )}
                </form>
            )}
        </div>
    );
}

function Input({
    label,
    type,
    value,
    error,
    onChange,
}: {
    label: string;
    type: string;
    value: string;
    error?: string;
    onChange: (v: string) => void;
}) {
    return (
        <label className="flex flex-col gap-1 text-xs text-slate-600">
            {label}
            <input
                type={type}
                step="any"
                min={type === 'number' ? 0 : undefined}
                value={value}
                onChange={(e) => onChange(e.target.value)}
                aria-invalid={error ? true : undefined}
                className={`input min-w-0 ${error ? 'border-red-600' : ''}`}
            />
            {error && <span className="text-red-700">{error}</span>}
        </label>
    );
}

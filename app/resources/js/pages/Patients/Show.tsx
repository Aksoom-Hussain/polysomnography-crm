import { Link, router } from '@inertiajs/react';
import { Fragment, useEffect } from 'react';

import AppLayout from '../../layouts/AppLayout';
import {
    figure,
    hours,
    metricsByCategory,
    metricTitle,
    minutes,
    PHENOTYPES,
    STUDY_TYPES,
    type AnalysisSummary,
    type Metric,
    type MetricValues,
    type Study,
} from '../../types';

type Recording = Study & { recorded_on?: string; summary: AnalysisSummary | null };

type Props = {
    patient: { id: number; code: string };
    identity?: { name: string; hospital_code: string; birthdate: string; sex: string };
    recordings: Recording[];
    nights: { study_id: number; subject_code: string; group: string | null; values: MetricValues }[];
    metrics: Metric[];
    otherPatients?: { id: number; label: string }[];
};

export default function Show({ patient, identity, recordings, nights, metrics, otherPatients }: Props) {
    const pending = recordings.some((r) => r.analysis_status === 'queued' || r.analysis_status === 'running');
    const codeOf = new Map(recordings.map((r) => [r.id, r.subject_code]));
    const categories = metricsByCategory(metrics.filter((m) => nights.some((n) => n.values[m.name] != null)));

    useEffect(() => {
        if (!pending) return;
        const timer = setInterval(() => router.reload({ only: ['recordings', 'nights'] }), 5000);
        return () => clearInterval(timer);
    }, [pending]);

    return (
        <AppLayout title={patient.code}>
            <div className="mb-6 flex flex-wrap items-start gap-6">
                <div>
                    <h1 className="font-mono text-xl font-semibold">{patient.code}</h1>
                    <p className="text-sm text-slate-500">
                        {recordings.length} {recordings.length === 1 ? 'recording' : 'recordings'}
                    </p>
                </div>
                {identity && (
                    <dl className="grid grid-cols-[auto_1fr] gap-x-3 rounded-lg border border-amber-200 bg-amber-50 px-4 py-2 text-xs">
                        <dt className="font-semibold text-amber-900">Patient</dt>
                        <dd>{identity.name || '—'}</dd>
                        <dt className="font-semibold text-amber-900">ID</dt>
                        <dd>{identity.hospital_code || '—'}</dd>
                        <dt className="font-semibold text-amber-900">Born / sex</dt>
                        <dd>
                            {identity.birthdate || '—'} / {identity.sex || '—'}
                        </dd>
                    </dl>
                )}
            </div>

            <h2 className="mb-2 font-semibold">Recordings</h2>
            <div className="mb-8 overflow-x-auto rounded-lg border border-slate-200 bg-white">
                <table className="w-full text-sm">
                    <thead className="bg-slate-100 text-left text-slate-600">
                        <tr>
                            <th className="px-4 py-2">Recording</th>
                            {identity && <th className="px-4 py-2">Started</th>}
                            <th className="px-4 py-2">Type</th>
                            <th className="px-4 py-2">Duration</th>
                            <th className="px-4 py-2">TST</th>
                            <th className="px-4 py-2">AHI</th>
                            <th className="px-4 py-2">Research consent</th>
                            <th className="px-4 py-2">De-identified</th>
                            {otherPatients && <th className="px-4 py-2">Wrong patient?</th>}
                        </tr>
                    </thead>
                    <tbody>
                        {recordings.map((r) => (
                            <tr key={r.id} className="border-t border-slate-100">
                                <td className="px-4 py-2 font-mono whitespace-nowrap">
                                    <Link href={`/studies/${r.id}`} className="text-blue-700 hover:underline">
                                        {r.subject_code}
                                    </Link>
                                </td>
                                {identity && <td className="px-4 py-2 whitespace-nowrap">{r.recorded_on}</td>}
                                <td className="px-4 py-2">
                                    {STUDY_TYPES[r.study_type] ?? r.study_type}
                                    {r.overnight_study_id != null && codeOf.has(r.overnight_study_id) && (
                                        <span className="block text-xs text-slate-500">
                                            follows {codeOf.get(r.overnight_study_id)}
                                        </span>
                                    )}
                                </td>
                                <td className="px-4 py-2 whitespace-nowrap">{hours(r.duration_seconds)}</td>
                                <td className="px-4 py-2 whitespace-nowrap">
                                    {r.summary ? minutes(r.summary.tst) : (r.analysis_status ?? 'not analysed')}
                                </td>
                                <td className="px-4 py-2">{r.summary?.ahi ?? ''}</td>
                                <td className="px-4 py-2">{r.research_consent ? 'Yes' : 'No'}</td>
                                <td className="px-4 py-2">{r.deidentified_at ? 'Yes' : 'No'}</td>
                                {otherPatients && (
                                    <td className="px-4 py-2">
                                        <MoveRecording recording={r} patients={otherPatients} />
                                    </td>
                                )}
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>

            <h2 className="mb-1 font-semibold">Results by night</h2>
            <p className="mb-2 text-sm text-slate-500">
                Measurements, questionnaires, naps and blood results are entered on each night&apos;s report.
            </p>
            {categories.length === 0 ? (
                <p className="text-sm text-slate-500">Results appear here once an overnight study is analysed.</p>
            ) : (
                <div className="w-fit max-w-full overflow-x-auto rounded-lg border border-slate-200 bg-white">
                    <table className="min-w-xl text-sm">
                        <thead className="bg-slate-100 text-slate-600">
                            <tr>
                                <th className="px-4 py-2 text-left">Measure</th>
                                {nights.map((n) => (
                                    <th key={n.study_id} className="px-4 py-2 text-right font-mono">
                                        {n.subject_code}
                                        {n.group && (
                                            <span className="block font-sans text-xs font-normal">
                                                {PHENOTYPES[n.group]}
                                            </span>
                                        )}
                                    </th>
                                ))}
                            </tr>
                        </thead>
                        <tbody>
                            {categories.map((c) => (
                                <Fragment key={c.category}>
                                    <tr className="border-t border-slate-200 bg-slate-50">
                                        <th colSpan={nights.length + 1} className="px-4 py-1.5 text-left font-semibold">
                                            {c.category}
                                        </th>
                                    </tr>
                                    {c.metrics.map((m) => (
                                        <tr key={m.name} className="border-t border-slate-100">
                                            <td className="px-4 py-1.5">{metricTitle(m)}</td>
                                            {nights.map((n) => (
                                                <td key={n.study_id} className="px-4 py-1.5 text-right tabular-nums">
                                                    {figure(n.values[m.name])}
                                                </td>
                                            ))}
                                        </tr>
                                    ))}
                                </Fragment>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}
        </AppLayout>
    );
}

function MoveRecording({ recording, patients }: { recording: Recording; patients: { id: number; label: string }[] }) {
    const move = (value: string, label: string) => {
        if (!confirm(`Move ${recording.subject_code} to ${label}? Its link to an overnight study is removed.`)) return;
        router.put(`/studies/${recording.id}/patient`, { patient_id: value === 'new' ? null : Number(value) });
    };

    return (
        <select
            value=""
            aria-label={`Move ${recording.subject_code} to another patient`}
            onChange={(e) => move(e.target.value, e.target.selectedOptions[0].text)}
            className="max-w-40 rounded border border-slate-300 bg-white px-2 py-1"
        >
            <option value="" disabled>
                Move to…
            </option>
            <option value="new">a new profile</option>
            {patients.map((p) => (
                <option key={p.id} value={p.id}>
                    {p.label}
                </option>
            ))}
        </select>
    );
}

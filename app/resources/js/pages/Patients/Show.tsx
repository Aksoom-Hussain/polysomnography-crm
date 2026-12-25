import { Link, router } from '@inertiajs/react';
import { Fragment, useEffect } from 'react';

import SummaryPanel from '../../components/SummaryPanel';
import { AnalysisBadge, IdentityCard, PageHeader, YesNo } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import {
    figure,
    hours,
    metricsByCategory,
    metricTitle,
    minutes,
    PHENOTYPES,
    STUDY_TYPES,
    type AISummary,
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
    summary: AISummary | null;
    canSummarize: boolean;
};

export default function Show({
    patient,
    identity,
    recordings,
    nights,
    metrics,
    otherPatients,
    summary,
    canSummarize,
}: Props) {
    const pending = recordings.some((r) => r.analysis_status === 'queued' || r.analysis_status === 'running');
    const codeOf = new Map(recordings.map((r) => [r.id, r.subject_code]));
    const categories = metricsByCategory(metrics.filter((m) => nights.some((n) => n.values[m.name] != null)));

    useEffect(() => {
        if (!pending) return;
        const timer = setInterval(
            () => router.reload({ only: ['recordings', 'nights', 'summary', 'canSummarize'] }),
            5000,
        );
        return () => clearInterval(timer);
    }, [pending]);

    return (
        <AppLayout title={patient.code}>
            <PageHeader
                title={patient.code}
                mono
                back={{ href: '/patients', label: 'Patients' }}
                description={`${recordings.length} ${recordings.length === 1 ? 'recording' : 'recordings'}`}
            />
            {identity && (
                <IdentityCard
                    rows={[
                        ['Patient', identity.name],
                        ['Hospital ID', identity.hospital_code],
                        ['Born', identity.birthdate],
                        ['Sex', identity.sex],
                    ]}
                />
            )}

            <h2 className="mb-2 text-lg font-semibold">Recordings</h2>
            <div className="card mb-8 overflow-x-auto">
                <table className="data-table">
                    <thead>
                        <tr>
                            <th>Recording</th>
                            {identity && <th>Started</th>}
                            <th>Type</th>
                            <th>Duration</th>
                            <th>Analysis</th>
                            <th className="num">TST</th>
                            <th className="num">AHI</th>
                            <th>Research consent</th>
                            <th>De-identified</th>
                            {otherPatients && <th>Wrong patient?</th>}
                        </tr>
                    </thead>
                    <tbody>
                        {recordings.map((r) => (
                            <tr key={r.id}>
                                <td className="font-mono whitespace-nowrap">
                                    <Link href={`/studies/${r.id}`} className="link">
                                        {r.subject_code}
                                    </Link>
                                </td>
                                {identity && <td className="whitespace-nowrap">{r.recorded_on}</td>}
                                <td>
                                    {STUDY_TYPES[r.study_type] ?? r.study_type}
                                    {r.overnight_study_id != null && codeOf.has(r.overnight_study_id) && (
                                        <span className="block text-xs text-slate-600">
                                            follows {codeOf.get(r.overnight_study_id)}
                                        </span>
                                    )}
                                </td>
                                <td className="whitespace-nowrap">{hours(r.duration_seconds)}</td>
                                <td>
                                    <AnalysisBadge status={r.analysis_status} />
                                </td>
                                <td className="num whitespace-nowrap">{minutes(r.summary?.tst)}</td>
                                <td className="num font-medium">{r.summary?.ahi ?? '—'}</td>
                                <td>
                                    <YesNo value={r.research_consent} />
                                </td>
                                <td>
                                    <YesNo value={r.deidentified_at != null} />
                                </td>
                                {otherPatients && (
                                    <td>
                                        <MoveRecording recording={r} patients={otherPatients} />
                                    </td>
                                )}
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>

            <SummaryPanel
                summary={summary}
                canSummarize={canSummarize}
                needs="Analyse an overnight study first. The summary is written from its results."
                action={`/patients/${patient.id}/summary`}
            />

            <h2 className="mb-1 text-lg font-semibold">Results by night</h2>
            <p className="mb-2 text-sm text-slate-500">
                Measurements, questionnaires, naps and blood results are entered on each night&apos;s report.
            </p>
            {categories.length === 0 ? (
                <p className="text-sm text-slate-500">Results appear here once an overnight study is analysed.</p>
            ) : (
                <div className="card w-fit max-w-full overflow-x-auto">
                    <table className="data-table min-w-xl">
                        <thead>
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
                                        <tr key={m.name}>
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
            className="max-w-40 input"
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

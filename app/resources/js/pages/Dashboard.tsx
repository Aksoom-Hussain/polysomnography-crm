import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

import ActivityList from '../components/ActivityList';
import BarList, { type Bar } from '../components/BarList';
import AppLayout from '../layouts/AppLayout';
import { STUDY_TYPES, type AnalysisSummary, type AuditEntry, type Study } from '../types';

type Props = {
    dashboard: {
        patients: number;
        recordings: number;
        overnight: number;
        analysed: number;
        pending: number;
        released: number;
        study_types: Record<string, number>;
        cohort: number;
        phenotypes: Bar[];
        group_target: number;
        severity: Bar[];
        completeness: Bar[];
        completeness_of: number;
        attention: {
            study_id: number;
            subject_code: string;
            study_type: string;
            failed: boolean;
            reasons: string[];
        }[];
        attention_total: number;
        recent: (Study & { summary: AnalysisSummary | null })[];
    };
    activity?: AuditEntry[];
    auth: { sees_identity: boolean };
};

export default function Dashboard({ dashboard: d, activity, auth }: Props) {
    if (d.recordings === 0) {
        return (
            <AppLayout title="Dashboard">
                <h1 className="mb-4 text-xl font-semibold">Dashboard</h1>
                <p className="text-sm text-slate-600">
                    {auth.sees_identity ? (
                        <>
                            No recordings yet.{' '}
                            <Link href="/patients" className="text-blue-700 hover:underline">
                                Import EDF recordings
                            </Link>{' '}
                            to get started.
                        </>
                    ) : (
                        'No study has been released to researchers yet.'
                    )}
                </p>
            </AppLayout>
        );
    }

    const grouped = d.phenotypes.filter((g) => g.key !== 'unknown');
    const ungrouped = d.phenotypes.find((g) => g.key === 'unknown')?.n ?? 0;
    const types = Object.entries(d.study_types)
        .map(([key, n]) => ({ key, label: STUDY_TYPES[key] ?? key, n }))
        .sort((a, b) => b.n - a.n);

    return (
        <AppLayout title="Dashboard">
            <h1 className="mb-4 text-xl font-semibold">Dashboard</h1>

            <dl className={`mb-6 grid grid-cols-2 gap-4 ${auth.sees_identity ? 'lg:grid-cols-4' : 'lg:grid-cols-3'}`}>
                <Tile label="Patients" value={d.patients} />
                <Tile
                    label="Recordings"
                    value={d.recordings}
                    note={`${d.overnight} overnight, ${d.recordings - d.overnight} daytime`}
                />
                <Tile
                    label="Analysed"
                    value={d.analysed}
                    note={`of ${d.recordings} recordings${d.pending > 0 ? `, ${d.pending} in progress` : ''}`}
                />
                {auth.sees_identity && (
                    <Tile label="Released to researchers" value={d.released} note={`of ${d.recordings} recordings`} />
                )}
            </dl>

            <div className="gap-6 lg:columns-2">
                {auth.sees_identity && (
                    <Panel title="Needs attention">
                        {d.attention.length === 0 ? (
                            <p className="text-sm text-slate-500">Nothing is waiting.</p>
                        ) : (
                            <ul className="divide-y divide-slate-100 text-sm">
                                {d.attention.map((a) => (
                                    <li key={a.study_id} className="py-2">
                                        <Link
                                            href={`/studies/${a.study_id}`}
                                            className="font-mono text-blue-700 hover:underline"
                                        >
                                            {a.subject_code}
                                        </Link>
                                        <span className="ml-2 text-slate-500">
                                            {STUDY_TYPES[a.study_type] ?? a.study_type}
                                        </span>
                                        <span className={`block ${a.failed ? 'text-red-700' : 'text-slate-700'}`}>
                                            {a.reasons.join('. ')}
                                        </span>
                                    </li>
                                ))}
                            </ul>
                        )}
                        {d.attention_total > d.attention.length && (
                            <p className="mt-2 text-sm text-slate-500">
                                Showing {d.attention.length} of {d.attention_total}.{' '}
                                <Link href="/studies" className="text-blue-700 hover:underline">
                                    All studies
                                </Link>
                            </p>
                        )}
                    </Panel>
                )}

                <Panel
                    title="Thesis groups"
                    note="Patients in each MSLT group, against the planned number. Eligibility is not checked here."
                >
                    <BarList bars={grouped} of={d.group_target} />
                    <p className="mt-3 text-sm text-slate-600">
                        {d.cohort === 0
                            ? 'Patients count once their overnight study is analysed and has research consent.'
                            : ungrouped > 0 &&
                              `${ungrouped} more ${ungrouped === 1 ? 'patient has' : 'patients have'} no group yet: all 5 MSLT naps are needed.`}{' '}
                        <Link href="/comparison" className="text-blue-700 hover:underline">
                            Compare groups
                        </Link>
                    </p>
                </Panel>

                <Panel
                    title="Data collected"
                    note="Patients with a diagnostic overnight study, by what is recorded on their first one."
                >
                    {d.completeness_of === 0 ? (
                        <p className="text-sm text-slate-500">No diagnostic overnight study yet.</p>
                    ) : (
                        <BarList bars={d.completeness} of={d.completeness_of} />
                    )}
                </Panel>

                <Panel title="OSA severity (AHI)" note="Analysed, consented patients, by their first diagnostic night.">
                    {d.cohort === 0 ? (
                        <p className="text-sm text-slate-500">No patient to show yet.</p>
                    ) : (
                        <BarList bars={d.severity} />
                    )}
                </Panel>
                <Panel title="Recordings by type">
                    <BarList bars={types} />
                </Panel>

                <Panel title="Latest recordings">
                    <div className="overflow-x-auto">
                        <table className="w-full text-sm">
                            <thead className="text-left text-slate-600">
                                <tr>
                                    <th className="py-1 pr-4 font-medium">Recording</th>
                                    <th className="py-1 pr-4 font-medium">Type</th>
                                    <th className="py-1 pr-4 font-medium">Analysis</th>
                                    <th className="py-1 text-right font-medium">AHI</th>
                                </tr>
                            </thead>
                            <tbody>
                                {d.recent.map((s) => (
                                    <tr key={s.id} className="border-t border-slate-100">
                                        <td className="py-1.5 pr-4 font-mono whitespace-nowrap">
                                            <Link href={`/studies/${s.id}`} className="text-blue-700 hover:underline">
                                                {s.subject_code}
                                            </Link>
                                        </td>
                                        <td className="py-1.5 pr-4">{STUDY_TYPES[s.study_type] ?? s.study_type}</td>
                                        <td className="py-1.5 pr-4">{s.analysis_status ?? 'not analysed'}</td>
                                        <td className="py-1.5 text-right tabular-nums">{s.summary?.ahi ?? '—'}</td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                </Panel>

                {activity && (
                    <Panel title="Latest activity">
                        <ActivityList entries={activity} showWho />
                        <Link href="/audit" className="mt-2 inline-block text-sm text-blue-700 hover:underline">
                            Full audit log
                        </Link>
                    </Panel>
                )}
            </div>
        </AppLayout>
    );
}

function Tile({ label, value, note }: { label: string; value: number; note?: string }) {
    return (
        <div className="rounded-lg border border-slate-200 bg-white px-4 py-3">
            <dt className="text-sm text-slate-600">{label}</dt>
            <dd className="text-2xl font-semibold">{value.toLocaleString('en')}</dd>
            {note && <dd className="text-xs text-slate-500">{note}</dd>}
        </div>
    );
}

function Panel({ title, note, children }: { title: string; note?: string; children: ReactNode }) {
    return (
        <section className="mb-6 break-inside-avoid rounded-lg border border-slate-200 bg-white p-4">
            <h2 className="font-semibold">{title}</h2>
            {note && <p className="text-xs text-slate-500">{note}</p>}
            <div className="mt-3">{children}</div>
        </section>
    );
}

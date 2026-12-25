import { Link } from '@inertiajs/react';

import AppLayout from '../../layouts/AppLayout';
import { hours, minutes, type AnalysisSummary, type Study } from '../../types';

type Row = Study & { patient_name?: string; summary: AnalysisSummary | null };

export default function Index({ studies }: { studies: Row[] }) {
    const identified = studies.some((s) => s.patient_name !== undefined);

    return (
        <AppLayout title="Studies">
            <div className="mb-4 flex items-center">
                <h1 className="text-xl font-semibold">Studies</h1>
                <a
                    href="/exports/thesis"
                    title="One row per consented, analysed study, keyed by subject code"
                    className="ml-auto rounded border border-slate-300 bg-white px-3 py-1.5 text-sm"
                >
                    Thesis export (CSV)
                </a>
            </div>
            {studies.length === 0 ? (
                <p className="text-sm text-slate-500">No studies available to you yet.</p>
            ) : (
                <table className="w-full overflow-hidden rounded-lg border border-slate-200 bg-white text-sm">
                    <thead className="bg-slate-100 text-left text-slate-600">
                        <tr>
                            <th className="px-4 py-2">Subject</th>
                            {identified && <th className="px-4 py-2">Patient</th>}
                            <th className="px-4 py-2">Duration</th>
                            <th className="px-4 py-2">Signals</th>
                            <th className="px-4 py-2">TST</th>
                            <th className="px-4 py-2">SE</th>
                            <th className="px-4 py-2">AHI</th>
                            <th className="px-4 py-2">ODI 3%</th>
                            <th className="px-4 py-2">De-identified</th>
                            <th className="px-4 py-2">Research consent</th>
                        </tr>
                    </thead>
                    <tbody>
                        {studies.map((s) => (
                            <tr key={s.id} className="border-t border-slate-100 hover:bg-slate-50">
                                <td className="px-4 py-2 font-mono">
                                    <Link href={`/studies/${s.id}`} className="text-blue-700 hover:underline">
                                        {s.subject_code}
                                    </Link>
                                </td>
                                {identified && <td className="px-4 py-2">{s.patient_name}</td>}
                                <td className="px-4 py-2">{hours(s.duration_seconds)}</td>
                                <td className="px-4 py-2">
                                    {s.signals.filter((g) => g.label !== 'EDF Annotations').length}
                                </td>
                                <td className="px-4 py-2">{s.summary ? minutes(s.summary.tst) : status(s)}</td>
                                <td className="px-4 py-2">{s.summary?.se != null ? `${s.summary.se}%` : ''}</td>
                                <td className="px-4 py-2">{s.summary?.ahi ?? ''}</td>
                                <td className="px-4 py-2">{s.summary?.odi3 ?? ''}</td>
                                <td className="px-4 py-2">{s.deidentified_at ? 'Yes' : 'No'}</td>
                                <td className="px-4 py-2">{s.research_consent ? 'Yes' : 'No'}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            )}
        </AppLayout>
    );
}

function status(s: Study) {
    if (!s.analysis_status) return <span className="text-slate-400">not analyzed</span>;
    return <span className="text-slate-500">{s.analysis_status}</span>;
}

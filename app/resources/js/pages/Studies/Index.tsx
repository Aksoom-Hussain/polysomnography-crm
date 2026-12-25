import { Link, useRemember } from '@inertiajs/react';

import Icon from '../../components/Icon';
import { AnalysisBadge, Count, EmptyState, PageHeader, YesNo } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import { hours, minutes, STUDY_TYPES, type AnalysisSummary, type Study } from '../../types';

type Row = Study & { patient_name?: string; summary: AnalysisSummary | null };

const STATUSES: Record<string, { label: string; has: (s: Row) => boolean }> = {
    done: { label: 'Analysed', has: (s) => s.analysis_status === 'done' },
    pending: { label: 'In progress', has: (s) => s.analysis_status === 'queued' || s.analysis_status === 'running' },
    failed: { label: 'Failed', has: (s) => s.analysis_status === 'failed' },
    none: { label: 'Not analysed', has: (s) => !s.analysis_status },
};

export default function Index({ studies }: { studies: Row[] }) {
    const [filter, setFilter] = useRemember({ search: '', type: '', status: '' }, 'studies.filter');
    const identified = studies.some((s) => s.patient_name !== undefined);
    const types = [...new Set(studies.map((s) => s.study_type))];
    const words = filter.search.trim().toLowerCase();
    const shown = studies.filter(
        (s) =>
            `${s.subject_code} ${s.patient_name ?? ''}`.toLowerCase().includes(words) &&
            (!filter.type || s.study_type === filter.type) &&
            (!filter.status || STATUSES[filter.status].has(s)),
    );

    return (
        <AppLayout title="Studies" wide>
            <PageHeader
                title="Studies"
                description="Every recording you can open, newest first."
                actions={
                    <a
                        href="/exports/thesis"
                        title="One row per consented, analysed study, keyed by subject code"
                        className="btn"
                    >
                        <Icon name="download" className="size-4" />
                        Thesis export (CSV)
                    </a>
                }
            />
            {studies.length === 0 ? (
                <EmptyState title="No studies available to you yet" />
            ) : (
                <section className="card overflow-hidden">
                    <div className="flex flex-wrap items-center gap-3 border-b border-slate-200 p-3">
                        <input
                            type="search"
                            value={filter.search}
                            onChange={(e) => setFilter({ ...filter, search: e.target.value })}
                            placeholder={identified ? 'Search code or patient' : 'Search code'}
                            aria-label="Search studies"
                            className="input w-full sm:w-72"
                        />
                        <select
                            value={filter.type}
                            onChange={(e) => setFilter({ ...filter, type: e.target.value })}
                            aria-label="Study type"
                            className="input"
                        >
                            <option value="">All types</option>
                            {types.map((t) => (
                                <option key={t} value={t}>
                                    {STUDY_TYPES[t] ?? t}
                                </option>
                            ))}
                        </select>
                        <select
                            value={filter.status}
                            onChange={(e) => setFilter({ ...filter, status: e.target.value })}
                            aria-label="Analysis status"
                            className="input"
                        >
                            <option value="">Any analysis status</option>
                            {Object.entries(STATUSES).map(([key, s]) => (
                                <option key={key} value={key}>
                                    {s.label}
                                </option>
                            ))}
                        </select>
                        <Count shown={shown.length} of={studies.length} />
                    </div>
                    <div className="overflow-x-auto">
                        <table className="data-table whitespace-nowrap">
                            <thead>
                                <tr>
                                    <th>Subject</th>
                                    {identified && <th>Patient</th>}
                                    <th>Type</th>
                                    <th>Analysis</th>
                                    <th className="num">Duration</th>
                                    <th className="num" title="Total sleep time">
                                        TST
                                    </th>
                                    <th className="num" title="Sleep efficiency">
                                        SE
                                    </th>
                                    <th className="num" title="Apnea-hypopnea index, per hour">
                                        AHI
                                    </th>
                                    <th className="num" title="Oxygen desaturation index, per hour">
                                        ODI 3%
                                    </th>
                                    <th>Research consent</th>
                                    <th>De-identified</th>
                                </tr>
                            </thead>
                            <tbody>
                                {shown.map((s) => (
                                    <tr key={s.id}>
                                        <td>
                                            <Link href={`/studies/${s.id}`} className="link font-mono">
                                                {s.subject_code}
                                            </Link>
                                        </td>
                                        {identified && <td>{s.patient_name || '—'}</td>}
                                        <td>{STUDY_TYPES[s.study_type] ?? s.study_type}</td>
                                        <td>
                                            <AnalysisBadge status={s.analysis_status} />
                                        </td>
                                        <td className="num">{hours(s.duration_seconds)}</td>
                                        <td className="num">{minutes(s.summary?.tst)}</td>
                                        <td className="num">{s.summary?.se != null ? `${s.summary.se}%` : '—'}</td>
                                        <td className="num font-medium">{s.summary?.ahi ?? '—'}</td>
                                        <td className="num">{s.summary?.odi3 ?? '—'}</td>
                                        <td>
                                            <YesNo value={s.research_consent} />
                                        </td>
                                        <td>
                                            <YesNo value={s.deidentified_at != null} />
                                        </td>
                                    </tr>
                                ))}
                                {shown.length === 0 && (
                                    <tr>
                                        <td colSpan={11} className="text-slate-600">
                                            No study matches.{' '}
                                            <button
                                                type="button"
                                                onClick={() => setFilter({ search: '', type: '', status: '' })}
                                                className="link"
                                            >
                                                Clear the filters
                                            </button>
                                        </td>
                                    </tr>
                                )}
                            </tbody>
                        </table>
                    </div>
                </section>
            )}
        </AppLayout>
    );
}

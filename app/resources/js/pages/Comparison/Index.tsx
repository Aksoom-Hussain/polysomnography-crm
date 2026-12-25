import { Link, router } from '@inertiajs/react';
import { Fragment, useState } from 'react';

import GroupPlot, { type ComparedPatient, type Group, type Stats } from '../../components/GroupPlot';
import AppLayout from '../../layouts/AppLayout';
import { figure, metricsByCategory, metricTitle, type Metric } from '../../types';

type Props = {
    groupBy: string;
    groupings: { key: string; label: string }[];
    metrics: Metric[];
    comparison: {
        groups: Group[];
        stats: Record<string, Stats[]>;
        patients: ComparedPatient[];
        left_out: { patient_id: number; code: string; reason: string }[];
    };
};

export default function Index({ groupBy, groupings, metrics, comparison }: Props) {
    const { groups, stats, patients, left_out: leftOut } = comparison;
    const categories = metricsByCategory(metrics);
    const [selected, setSelected] = useState('ahi');
    const metric = metrics.find((m) => m.name === selected) ?? metrics[0];
    const category = categories.find((c) => c.category === metric.category) ?? categories[0];
    const labelOf = new Map(groups.map((g) => [g.key, g.label]));

    return (
        <AppLayout title="Compare patients">
            <div className="mb-4 flex flex-wrap items-center gap-4">
                <h1 className="text-xl font-semibold">Compare patients</h1>
                <a
                    href="/exports/thesis"
                    title="One row per consented, analysed overnight study, with no patient identity"
                    className="ml-auto rounded border border-slate-300 bg-white px-3 py-1.5 text-sm"
                >
                    Export all nights (CSV)
                </a>
            </div>

            <div className="mb-4 flex flex-wrap items-end gap-4 text-sm">
                <label>
                    <span className="mb-1 block text-slate-600">Group patients by</span>
                    <select
                        value={groupBy}
                        onChange={(e) =>
                            router.get(
                                '/comparison',
                                { group_by: e.target.value },
                                { preserveState: true, preserveScroll: true, replace: true },
                            )
                        }
                        className="rounded border border-slate-300 bg-white px-2 py-1.5"
                    >
                        {groupings.map((g) => (
                            <option key={g.key} value={g.key}>
                                {g.label}
                            </option>
                        ))}
                    </select>
                </label>
                <label>
                    <span className="mb-1 block text-slate-600">Measure</span>
                    <select
                        value={metric.name}
                        onChange={(e) => setSelected(e.target.value)}
                        className="rounded border border-slate-300 bg-white px-2 py-1.5"
                    >
                        {categories.map((c) => (
                            <optgroup key={c.category} label={c.category}>
                                {c.metrics.map((m) => (
                                    <option key={m.name} value={m.name}>
                                        {metricTitle(m)}
                                    </option>
                                ))}
                            </optgroup>
                        ))}
                    </select>
                </label>
            </div>

            <p className="mb-4 text-sm text-slate-600">
                {patients.length} {patients.length === 1 ? 'patient' : 'patients'}, each counted once by their first
                diagnostic night. Only analysed studies with research consent are used.
            </p>

            {leftOut.length > 0 && (
                <details
                    open={patients.length === 0}
                    className="mb-6 rounded-lg border border-slate-200 bg-white px-4 py-2 text-sm"
                >
                    <summary className="cursor-pointer">
                        {leftOut.length} {leftOut.length === 1 ? 'patient is' : 'patients are'} left out
                    </summary>
                    <p className="mt-2 text-slate-500">
                        To include a patient, open their overnight study, record research consent and run the analysis.
                    </p>
                    <ul className="mt-2 space-y-1">
                        {leftOut.map((p) => (
                            <li key={p.patient_id}>
                                <Link
                                    href={`/patients/${p.patient_id}`}
                                    className="font-mono text-blue-700 hover:underline"
                                >
                                    {p.code}
                                </Link>{' '}
                                {p.reason}
                            </li>
                        ))}
                    </ul>
                </details>
            )}

            {patients.length > 0 && (
                <>
                    <section className="mb-8 rounded-lg border border-slate-200 bg-white p-4">
                        <h2 className="mb-3 font-semibold">{metricTitle(metric)}</h2>
                        <GroupPlot metric={metric} groups={groups} stats={stats[metric.name]} patients={patients} />
                    </section>

                    <h2 className="mb-1 font-semibold">All measures by group</h2>
                    <p className="mb-2 text-sm text-slate-500">
                        Mean ± SD, then median (Q1 to Q3). Select a measure to plot it.
                    </p>
                    <div className="mb-8 max-h-[36rem] overflow-auto rounded-lg border border-slate-200 bg-white">
                        <table className="w-full text-sm">
                            <thead className="sticky top-0 bg-slate-100 text-slate-600">
                                <tr>
                                    <th className="px-4 py-2 text-left">Measure</th>
                                    {groups.map((g) => (
                                        <th key={g.key} className="px-4 py-2 text-right">
                                            {g.label}
                                            <span className="block text-xs font-normal">
                                                {g.n} {g.n === 1 ? 'patient' : 'patients'}
                                            </span>
                                        </th>
                                    ))}
                                </tr>
                            </thead>
                            <tbody>
                                {categories.map((c) => (
                                    <Fragment key={c.category}>
                                        <tr className="border-t border-slate-200 bg-slate-50">
                                            <th
                                                colSpan={groups.length + 1}
                                                className="px-4 py-1.5 text-left font-semibold"
                                            >
                                                {c.category}
                                            </th>
                                        </tr>
                                        {c.metrics.map((m) => (
                                            <tr
                                                key={m.name}
                                                className={`border-t border-slate-100 ${m.name === metric.name ? 'bg-blue-50' : ''}`}
                                            >
                                                <td className="px-4 py-1.5">
                                                    <button
                                                        type="button"
                                                        onClick={() => setSelected(m.name)}
                                                        className="text-left text-blue-700 hover:underline"
                                                    >
                                                        {metricTitle(m)}
                                                    </button>
                                                </td>
                                                {stats[m.name].map((s, i) => (
                                                    <td
                                                        key={groups[i].key}
                                                        className="px-4 py-1.5 text-right whitespace-nowrap tabular-nums"
                                                    >
                                                        <StatsCell stats={s} of={groups[i].n} />
                                                    </td>
                                                ))}
                                            </tr>
                                        ))}
                                    </Fragment>
                                ))}
                            </tbody>
                        </table>
                    </div>

                    <h2 className="mb-1 font-semibold">Patients side by side: {category.category.toLowerCase()}</h2>
                    <p className="mb-2 text-sm text-slate-500">Follows the measure selected above.</p>
                    <div className="overflow-x-auto rounded-lg border border-slate-200 bg-white">
                        <table className="w-full text-sm">
                            <thead className="bg-slate-100 text-slate-600">
                                <tr>
                                    <th className="px-4 py-2 text-left">Patient</th>
                                    <th className="px-4 py-2 text-left">Group</th>
                                    {category.metrics.map((m) => (
                                        <th key={m.name} className="px-3 py-2 text-right">
                                            {metricTitle(m)}
                                        </th>
                                    ))}
                                </tr>
                            </thead>
                            <tbody>
                                {patients.map((p) => (
                                    <tr key={p.patient_id} className="border-t border-slate-100">
                                        <td className="px-4 py-1.5 font-mono whitespace-nowrap">
                                            <Link
                                                href={`/patients/${p.patient_id}`}
                                                className="text-blue-700 hover:underline"
                                            >
                                                {p.code}
                                            </Link>
                                        </td>
                                        <td className="px-4 py-1.5 whitespace-nowrap">{labelOf.get(p.group)}</td>
                                        {category.metrics.map((m) => (
                                            <td key={m.name} className="px-3 py-1.5 text-right tabular-nums">
                                                {figure(p.values[m.name])}
                                            </td>
                                        ))}
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                </>
            )}
        </AppLayout>
    );
}

function StatsCell({ stats, of }: { stats: Stats; of: number }) {
    if (stats.n === 0) return <span className="text-slate-400">—</span>;
    return (
        <>
            {figure(stats.mean)}
            {stats.sd != null && ` ± ${figure(stats.sd, stats.mean ?? undefined)}`}
            <span className="block text-xs text-slate-500">
                {stats.n > 1 && `${figure(stats.median)} (${figure(stats.q1)} to ${figure(stats.q3)})`}
                {stats.n < of && ` n = ${stats.n}`}
            </span>
        </>
    );
}

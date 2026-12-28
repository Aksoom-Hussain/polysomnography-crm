import { Deferred, Link, router } from '@inertiajs/react';
import { Fragment, useState } from 'react';

import GroupPlot, { type ComparedPatient, type Group, type Stats } from '../../components/GroupPlot';
import { Correlations, pValue, TestSentence, type Tests } from '../../components/GroupTests';
import Icon from '../../components/Icon';
import SummaryPanel from '../../components/SummaryPanel';
import { PageHeader } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import { figure, metricsByCategory, metricTitle, type AISummary, type Metric } from '../../types';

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
    summary: AISummary | null;
    canSummarize: boolean;
    /** Loaded after the page. */
    tests?: Tests;
};

export default function Index({ groupBy, groupings, metrics, comparison, summary, canSummarize, tests }: Props) {
    const { groups, stats, patients, left_out: leftOut } = comparison;
    const categories = metricsByCategory(metrics);
    const [selected, setSelected] = useState('ahi');
    const metric = metrics.find((m) => m.name === selected) ?? metrics[0];
    const category = categories.find((c) => c.category === metric.category) ?? categories[0];
    const labelOf = new Map(groups.map((g) => [g.key, g.label]));

    return (
        <AppLayout title="Compare patients">
            <PageHeader
                title="Compare patients"
                description={`${patients.length} ${patients.length === 1 ? 'patient' : 'patients'}, each counted once by their first diagnostic night. Only analysed studies with research consent are used.`}
                actions={
                    <a
                        href="/exports/thesis"
                        title="One row per consented, analysed overnight study, with no patient identity"
                        className="btn"
                    >
                        <Icon name="download" className="size-4" />
                        Export all nights (CSV)
                    </a>
                }
            />

            <div className="card mb-6 flex flex-wrap items-end gap-4 p-4 text-sm">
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
                        className="input"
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
                    <select value={metric.name} onChange={(e) => setSelected(e.target.value)} className="input">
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

            {leftOut.length > 0 && (
                <details open={patients.length === 0} className="card mb-6 px-4 py-3 text-sm">
                    <summary className="cursor-pointer">
                        {leftOut.length} {leftOut.length === 1 ? 'patient is' : 'patients are'} left out
                    </summary>
                    <p className="mt-2 text-slate-500">
                        To include a patient, open their overnight study, record research consent and run the analysis.
                    </p>
                    <ul className="mt-2 space-y-1">
                        {leftOut.map((p) => (
                            <li key={p.patient_id}>
                                <Link href={`/patients/${p.patient_id}`} className="font-mono link">
                                    {p.code}
                                </Link>{' '}
                                {p.reason}
                            </li>
                        ))}
                    </ul>
                </details>
            )}

            <SummaryPanel
                key={groupBy}
                summary={summary}
                canSummarize={canSummarize}
                needs="This needs at least two groups with two patients each."
                action="/comparison/summary"
                data={{ group_by: groupBy }}
            />

            {patients.length > 0 && (
                <>
                    <section className="card mb-8 p-4">
                        <h2 className="mb-3 text-lg font-semibold">{metricTitle(metric)}</h2>
                        <GroupPlot metric={metric} groups={groups} stats={stats[metric.name]} patients={patients} />
                        <Deferred
                            data="tests"
                            fallback={<p className="mt-3 text-sm text-slate-600">Running the statistical tests…</p>}
                        >
                            {tests && <TestSentence test={tests.measures[metric.name]} tests={tests} groups={groups} />}
                        </Deferred>
                    </section>

                    <h2 className="mb-1 text-lg font-semibold">All measures by group</h2>
                    <p className="mb-2 text-sm text-slate-500">
                        Mean ± SD, then median (Q1 to Q3). Select a measure to plot it. p compares the groups of at
                        least 3 patients, leaving out Not recorded: a t-test or ANOVA when all are normally distributed,
                        else a rank test. The adjusted p allows for testing many measures at once (Benjamini-Hochberg).
                        Treat measures the protocol did not name as exploratory.
                    </p>
                    <div className="card mb-8 max-h-[36rem] overflow-auto">
                        <table className="data-table">
                            <thead className="sticky top-0 z-10">
                                <tr>
                                    <th>Measure</th>
                                    {groups.map((g) => (
                                        <th key={g.key} className="num">
                                            {g.label}
                                            <span className="block text-xs font-normal">
                                                {g.n} {g.n === 1 ? 'patient' : 'patients'}
                                            </span>
                                        </th>
                                    ))}
                                    <th className="num">
                                        p<span className="block text-xs font-normal">adjusted p</span>
                                    </th>
                                </tr>
                            </thead>
                            <tbody>
                                {categories.map((c) => (
                                    <Fragment key={c.category}>
                                        <tr className="border-t border-slate-200 bg-slate-50">
                                            <th
                                                colSpan={groups.length + 2}
                                                className="px-4 py-1.5 text-left font-semibold"
                                            >
                                                {c.category}
                                            </th>
                                        </tr>
                                        {c.metrics.map((m) => (
                                            <tr
                                                key={m.name}
                                                className={`border-t border-slate-100 ${m.name === metric.name ? 'bg-brand-50' : ''}`}
                                            >
                                                <td className="px-4 py-1.5">
                                                    <button
                                                        type="button"
                                                        onClick={() => setSelected(m.name)}
                                                        className="text-left link"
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
                                                <td className="px-4 py-1.5 text-right whitespace-nowrap tabular-nums">
                                                    <PCell test={tests?.measures[m.name]} />
                                                </td>
                                            </tr>
                                        ))}
                                    </Fragment>
                                ))}
                            </tbody>
                        </table>
                    </div>

                    {tests && <Correlations tests={tests} metrics={metrics} />}

                    <h2 className="mb-1 text-lg font-semibold">
                        Patients side by side: {category.category.toLowerCase()}
                    </h2>
                    <p className="mb-2 text-sm text-slate-500">Follows the measure selected above.</p>
                    <div className="card overflow-x-auto">
                        <table className="data-table">
                            <thead>
                                <tr>
                                    <th>Patient</th>
                                    <th>Group</th>
                                    {category.metrics.map((m) => (
                                        <th key={m.name} className="num">
                                            {metricTitle(m)}
                                        </th>
                                    ))}
                                </tr>
                            </thead>
                            <tbody>
                                {patients.map((p) => (
                                    <tr key={p.patient_id} className="border-t border-slate-100">
                                        <td className="px-4 py-1.5 font-mono whitespace-nowrap">
                                            <Link href={`/patients/${p.patient_id}`} className="link">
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

function PCell({ test }: { test?: { p: number; p_adjusted: number } }) {
    if (!test) return <span className="text-slate-500">—</span>;
    return (
        <>
            {pValue(test.p)}
            <span className="block text-xs text-slate-600">{pValue(test.p_adjusted)}</span>
        </>
    );
}

function StatsCell({ stats, of }: { stats: Stats; of: number }) {
    if (stats.n === 0) return <span className="text-slate-500">—</span>;
    return (
        <>
            {figure(stats.mean)}
            {stats.sd != null && ` ± ${figure(stats.sd, stats.mean ?? undefined)}`}
            <span className="block text-xs text-slate-600">
                {stats.n > 1 && `${figure(stats.median)} (${figure(stats.q1)} to ${figure(stats.q3)})`}
                {stats.n < of && ` n = ${stats.n}`}
            </span>
        </>
    );
}

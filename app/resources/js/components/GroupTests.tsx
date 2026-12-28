import { Fragment } from 'react';

import type { Group } from './GroupPlot';
import { figure, metricsByCategory, metricTitle, type Metric } from '../types';

type Tested = { test: string; p: number; p_adjusted: number };

export type GroupTest = Tested & {
    /** Positions in `Tests.groups` of the groups that were large enough. */
    groups: number[];
    normal: boolean;
    effect?: number | null;
    effect_name?: string;
    difference?: number | null;
    low?: number | null;
    high?: number | null;
};

type Correlation = Tested & { n: number; r: number };

export type Tests = {
    measures: Record<string, GroupTest>;
    correlations: Record<string, Record<string, Correlation>>;
    groups: string[];
    failed: boolean;
};

export function pValue(p: number) {
    return p < 0.001 ? '<0.001' : p.toFixed(3);
}

/** One measure's test in words, under its plot. */
export function TestSentence({ test, tests, groups }: { test?: GroupTest; tests: Tests; groups: Group[] }) {
    if (tests.failed) {
        return (
            <p role="alert" className="mt-3 text-sm text-red-700">
                The statistical tests could not be run. The figures on this page are not affected.
            </p>
        );
    }
    if (!test) {
        return (
            <p className="mt-3 text-sm text-slate-600">
                Not tested. A test needs at least 3 patients with a value in two groups, and a measure that does not
                itself define the groups.
            </p>
        );
    }
    const names = test.groups.map((i) => groups.find((g) => g.key === tests.groups[i])?.label ?? tests.groups[i]);
    return (
        <p className="mt-3 text-sm">
            <strong>
                {test.test}: p {test.p < 0.001 ? '< 0.001' : `= ${pValue(test.p)}`}
            </strong>{' '}
            (adjusted for testing many measures: {pValue(test.p_adjusted)}), {names.join(' vs ')}.
            {test.difference != null &&
                ` Difference in means ${figure(test.difference)} (95% CI ${figure(test.low)} to ${figure(test.high)}).`}
            {test.effect != null && ` ${test.effect_name} ${figure(test.effect)}.`}{' '}
            <span className="text-slate-600">
                {test.normal
                    ? 'Every group passed the Shapiro-Wilk test for a normal distribution.'
                    : 'At least one group is not normally distributed (Shapiro-Wilk), so ranks are compared.'}
            </span>
        </p>
    );
}

export function Correlations({ tests, metrics }: { tests: Tests; metrics: Metric[] }) {
    const scales = metrics.filter((m) => Object.keys(tests.correlations[m.name] ?? {}).length > 0);
    if (scales.length === 0) return null;
    const rows = metrics.filter((m) => scales.some((s) => tests.correlations[s.name][m.name]));

    return (
        <>
            <h2 className="mb-1 text-lg font-semibold">Relation to sleepiness</h2>
            <p className="mb-2 text-sm text-slate-600">
                Over all patients with both values, whatever their group: Pearson r when both are normally distributed,
                else Spearman ρ. Needs at least 5 patients.
            </p>
            <div className="card mb-8 max-h-[36rem] overflow-auto">
                <table className="data-table">
                    <thead className="sticky top-0 z-10">
                        <tr>
                            <th>Measure</th>
                            {scales.map((s) => (
                                <th key={s.name} className="num">
                                    {metricTitle(s)}
                                    <span className="block text-xs font-normal">coefficient, p (adjusted p)</span>
                                </th>
                            ))}
                        </tr>
                    </thead>
                    <tbody>
                        {metricsByCategory(rows).map((c) => (
                            <Fragment key={c.category}>
                                <tr className="border-t border-slate-200 bg-slate-50">
                                    <th colSpan={scales.length + 1} className="px-4 py-1.5 text-left font-semibold">
                                        {c.category}
                                    </th>
                                </tr>
                                {c.metrics.map((m) => (
                                    <tr key={m.name} className="border-t border-slate-100">
                                        <td className="px-4 py-1.5">{metricTitle(m)}</td>
                                        {scales.map((s) => {
                                            const r = tests.correlations[s.name][m.name];
                                            return (
                                                <td
                                                    key={s.name}
                                                    className="px-4 py-1.5 text-right whitespace-nowrap tabular-nums"
                                                >
                                                    {r ? (
                                                        <>
                                                            {r.test} = {r.r.toFixed(2).replace('-0.00', '0.00')}
                                                            <span className="block text-xs text-slate-600">
                                                                p {pValue(r.p)} ({pValue(r.p_adjusted)}), n = {r.n}
                                                            </span>
                                                        </>
                                                    ) : (
                                                        <span className="text-slate-500">—</span>
                                                    )}
                                                </td>
                                            );
                                        })}
                                    </tr>
                                ))}
                            </Fragment>
                        ))}
                    </tbody>
                </table>
            </div>
        </>
    );
}

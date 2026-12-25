import { router } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import { Badge } from './ui';
import type { AISummary } from '../types';

/** A draft by the local model. Its sentences were checked on the server; every value here comes from the facts. */
export default function SummaryPanel({
    summary,
    canSummarize,
    needs,
    action,
    data = {},
}: {
    summary: AISummary | null;
    canSummarize: boolean;
    /** Said instead of the button while there is too little data. */
    needs: string;
    action: string;
    data?: Record<string, string>;
}) {
    const [sending, setSending] = useState(false);
    const writing = summary?.status === 'queued' || summary?.status === 'running';

    useEffect(() => {
        if (!writing) return;
        const timer = setInterval(() => router.reload({ only: ['summary'] }), 3000);
        return () => clearInterval(timer);
    }, [writing]);

    const write = () =>
        router.post(action, data, {
            preserveScroll: true,
            onStart: () => setSending(true),
            onFinish: () => setSending(false),
        });

    return (
        <section className="card mb-8 p-4 text-sm" aria-busy={writing}>
            <div className="flex flex-wrap items-center gap-3">
                <h2 className="text-lg font-semibold">AI summary</h2>
                {summary?.status === 'done' && <Badge>Draft, check before use</Badge>}
                {canSummarize && (
                    <button
                        type="button"
                        onClick={write}
                        disabled={writing || sending}
                        className={`btn ml-auto ${summary ? '' : 'btn-primary'}`}
                    >
                        {writing ? 'Writing…' : summary ? 'Write again' : 'Write summary'}
                    </button>
                )}
            </div>

            {!summary && (
                <p className="mt-1 text-slate-600">
                    {canSummarize
                        ? 'A language model on this computer describes these results. It gets no name, code or date, and nothing is sent to the internet.'
                        : needs}
                </p>
            )}
            {writing && (
                <p role="status" className="mt-2 text-slate-600">
                    The model is writing. This takes up to a minute, or longer while a sleep analysis is running.
                </p>
            )}
            {summary?.status === 'failed' && (
                <p role="alert" className="mt-2 text-red-700">
                    {summary.error}
                </p>
            )}
            {summary?.status === 'done' && <Written summary={summary} />}
        </section>
    );
}

function Written({ summary }: { summary: AISummary }) {
    const { facts, key_measures: keys } = summary;
    const measures = facts.measures.filter((m) => keys?.includes(m.label));
    const flagged = facts.columns.filter((c) => c.flags.length > 0);
    const isComparison = facts.measures.some((m) => m.medians.length > 0);

    return (
        <>
            {summary.outdated && (
                <p className="mt-2 rounded-md bg-amber-50 px-3 py-2 text-amber-900">
                    The data has changed since this was written. Write it again to update it.
                </p>
            )}
            <p className="mt-2 max-w-3xl text-base">{summary.overview}</p>

            {measures.length > 0 && (
                <div className="mt-4 overflow-x-auto rounded-lg border border-slate-200">
                    <table className="data-table">
                        <thead>
                            <tr>
                                <th>{isComparison ? 'Largest differences, median (Q1 to Q3)' : 'Look at first'}</th>
                                {facts.columns.map((c) => (
                                    <th key={c.label} className="num">
                                        {c.label}
                                        <span className="block font-normal">{c.detail}</span>
                                    </th>
                                ))}
                            </tr>
                        </thead>
                        <tbody>
                            {measures.map((m) => (
                                <tr key={m.label}>
                                    <td>
                                        {m.label}
                                        {m.unit && <span className="text-slate-600"> ({m.unit})</span>}
                                    </td>
                                    {m.values.map((v, i) => (
                                        <td key={i} className="num">
                                            {v}
                                        </td>
                                    ))}
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}

            {(flagged.length > 0 || facts.notes.length > 0) && (
                <div className="mt-4 grid gap-4 md:grid-cols-2">
                    {flagged.length > 0 && (
                        <div>
                            <h3 className="font-semibold">Flags from the data</h3>
                            {flagged.map((c) => (
                                <div key={c.label}>
                                    {facts.columns.length > 1 && <p className="mt-1 text-slate-600">{c.label}</p>}
                                    <ul className="list-disc space-y-0.5 pl-5">
                                        {c.flags.map((f) => (
                                            <li key={f.text}>{f.text}</li>
                                        ))}
                                    </ul>
                                </div>
                            ))}
                        </div>
                    )}
                    {facts.notes.length > 0 && (
                        <div>
                            <h3 className="font-semibold">Missing or left out</h3>
                            <ul className="list-disc space-y-0.5 pl-5">
                                {facts.notes.map((n) => (
                                    <li key={n}>{n}</li>
                                ))}
                            </ul>
                        </div>
                    )}
                </div>
            )}

            <p className="mt-4 text-xs text-slate-600">
                Text by {summary.model.replace(/:latest$/, '')} on this computer,{' '}
                {new Date(summary.updated_at).toLocaleString()}. All values, flags and notes come from the database.
                {isComparison && ' No statistical test was run.'}
                {summary.removed > 0 &&
                    ` ${summary.removed} ${summary.removed === 1 ? 'sentence was' : 'sentences were'} removed because the data did not support ${summary.removed === 1 ? 'it' : 'them'}.`}
            </p>
        </>
    );
}

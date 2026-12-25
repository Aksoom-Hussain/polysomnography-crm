import { useState } from 'react';

import { EDITABLE, clock, type PendingEdits } from './scoring';
import type { ScoredEvent, Stage } from '../types';

export type HistoryRow = {
    id: number;
    kind: 'epoch' | 'add' | 'delete' | 'reset';
    epoch: number | null;
    stage: Stage | null;
    event: { type: string; start: number; duration: number; drop?: number } | null;
    created_at: string;
    user_name: string;
};

export type ScoringSummary = { edits: number; editors: string[]; last_edit: string | null };

const WITH_DROP = new Set(['hypopnea', 'desaturation']);

export function NewEventForm({
    range,
    onAdd,
    onCancel,
}: {
    range: { start: number; end: number };
    onAdd: (e: ScoredEvent) => void;
    onCancel: () => void;
}) {
    const [type, setType] = useState<ScoredEvent['type']>('hypopnea');
    const [drop, setDrop] = useState('');
    const duration = Math.round((range.end - range.start) * 10) / 10;

    return (
        <form
            onSubmit={(e) => {
                e.preventDefault();
                onAdd({
                    type,
                    start: Math.round(range.start * 10) / 10,
                    duration,
                    drop: WITH_DROP.has(type) && drop !== '' ? Number(drop) : null,
                });
            }}
            className="flex flex-wrap items-end gap-3 rounded-lg border border-violet-300 bg-violet-50 px-4 py-2 text-sm"
        >
            <p className="w-full text-xs text-violet-900">
                New event at {clock(range.start)}, {duration} s
            </p>
            <label className="flex flex-col gap-1">
                <span className="text-xs text-slate-600">Type</span>
                <select
                    autoFocus
                    value={type}
                    onChange={(e) => setType(e.target.value as ScoredEvent['type'])}
                    className="rounded border border-slate-300 bg-white px-2 py-1"
                >
                    {EDITABLE.map((t) => (
                        <option key={t} value={t}>
                            {t.replace('_', ' ')}
                        </option>
                    ))}
                </select>
            </label>
            {WITH_DROP.has(type) && (
                <label className="flex flex-col gap-1">
                    <span className="text-xs text-slate-600">SpO₂ drop % (≥4 also counts for the 4% rule)</span>
                    <input
                        type="number"
                        min={0}
                        max={50}
                        step={0.5}
                        value={drop}
                        onChange={(e) => setDrop(e.target.value)}
                        className="w-28 rounded border border-slate-300 bg-white px-2 py-1"
                    />
                </label>
            )}
            {type === 'hypopnea' && (
                <p className="max-w-xs text-xs text-slate-500">
                    A scored hypopnea counts as meeting rule 1A (≥3% desaturation or an arousal, VIII.1.D.1A).
                </p>
            )}
            <button type="submit" className="rounded bg-violet-700 px-3 py-1.5 text-white">
                Add event
            </button>
            <button type="button" onClick={onCancel} className="rounded border border-slate-300 px-3 py-1.5">
                Cancel
            </button>
        </form>
    );
}

export function PendingChanges({ edits, recalculating }: { edits: PendingEdits; recalculating: boolean }) {
    if (edits.awaiting || (recalculating && edits.count > 0)) {
        return (
            <p className="rounded-lg border border-violet-200 bg-violet-50 px-4 py-2 text-sm text-violet-900">
                Recalculating the indices with your changes. The page updates when it finishes (about a minute).
            </p>
        );
    }
    if (edits.count === 0) return null;

    const epochs = Object.entries(edits.epochs).map(([e, s]) => [Number(e), s] as const);

    return (
        <div className="rounded-lg border border-violet-300 bg-white px-4 py-3 text-sm">
            <div className="mb-2 flex items-center gap-2">
                <p className="font-semibold">
                    {edits.count} unsaved scoring change{edits.count === 1 ? '' : 's'}
                </p>
                <button
                    onClick={() => edits.save()}
                    disabled={edits.saving}
                    className="ml-auto rounded bg-violet-700 px-3 py-1.5 text-white disabled:opacity-50"
                >
                    Save and recalculate
                </button>
                <button onClick={edits.discard} className="rounded border border-slate-300 px-3 py-1.5">
                    Discard
                </button>
            </div>
            <ul className="max-h-40 space-y-0.5 overflow-y-auto text-xs">
                {epochs.map(([epoch, stage]) => (
                    <Change key={`e${epoch}`} onUndo={() => edits.undoEpoch(epoch)}>
                        Epoch {epoch + 1} ({clock(epoch * 30)}) → {stage}
                    </Change>
                ))}
                {edits.added.map((e) => (
                    <Change key={`a${e.type}${e.start}`} onUndo={() => edits.undoAdd(e)}>
                        Add {e.type.replace('_', ' ')} at {clock(e.start)} ({e.duration} s)
                        {e.drop != null ? `, drop ${e.drop}%` : ''}
                    </Change>
                ))}
                {edits.deleted.map((e) => (
                    <Change key={`d${e.type}${e.start}`} onUndo={() => edits.undoDelete(e)}>
                        Delete {e.type.replace('_', ' ')} at {clock(e.start)} ({e.duration} s)
                    </Change>
                ))}
            </ul>
        </div>
    );
}

function Change({ children, onUndo }: { children: React.ReactNode; onUndo: () => void }) {
    return (
        <li className="flex items-center gap-2">
            <span>{children}</span>
            <button onClick={onUndo} className="text-violet-700 hover:underline">
                undo
            </button>
        </li>
    );
}

export function ScoringHistory({
    history,
    summary,
    edits,
    canEdit,
}: {
    history: HistoryRow[];
    summary: ScoringSummary;
    edits: PendingEdits;
    canEdit: boolean;
}) {
    return (
        <details className="rounded-lg border border-slate-200 bg-white px-4 py-2 text-sm">
            <summary className="cursor-pointer text-slate-600">
                Scoring history:{' '}
                {summary.edits === 0
                    ? 'automatic score, not edited'
                    : `${summary.edits} manual edit${summary.edits === 1 ? '' : 's'} by ${summary.editors.join(', ')}`}
            </summary>
            {history.length > 0 && (
                <table className="mt-2 w-full text-xs">
                    <thead className="text-left text-slate-500">
                        <tr>
                            <th className="py-1 font-medium">When</th>
                            <th className="py-1 font-medium">Scorer</th>
                            <th className="py-1 font-medium">Change</th>
                        </tr>
                    </thead>
                    <tbody>
                        {history.map((h) => (
                            <tr key={h.id} className="border-t border-slate-100">
                                <td className="py-1 pr-3 whitespace-nowrap">
                                    {new Date(h.created_at).toLocaleString()}
                                </td>
                                <td className="py-1 pr-3">{h.user_name}</td>
                                <td className="py-1">{describe(h)}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            )}
            {canEdit && summary.edits > 0 && (
                <button
                    onClick={() => {
                        if (
                            confirm(
                                'Discard every manual edit and go back to the automatic score? The history is kept.',
                            )
                        )
                            edits.save(true);
                    }}
                    className="mt-2 rounded border border-red-300 px-3 py-1 text-xs text-red-700"
                >
                    Reset to automatic score
                </button>
            )}
        </details>
    );
}

function describe(h: HistoryRow) {
    if (h.kind === 'reset') return 'Reset to the automatic score';
    if (h.kind === 'epoch') return `Epoch ${(h.epoch ?? 0) + 1} (${clock((h.epoch ?? 0) * 30)}) → ${h.stage}`;
    const e = h.event!;
    const what = `${e.type.replace('_', ' ')} at ${clock(e.start)} (${e.duration} s)`;
    return h.kind === 'add' ? `Added ${what}${e.drop != null ? `, drop ${e.drop}%` : ''}` : `Deleted ${what}`;
}

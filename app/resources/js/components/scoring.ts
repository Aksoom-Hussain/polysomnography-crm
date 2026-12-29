import { router } from '@inertiajs/react';
import { useEffect, useMemo, useState } from 'react';

import type { Analysis, ScoredEvent, Stage } from '../types';

export const EDITABLE: ScoredEvent['type'][] = [
    'obstructive_apnea',
    'central_apnea',
    'mixed_apnea',
    'hypopnea',
    'arousal',
    'desaturation',
    'plm',
];

/** Every scored event a scorer may delete; heart-rate episodes and pauses are derived, not scored. */
export const deletable = (e: ScoredEvent) => !['tachycardia', 'bradycardia', 'asystole'].includes(e.type);

export const EVENT_COLORS: Record<string, string> = {
    obstructive_apnea: 'var(--event-red)',
    central_apnea: 'var(--event-blue)',
    mixed_apnea: 'var(--event-purple)',
    apnea: 'var(--event-red)',
    hypopnea: 'var(--event-orange)',
    desaturation: 'var(--event-violet)',
    arousal: 'var(--event-cyan)',
    plm: 'var(--event-green)',
    tachycardia: 'var(--event-pink)',
    bradycardia: 'var(--event-pink)',
    asystole: 'var(--event-red)',
};

export function eventLabel(e: ScoredEvent) {
    const parts = [`${e.type.replace('_', ' ')} at ${clock(e.start)} (${e.duration}s)`];
    if (e.source === 'manual') parts.push('added by scorer');
    if (e.source === 'imported') parts.push('imported');
    if (e.pending) parts.push('unsaved');
    if (e.cause) parts.push(e.cause);
    if (e.nadir != null) parts.push(`nadir ${e.nadir}%`);
    if (e.drop != null) parts.push(`drop ${e.drop}%`);
    if (e.desat != null) parts.push(`desat ${e.desat}%`);
    if (e.arousal) parts.push('with arousal');
    if (e.rules) parts.push(`rule ${e.rules.join('+')}`);
    return parts.join(', ');
}

export function clock(seconds: number) {
    return [seconds / 3600, (seconds % 3600) / 60, seconds % 60]
        .map((n) => String(Math.floor(n)).padStart(2, '0'))
        .join(':');
}

const same = (a: ScoredEvent, b: ScoredEvent) => a.type === b.type && a.start === b.start && a.duration === b.duration;

export type PendingEdits = ReturnType<typeof useScoringEdits>;

/** Unsaved scoring changes, shown on top of the last analysis until the re-score that includes them lands. */
export function useScoringEdits(studyId: number, analysis: Analysis | null, recalculating: boolean) {
    const [epochs, setEpochs] = useState<Record<number, Stage>>({});
    const [added, setAdded] = useState<ScoredEvent[]>([]);
    const [deleted, setDeleted] = useState<ScoredEvent[]>([]);
    const [saving, setSaving] = useState(false);
    const [awaiting, setAwaiting] = useState(false);

    const discard = () => {
        setEpochs({});
        setAdded([]);
        setDeleted([]);
    };

    useEffect(() => {
        if (awaiting && !recalculating) {
            discard();
            setAwaiting(false);
        }
    }, [awaiting, recalculating]);

    const view = useMemo(() => {
        if (!analysis) return null;
        const hypnogram = analysis.hypnogram.map((s, i) => epochs[i] ?? s);
        const events = [
            ...analysis.events.filter((e) => !deleted.some((d) => same(d, e))),
            ...added.map((e) => ({ ...e, pending: true })),
        ].sort((a, b) => a.start - b.start);
        return { ...analysis, hypnogram, events };
    }, [analysis, epochs, added, deleted]);

    const editedEpochs = useMemo(() => {
        const saved = new Set(analysis?.scoring?.edited_epochs ?? []);
        Object.keys(epochs).forEach((k) => saved.add(Number(k)));
        return saved;
    }, [analysis, epochs]);

    const count = Object.keys(epochs).length + added.length + deleted.length;

    const save = (reset = false) => {
        setSaving(true);
        router.post(
            `/studies/${studyId}/scoring-edits`,
            {
                reset,
                epochs: Object.entries(epochs).map(([epoch, stage]) => ({ epoch: Number(epoch), stage })),
                add: added.map(({ type, start, duration, drop }) => ({ type, start, duration, drop: drop ?? null })),
                delete: deleted.map(({ type, start, duration }) => ({ type, start, duration })),
            },
            {
                preserveScroll: true,
                onSuccess: () => (reset ? discard() : setAwaiting(true)),
                onFinish: () => setSaving(false),
            },
        );
    };

    return {
        view,
        epochs,
        added,
        deleted,
        count,
        saving,
        awaiting,
        editedEpochs,
        setStage: (epoch: number, stage: Stage) =>
            setEpochs((cur) => {
                const next = { ...cur };
                if (analysis?.hypnogram[epoch] === stage) delete next[epoch];
                else next[epoch] = stage;
                return next;
            }),
        add: (e: ScoredEvent) => setAdded((cur) => [...cur, e]),
        remove: (e: ScoredEvent) => {
            if (e.pending) setAdded((cur) => cur.filter((a) => !same(a, e)));
            else setDeleted((cur) => [...cur, e]);
        },
        undoEpoch: (epoch: number) =>
            setEpochs((cur) => {
                const next = { ...cur };
                delete next[epoch];
                return next;
            }),
        undoAdd: (e: ScoredEvent) => setAdded((cur) => cur.filter((a) => !same(a, e))),
        undoDelete: (e: ScoredEvent) => setDeleted((cur) => cur.filter((d) => !same(d, e))),
        discard,
        save,
    };
}

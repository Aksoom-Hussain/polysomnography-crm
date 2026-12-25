import { Link, router } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import { AnalysisSummary, Hypnogram, Warnings } from '../../components/AnalysisPanel';
import { deletable, useScoringEdits } from '../../components/scoring';
import {
    NewEventForm,
    PendingChanges,
    ScoringHistory,
    type HistoryRow,
    type ScoringSummary,
} from '../../components/ScoringPanel';
import SignalViewer from '../../components/SignalViewer';
import { StudyLinkPanel } from '../../components/StudyRecords';
import StudySettings, { type Settings } from '../../components/StudySettings';
import AppLayout from '../../layouts/AppLayout';
import { hours, type Analysis, type Study, type StudyLinks } from '../../types';

type Identity = {
    name: string;
    patient_code: string;
    birthdate: string;
    sex: string;
    recorded_on: string;
    original_filename: string;
};

type Props = StudyLinks & {
    study: Study;
    identity?: Identity;
    deidentified: boolean;
    canDeidentify: boolean;
    canConsent: boolean;
    viewingSource: boolean;
    canAnalyze: boolean;
    analysis: Analysis | null;
    settings?: Settings;
    studyTypes: string[];
    scoringHistory: HistoryRow[];
    scoring: ScoringSummary;
    canEditScoring: boolean;
};

export default function Show({
    study,
    identity,
    deidentified,
    canDeidentify,
    canConsent,
    viewingSource,
    canAnalyze,
    analysis,
    settings,
    studyTypes,
    scoringHistory,
    scoring,
    canEditScoring,
    ...links
}: Props) {
    const [jump, setJump] = useState<{ at: number }>();
    const [range, setRange] = useState<{ start: number; end: number } | null>(null);
    const pending = study.analysis_status === 'queued' || study.analysis_status === 'running';
    const edits = useScoringEdits(study.id, analysis, pending);
    const view = edits.view;
    const editable = canEditScoring && !pending && !edits.awaiting;

    useEffect(() => {
        if (!pending) return;
        const timer = setInterval(
            () => router.reload({ only: ['study', 'analysis', 'scoringHistory', 'scoring'] }),
            5000,
        );
        return () => clearInterval(timer);
    }, [pending]);

    return (
        <AppLayout title={study.subject_code}>
            <div className="mb-4 flex flex-wrap items-start gap-6">
                <div>
                    <h1 className="font-mono text-xl font-semibold">{study.subject_code}</h1>
                    <p className="text-sm text-slate-500">
                        {hours(study.duration_seconds)} · {study.signals.length} signals ·{' '}
                        {viewingSource ? 'viewing identified source recording' : 'viewing de-identified copy'}
                    </p>
                    {study.patient_id && (
                        <Link href={`/patients/${study.patient_id}`} className="text-sm text-blue-700 hover:underline">
                            Patient profile
                        </Link>
                    )}
                </div>

                {identity && (
                    <dl className="grid grid-cols-[auto_1fr] gap-x-3 rounded-lg border border-amber-200 bg-amber-50 px-4 py-2 text-xs">
                        <dt className="font-semibold text-amber-900">Patient</dt>
                        <dd>{identity.name || '—'}</dd>
                        <dt className="font-semibold text-amber-900">ID</dt>
                        <dd>{identity.patient_code || '—'}</dd>
                        <dt className="font-semibold text-amber-900">Born / sex</dt>
                        <dd>
                            {identity.birthdate || '—'} / {identity.sex || '—'}
                        </dd>
                        <dt className="font-semibold text-amber-900">Recorded</dt>
                        <dd>{identity.recorded_on}</dd>
                    </dl>
                )}

                <div className="ml-auto flex flex-wrap items-center gap-2 text-sm">
                    {canAnalyze && (
                        <Link
                            href={`/studies/${study.id}/analysis`}
                            method="post"
                            as="button"
                            disabled={pending}
                            className="rounded bg-blue-700 px-3 py-1.5 text-white disabled:opacity-50"
                        >
                            {pending ? 'Analyzing…' : analysis ? 'Re-run analysis' : 'Run sleep analysis'}
                        </Link>
                    )}
                    {analysis && (
                        <a href={`/studies/${study.id}/report`} className="rounded border border-slate-300 px-3 py-1.5">
                            Report
                        </a>
                    )}
                    {canConsent &&
                        (study.research_consent ? (
                            <Link
                                href={`/studies/${study.id}/consent`}
                                method="delete"
                                as="button"
                                className="rounded border border-slate-300 px-3 py-1.5"
                            >
                                Withdraw research consent
                            </Link>
                        ) : (
                            <Link
                                href={`/studies/${study.id}/consent`}
                                method="post"
                                as="button"
                                className="rounded border border-slate-300 px-3 py-1.5"
                            >
                                Record research consent
                            </Link>
                        ))}
                    {canDeidentify && (
                        <Link
                            href={`/studies/${study.id}/deidentification`}
                            method="post"
                            as="button"
                            className="rounded border border-slate-300 px-3 py-1.5"
                        >
                            {deidentified ? 'Re-run de-identification' : 'De-identify'}
                        </Link>
                    )}
                    {deidentified && (
                        <a href={`/studies/${study.id}/export`} className="rounded bg-slate-900 px-3 py-1.5 text-white">
                            Download de-identified EDF
                        </a>
                    )}
                </div>
            </div>

            {study.deidentified_sha256 && (
                <p className="mb-4 font-mono text-xs text-slate-400">SHA-256 {study.deidentified_sha256}</p>
            )}

            {settings && canAnalyze && <StudySettings studyId={study.id} settings={settings} studyTypes={studyTypes} />}

            <StudyLinkPanel studyId={study.id} links={links} />

            {study.analysis_status === 'failed' && (
                <p className="mb-4 rounded bg-red-50 px-4 py-2 text-sm text-red-800">
                    Analysis failed: {study.analysis_error}
                </p>
            )}

            {analysis && view && (
                <section className="mb-6 space-y-4">
                    <div className="rounded-lg border border-slate-200 bg-white p-3">
                        <p className="mb-2 text-xs text-slate-500">
                            Hypnogram · click to open that epoch below
                            {edits.editedEpochs.size > 0 && ' · violet marks: epochs staged by a scorer'}
                        </p>
                        <Hypnogram analysis={view} edited={edits.editedEpochs} onSelect={(at) => setJump({ at })} />
                    </div>
                    <ScoringHistory
                        history={scoringHistory}
                        summary={scoring}
                        edits={edits}
                        canEdit={canEditScoring && !pending}
                    />
                    <Warnings analysis={analysis} />
                    <AnalysisSummary analysis={analysis} />
                </section>
            )}

            <div className="sticky top-0 z-10 mb-2 space-y-2">
                <PendingChanges edits={edits} recalculating={pending} />
                {range && editable && (
                    <NewEventForm
                        range={range}
                        onAdd={(e) => {
                            edits.add(e);
                            setRange(null);
                        }}
                        onCancel={() => setRange(null)}
                    />
                )}
            </div>

            <SignalViewer
                studyId={study.id}
                signals={study.signals}
                duration={study.duration_seconds}
                jump={jump}
                scoring={
                    view
                        ? {
                              events: view.events,
                              stageAt: (epoch) =>
                                  view.hypnogram[epoch]
                                      ? { stage: view.hypnogram[epoch], edited: edits.editedEpochs.has(epoch) }
                                      : undefined,
                              editable,
                              onStage: edits.setStage,
                              onRange: (start, end) => setRange({ start, end }),
                              onEvent: (e) => deletable(e) && edits.remove(e),
                          }
                        : undefined
                }
            />
        </AppLayout>
    );
}

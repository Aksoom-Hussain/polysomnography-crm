import { Link, router } from '@inertiajs/react';
import { useEffect, useState, type ReactNode } from 'react';

import { AnalysisSummary, Hypnogram, Warnings } from '../../components/AnalysisPanel';
import Icon from '../../components/Icon';
import ImportStaging from '../../components/ImportStaging';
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
import { AnalysisBadge, Badge, IdentityCard, PageHeader } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import { hours, STUDY_TYPES, type Analysis, type Study, type StudyLinks } from '../../types';

type Tab = 'results' | 'signals' | 'settings';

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
    const [shown, setShown] = useState({ from: 0, seconds: 30 });
    const [range, setRange] = useState<{ start: number; end: number } | null>(null);
    const pending = study.analysis_status === 'queued' || study.analysis_status === 'running';
    const edits = useScoringEdits(study.id, analysis, pending);
    const view = edits.view;
    const editable = canEditScoring && !pending && !edits.awaiting;

    useEffect(() => {
        if (!pending) return;
        const timer = setInterval(
            () => router.reload({ only: ['study', 'analysis', 'scoringHistory', 'scoring', 'canEditScoring'] }),
            5000,
        );
        return () => clearInterval(timer);
    }, [pending]);

    const tabs: { key: Tab; label: string }[] = [
        ...(analysis ? [{ key: 'results' as const, label: 'Results' }] : []),
        { key: 'signals', label: canEditScoring ? 'Signals and scoring' : 'Signals' },
        ...(canAnalyze || canConsent || canDeidentify
            ? [{ key: 'settings' as const, label: 'Settings and release' }]
            : []),
    ];
    const [tab, setTab] = useState<Tab>(analysis ? 'results' : 'signals');

    return (
        <AppLayout title={study.subject_code} wide>
            <PageHeader
                title={study.subject_code}
                mono
                back={
                    study.patient_id
                        ? { href: `/patients/${study.patient_id}`, label: 'Patient profile' }
                        : { href: '/studies', label: 'Studies' }
                }
                badges={
                    <>
                        <Badge>{STUDY_TYPES[study.study_type] ?? study.study_type}</Badge>
                        <AnalysisBadge status={study.analysis_status} />
                    </>
                }
                description={`${hours(study.duration_seconds)}, ${study.signals.length} ${study.signals.length === 1 ? 'signal' : 'signals'}, ${
                    viewingSource ? 'identified source recording' : 'de-identified copy'
                }`}
                actions={
                    <>
                        {deidentified && (
                            <a href={`/studies/${study.id}/export`} className="btn">
                                <Icon name="download" className="size-4" />
                                De-identified EDF
                            </a>
                        )}
                        {canAnalyze && (
                            <Link
                                href={`/studies/${study.id}/analysis`}
                                method="post"
                                as="button"
                                disabled={pending}
                                className={`btn ${analysis ? '' : 'btn-primary'}`}
                            >
                                {pending ? 'Analysing…' : analysis ? 'Re-run analysis' : 'Run sleep analysis'}
                            </Link>
                        )}
                        {analysis && (
                            <Link href={`/studies/${study.id}/report`} className="btn btn-primary">
                                Open report
                            </Link>
                        )}
                    </>
                }
            />

            {identity && (
                <IdentityCard
                    rows={[
                        ['Patient', identity.name],
                        ['Hospital ID', identity.patient_code],
                        ['Born', identity.birthdate],
                        ['Sex', identity.sex],
                        ['Recorded', identity.recorded_on],
                    ]}
                />
            )}

            <StudyLinkPanel studyId={study.id} links={links} />

            {study.analysis_status === 'failed' && (
                <p
                    role="alert"
                    className="mb-4 rounded-lg border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-800"
                >
                    Analysis failed: {study.analysis_error}
                </p>
            )}

            {view && (
                <section className="card mb-4 p-4">
                    <div className="mb-3 flex flex-wrap items-baseline justify-between gap-x-4">
                        <h2 className="font-semibold">Hypnogram</h2>
                        <p className="text-xs text-slate-600">
                            Click a moment to open it in the signals.
                            {edits.editedEpochs.size > 0 && ' Violet marks are epochs staged by a scorer.'}
                        </p>
                    </div>
                    <Hypnogram
                        analysis={view}
                        edited={edits.editedEpochs}
                        window={tab === 'signals' ? shown : undefined}
                        onSelect={(at) => {
                            setTab('signals');
                            setJump({ at });
                        }}
                    />
                </section>
            )}

            <div
                role="tablist"
                aria-label="Study"
                className="mb-4 flex gap-1 overflow-x-auto overflow-y-hidden border-b border-slate-300"
            >
                {tabs.map((t) => (
                    <button
                        key={t.key}
                        type="button"
                        role="tab"
                        id={`tab-${t.key}`}
                        aria-selected={tab === t.key}
                        aria-controls={`panel-${t.key}`}
                        onClick={() => setTab(t.key)}
                        className={`-mb-px border-b-2 px-4 py-2.5 text-sm font-medium whitespace-nowrap ${
                            tab === t.key
                                ? 'border-brand-500 text-brand-ink'
                                : 'border-transparent text-slate-600 hover:text-slate-900'
                        }`}
                    >
                        {t.label}
                    </button>
                ))}
            </div>

            <div className="sticky top-0 z-10 space-y-2 *:mb-4 *:shadow-sm">
                <PendingChanges edits={edits} recalculating={pending} />
                {range && editable && tab === 'signals' && (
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

            {analysis && (
                <div role="tabpanel" id="panel-results" aria-labelledby="tab-results" hidden={tab !== 'results'}>
                    <div className="mb-4 empty:hidden">
                        <Warnings analysis={analysis} />
                    </div>
                    <AnalysisSummary analysis={analysis} />
                </div>
            )}

            {/* Stays mounted while hidden, so the scorer comes back to the same epoch and channels. */}
            <div
                role="tabpanel"
                id="panel-signals"
                aria-labelledby="tab-signals"
                hidden={tab !== 'signals'}
                className="space-y-4"
            >
                <SignalViewer
                    studyId={study.id}
                    signals={study.signals}
                    duration={study.duration_seconds}
                    jump={jump}
                    active={tab === 'signals'}
                    startsAt={settings?.recording_start}
                    onMove={setShown}
                    scoring={
                        view
                            ? {
                                  events: view.events,
                                  stageAt: (epoch) =>
                                      view.hypnogram[epoch]
                                          ? {
                                                stage: view.hypnogram[epoch],
                                                source: edits.editedEpochs.has(epoch)
                                                    ? 'edited'
                                                    : analysis?.scoring?.imported
                                                      ? 'imported'
                                                      : 'auto',
                                            }
                                          : undefined,
                                  editable,
                                  onStage: edits.setStage,
                                  onRange: (start, end) => setRange({ start, end }),
                                  onEvent: (e) => deletable(e) && edits.remove(e),
                              }
                            : undefined
                    }
                />
                {analysis && (
                    <ScoringHistory
                        history={scoringHistory}
                        summary={scoring}
                        edits={edits}
                        canEdit={canEditScoring && !pending}
                    />
                )}
                {canEditScoring && (
                    <ImportStaging studyId={study.id} unsaved={edits.count > 0} busy={pending || edits.awaiting} />
                )}
            </div>

            <div
                role="tabpanel"
                id="panel-settings"
                aria-labelledby="tab-settings"
                hidden={tab !== 'settings'}
                className="space-y-4"
            >
                {settings && canAnalyze && (
                    <StudySettings studyId={study.id} settings={settings} studyTypes={studyTypes} />
                )}
                <section className="card p-4 text-sm">
                    <h2 className="font-semibold">Release to researchers</h2>
                    <p className="mt-0.5 text-slate-600">
                        Researchers see this study once both steps are done. They never see the patient&apos;s identity.
                    </p>
                    <ul className="mt-3 divide-y divide-slate-100">
                        <Step
                            label="Research consent"
                            done={study.research_consent}
                            state={study.research_consent ? 'Recorded' : 'Not recorded'}
                        >
                            {canConsent && (
                                <Link
                                    href={`/studies/${study.id}/consent`}
                                    method={study.research_consent ? 'delete' : 'post'}
                                    as="button"
                                    preserveScroll
                                    className={`btn ${study.research_consent ? 'btn-danger' : ''}`}
                                >
                                    {study.research_consent ? 'Withdraw consent' : 'Record consent'}
                                </Link>
                            )}
                        </Step>
                        <Step
                            label="De-identified copy"
                            done={deidentified}
                            state={
                                deidentified
                                    ? study.deidentified_at
                                        ? `Made ${new Date(study.deidentified_at).toLocaleString()}`
                                        : 'Made'
                                    : canDeidentify
                                      ? 'Not made'
                                      : 'Not made. An administrator does this.'
                            }
                        >
                            {canDeidentify && (
                                <Link
                                    href={`/studies/${study.id}/deidentification`}
                                    method="post"
                                    as="button"
                                    preserveScroll
                                    className="btn"
                                >
                                    {deidentified ? 'Make it again' : 'De-identify'}
                                </Link>
                            )}
                        </Step>
                    </ul>
                    {study.deidentified_sha256 && (
                        <p className="mt-2 font-mono text-xs break-all text-slate-600">
                            SHA-256 {study.deidentified_sha256}
                        </p>
                    )}
                </section>
            </div>
        </AppLayout>
    );
}

function Step({ label, done, state, children }: { label: string; done: boolean; state: string; children: ReactNode }) {
    return (
        <li className="flex flex-wrap items-center gap-3 py-3">
            <span
                className={`flex size-6 items-center justify-center rounded-full ${done ? 'bg-emerald-100 text-emerald-800' : 'border border-slate-300'}`}
            >
                {done && <Icon name="check" className="size-4" />}
            </span>
            <span className="flex-1">
                <span className="block font-medium">{label}</span>
                <span className="text-slate-600">{state}</span>
            </span>
            {children}
        </li>
    );
}

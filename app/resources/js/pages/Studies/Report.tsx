import { Head, Link } from '@inertiajs/react';

import { AnalysisSummary, Hypnogram, Warnings } from '../../components/AnalysisPanel';
import {
    AttachmentPanel,
    BiomarkerPanel,
    MeasurementPanel,
    MsltPanel,
    QuestionnairePanel,
    StudyLinkPanel,
    type StopBangFacts,
} from '../../components/StudyRecords';
import {
    hours,
    type Analysis,
    type Attachment,
    type MsltNap,
    type MsltSummary,
    type Questionnaire,
    type Study,
    type StudyLinks,
} from '../../types';

type Identity = { name: string; patient_code: string; birthdate: string; sex: string; recorded_on: string };

export default function Report({
    study,
    analysis,
    identity,
    scoring,
    attachments,
    questionnaires,
    stopBangFacts,
    msltNaps,
    mslt,
    ...links
}: StudyLinks & {
    study: Study;
    analysis: Analysis;
    identity?: Identity;
    scoring: { edits: number; editors: string[]; last_edit: string | null };
    attachments?: Attachment[];
    questionnaires: Questionnaire[];
    stopBangFacts?: StopBangFacts;
    msltNaps: MsltNap[];
    mslt: MsltSummary;
}) {
    return (
        <div className="mx-auto max-w-5xl bg-white p-8 text-slate-900 print:max-w-none print:p-0">
            <Head title={`Report ${study.subject_code}`} />
            <div className="mb-6 flex gap-2 text-sm print:hidden">
                <Link href={`/studies/${study.id}`} className="rounded border border-slate-300 px-3 py-1.5">
                    ← Back to study
                </Link>
                <button onClick={() => window.print()} className="rounded bg-slate-900 px-3 py-1.5 text-white">
                    Print / save PDF
                </button>
            </div>

            <header className="mb-6 flex items-start justify-between border-b border-slate-300 pb-4">
                <div>
                    <h1 className="text-2xl font-semibold">Polysomnography report</h1>
                    <p className="text-sm text-slate-500">
                        {study.subject_code} · recording {hours(study.duration_seconds)} · scored{' '}
                        {study.analyzed_at ? new Date(study.analyzed_at).toLocaleString() : '—'}
                    </p>
                    <p className="text-sm text-slate-500">
                        Scoring:{' '}
                        {scoring.edits === 0
                            ? 'automatic (not reviewed by a scorer)'
                            : `automatic, reviewed with ${scoring.edits} manual edit${scoring.edits === 1 ? '' : 's'} by ${scoring.editors.join(', ')}${scoring.last_edit ? `, last ${new Date(scoring.last_edit).toLocaleString()}` : ''}`}{' '}
                        (AASM III.D.1)
                    </p>
                    <p className="text-sm text-slate-500">
                        {analysis.study.type.replace('_', ' ')} study
                        {analysis.patient.age != null ? ` · age ${Math.floor(analysis.patient.age)}` : ''}
                        {analysis.study.supplemental_o2 ? ' · supplemental O₂' : ''}
                        {analysis.respiratory
                            ? ` · hypopneas scored by ${analysis.rules.hypopnea} (AHI) and ${analysis.rules.hypopnea_4} (AHI 4%)`
                            : ''}
                    </p>
                </div>
                {identity && (
                    <dl className="grid grid-cols-[auto_1fr] gap-x-3 text-sm">
                        <dt className="font-semibold">Patient</dt>
                        <dd>{identity.name || '—'}</dd>
                        <dt className="font-semibold">ID</dt>
                        <dd>{identity.patient_code || '—'}</dd>
                        <dt className="font-semibold">Born / sex</dt>
                        <dd>
                            {identity.birthdate || '—'} / {identity.sex || '—'}
                        </dd>
                        <dt className="font-semibold">Recorded</dt>
                        <dd>{identity.recorded_on}</dd>
                    </dl>
                )}
            </header>

            <section className="mb-6">
                <h2 className="mb-2 text-sm font-semibold text-slate-600">Hypnogram</h2>
                <Hypnogram analysis={analysis} />
            </section>

            <div className="mb-4">
                <Warnings analysis={analysis} />
            </div>

            <AnalysisSummary analysis={analysis} />

            <StudyLinkPanel studyId={study.id} links={links} />

            {['mslt', 'mwt'].includes(analysis.study.type) ? null : (
                <MsltPanel
                    studyId={study.id}
                    naps={msltNaps}
                    summary={mslt}
                    psgTst={analysis.stats.TST}
                    canEdit={identity !== undefined}
                />
            )}

            <MeasurementPanel
                studyId={study.id}
                heightCm={study.height_cm}
                weightKg={study.weight_kg}
                neckCm={study.neck_cm}
                canEdit={identity !== undefined}
            />

            <QuestionnairePanel
                studyId={study.id}
                questionnaires={questionnaires}
                canEdit={identity !== undefined}
                stopBangFacts={stopBangFacts}
            />

            <BiomarkerPanel studyId={study.id} biomarkers={study.biomarkers} canEdit={identity !== undefined} />

            <section className="mt-8 grid grid-cols-2 gap-8 text-sm">
                <div>
                    <p className="font-semibold">Interpretation</p>
                    <div className="mt-1 h-24 border-b border-slate-300" />
                </div>
                <div>
                    <p className="font-semibold">Reviewed by / date</p>
                    <div className="mt-1 h-24 border-b border-slate-300" />
                </div>
            </section>

            {attachments && <AttachmentPanel studyId={study.id} attachments={attachments} />}
        </div>
    );
}

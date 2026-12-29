import Icon from '../../components/Icon';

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
import { PageHeader } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import {
    hours,
    STUDY_TYPES,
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
    const canEdit = identity !== undefined;
    const overnight = !['mslt', 'mwt'].includes(analysis.study.type);
    const sections = [
        ['results', 'Results'],
        ...(overnight ? [['mslt', 'MSLT naps']] : []),
        ['measurements', 'Body measurements'],
        ['questionnaires', 'Questionnaires'],
        ['blood', 'Blood results'],
        ...(attachments ? [['forms', 'Scanned forms']] : []),
    ];

    return (
        <AppLayout title={`Report ${study.subject_code}`}>
            <div className="print:hidden">
                <PageHeader
                    title="Report and records"
                    description={
                        canEdit
                            ? 'Shaded boxes are for entering records; they are left out when you print.'
                            : 'Results and records of this study.'
                    }
                    back={{ href: `/studies/${study.id}`, label: study.subject_code }}
                    actions={
                        <button onClick={() => window.print()} className="btn btn-primary">
                            <Icon name="print" className="size-4" />
                            Print or save PDF
                        </button>
                    }
                />
                <nav aria-label="Report sections" className="mb-4 flex gap-2 overflow-x-auto text-sm">
                    {sections.map(([id, label]) => (
                        <a key={id} href={`#${id}`} className="btn rounded-full">
                            {label}
                        </a>
                    ))}
                </nav>
            </div>
            <article className="card p-5 sm:p-8 print:border-0 print:p-0">
                <header className="mb-6 flex flex-wrap items-start justify-between gap-4 border-b border-slate-300 pb-4">
                    <div>
                        <h2 className="text-2xl font-semibold tracking-tight">Polysomnography report</h2>
                        <p className="text-sm text-slate-600">
                            {study.subject_code} · recording {hours(study.duration_seconds)} · scored{' '}
                            {study.analyzed_at ? new Date(study.analyzed_at).toLocaleString() : '—'}
                        </p>
                        <p className="text-sm text-slate-600">
                            Scoring:{' '}
                            {scoring.edits === 0
                                ? 'automatic (not reviewed by a scorer)'
                                : `${analysis.scoring?.imported ? `manual staging imported (${analysis.scoring.imported.format})` : 'automatic staging'}, ${analysis.rules.imported_events ? `imported ${analysis.rules.imported_events} events` : 'events automatic'}, reviewed with ${scoring.edits} manual edit${scoring.edits === 1 ? '' : 's'} by ${scoring.editors.join(', ')}${scoring.last_edit ? `, last ${new Date(scoring.last_edit).toLocaleString()}` : ''}`}{' '}
                            (AASM III.D.1)
                        </p>
                        <p className="text-sm text-slate-600">
                            {STUDY_TYPES[analysis.study.type] ?? analysis.study.type}
                            {analysis.patient.age != null ? ` · age ${Math.floor(analysis.patient.age)}` : ''}
                            {analysis.study.supplemental_o2 ? ' · supplemental O₂' : ''}
                            {analysis.event_agreement?.respiratory
                                ? ' · hypopneas as scored in the imported file'
                                : analysis.respiratory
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

                <section id="results" className="mb-6 scroll-mt-4">
                    <h3 className="mb-2 text-lg font-semibold">Hypnogram</h3>
                    <Hypnogram analysis={analysis} />
                </section>

                <div className="mb-4">
                    <Warnings analysis={analysis} />
                </div>

                <AnalysisSummary analysis={analysis} />

                <StudyLinkPanel studyId={study.id} links={links} />

                {overnight && (
                    <MsltPanel
                        studyId={study.id}
                        naps={msltNaps}
                        summary={mslt}
                        psgTst={analysis.stats.TST}
                        canEdit={canEdit}
                    />
                )}

                <MeasurementPanel
                    studyId={study.id}
                    heightCm={study.height_cm}
                    weightKg={study.weight_kg}
                    neckCm={study.neck_cm}
                    canEdit={canEdit}
                />

                <QuestionnairePanel
                    studyId={study.id}
                    questionnaires={questionnaires}
                    canEdit={canEdit}
                    stopBangFacts={stopBangFacts}
                />

                <BiomarkerPanel studyId={study.id} biomarkers={study.biomarkers} canEdit={canEdit} />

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
            </article>
        </AppLayout>
    );
}

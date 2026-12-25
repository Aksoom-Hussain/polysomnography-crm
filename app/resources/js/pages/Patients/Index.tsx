import { Link, useForm, useRemember } from '@inertiajs/react';

import { Badge, Count, EmptyState, PageHeader } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import { STUDY_TYPES } from '../../types';

type Row = {
    id: number;
    code: string;
    name?: string;
    recordings: number;
    study_types: string[];
    analysed: number;
    consented: number;
};

export default function Index({ patients, canImport }: { patients: Row[]; canImport: boolean }) {
    const [search, setSearch] = useRemember('', 'patients.search');
    const words = search.trim().toLowerCase();
    const shown = patients.filter((p) => `${p.code} ${p.name ?? ''}`.toLowerCase().includes(words));

    return (
        <AppLayout title="Patients">
            <PageHeader
                title="Patients"
                description={
                    canImport
                        ? 'One profile per person, holding all of their recordings.'
                        : 'Patients with a study released to researchers.'
                }
            />

            {canImport && <UploadRecordings />}

            {patients.length === 0 ? (
                <EmptyState title="No patients yet">
                    {canImport
                        ? 'Add their EDF recordings above to create the profiles.'
                        : 'They appear here once a study has consent and is de-identified.'}
                </EmptyState>
            ) : (
                <section className="card overflow-hidden">
                    <div className="flex flex-wrap items-center gap-3 border-b border-slate-200 p-3">
                        <input
                            type="search"
                            value={search}
                            onChange={(e) => setSearch(e.target.value)}
                            placeholder={canImport ? 'Search name or code' : 'Search code'}
                            aria-label="Search patients"
                            className="input w-full sm:w-72"
                        />
                        <Count shown={shown.length} of={patients.length} />
                    </div>
                    <div className="overflow-x-auto">
                        <table className="data-table">
                            <thead>
                                <tr>
                                    <th>Code</th>
                                    {canImport && <th>Patient</th>}
                                    <th>Recordings</th>
                                    <th>Analysed</th>
                                    <th>Research consent</th>
                                </tr>
                            </thead>
                            <tbody>
                                {shown.map((p) => (
                                    <tr key={p.id}>
                                        <td>
                                            <Link href={`/patients/${p.id}`} className="link font-mono">
                                                {p.code}
                                            </Link>
                                        </td>
                                        {canImport && <td>{p.name || '—'}</td>}
                                        <td>
                                            <span className="flex flex-wrap gap-1">
                                                {p.study_types.map((t, i) => (
                                                    <Badge key={i}>{STUDY_TYPES[t] ?? t}</Badge>
                                                ))}
                                                {p.study_types.length === 0 && 'None'}
                                            </span>
                                        </td>
                                        <td>
                                            <Part n={p.analysed} of={p.recordings} />
                                        </td>
                                        <td>
                                            <Part n={p.consented} of={p.recordings} />
                                        </td>
                                    </tr>
                                ))}
                                {shown.length === 0 && (
                                    <tr>
                                        <td colSpan={5} className="text-slate-600">
                                            No patient matches “{search}”.
                                        </td>
                                    </tr>
                                )}
                            </tbody>
                        </table>
                    </div>
                </section>
            )}
        </AppLayout>
    );
}

function Part({ n, of }: { n: number; of: number }) {
    return (
        <span className={`tabular-nums ${n === 0 ? 'text-slate-500' : ''}`}>
            {n} of {of}
        </span>
    );
}

function UploadRecordings() {
    const form = useForm<{ files: File[] }>({ files: [] });
    const percent = form.progress?.percentage;
    const uploading = form.processing && percent != null && percent < 100;

    const submit = (e: React.FormEvent<HTMLFormElement>) => {
        e.preventDefault();
        const element = e.currentTarget;
        form.post('/studies', {
            forceFormData: true,
            preserveScroll: true,
            onSuccess: () => {
                form.reset();
                element.reset();
            },
        });
    };

    return (
        <form onSubmit={submit} className="card mb-6 p-4 text-sm">
            <h2 className="font-semibold">Add recordings</h2>
            <p className="mt-0.5 mb-3 text-slate-600">
                Each EDF file goes to the patient named in its header. A daytime recording within 24 hours of a
                patient&apos;s overnight study is set as its MSLT.
            </p>
            <div className="flex flex-wrap items-center gap-3">
                <input
                    type="file"
                    accept=".edf"
                    multiple
                    aria-label="EDF files"
                    onChange={(e) => form.setData('files', [...(e.target.files ?? [])])}
                    className="max-w-full grow rounded-md border border-dashed border-slate-400 bg-slate-50 p-2 file:mr-3 file:cursor-pointer file:rounded-md file:border file:border-solid file:border-slate-300 file:bg-surface file:px-3 file:py-1.5 file:font-medium"
                />
                <button disabled={form.processing || form.data.files.length === 0} className="btn btn-primary">
                    {!form.processing
                        ? form.data.files.length > 1
                            ? `Import ${form.data.files.length} files`
                            : 'Import'
                        : uploading
                          ? `Uploading ${Math.round(percent)}%`
                          : 'Importing…'}
                </button>
            </div>
            {uploading && (
                <progress
                    value={percent}
                    max={100}
                    aria-label="Upload"
                    className="mt-3 h-1.5 w-full accent-brand-500"
                />
            )}
            {form.errors.files && (
                <p role="alert" className="mt-2 text-red-700">
                    {form.errors.files}
                </p>
            )}
        </form>
    );
}

import { Link, useForm } from '@inertiajs/react';
import { useState } from 'react';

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
    const [search, setSearch] = useState('');
    const words = search.trim().toLowerCase();
    const shown = patients.filter((p) => `${p.code} ${p.name ?? ''}`.toLowerCase().includes(words));

    return (
        <AppLayout title="Patients">
            <div className="mb-4 flex items-center gap-4">
                <h1 className="text-xl font-semibold">Patients</h1>
                <input
                    type="search"
                    value={search}
                    onChange={(e) => setSearch(e.target.value)}
                    placeholder={canImport ? 'Search name or code' : 'Search code'}
                    aria-label="Search patients"
                    className="ml-auto w-64 rounded border border-slate-300 bg-white px-3 py-1.5 text-sm"
                />
            </div>

            {canImport && <UploadRecordings />}

            {patients.length === 0 ? (
                <p className="text-sm text-slate-500">
                    {canImport
                        ? 'No patients yet. Add their EDF recordings above to create the profiles.'
                        : 'No patients available to you yet.'}
                </p>
            ) : (
                <table className="w-full overflow-hidden rounded-lg border border-slate-200 bg-white text-sm">
                    <thead className="bg-slate-100 text-left text-slate-600">
                        <tr>
                            <th className="px-4 py-2">Code</th>
                            {canImport && <th className="px-4 py-2">Patient</th>}
                            <th className="px-4 py-2">Recordings</th>
                            <th className="px-4 py-2">Analysed</th>
                            <th className="px-4 py-2">Research consent</th>
                        </tr>
                    </thead>
                    <tbody>
                        {shown.map((p) => (
                            <tr key={p.id} className="border-t border-slate-100 hover:bg-slate-50">
                                <td className="px-4 py-2 font-mono">
                                    <Link href={`/patients/${p.id}`} className="text-blue-700 hover:underline">
                                        {p.code}
                                    </Link>
                                </td>
                                {canImport && <td className="px-4 py-2">{p.name || '—'}</td>}
                                <td className="px-4 py-2">
                                    {p.study_types.map((t) => STUDY_TYPES[t] ?? t).join(', ') || 'None'}
                                </td>
                                <td className="px-4 py-2">
                                    {p.analysed} of {p.recordings}
                                </td>
                                <td className="px-4 py-2">
                                    {p.consented} of {p.recordings}
                                </td>
                            </tr>
                        ))}
                        {shown.length === 0 && (
                            <tr>
                                <td colSpan={5} className="px-4 py-3 text-slate-500">
                                    No patient matches “{search}”.
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
            )}
        </AppLayout>
    );
}

function UploadRecordings() {
    const form = useForm<{ files: File[] }>({ files: [] });
    const percent = form.progress?.percentage;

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
        <form
            onSubmit={submit}
            className="mb-4 flex flex-wrap items-center gap-4 rounded-lg border border-slate-200 bg-white px-4 py-3 text-sm"
        >
            <label className="flex items-center gap-3">
                <span className="font-semibold">Add recordings</span>
                <input
                    type="file"
                    accept=".edf"
                    multiple
                    onChange={(e) => form.setData('files', [...(e.target.files ?? [])])}
                    className="file:mr-3 file:rounded file:border file:border-slate-300 file:bg-white file:px-3 file:py-1"
                />
            </label>
            <button
                disabled={form.processing || form.data.files.length === 0}
                className="rounded bg-slate-900 px-3 py-1.5 text-white disabled:opacity-50"
            >
                {!form.processing
                    ? 'Import'
                    : percent != null && percent < 100
                      ? `Uploading ${Math.round(percent)}%`
                      : 'Importing…'}
            </button>
            <p className="w-full text-xs text-slate-500">
                Each EDF file goes to the patient named in its header. A daytime recording within 24 hours of a
                patient&apos;s overnight study is set as its MSLT.
            </p>
            {form.errors.files && (
                <p role="alert" className="w-full text-red-700">
                    {form.errors.files}
                </p>
            )}
        </form>
    );
}

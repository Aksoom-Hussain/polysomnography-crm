import { useForm } from '@inertiajs/react';

/** Replaces the night's stages with a hypnogram scored by hand in other software. */
export default function ImportStaging({
    studyId,
    unsaved,
    busy,
}: {
    studyId: number;
    unsaved: boolean;
    busy: boolean;
}) {
    const form = useForm<{ file: File | null }>({ file: null });

    return (
        <details className="card px-4 py-3 text-sm">
            <summary className="text-slate-700">Import manual staging from other software</summary>
            <form
                onSubmit={(e) => {
                    e.preventDefault();
                    const el = e.currentTarget;
                    form.post(`/studies/${studyId}/staging`, {
                        preserveScroll: true,
                        forceFormData: true,
                        onSuccess: () => {
                            form.reset();
                            el.reset();
                        },
                    });
                }}
                className="mt-3 space-y-3"
            >
                <p className="max-w-3xl text-slate-600">
                    Accepts a DOMINO sleep profile (text), EDF+ stage annotations, or a list or CSV with one stage per
                    30 s epoch covering the whole recording. It replaces every stage on this night, including earlier
                    manual stages; scored events are kept. The results then show how well the automatic staging agrees.
                    Only the stages are stored, not the file.
                </p>
                <div className="flex flex-wrap items-center gap-3">
                    <input
                        type="file"
                        aria-label="Staging file"
                        accept=".txt,.csv,.tsv,.edf"
                        onChange={(e) => form.setData('file', e.target.files?.[0] ?? null)}
                        className="text-sm"
                    />
                    <button
                        type="submit"
                        disabled={!form.data.file || form.processing || unsaved || busy}
                        className="btn btn-scorer"
                    >
                        {form.processing ? 'Importing…' : 'Import staging'}
                    </button>
                </div>
                {unsaved && <p className="text-slate-600">Save or discard your unsaved scoring changes first.</p>}
                {form.errors.file && (
                    <p role="alert" className="text-red-600">
                        {form.errors.file}
                    </p>
                )}
            </form>
        </details>
    );
}

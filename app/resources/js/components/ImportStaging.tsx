import { useForm } from '@inertiajs/react';

/** Replaces the night's stages or events with scoring done by hand in other software. */
export default function ImportStaging({
    studyId,
    unsaved,
    busy,
}: {
    studyId: number;
    unsaved: boolean;
    busy: boolean;
}) {
    const form = useForm<{ files: File[] }>({ files: [] });

    // One file's own error, such as its size, is keyed files.0.
    const error = Object.values(form.errors)[0];

    return (
        <details className="card px-4 py-3 text-sm">
            <summary className="text-slate-700">Import manual scoring from other software</summary>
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
                    <strong>Stages:</strong> a DOMINO sleep profile (text), EDF+ stage annotations, or a list or CSV
                    with one stage per 30 s epoch covering the whole recording. They replace every stage on this night,
                    including earlier manual stages.
                </p>
                <p className="max-w-3xl text-slate-600">
                    <strong>Events:</strong> DOMINO&apos;s flow, SpO₂, PLM and arousal event lists (text). Each replaces
                    all events of its kind, including earlier manual changes to them.
                </p>
                <p className="max-w-3xl text-slate-600">
                    Choose up to five files of one night together. The results then show how well the automatic scoring
                    agrees. Only the stages and events are stored, not the files.
                </p>
                <div className="flex flex-wrap items-center gap-3">
                    <input
                        type="file"
                        multiple
                        aria-label="Scoring files"
                        accept=".txt,.csv,.tsv,.edf"
                        onChange={(e) => form.setData('files', Array.from(e.target.files ?? []))}
                        className="text-sm"
                    />
                    <button
                        type="submit"
                        disabled={!form.data.files.length || form.processing || unsaved || busy}
                        className="btn btn-scorer"
                    >
                        {form.processing ? 'Importing…' : 'Import scoring'}
                    </button>
                </div>
                {unsaved && <p className="text-slate-600">Save or discard your unsaved scoring changes first.</p>}
                {error && (
                    <p role="alert" className="text-red-600">
                        {error}
                    </p>
                )}
            </form>
        </details>
    );
}

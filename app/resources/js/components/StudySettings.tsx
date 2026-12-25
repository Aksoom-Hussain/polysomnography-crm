import { useForm } from '@inertiajs/react';

export type Settings = {
    recording_start: string;
    age: number | null;
    lights_out: string | null;
    lights_on: string | null;
    study_type: string;
    supplemental_o2: boolean;
};

const LABELS: Record<string, string> = {
    diagnostic: 'Diagnostic PSG',
    titration: 'PAP titration',
    split_night: 'Split night',
    hsat: 'Home sleep apnea test',
    mslt: 'MSLT',
    mwt: 'MWT',
};

export default function StudySettings({
    studyId,
    settings,
    studyTypes,
}: {
    studyId: number;
    settings: Settings;
    studyTypes: string[];
}) {
    const form = useForm({
        lights_out: settings.lights_out ?? '',
        lights_on: settings.lights_on ?? '',
        study_type: settings.study_type,
        supplemental_o2: settings.supplemental_o2,
    });

    const submit = (e: React.FormEvent) => {
        e.preventDefault();
        form.transform((d) => ({ ...d, lights_out: d.lights_out || null, lights_on: d.lights_on || null }));
        form.put(`/studies/${studyId}`, { preserveScroll: true });
    };

    return (
        <form
            onSubmit={submit}
            className="mb-4 flex flex-wrap items-end gap-4 rounded-lg border border-slate-200 bg-white px-4 py-3 text-sm"
        >
            <p className="w-full text-xs text-slate-500">
                Scoring settings · recording starts {settings.recording_start || '—'}
                {settings.age != null ? ` · patient ${settings.age} y at study` : ' · age unknown'}
                {' · '}lights out/on set TRT, sleep latency and WASO (AASM II.1.B); leave blank to use the whole
                recording
            </p>
            <Field label="Lights out" error={form.errors.lights_out}>
                <input
                    type="time"
                    value={form.data.lights_out}
                    onChange={(e) => form.setData('lights_out', e.target.value)}
                    className="rounded border border-slate-300 px-2 py-1"
                />
            </Field>
            <Field label="Lights on" error={form.errors.lights_on}>
                <input
                    type="time"
                    value={form.data.lights_on}
                    onChange={(e) => form.setData('lights_on', e.target.value)}
                    className="rounded border border-slate-300 px-2 py-1"
                />
            </Field>
            <Field label="Study type" error={form.errors.study_type}>
                <select
                    value={form.data.study_type}
                    onChange={(e) => form.setData('study_type', e.target.value)}
                    className="rounded border border-slate-300 px-2 py-1"
                >
                    {studyTypes.map((t) => (
                        <option key={t} value={t}>
                            {LABELS[t] ?? t}
                        </option>
                    ))}
                </select>
            </Field>
            <label className="flex items-center gap-2 pb-1.5">
                <input
                    type="checkbox"
                    checked={form.data.supplemental_o2}
                    onChange={(e) => form.setData('supplemental_o2', e.target.checked)}
                />
                Supplemental O₂
            </label>
            <button
                type="submit"
                disabled={form.processing || !form.isDirty}
                className="rounded bg-slate-900 px-3 py-1.5 text-white disabled:opacity-40"
            >
                Save settings
            </button>
        </form>
    );
}

function Field({ label, error, children }: { label: string; error?: string; children: React.ReactNode }) {
    return (
        <label className="flex flex-col gap-1">
            <span className="text-xs text-slate-500">{label}</span>
            {children}
            {error && <span className="text-xs text-red-600">{error}</span>}
        </label>
    );
}

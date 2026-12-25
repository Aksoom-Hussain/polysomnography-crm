import { useForm } from '@inertiajs/react';

import { STUDY_TYPES } from '../types';

export type Settings = {
    recording_start: string;
    age: number | null;
    lights_out: string | null;
    lights_on: string | null;
    study_type: string;
    supplemental_o2: boolean;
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
        <form onSubmit={submit} className="card flex flex-wrap items-end gap-4 p-4 text-sm">
            <div className="w-full">
                <h2 className="font-semibold">Scoring settings</h2>
                <p className="mt-0.5 max-w-3xl text-slate-600">
                    Recording starts at {settings.recording_start || '—'},{' '}
                    {settings.age != null ? `patient aged ${settings.age} at the study` : 'age unknown'}. Lights out and
                    on set time in bed, sleep latency and WASO (AASM II.1.B); leave them blank to use the whole
                    recording. Saving re-scores a study that is already analysed.
                </p>
            </div>
            <Field label="Lights out" error={form.errors.lights_out}>
                <input
                    type="time"
                    value={form.data.lights_out}
                    onChange={(e) => form.setData('lights_out', e.target.value)}
                    className="input"
                />
            </Field>
            <Field label="Lights on" error={form.errors.lights_on}>
                <input
                    type="time"
                    value={form.data.lights_on}
                    onChange={(e) => form.setData('lights_on', e.target.value)}
                    className="input"
                />
            </Field>
            <Field label="Study type" error={form.errors.study_type}>
                <select
                    value={form.data.study_type}
                    onChange={(e) => form.setData('study_type', e.target.value)}
                    className="input"
                >
                    {studyTypes.map((t) => (
                        <option key={t} value={t}>
                            {STUDY_TYPES[t] ?? t}
                        </option>
                    ))}
                </select>
            </Field>
            <label className="flex min-h-9 items-center gap-2">
                <input
                    type="checkbox"
                    checked={form.data.supplemental_o2}
                    onChange={(e) => form.setData('supplemental_o2', e.target.checked)}
                />
                Supplemental O₂
            </label>
            <button type="submit" disabled={form.processing || !form.isDirty} className="btn btn-primary">
                Save settings
            </button>
        </form>
    );
}

function Field({ label, error, children }: { label: string; error?: string; children: React.ReactNode }) {
    return (
        <label className="flex flex-col gap-1">
            <span className="text-xs text-slate-600">{label}</span>
            {children}
            {error && <span className="text-xs text-red-600">{error}</span>}
        </label>
    );
}

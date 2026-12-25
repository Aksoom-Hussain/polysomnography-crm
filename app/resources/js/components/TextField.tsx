import type { InputHTMLAttributes } from 'react';

type Props = InputHTMLAttributes<HTMLInputElement> & { label: string; name: string; error?: string };

export default function TextField({ label, error, ...input }: Props) {
    return (
        <label className="block">
            {label}
            <input
                {...input}
                aria-invalid={error ? true : undefined}
                className="mt-1 w-full rounded border border-slate-300 px-3 py-1.5"
            />
            {error && <span className="text-red-700">{error}</span>}
        </label>
    );
}

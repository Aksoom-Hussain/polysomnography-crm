import type { InputHTMLAttributes } from 'react';

type Props = InputHTMLAttributes<HTMLInputElement> & { label: string; name: string; error?: string };

export default function TextField({ label, error, ...input }: Props) {
    return (
        <label className="block font-medium text-slate-700">
            {label}
            <input
                {...input}
                aria-invalid={error ? true : undefined}
                className={`input mt-1 w-full font-normal ${error ? 'border-red-600' : ''}`}
            />
            {error && <span className="mt-1 block font-normal text-red-700">{error}</span>}
        </label>
    );
}

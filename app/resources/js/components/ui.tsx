import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

import Icon from './Icon';
import type { Study } from '../types';

export const APP_NAME = 'PSG Manager';

/** The mark is a short hypnogram: a night going down through the stages and back up. */
export function Brand({ className = '' }: { className?: string }) {
    return (
        <span className={`flex items-center gap-2.5 font-semibold ${className}`}>
            <svg viewBox="0 0 32 32" aria-hidden="true" className="size-8 shrink-0">
                <rect width="32" height="32" rx="7" className="fill-brand-500" />
                <path
                    d="M6 9h4v7h4v7h5v-10h4v-4h3"
                    fill="none"
                    stroke="#fff"
                    strokeWidth="2.500"
                    strokeLinejoin="round"
                    strokeLinecap="round"
                />
            </svg>
            {APP_NAME}
        </span>
    );
}

export function PageHeader({
    title,
    description,
    back,
    mono = false,
    badges,
    actions,
}: {
    title: string;
    description?: ReactNode;
    back?: { href: string; label: string };
    mono?: boolean;
    badges?: ReactNode;
    actions?: ReactNode;
}) {
    return (
        <div className="mb-6 flex flex-wrap items-end justify-between gap-x-6 gap-y-3">
            <div className="min-w-0">
                {back && (
                    <Link
                        href={back.href}
                        className="mb-1 -ml-1 inline-flex items-center gap-0.5 text-sm text-slate-600 hover:text-slate-900"
                    >
                        <Icon name="back" className="size-4" />
                        {back.label}
                    </Link>
                )}
                <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
                    <h1 className={`text-2xl font-semibold tracking-tight ${mono ? 'font-mono' : ''}`}>{title}</h1>
                    {badges}
                </div>
                {description && <p className="mt-1 max-w-3xl text-sm text-slate-600">{description}</p>}
            </div>
            {actions && <div className="flex flex-wrap items-center gap-2">{actions}</div>}
        </div>
    );
}

const TONES = {
    neutral: 'bg-slate-200/80 text-slate-700',
    info: 'bg-brand-100 text-brand-700',
    good: 'bg-emerald-100 text-emerald-800',
    warn: 'bg-amber-100 text-amber-900',
    bad: 'bg-red-100 text-red-800',
};

export function Badge({ tone = 'neutral', children }: { tone?: keyof typeof TONES; children: ReactNode }) {
    return (
        <span
            className={`inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-xs font-medium whitespace-nowrap ${TONES[tone]}`}
        >
            {children}
        </span>
    );
}

export function AnalysisBadge({ status }: { status: Study['analysis_status'] }) {
    if (status === 'done') return <Badge tone="good">Analysed</Badge>;
    if (status === 'failed') {
        return (
            <Badge tone="bad">
                <Icon name="alert" className="size-3.5" />
                Failed
            </Badge>
        );
    }
    if (status === 'running') return <Badge tone="info">Analysing</Badge>;
    if (status === 'queued') return <Badge tone="info">Queued</Badge>;
    return <Badge>Not analysed</Badge>;
}

/** A yes/no table cell: the tick makes "yes" findable down a long column. */
export function YesNo({ value }: { value: boolean }) {
    return value ? (
        <span className="inline-flex items-center gap-1 align-bottom text-slate-900">
            <Icon name="check" className="size-4 text-emerald-700" />
            Yes
        </span>
    ) : (
        <span className="text-slate-500">No</span>
    );
}

export function EmptyState({ title, children }: { title: string; children?: ReactNode }) {
    return (
        <div className="card px-6 py-12 text-center">
            <p className="font-medium">{title}</p>
            {children && <p className="mx-auto mt-1 max-w-md text-sm text-slate-600">{children}</p>}
        </div>
    );
}

export function IdentityCard({ rows }: { rows: [string, string | undefined][] }) {
    return (
        <dl className="mb-6 flex flex-wrap gap-x-8 gap-y-2 rounded-lg border border-amber-200 bg-amber-50 px-4 py-3 text-sm">
            {rows.map(([label, value]) => (
                <div key={label}>
                    <dt className="text-xs text-amber-900">{label}</dt>
                    <dd className="font-medium">{value || '—'}</dd>
                </div>
            ))}
        </dl>
    );
}

export function Avatar({ name }: { name: string }) {
    const words = name.split(/\s+/).filter((w) => w && !/^(dr|prof|mr|ms|mrs)\.?$/i.test(w));
    const initials = [words[0], words.length > 1 ? words[words.length - 1] : '']
        .map((w) => (w ?? '').charAt(0))
        .join('')
        .toUpperCase();

    return (
        <span
            aria-hidden="true"
            className="flex size-8 shrink-0 items-center justify-center rounded-full bg-brand-100 text-xs font-semibold text-brand-700"
        >
            {initials || '?'}
        </span>
    );
}

export function Count({ shown, of }: { shown: number; of: number }) {
    return (
        <p className="ml-auto text-sm text-slate-600 tabular-nums" role="status">
            {shown === of ? `${of} in total` : `${shown} of ${of}`}
        </p>
    );
}

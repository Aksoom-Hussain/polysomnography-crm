import { Head } from '@inertiajs/react';

import { Brand } from '../components/ui';

export default function Error({ error }: { error: { status: number; message: string } }) {
    return (
        <main className="flex min-h-screen flex-col items-center justify-center gap-6 bg-slate-100 px-6 text-center text-slate-900">
            <Head title={error.message} />
            <Brand />
            <div>
                <p className="text-5xl font-semibold tracking-tight">{error.status}</p>
                <h1 className="mt-2 text-slate-600">{error.message}</h1>
            </div>
            <a href="/dashboard" className="btn">
                Go to the dashboard
            </a>
        </main>
    );
}

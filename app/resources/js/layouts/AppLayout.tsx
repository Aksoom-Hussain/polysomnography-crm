import { Head, Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

type Shared = {
    name: string;
    auth?: { name: string; role: 'admin' | 'clinician' | 'researcher' };
};

export default function AppLayout({ title, children }: { title: string; children: ReactNode }) {
    const page = usePage<Shared>();
    const { auth, name } = page.props;
    const toast = page.flash?.toast;

    return (
        <div className="min-h-screen bg-slate-50 text-slate-900">
            <Head title={title} />
            <header className="border-b border-slate-200 bg-white">
                <div className="mx-auto flex max-w-7xl flex-wrap items-center gap-x-6 gap-y-2 px-6 py-3 text-sm">
                    <Link href="/dashboard" className="font-semibold">
                        {name}
                    </Link>
                    <Link href="/dashboard" className="text-slate-600 hover:text-slate-900">
                        Dashboard
                    </Link>
                    <Link href="/patients" className="text-slate-600 hover:text-slate-900">
                        Patients
                    </Link>
                    <Link href="/studies" className="text-slate-600 hover:text-slate-900">
                        Studies
                    </Link>
                    <Link href="/comparison" className="text-slate-600 hover:text-slate-900">
                        Compare
                    </Link>
                    {auth?.role === 'admin' && (
                        <>
                            <Link href="/users" className="text-slate-600 hover:text-slate-900">
                                Users
                            </Link>
                            <Link href="/audit" className="text-slate-600 hover:text-slate-900">
                                Audit log
                            </Link>
                        </>
                    )}
                    <Link href="/profile" className="ml-auto text-slate-600 hover:text-slate-900">
                        {auth?.name} · <span className="capitalize">{auth?.role}</span>
                    </Link>
                    <Link
                        href="/logout"
                        method="post"
                        as="button"
                        className="rounded border border-slate-300 px-3 py-1 hover:bg-slate-100"
                    >
                        Log out
                    </Link>
                </div>
            </header>
            {typeof toast === 'string' && (
                <div className="mx-auto mt-4 max-w-7xl px-6">
                    <p className="rounded bg-emerald-50 px-4 py-2 text-sm text-emerald-800">{toast}</p>
                </div>
            )}
            <main className="mx-auto max-w-7xl px-6 py-6">{children}</main>
        </div>
    );
}

import { Head, Link, usePage } from '@inertiajs/react';
import { useEffect, useState, type ReactNode } from 'react';

import Icon, { type IconName } from '../components/Icon';
import ThemeSwitch from '../components/ThemeSwitch';
import { Avatar, Brand } from '../components/ui';

type Shared = { auth?: { name: string; role: 'admin' | 'clinician' | 'researcher' } };

const NAV: { href: string; label: string; icon: IconName; admin?: boolean }[] = [
    { href: '/dashboard', label: 'Dashboard', icon: 'dashboard' },
    { href: '/patients', label: 'Patients', icon: 'patients' },
    { href: '/studies', label: 'Studies', icon: 'studies' },
    { href: '/comparison', label: 'Compare', icon: 'compare' },
    { href: '/users', label: 'Users and roles', icon: 'users', admin: true },
    { href: '/audit', label: 'Audit log', icon: 'audit', admin: true },
];

export default function AppLayout({
    title,
    wide = false,
    children,
}: {
    title: string;
    wide?: boolean;
    children: ReactNode;
}) {
    const { auth } = usePage<Shared>().props;
    const [open, setOpen] = useState(false);

    return (
        <div className="min-h-screen bg-canvas text-slate-900 lg:pl-60 print:bg-white print:pl-0">
            <Head title={title} />
            <a
                href="#content"
                className="sr-only focus:not-sr-only focus:fixed focus:top-2 focus:left-2 focus:z-50 focus:rounded focus:bg-surface focus:px-3 focus:py-2"
            >
                Skip to content
            </a>

            <header className="bg-night-900 text-white lg:fixed lg:inset-y-0 lg:left-0 lg:z-30 lg:flex lg:w-60 lg:flex-col lg:overflow-y-auto print:hidden">
                <div className="flex items-center justify-between px-4 py-3 lg:px-5 lg:py-5">
                    <Link href="/dashboard">
                        <Brand />
                    </Link>
                    <button
                        type="button"
                        onClick={() => setOpen(!open)}
                        aria-expanded={open}
                        aria-controls="navigation"
                        className="-mr-2 flex items-center gap-2 rounded-md p-2 text-sm hover:bg-night-800 lg:hidden"
                    >
                        <Icon name={open ? 'close' : 'menu'} />
                        Menu
                    </button>
                </div>

                <div id="navigation" className={`${open ? 'flex' : 'hidden'} flex-1 flex-col lg:flex`}>
                    <nav aria-label="Main" className="flex-1 space-y-0.5 px-3 pb-3">
                        {NAV.filter((n) => !n.admin || auth?.role === 'admin').map((n) => (
                            <NavLink key={n.href} {...n} />
                        ))}
                    </nav>
                    <ThemeSwitch />
                    {auth && (
                        <div className="flex items-center gap-1 border-t border-night-700 p-3">
                            <Link
                                href="/profile"
                                className="flex min-w-0 flex-1 items-center gap-2.5 rounded-md p-2 hover:bg-night-800"
                            >
                                <Avatar name={auth.name} />
                                <span className="min-w-0 text-sm">
                                    <span className="block truncate font-medium">{auth.name}</span>
                                    <span className="block text-xs text-night-200 capitalize">{auth.role}</span>
                                </span>
                            </Link>
                            <Link
                                href="/logout"
                                method="post"
                                as="button"
                                title="Log out"
                                aria-label="Log out"
                                className="rounded-md p-2 text-night-200 hover:bg-night-800 hover:text-white"
                            >
                                <Icon name="logout" />
                            </Link>
                        </div>
                    )}
                </div>
            </header>

            <main
                id="content"
                className={`mx-auto px-4 py-6 sm:px-8 sm:py-8 print:max-w-none print:p-0 ${wide ? 'max-w-[1760px]' : 'max-w-7xl'}`}
            >
                {children}
            </main>
            <Toast />
        </div>
    );
}

function NavLink({ href, label, icon }: { href: string; label: string; icon: IconName }) {
    const { url } = usePage();
    const path = url.split('?')[0];
    const active = path === href || path.startsWith(`${href}/`);

    return (
        <Link
            href={href}
            aria-current={active ? 'page' : undefined}
            className={`flex items-center gap-3 rounded-md px-3 py-2 text-sm ${active ? 'bg-night-700 font-medium text-white' : 'text-night-200 hover:bg-night-800 hover:text-white'}`}
        >
            <Icon name={icon} />
            {label}
        </Link>
    );
}

function Toast() {
    const { flash } = usePage();
    const [hidden, setHidden] = useState(false);
    const message = flash?.toast;

    useEffect(() => {
        setHidden(false);
        const timer = setTimeout(() => setHidden(true), 6000);
        return () => clearTimeout(timer);
    }, [flash]);

    return (
        <div role="status" className="fixed right-4 bottom-4 left-4 z-40 sm:left-auto print:hidden">
            {typeof message === 'string' && !hidden && (
                <div className="flex items-start gap-3 rounded-lg border border-night-700 bg-night-900 px-4 py-3 text-sm text-white shadow-lg sm:max-w-md">
                    <Icon name="check" className="size-5 text-emerald-300" />
                    <p className="flex-1">{message}</p>
                    <button type="button" onClick={() => setHidden(true)} aria-label="Dismiss" className="rounded">
                        <Icon name="close" className="size-5 text-night-200 hover:text-white" />
                    </button>
                </div>
            )}
        </div>
    );
}

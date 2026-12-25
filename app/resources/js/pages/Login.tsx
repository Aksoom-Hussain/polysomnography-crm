import { Form, Head } from '@inertiajs/react';

import TextField from '../components/TextField';
import { Brand } from '../components/ui';

export default function Login() {
    return (
        <div className="grid min-h-screen bg-surface text-slate-900 lg:grid-cols-[1.2fr_1fr]">
            <Head title="Log in" />
            <div className="relative hidden flex-col justify-between overflow-hidden bg-night-900 p-10 text-white lg:flex">
                <Brand className="text-lg" />
                <Night />
                <p className="max-w-md text-sm text-night-200">
                    Overnight polysomnography and daytime MSLT recordings: scoring, review, reports and research
                    release.
                </p>
            </div>
            <main className="flex flex-col items-center justify-center p-6">
                <Form action="/login" method="post" className="w-full max-w-sm space-y-5 text-sm">
                    {({ errors, processing }) => (
                        <>
                            <Brand className="text-lg lg:hidden" />
                            <div>
                                <h1 className="text-2xl font-semibold tracking-tight">Log in</h1>
                                <p className="mt-1 text-slate-600">Access to patient data is logged.</p>
                            </div>
                            <TextField
                                label="Email"
                                name="email"
                                type="email"
                                autoComplete="username"
                                autoFocus
                                required
                                error={errors.email}
                            />
                            <TextField
                                label="Password"
                                name="password"
                                type="password"
                                autoComplete="current-password"
                                required
                                error={errors.password}
                            />
                            <button disabled={processing} className="btn btn-primary min-h-10 w-full">
                                {processing ? 'Logging in…' : 'Log in'}
                            </button>
                        </>
                    )}
                </Form>
            </main>
        </div>
    );
}

/** A normal night drawn as a hypnogram, bleeding off both edges. */
function Night() {
    const steps: [number, number][] = [
        [0, 0], [40, 2], [70, 3], [130, 4], [210, 3], [240, 1], [265, 3], [330, 4], [380, 3], [420, 1],
        [470, 0], [482, 3], [560, 1], [630, 2], [645, 3], [710, 1], [780, 0],
    ]; // prettier-ignore
    const y = (row: number) => 20 + row * 55;
    const line = steps.map(([x, row], i) => (i === 0 ? `M0 ${y(row)}` : `H${x}V${y(row)}`)).join('') + 'H800';

    return (
        <div className="-mx-10">
            <svg viewBox="0 0 800 260" className="w-full" aria-hidden="true">
                {[0, 1, 2, 3, 4].map((row) => (
                    <line key={row} x1={0} x2={800} y1={y(row)} y2={y(row)} className="stroke-night-800" />
                ))}
                <path d={`${line}V260H0Z`} className="fill-brand-500/15" />
                <path d={line} fill="none" strokeWidth={3} strokeLinejoin="round" className="stroke-brand-500" />
            </svg>
        </div>
    );
}

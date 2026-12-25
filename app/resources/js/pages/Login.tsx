import { Form, Head } from '@inertiajs/react';

export default function Login() {
    return (
        <div className="flex min-h-screen items-center justify-center bg-slate-50">
            <Head title="Log in" />
            <Form
                action="/login"
                method="post"
                className="w-80 space-y-4 rounded-lg border border-slate-200 bg-white p-6 shadow-sm"
            >
                {({ errors, processing }) => (
                    <>
                        <h1 className="text-lg font-semibold">PSG Manager</h1>
                        <p className="text-xs text-slate-500">Restricted system. Access to patient data is logged.</p>
                        <label className="block text-sm">
                            Email
                            <input
                                name="email"
                                type="email"
                                autoComplete="username"
                                required
                                className="mt-1 w-full rounded border border-slate-300 px-3 py-2"
                            />
                        </label>
                        {errors.email && <p className="text-sm text-red-600">{errors.email}</p>}
                        <label className="block text-sm">
                            Password
                            <input
                                name="password"
                                type="password"
                                autoComplete="current-password"
                                required
                                className="mt-1 w-full rounded border border-slate-300 px-3 py-2"
                            />
                        </label>
                        <button
                            disabled={processing}
                            className="w-full rounded bg-slate-900 py-2 text-sm text-white disabled:opacity-50"
                        >
                            Log in
                        </button>
                    </>
                )}
            </Form>
        </div>
    );
}

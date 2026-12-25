import { Form, Link, router } from '@inertiajs/react';

import RolesTable from '../../components/RolesTable';
import TextField from '../../components/TextField';
import AppLayout from '../../layouts/AppLayout';
import type { Account, Permission } from '../../types';

type Props = { user: Account; roles: string[]; permissions: Permission[]; canChangeAccess: boolean };

const card = 'rounded-lg border border-slate-200 bg-white p-4 text-sm';

export default function Edit({ user, roles, permissions, canChangeAccess }: Props) {
    const url = `/users/${user.id}`;

    const toggleSuspension = () => {
        if (user.suspended_at) {
            router.delete(`${url}/suspension`, { preserveScroll: true });
        } else if (confirm(`Suspend ${user.name}? They are signed out at once and cannot sign in again.`)) {
            router.post(`${url}/suspension`, {}, { preserveScroll: true });
        }
    };

    return (
        <AppLayout title={user.name}>
            <Link href="/users" className="text-sm text-blue-700 hover:underline">
                Users and roles
            </Link>
            <h1 className="mt-1 mb-4 text-xl font-semibold">
                {user.name}
                {user.suspended_at && (
                    <span className="ml-3 rounded bg-red-50 px-2 py-0.5 text-sm font-normal text-red-700">
                        Suspended {new Date(user.suspended_at).toLocaleDateString()}
                    </span>
                )}
            </h1>

            <div className="mb-8 grid items-start gap-6 md:grid-cols-2">
                <Form action={url} method="put" options={{ preserveScroll: true }} className={`space-y-3 ${card}`}>
                    {({ errors, processing }) => (
                        <>
                            <h2 className="text-base font-semibold">Account</h2>
                            <TextField label="Name" name="name" defaultValue={user.name} required error={errors.name} />
                            <TextField
                                label="Email, used to sign in"
                                name="email"
                                type="email"
                                defaultValue={user.email}
                                required
                                error={errors.email}
                            />
                            <TextField
                                label="Job title"
                                name="job_title"
                                defaultValue={user.job_title ?? ''}
                                error={errors.job_title}
                            />
                            <TextField
                                label="Department"
                                name="department"
                                defaultValue={user.department ?? ''}
                                error={errors.department}
                            />
                            {canChangeAccess ? (
                                <label className="block">
                                    Role
                                    <select
                                        name="role"
                                        defaultValue={user.role}
                                        className="mt-1 w-full rounded border border-slate-300 px-3 py-1.5 capitalize"
                                    >
                                        {roles.map((r) => (
                                            <option key={r} value={r}>
                                                {r}
                                            </option>
                                        ))}
                                    </select>
                                    {errors.role && <span className="text-red-700">{errors.role}</span>}
                                </label>
                            ) : (
                                <input type="hidden" name="role" value={user.role} />
                            )}
                            <button
                                disabled={processing}
                                className="rounded bg-slate-900 px-4 py-2 text-white disabled:opacity-50"
                            >
                                Save account
                            </button>
                        </>
                    )}
                </Form>

                {canChangeAccess ? (
                    <div className="grid gap-6">
                        <Form
                            action={`${url}/password`}
                            method="put"
                            resetOnSuccess
                            options={{ preserveScroll: true }}
                            className={`space-y-3 ${card}`}
                        >
                            {({ errors, processing }) => (
                                <>
                                    <h2 className="text-base font-semibold">Reset password</h2>
                                    <TextField
                                        label="Temporary password (12 characters or more)"
                                        name="password"
                                        type="password"
                                        autoComplete="new-password"
                                        minLength={12}
                                        required
                                        error={errors.password}
                                    />
                                    <p className="text-slate-500">
                                        This signs them out everywhere. Ask them to change it on their profile.
                                    </p>
                                    <button
                                        disabled={processing}
                                        className="rounded border border-slate-300 px-4 py-2 disabled:opacity-50"
                                    >
                                        Reset password
                                    </button>
                                </>
                            )}
                        </Form>
                        <section className={`space-y-3 ${card}`}>
                            <h2 className="text-base font-semibold">Access</h2>
                            <p className="text-slate-500">
                                {user.suspended_at
                                    ? 'This person cannot sign in. Their past work and audit entries are kept.'
                                    : 'Suspend an account when someone leaves. Their work and audit entries are kept.'}
                            </p>
                            <button
                                type="button"
                                onClick={toggleSuspension}
                                className={`rounded border px-4 py-2 ${user.suspended_at ? 'border-slate-300' : 'border-red-300 text-red-700'}`}
                            >
                                {user.suspended_at ? 'Restore account' : 'Suspend account'}
                            </button>
                        </section>
                    </div>
                ) : (
                    <p className={`text-slate-600 ${card}`}>
                        This is your own account. Another administrator has to change your role or suspend you. Change
                        your password on{' '}
                        <Link href="/profile" className="text-blue-700 hover:underline">
                            your profile
                        </Link>
                        .
                    </p>
                )}
            </div>

            <h2 className="mb-2 font-semibold">What each role can do</h2>
            <RolesTable permissions={permissions} roles={roles} />
        </AppLayout>
    );
}

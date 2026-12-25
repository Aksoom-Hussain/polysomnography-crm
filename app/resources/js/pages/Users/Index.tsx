import { Form, Link } from '@inertiajs/react';

import RolesTable from '../../components/RolesTable';
import TextField from '../../components/TextField';
import AppLayout from '../../layouts/AppLayout';
import type { Account, Permission } from '../../types';

type Props = { users: (Account & { last_login: string | null })[]; roles: string[]; permissions: Permission[] };

export default function Index({ users, roles, permissions }: Props) {
    return (
        <AppLayout title="Users and roles">
            <h1 className="mb-4 text-xl font-semibold">Users and roles</h1>
            <div className="mb-8 grid items-start gap-6 lg:grid-cols-[1fr_320px]">
                <div className="overflow-x-auto rounded-lg border border-slate-200 bg-white">
                    <table className="w-full text-sm">
                        <thead className="bg-slate-100 text-left text-slate-600">
                            <tr>
                                <th className="px-4 py-2">Name</th>
                                <th className="px-4 py-2">Email</th>
                                <th className="px-4 py-2">Role</th>
                                <th className="px-4 py-2">Status</th>
                                <th className="px-4 py-2">Last sign-in</th>
                            </tr>
                        </thead>
                        <tbody>
                            {users.map((u) => (
                                <tr key={u.id} className="border-t border-slate-100">
                                    <td className="px-4 py-2">
                                        <Link href={`/users/${u.id}/edit`} className="text-blue-700 hover:underline">
                                            {u.name}
                                        </Link>
                                        {(u.job_title || u.department) && (
                                            <span className="block text-xs text-slate-500">
                                                {[u.job_title, u.department].filter(Boolean).join(', ')}
                                            </span>
                                        )}
                                    </td>
                                    <td className="px-4 py-2">{u.email}</td>
                                    <td className="px-4 py-2 capitalize">{u.role}</td>
                                    <td className={`px-4 py-2 ${u.suspended_at ? 'text-red-700' : ''}`}>
                                        {u.suspended_at ? 'Suspended' : 'Active'}
                                    </td>
                                    <td className="px-4 py-2 whitespace-nowrap">
                                        {u.last_login ? new Date(u.last_login).toLocaleString() : 'Never'}
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>

                <Form
                    action="/users"
                    method="post"
                    resetOnSuccess
                    className="space-y-3 rounded-lg border border-slate-200 bg-white p-4 text-sm"
                >
                    {({ errors, processing }) => (
                        <>
                            <h2 className="font-semibold">Add user</h2>
                            <TextField label="Name" name="name" autoComplete="off" required error={errors.name} />
                            <TextField
                                label="Email"
                                name="email"
                                type="email"
                                autoComplete="off"
                                required
                                error={errors.email}
                            />
                            <TextField
                                label="Temporary password (12 characters or more)"
                                name="password"
                                type="password"
                                autoComplete="new-password"
                                minLength={12}
                                required
                                error={errors.password}
                            />
                            <label className="block">
                                Role
                                <select
                                    name="role"
                                    defaultValue="researcher"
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
                            <button
                                disabled={processing}
                                className="w-full rounded bg-slate-900 py-2 text-white disabled:opacity-50"
                            >
                                Create user
                            </button>
                        </>
                    )}
                </Form>
            </div>

            <h2 className="mb-2 font-semibold">What each role can do</h2>
            <RolesTable permissions={permissions} roles={roles} />
        </AppLayout>
    );
}

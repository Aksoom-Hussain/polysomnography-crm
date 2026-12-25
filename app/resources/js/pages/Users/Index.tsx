import { Form, Link } from '@inertiajs/react';

import RolesTable from '../../components/RolesTable';
import TextField from '../../components/TextField';
import { Avatar, Badge, PageHeader } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import type { Account, Permission } from '../../types';

type Props = { users: (Account & { last_login: string | null })[]; roles: string[]; permissions: Permission[] };

export default function Index({ users, roles, permissions }: Props) {
    return (
        <AppLayout title="Users and roles">
            <PageHeader title="Users and roles" description="Who can sign in, and what they can see and do." />
            <div className="mb-8 grid items-start gap-6 lg:grid-cols-[1fr_320px]">
                <div className="card overflow-x-auto">
                    <table className="data-table">
                        <thead>
                            <tr>
                                <th>Name</th>
                                <th>Email</th>
                                <th>Role</th>
                                <th>Status</th>
                                <th>Last sign-in</th>
                            </tr>
                        </thead>
                        <tbody>
                            {users.map((u) => (
                                <tr key={u.id}>
                                    <td>
                                        <span className="flex items-center gap-3">
                                            <Avatar name={u.name} />
                                            <span>
                                                <Link href={`/users/${u.id}/edit`} className="link">
                                                    {u.name}
                                                </Link>
                                                {(u.job_title || u.department) && (
                                                    <span className="block text-xs text-slate-600">
                                                        {[u.job_title, u.department].filter(Boolean).join(', ')}
                                                    </span>
                                                )}
                                            </span>
                                        </span>
                                    </td>
                                    <td>{u.email}</td>
                                    <td className="capitalize">{u.role}</td>
                                    <td>
                                        {u.suspended_at ? (
                                            <Badge tone="bad">Suspended</Badge>
                                        ) : (
                                            <Badge tone="good">Active</Badge>
                                        )}
                                    </td>
                                    <td className="whitespace-nowrap">
                                        {u.last_login ? new Date(u.last_login).toLocaleString() : 'Never'}
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>

                <Form action="/users" method="post" resetOnSuccess className="card space-y-3 p-4 text-sm">
                    {({ errors, processing }) => (
                        <>
                            <h2 className="text-base font-semibold">Add user</h2>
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
                            <label className="block font-medium text-slate-700">
                                Role
                                <select name="role" defaultValue="researcher" className="input mt-1 w-full capitalize">
                                    {roles.map((r) => (
                                        <option key={r} value={r}>
                                            {r}
                                        </option>
                                    ))}
                                </select>
                                {errors.role && <span className="text-red-700">{errors.role}</span>}
                            </label>
                            <button disabled={processing} className="btn btn-primary w-full">
                                Create user
                            </button>
                        </>
                    )}
                </Form>
            </div>

            <h2 className="mb-2 text-lg font-semibold">What each role can do</h2>
            <RolesTable permissions={permissions} roles={roles} />
        </AppLayout>
    );
}

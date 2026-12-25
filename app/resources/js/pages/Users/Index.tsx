import { Form } from '@inertiajs/react';

import AppLayout from '../../layouts/AppLayout';

type User = { id: number; name: string; email: string; role: string };

export default function Index({ users, roles }: { users: User[]; roles: string[] }) {
    return (
        <AppLayout title="Users">
            <h1 className="mb-4 text-xl font-semibold">Users</h1>
            <div className="grid gap-6 md:grid-cols-[1fr_320px]">
                <table className="h-fit w-full rounded-lg border border-slate-200 bg-white text-sm">
                    <thead className="bg-slate-100 text-left text-slate-600">
                        <tr>
                            <th className="px-4 py-2">Name</th>
                            <th className="px-4 py-2">Email</th>
                            <th className="px-4 py-2">Role</th>
                        </tr>
                    </thead>
                    <tbody>
                        {users.map((u) => (
                            <tr key={u.id} className="border-t border-slate-100">
                                <td className="px-4 py-2">{u.name}</td>
                                <td className="px-4 py-2">{u.email}</td>
                                <td className="px-4 py-2 uppercase">{u.role}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>

                <Form
                    action="/users"
                    method="post"
                    resetOnSuccess
                    className="space-y-3 rounded-lg border border-slate-200 bg-white p-4 text-sm"
                >
                    {({ errors, processing }) => (
                        <>
                            <h2 className="font-semibold">Add user</h2>
                            {(['name', 'email', 'password'] as const).map((field) => (
                                <label key={field} className="block capitalize">
                                    {field}
                                    <input
                                        name={field}
                                        type={field === 'password' ? 'password' : field === 'email' ? 'email' : 'text'}
                                        autoComplete={field === 'password' ? 'new-password' : 'off'}
                                        className="mt-1 w-full rounded border border-slate-300 px-3 py-1.5"
                                    />
                                    {errors[field] && <span className="text-red-600 normal-case">{errors[field]}</span>}
                                </label>
                            ))}
                            <label className="block">
                                Role
                                <select
                                    name="role"
                                    defaultValue="researcher"
                                    className="mt-1 w-full rounded border border-slate-300 px-3 py-1.5"
                                >
                                    {roles.map((r) => (
                                        <option key={r} value={r}>
                                            {r}
                                        </option>
                                    ))}
                                </select>
                                {errors.role && <span className="text-red-600">{errors.role}</span>}
                            </label>
                            <button
                                disabled={processing}
                                className="w-full rounded bg-slate-900 py-2 text-white disabled:opacity-50"
                            >
                                Create
                            </button>
                        </>
                    )}
                </Form>
            </div>
        </AppLayout>
    );
}

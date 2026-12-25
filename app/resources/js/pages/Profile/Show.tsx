import { Form } from '@inertiajs/react';

import ActivityList from '../../components/ActivityList';
import TextField from '../../components/TextField';
import { Badge, PageHeader } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import type { Account, AuditEntry, Permission } from '../../types';

type Props = { user: Account; permissions: Permission[]; activity: AuditEntry[] };

const card = 'card p-4 text-sm';
const button = 'btn btn-primary';

export default function Show({ user, permissions, activity }: Props) {
    return (
        <AppLayout title="My profile">
            <PageHeader
                title={user.name}
                badges={
                    <Badge tone="info">
                        <span className="capitalize">{user.role}</span>
                    </Badge>
                }
                description={`${user.email}, member since ${new Date(user.created_at).toLocaleDateString()}`}
            />

            <div className="grid items-start gap-6 md:grid-cols-2">
                <Form action="/profile" method="put" options={{ preserveScroll: true }} className={`space-y-3 ${card}`}>
                    {({ errors, processing }) => (
                        <>
                            <h2 className="text-base font-semibold">Your details</h2>
                            <TextField
                                label="Name"
                                name="name"
                                defaultValue={user.name}
                                autoComplete="name"
                                required
                                error={errors.name}
                            />
                            <TextField
                                label="Job title"
                                name="job_title"
                                defaultValue={user.job_title ?? ''}
                                autoComplete="organization-title"
                                error={errors.job_title}
                            />
                            <TextField
                                label="Department"
                                name="department"
                                defaultValue={user.department ?? ''}
                                error={errors.department}
                            />
                            <p className="text-slate-600">An administrator changes your email and role.</p>
                            <button disabled={processing} className={button}>
                                Save details
                            </button>
                        </>
                    )}
                </Form>

                <Form
                    action="/profile/password"
                    method="put"
                    resetOnSuccess
                    options={{ preserveScroll: true }}
                    className={`space-y-3 ${card}`}
                >
                    {({ errors, processing }) => (
                        <>
                            <h2 className="text-base font-semibold">Password</h2>
                            <TextField
                                label="Current password"
                                name="current_password"
                                type="password"
                                autoComplete="current-password"
                                required
                                error={errors.current_password}
                            />
                            <TextField
                                label="New password (12 characters or more)"
                                name="password"
                                type="password"
                                autoComplete="new-password"
                                minLength={12}
                                required
                                error={errors.password}
                            />
                            <TextField
                                label="New password again"
                                name="password_confirmation"
                                type="password"
                                autoComplete="new-password"
                                required
                            />
                            <p className="text-slate-600">Changing it signs you out on every other device.</p>
                            <button disabled={processing} className={button}>
                                Change password
                            </button>
                        </>
                    )}
                </Form>

                <section className={card}>
                    <h2 className="mb-2 text-base font-semibold">What your role can do</h2>
                    <ul className="list-disc space-y-1 pl-5">
                        {permissions
                            .filter((p) => p.allowed[user.role])
                            .map((p) => (
                                <li key={p.label}>{p.label}</li>
                            ))}
                    </ul>
                </section>

                <section className={card}>
                    <h2 className="mb-2 text-base font-semibold">Your recent activity</h2>
                    <ActivityList entries={activity} />
                </section>
            </div>
        </AppLayout>
    );
}

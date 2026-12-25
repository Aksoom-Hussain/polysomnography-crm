import { useState } from 'react';

import { Count, PageHeader } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import { auditAction, type AuditEntry } from '../../types';

export default function Index({ logs }: { logs: AuditEntry[] }) {
    const [search, setSearch] = useState('');
    const words = search.trim().toLowerCase();
    const shown = logs.filter((l) =>
        [l.user?.name ?? 'system', auditAction(l.action), l.action, l.study?.subject_code, l.target_user?.name, l.ip]
            .join(' ')
            .toLowerCase()
            .includes(words),
    );

    return (
        <AppLayout title="Audit log">
            <PageHeader
                title="Audit log"
                description="The latest 500 entries. The database refuses to change or delete any of them."
            />
            <section className="card overflow-hidden">
                <div className="flex flex-wrap items-center gap-3 border-b border-slate-200 p-3">
                    <input
                        type="search"
                        value={search}
                        onChange={(e) => setSearch(e.target.value)}
                        placeholder="Search person, action or study"
                        aria-label="Search the audit log"
                        className="input w-full sm:w-80"
                    />
                    <Count shown={shown.length} of={logs.length} />
                </div>
                <div className="overflow-x-auto">
                    <table className="data-table whitespace-nowrap">
                        <thead>
                            <tr>
                                <th>When</th>
                                <th>Who</th>
                                <th>Action</th>
                                <th>Study</th>
                                <th>Account</th>
                                <th>IP</th>
                            </tr>
                        </thead>
                        <tbody>
                            {shown.map((l) => (
                                <tr key={l.id}>
                                    <td className="tabular-nums">{new Date(l.created_at).toLocaleString()}</td>
                                    <td>
                                        {l.user?.name ?? 'System'}
                                        {l.user && <span className="ml-1 text-slate-600">({l.user.role})</span>}
                                    </td>
                                    <td title={l.action}>{auditAction(l.action)}</td>
                                    <td className="font-mono">{l.study?.subject_code ?? '—'}</td>
                                    <td>{l.target_user?.name ?? '—'}</td>
                                    <td className="tabular-nums">{l.ip ?? '—'}</td>
                                </tr>
                            ))}
                            {shown.length === 0 && (
                                <tr>
                                    <td colSpan={6} className="text-slate-600">
                                        No entry matches “{search}”.
                                    </td>
                                </tr>
                            )}
                        </tbody>
                    </table>
                </div>
            </section>
        </AppLayout>
    );
}

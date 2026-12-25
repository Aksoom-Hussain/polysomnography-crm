import AppLayout from '../../layouts/AppLayout';
import type { AuditEntry } from '../../types';

export default function Index({ logs }: { logs: AuditEntry[] }) {
    return (
        <AppLayout title="Audit log">
            <h1 className="mb-1 text-xl font-semibold">Audit log</h1>
            <p className="mb-4 text-sm text-slate-500">
                Latest 500 entries. Append-only: the database rejects edits and deletes.
            </p>
            <table className="w-full rounded-lg border border-slate-200 bg-white text-sm">
                <thead className="bg-slate-100 text-left text-slate-600">
                    <tr>
                        <th className="px-4 py-2">When</th>
                        <th className="px-4 py-2">Who</th>
                        <th className="px-4 py-2">Action</th>
                        <th className="px-4 py-2">Study</th>
                        <th className="px-4 py-2">Account</th>
                        <th className="px-4 py-2">IP</th>
                    </tr>
                </thead>
                <tbody>
                    {logs.map((l) => (
                        <tr key={l.id} className="border-t border-slate-100">
                            <td className="px-4 py-2 whitespace-nowrap">{new Date(l.created_at).toLocaleString()}</td>
                            <td className="px-4 py-2">{l.user ? `${l.user.name} (${l.user.role})` : 'system'}</td>
                            <td className="px-4 py-2 font-mono">{l.action}</td>
                            <td className="px-4 py-2 font-mono">{l.study?.subject_code ?? '—'}</td>
                            <td className="px-4 py-2">{l.target_user?.name ?? '—'}</td>
                            <td className="px-4 py-2">{l.ip ?? '—'}</td>
                        </tr>
                    ))}
                </tbody>
            </table>
        </AppLayout>
    );
}

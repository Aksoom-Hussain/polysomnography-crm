import { auditAction, type AuditEntry } from '../types';

export default function ActivityList({ entries, showWho = false }: { entries: AuditEntry[]; showWho?: boolean }) {
    if (entries.length === 0) return <p className="text-sm text-slate-500">Nothing recorded yet.</p>;

    return (
        <ul className="divide-y divide-slate-100 text-sm">
            {entries.map((e) => (
                <li key={e.id} className="flex flex-wrap items-baseline gap-x-3 py-1.5">
                    <span>
                        {showWho && <span className="font-medium">{e.user?.name ?? 'System'}: </span>}
                        {auditAction(e.action)}
                        {e.study && (
                            <span className="ml-1 font-mono text-xs text-slate-600">{e.study.subject_code}</span>
                        )}
                        {e.target_user && e.target_user.id !== e.user_id && (
                            <span className="ml-1 text-slate-600">({e.target_user.name})</span>
                        )}
                    </span>
                    <time dateTime={e.created_at} className="ml-auto text-xs whitespace-nowrap text-slate-500">
                        {new Date(e.created_at).toLocaleString()}
                    </time>
                </li>
            ))}
        </ul>
    );
}

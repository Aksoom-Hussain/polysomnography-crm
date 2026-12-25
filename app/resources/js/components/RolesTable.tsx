import type { Permission } from '../types';

export default function RolesTable({ permissions, roles }: { permissions: Permission[]; roles: string[] }) {
    return (
        <div className="overflow-x-auto rounded-lg border border-slate-200 bg-white">
            <table className="w-full text-sm">
                <thead className="bg-slate-100 text-slate-600">
                    <tr>
                        <th className="px-4 py-2 text-left">Permission</th>
                        {roles.map((r) => (
                            <th key={r} className="px-4 py-2 capitalize">
                                {r}
                            </th>
                        ))}
                    </tr>
                </thead>
                <tbody>
                    {permissions.map((p) => (
                        <tr key={p.label} className="border-t border-slate-100">
                            <th className="px-4 py-2 text-left font-normal">{p.label}</th>
                            {roles.map((r) => (
                                <td key={r} className="px-4 py-2 text-center">
                                    {p.allowed[r] ? (
                                        <span className="font-medium">Yes</span>
                                    ) : (
                                        <span className="text-slate-500">No</span>
                                    )}
                                </td>
                            ))}
                        </tr>
                    ))}
                </tbody>
            </table>
        </div>
    );
}

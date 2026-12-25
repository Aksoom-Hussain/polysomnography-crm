import { YesNo } from './ui';
import type { Permission } from '../types';

export default function RolesTable({ permissions, roles }: { permissions: Permission[]; roles: string[] }) {
    return (
        <div className="card overflow-x-auto">
            <table className="data-table">
                <thead>
                    <tr>
                        <th>Permission</th>
                        {roles.map((r) => (
                            <th key={r} className="text-center! capitalize">
                                {r}
                            </th>
                        ))}
                    </tr>
                </thead>
                <tbody>
                    {permissions.map((p) => (
                        <tr key={p.label}>
                            <th className="font-normal!">{p.label}</th>
                            {roles.map((r) => (
                                <td key={r} className="text-center">
                                    <YesNo value={p.allowed[r]} />
                                </td>
                            ))}
                        </tr>
                    ))}
                </tbody>
            </table>
        </div>
    );
}

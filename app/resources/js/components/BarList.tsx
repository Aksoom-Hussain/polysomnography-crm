export type Bar = { key: string; label: string; n: number };

/** One bar per row on a shared scale. With `of`, each bar is a share of that whole and shows its track. */
export default function BarList({ bars, of }: { bars: Bar[]; of?: number }) {
    const scale = of ?? Math.max(...bars.map((b) => b.n), 1);

    return (
        <ul className="grid grid-cols-[auto_1fr_auto] items-center gap-x-3 gap-y-2 text-sm">
            {bars.map((b) => {
                const share = scale > 0 ? Math.min(b.n / scale, 1) * 100 : 0;
                return (
                    <li
                        key={b.key}
                        className="group col-span-3 grid grid-cols-subgrid items-center"
                        title={of ? `${b.label}: ${b.n} of ${of} (${Math.round(share)}%)` : `${b.label}: ${b.n}`}
                    >
                        <span className="text-slate-700">{b.label}</span>
                        <span className={`h-3 overflow-hidden rounded-r ${of ? 'bg-brand-100' : ''}`}>
                            <span
                                className="block h-full rounded-r bg-brand-500 group-hover:bg-brand-700"
                                style={{ width: `${share}%` }}
                            />
                        </span>
                        <span className="text-right text-slate-900 tabular-nums">
                            {b.n}
                            {of != null && <span className="text-slate-500"> of {of}</span>}
                        </span>
                    </li>
                );
            })}
        </ul>
    );
}

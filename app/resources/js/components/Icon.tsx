const PATHS = {
    dashboard: 'M4 4h7v8H4zM13 4h7v5h-7zM13 12h7v8h-7zM4 15h7v5H4z',
    patients:
        'M9 11a3.5 3.5 0 1 0 0-7 3.5 3.5 0 0 0 0 7zM3 20c0-3.3 2.7-6 6-6s6 2.7 6 6M16 4.5a3.5 3.5 0 0 1 0 6M18 14.5c1.9 1 3 3 3 5.5',
    studies: 'M3 12h3l2-7 4 15 3-11 2 3h4',
    compare: 'M4 20h16M7 20v-6M12 20V5M17 20v-9',
    users: 'M12 3l7 3v5c0 4.6-3 8-7 10-4-2-7-5.400-7-10V6zM9 12l2 2 4-4',
    audit: 'M6 3h9l4 4v14H6zM14 3v5h5M9 12h7M9 16h7',
    logout: 'M14 4h5v16h-5M10 8l-4 4 4 4M6 12h9',
    menu: 'M4 7h16M4 12h16M4 17h16',
    close: 'M6 6l12 12M18 6L6 18',
    check: 'M5 12.500l4.500 4.500L19 7.500',
    alert: 'M12 4l9 16H3zM12 10v4M12 17v.010',
    back: 'M15 5l-7 7 7 7',
    next: 'M9 5l7 7-7 7',
    sun: 'M12 16a4 4 0 1 0 0-8 4 4 0 0 0 0 8zM12 2.500v2M12 19.500v2M2.500 12h2M19.500 12h2M5.300 5.300l1.400 1.400M17.300 17.300l1.400 1.400M5.300 18.700l1.400-1.400M17.300 6.700l1.400-1.400',
    moon: 'M20 14.500A8.500 8.500 0 0 1 9.500 4 8.500 8.500 0 1 0 20 14.500z',
    device: 'M4 5h16v11H4zM9 20h6M12 16v4',
    download: 'M12 4v11M7.500 11l4.500 4.500 4.500-4.500M4 20h16',
    print: 'M7 9V4h10v5M7 17H4v-7h16v7h-3M7 14h10v6H7z',
};

export type IconName = keyof typeof PATHS;

export default function Icon({ name, className = 'size-5' }: { name: IconName; className?: string }) {
    return (
        <svg
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth={1.75}
            strokeLinecap="round"
            strokeLinejoin="round"
            aria-hidden="true"
            className={`shrink-0 ${className}`}
        >
            <path d={PATHS[name]} />
        </svg>
    );
}

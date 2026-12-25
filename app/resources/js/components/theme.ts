import { useSyncExternalStore } from 'react';

export type ThemeChoice = 'system' | 'light' | 'dark';

const KEY = 'theme'; // also read by the inline script in resources/views/app.html
const system = window.matchMedia('(prefers-color-scheme: dark)');
const listeners = new Set<() => void>();

// Storage can be blocked; the choice then lasts until the page is reloaded.
let choice: ThemeChoice = 'system';
try {
    const saved = localStorage.getItem(KEY);
    if (saved === 'light' || saved === 'dark') choice = saved;
} catch {}

function apply() {
    const dark = choice === 'dark' || (choice === 'system' && system.matches);
    document.documentElement.dataset.theme = dark ? 'dark' : 'light';
    listeners.forEach((notify) => notify());
}

apply();
system.addEventListener('change', apply);

export function setTheme(next: ThemeChoice) {
    choice = next;
    try {
        localStorage.setItem(KEY, next);
    } catch {}
    apply();
}

function subscribe(notify: () => void) {
    listeners.add(notify);
    return () => {
        listeners.delete(notify);
    };
}

export const useThemeChoice = () => useSyncExternalStore(subscribe, () => choice);

/** What is on screen now; canvases need it, since they do not follow CSS. */
export const useThemeShown = () => useSyncExternalStore(subscribe, () => document.documentElement.dataset.theme);

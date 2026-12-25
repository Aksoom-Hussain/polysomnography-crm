import Icon, { type IconName } from './Icon';
import { setTheme, useThemeChoice, type ThemeChoice } from './theme';

const CHOICES: { value: ThemeChoice; label: string; icon: IconName }[] = [
    { value: 'light', label: 'Light', icon: 'sun' },
    { value: 'dark', label: 'Dark', icon: 'moon' },
    { value: 'system', label: 'Same as this device', icon: 'device' },
];

export default function ThemeSwitch() {
    const choice = useThemeChoice();

    return (
        <div role="group" aria-label="Theme" className="mx-3 mb-3 flex gap-1 rounded-md bg-night-800 p-1">
            {CHOICES.map((c) => (
                <button
                    key={c.value}
                    type="button"
                    title={c.label}
                    aria-label={c.label}
                    aria-pressed={choice === c.value}
                    onClick={() => setTheme(c.value)}
                    className={`flex flex-1 justify-center rounded py-1.5 ${choice === c.value ? 'bg-night-700 text-white' : 'text-night-200 hover:text-white'}`}
                >
                    <Icon name={c.icon} className="size-4" />
                </button>
            ))}
        </div>
    );
}

import { useTheme } from 'next-themes';

import { Button } from '@/components/ui/button';

export function ThemeToggle() {
    const { theme, setTheme } = useTheme();

    return (
        <div role="group" aria-label="Appearance" className="flex gap-2">
            {['light', 'dark', 'system'].map((t) => (
                <Button
                    key={t}
                    variant={theme === t ? 'default' : 'outline'}
                    aria-pressed={theme === t}
                    className="capitalize"
                    onClick={() => setTheme(t)}
                >
                    {t}
                </Button>
            ))}
        </div>
    );
}

import { Link } from '@inertiajs/react';

import { cn } from '@/lib/utils';

type Tab = { title: string; url: string };

/** What agents can call, and the provider keys and accounts that make it work. */
export const toolsTabs: Tab[] = [
    { title: 'Tools', url: '/tools' },
    { title: 'Providers', url: '/tools/providers' },
    { title: 'Apps', url: '/tools/apps' },
];

/** What may call them: your own code with a key, and agents that sign in. */
export const accessTabs: Tab[] = [
    { title: 'API keys', url: '/keys' },
    { title: 'Agents', url: '/keys/agents' },
];

/** The views of one page of the menu. */
export function PageTabs({ tabs, active }: { tabs: Tab[]; active: string }) {
    return (
        <nav aria-label={tabs.map(({ title }) => title).join(', ')} className="flex gap-6 border-b">
            {tabs.map(({ title, url }) => (
                <Link
                    key={url}
                    href={url}
                    aria-current={title === active ? 'page' : undefined}
                    className={cn(
                        '-mb-px border-b-2 py-2 text-sm font-medium',
                        title === active
                            ? 'border-foreground'
                            : 'border-transparent text-muted-foreground hover:text-foreground',
                    )}
                >
                    {title}
                </Link>
            ))}
        </nav>
    );
}

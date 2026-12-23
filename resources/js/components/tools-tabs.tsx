import { Link } from '@inertiajs/react';

import { cn } from '@/lib/utils';

const tabs = [
    { title: 'Tools', url: '/tools' },
    { title: 'Providers', url: '/tools/providers' },
    { title: 'Apps', url: '/tools/apps' },
] as const;

/** The views of the Tools page: what agents can call, and the provider keys and accounts that make it work. */
export function ToolsTabs({ active }: { active: (typeof tabs)[number]['title'] }) {
    return (
        <nav aria-label="Tools, providers and apps" className="flex gap-6 border-b">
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

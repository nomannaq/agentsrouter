import { Link } from '@inertiajs/react';
import { motion } from 'motion/react';

import { slide } from '@/components/motion';
import { cn } from '@/lib/utils';

type Tab = { title: string; url: string };

/** What agents can call with provider keys, and the accounts people sign in to for them. */
export const toolsTabs: Tab[] = [
    { title: 'Tools', url: '/tools' },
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
                        'relative -mb-px py-2 text-sm font-medium',
                        title !== active && 'text-muted-foreground hover:text-foreground',
                    )}
                >
                    {title}
                    {title === active && (
                        <motion.span
                            layoutId={`tab-${tabs[0].url}`}
                            transition={slide}
                            className="absolute inset-x-0 bottom-0 h-0.5 bg-foreground"
                        />
                    )}
                </Link>
            ))}
        </nav>
    );
}

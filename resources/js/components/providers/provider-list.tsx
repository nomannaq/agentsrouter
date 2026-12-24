import { Link } from '@inertiajs/react';
import { AltArrowRightIcon } from '@solar-icons/react/linear';
import { useId, useState } from 'react';

import { Reveal } from '@/components/motion';
import { RegionBadge } from '@/components/region-badge';
import { StatusBadge } from '@/components/status-badge';
import { type ListedTool, ToolIcon, ToolPrice } from '@/components/tools/tool';
import { cn } from '@/lib/utils';

import { KeyActions } from './dialogs';
import { ProviderLogo, type ProviderKey } from './provider';
import { type CatalogProvider, ProviderAccess } from './provider-access';

const keyStatuses = {
    unverified: { status: 'pending', label: 'Saved', detail: 'Not yet verified' },
    active: { status: 'active', label: 'Verified' },
    invalid: { status: 'declined', label: 'Rejected', detail: 'By provider' },
    disabled: { status: 'revoked', label: 'Disabled' },
} as const;

/** A provider with its tools and the workspace's key. Without `provider` it left the catalog, and only the key remains. */
export type ProviderRow = {
    id: string;
    name: string;
    provider?: CatalogProvider;
    tools: ListedTool[];
    saved?: ProviderKey;
};

/** Providers that open to show their tools. */
export function ProviderList({ rows, canManage }: { rows: ProviderRow[]; canManage: boolean }) {
    const id = useId();

    return (
        <section aria-labelledby={id} className="surface-frame bg-card">
            <h2 id={id} className="rounded-t-xl border-b bg-muted/50 px-3 py-2 text-sm font-medium">
                Providers <span className="font-normal text-muted-foreground tabular-nums">{rows.length}</span>
            </h2>
            <ul className="divide-y divide-border">
                {rows.map((row) => (
                    <ProviderItem key={row.id} row={row} canManage={canManage} />
                ))}
            </ul>
        </section>
    );
}

// The whole row opens the provider: the button covers it, and the action sits above the button.
function ProviderItem({ row, canManage }: { row: ProviderRow; canManage: boolean }) {
    const { id, name, provider, tools, saved } = row;
    const [open, setOpen] = useState(false);
    const listId = useId();
    const categories = [...new Set(tools.map(({ category }) => category.label))].sort();

    return (
        <li className="group">
            <div
                className={cn(
                    'relative grid min-w-0 grid-cols-[minmax(0,1fr)_auto] items-center gap-x-3 gap-y-2 p-3 sm:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_7rem]',
                    provider && 'hover:bg-muted/50',
                    !open && 'group-last:rounded-b-xl',
                )}
            >
                <div className="flex min-w-0 items-center gap-3">
                    <AltArrowRightIcon
                        aria-hidden
                        className={cn(
                            'size-4 shrink-0 text-muted-foreground transition-transform motion-reduce:transition-none',
                            open && 'rotate-90',
                            !provider && 'invisible',
                        )}
                    />
                    <ProviderLogo id={id} name={name} />
                    <div className="min-w-0">
                        <div className="flex flex-wrap items-center gap-x-2 gap-y-1 text-sm font-medium wrap-break-word">
                            {provider ? (
                                <button
                                    type="button"
                                    aria-expanded={open}
                                    aria-controls={open ? listId : undefined}
                                    onClick={() => setOpen(!open)}
                                    className="cursor-pointer text-left after:absolute after:inset-0"
                                >
                                    {name}
                                </button>
                            ) : (
                                name
                            )}
                            {provider && <RegionBadge region={provider.data_region} />}
                        </div>
                        <p className="text-xs text-muted-foreground">
                            {provider
                                ? `${tools.length} ${tools.length === 1 ? 'tool' : 'tools'} · ${categories.join(', ')}`
                                : 'No longer available'}
                        </p>
                    </div>
                </div>
                <div className="order-last col-span-2 flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-muted-foreground empty:hidden sm:order-none sm:col-span-1 sm:empty:block">
                    {saved && <KeyStatus saved={saved} />}
                </div>
                <div className="relative justify-self-end">
                    {saved && canManage ? (
                        <KeyActions saved={saved} provider={provider} />
                    ) : (
                        provider && !saved && <ProviderAccess provider={provider} canManage={canManage} />
                    )}
                </div>
            </div>
            <Reveal show={open}>
                <ul id={listId} aria-label={`${name} tools`} className="divide-y divide-border border-t bg-muted/30">
                    {tools.map((tool) => (
                        <li
                            key={tool.id}
                            className="relative grid gap-x-4 gap-y-1 py-2.5 ps-10 pe-3 hover:bg-muted/50 sm:grid-cols-[minmax(0,1fr)_auto] sm:items-center"
                        >
                            <div className="flex min-w-0 items-center gap-3">
                                <ToolIcon tool={tool} />
                                <div className="grid min-w-0 gap-0.5">
                                    <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
                                        <Link
                                            href={`/tools/${id}/${tool.id}`}
                                            className="text-sm font-medium after:absolute after:inset-0"
                                        >
                                            {tool.name}
                                        </Link>
                                        {categories.length > 1 && (
                                            <span className="text-xs text-muted-foreground">{tool.category.label}</span>
                                        )}
                                    </div>
                                    <p className="text-sm text-muted-foreground">{tool.description}</p>
                                </div>
                            </div>
                            {/* On a phone the price goes below, in line with the name. */}
                            <div className="ps-11 sm:ps-0">
                                <ToolPrice tool={tool} />
                            </div>
                        </li>
                    ))}
                </ul>
            </Reveal>
        </li>
    );
}

function KeyStatus({ saved }: { saved: ProviderKey }) {
    const state = keyStatuses[saved.state];

    return (
        <>
            <StatusBadge status={state.status} label={state.label} />
            {saved.checking ? (
                <span>Checking with the provider…</span>
            ) : saved.state === 'unverified' && saved.verified_at ? (
                <span>Worked before, confirmed on the next call</span>
            ) : (
                'detail' in state && <span>{state.detail}</span>
            )}
            <span>{saved.last_used_at ? `Last used ${formatLastUsed(saved.last_used_at)}` : 'Never used'}</span>
            {saved.hint && (
                <span>
                    Key <span className="font-mono">{saved.hint}</span>
                </span>
            )}
        </>
    );
}

const relativeTime = new Intl.RelativeTimeFormat(undefined, { style: 'short' });

function formatLastUsed(value: string) {
    const minutes = Math.max(0, Math.floor((Date.now() - new Date(value).getTime()) / 60_000));
    if (minutes === 0) return 'just now';
    if (minutes < 60) return relativeTime.format(-minutes, 'minute');
    if (minutes < 1440) return relativeTime.format(-Math.floor(minutes / 60), 'hour');
    return relativeTime.format(-Math.floor(minutes / 1440), 'day');
}

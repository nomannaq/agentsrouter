import { useId } from 'react';

import { LayersIcon } from '@/components/icons';
import { RegionBadge } from '@/components/region-badge';
import { StatusBadge } from '@/components/status-badge';
import { categoryNames, countTools, type ListedTool } from '@/components/tools/tool';
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip';
import { cn } from '@/lib/utils';

import { KeyActions } from './dialogs';
import { ProviderLogo, type ProviderKey } from './provider';
import { type CatalogProvider, ProviderAccess } from './provider-access';

const keyStatuses = {
    unverified: { status: 'pending', label: 'Saved', detail: 'Not yet verified' },
    active: { status: 'active', label: 'Verified' },
    invalid: { status: 'declined', label: 'Rejected', detail: 'By provider' },
    disabled: { status: 'disabled', label: 'Disabled' },
} as const;

/** A provider with its tools and the workspace's key. Without `provider` it left the catalog, and only the key remains. */
export type ProviderRow = {
    id: string;
    name: string;
    provider?: CatalogProvider;
    tools: ListedTool[];
    saved?: ProviderKey;
};

/** The id of a provider's row, which the panel grows out of. */
export const providerRowId = (id: string) => `provider-${id}`;

// The heading row and the providers share these columns.
const columns =
    'grid min-w-0 grid-cols-[minmax(0,1fr)_auto] items-center gap-x-3 gap-y-2 px-3 sm:grid-cols-[minmax(0,1fr)_minmax(0,14rem)_7rem]';

/** Providers that open in a panel to show their tools. */
export function ProviderList({
    rows,
    canManage,
    onOpen,
}: {
    rows: ProviderRow[];
    canManage: boolean;
    onOpen: (id: string) => void;
}) {
    const id = useId();

    return (
        <section aria-labelledby={id} className="surface-frame bg-card">
            <div className={cn(columns, 'border-b bg-muted/50 py-2')}>
                <h2 id={id} className="text-sm font-medium">
                    Providers <span className="font-normal text-muted-foreground tabular-nums">{rows.length}</span>
                </h2>
                <span aria-hidden className="hidden text-xs text-muted-foreground sm:block">
                    Access
                </span>
            </div>
            <ul className="divide-y divide-border">
                {rows.map((row) => (
                    <ProviderItem key={row.id} row={row} canManage={canManage} onOpen={onOpen} />
                ))}
            </ul>
        </section>
    );
}

// The whole row opens the provider: the button covers it, and the action sits above the button.
function ProviderItem({
    row: { id, name, provider, tools, saved },
    canManage,
    onOpen,
}: {
    row: ProviderRow;
    canManage: boolean;
    onOpen: (id: string) => void;
}) {
    return (
        <li id={providerRowId(id)} className={cn(columns, 'relative py-3', provider && 'hover:bg-muted/50')}>
            <div className="flex min-w-0 items-center gap-3">
                <ProviderLogo id={id} name={name} />
                <div className="min-w-0">
                    <div className="flex flex-wrap items-center gap-x-2 gap-y-1 text-sm font-medium wrap-break-word">
                        {provider ? (
                            <button
                                type="button"
                                aria-haspopup="dialog"
                                onClick={() => onOpen(id)}
                                className="flex cursor-pointer items-center gap-2 text-left after:absolute after:inset-0"
                            >
                                {name}
                                <ToolCount tools={tools} />
                            </button>
                        ) : (
                            name
                        )}
                        {provider && <RegionBadge region={provider.data_region} />}
                    </div>
                    <p className="text-xs text-muted-foreground">
                        {provider ? categoryNames(tools) : 'No longer available'}
                    </p>
                </div>
            </div>
            {/* On a phone only a saved key gets this line: Connect already says that something is needed. */}
            <div
                className={cn(
                    'order-last col-span-2 flex-wrap items-center gap-x-2 gap-y-1 text-xs text-muted-foreground sm:order-none sm:col-span-1 sm:flex',
                    saved ? 'flex' : 'hidden',
                )}
            >
                {saved ? <KeyStatus saved={saved} /> : provider?.uses_account ? 'Your account' : 'Your own key'}
            </div>
            <div className="relative justify-self-end">
                {saved && canManage ? (
                    <KeyActions saved={saved} provider={provider} />
                ) : (
                    provider && !saved && <ProviderAccess provider={provider} canManage={canManage} />
                )}
            </div>
        </li>
    );
}

// Part of the row's button, so a click on it opens the provider too.
function ToolCount({ tools }: { tools: ListedTool[] }) {
    return (
        <Tooltip>
            <TooltipTrigger
                render={
                    <span className="relative z-10 inline-flex items-center gap-1 rounded-md px-1.5 py-0.5 text-xs font-normal text-muted-foreground tabular-nums hover:bg-muted hover:text-foreground" />
                }
            >
                <LayersIcon aria-hidden />
                <span aria-hidden>{tools.length}</span>
                <span className="sr-only">{countTools(tools)}</span>
            </TooltipTrigger>
            <TooltipContent>{countTools(tools)}</TooltipContent>
        </Tooltip>
    );
}

/** The state of a saved key. In full it also says when it was used and how it starts. */
export function KeyStatus({ saved, full = false }: { saved: ProviderKey; full?: boolean }) {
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
            {full && (
                <>
                    <span>{saved.last_used_at ? `Last used ${formatLastUsed(saved.last_used_at)}` : 'Never used'}</span>
                    {saved.hint && (
                        <span>
                            Key <span className="font-mono">{saved.hint}</span>
                        </span>
                    )}
                </>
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

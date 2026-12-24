import { usePage } from '@inertiajs/react';
import { Grid2x2Icon, ListIcon } from '@solar-icons/react/linear';
import { useState } from 'react';

import { CategoryFilter } from '@/components/category-filter';
import { EmptyState } from '@/components/empty-state';
import { Connect, KeyActions, RequestProvider } from '@/components/providers/dialogs';
import { ProviderLogo, type Provider, type ProviderKey } from '@/components/providers/provider';
import { useKeyCheckPoll } from '@/components/providers/provider-access';
import { RegionBadge } from '@/components/region-badge';
import { StatusBadge } from '@/components/status-badge';
import { PageTabs, toolsTabs } from '@/components/page-tabs';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { cn } from '@/lib/utils';

const keyStatuses = {
    unverified: { status: 'pending', label: 'Saved', detail: 'Not yet verified' },
    active: { status: 'active', label: 'Verified' },
    invalid: { status: 'declined', label: 'Rejected', detail: 'By provider' },
    disabled: { status: 'revoked', label: 'Disabled' },
} as const;

type Props = { keys: ProviderKey[]; providers: Provider[]; can_manage: boolean };
type ProviderRow = { id: string; name: string; provider?: Provider; saved?: ProviderKey };

const relativeTime = new Intl.RelativeTimeFormat(undefined, { style: 'short' });

function formatLastUsed(value: string) {
    const minutes = Math.max(0, Math.floor((Date.now() - new Date(value).getTime()) / 60_000));
    if (minutes === 0) return 'just now';
    if (minutes < 60) return relativeTime.format(-minutes, 'minute');
    if (minutes < 1440) return relativeTime.format(-Math.floor(minutes / 60), 'hour');
    return relativeTime.format(-Math.floor(minutes / 1440), 'day');
}

export default function Providers({ keys, providers, can_manage }: Props) {
    const { flash } = usePage();
    const checking = keys.some((saved) => saved.checking);
    useKeyCheckPoll(checking, 'keys');
    const [query, setQuery] = useState('');
    const [grid, setGrid] = useState(false);
    const [category, setCategory] = useState('');
    const rows = new Map<string, ProviderRow>(
        providers.map((provider) => [provider.id, { id: provider.id, name: provider.name, provider }]),
    );
    for (const saved of keys) {
        const id = saved.provider_id;
        const provider = rows.get(id)?.provider;
        rows.set(id, { id, name: provider?.name ?? saved.provider_name, provider, saved });
    }

    // Each category with how many listed providers have a tool in it, most common first.
    const categories = new Map<string, { label: string; count: number }>();
    for (const { provider } of rows.values()) {
        for (const { value, label } of provider?.categories ?? []) {
            categories.set(value, { label, count: (categories.get(value)?.count ?? 0) + 1 });
        }
    }
    const categoryList = [...categories.entries()]
        .map(([value, { label, count }]) => ({ value, label, count }))
        .sort((a, b) => b.count - a.count || a.label.localeCompare(b.label));

    const search = query.trim().toLocaleLowerCase();
    const matches = [...rows.values()]
        .filter(({ name }) => name.toLocaleLowerCase().includes(search))
        .filter(({ provider }) => !category || provider?.categories.some(({ value }) => value === category))
        .sort((a, b) => Number(Boolean(b.saved)) - Number(Boolean(a.saved)) || a.name.localeCompare(b.name));

    return (
        <>
            <PageTabs tabs={toolsTabs} active="Providers" />
            {typeof flash.error === 'string' && (
                <p role="alert" className="rounded-lg border px-3 py-2 text-sm text-destructive">
                    {flash.error}
                </p>
            )}
            {rows.size === 0 ? (
                <EmptyState
                    title="No providers accept your own key yet"
                    description="When a provider allows it, you can connect your own key here and calls will run on your account."
                >
                    <RequestProvider variant="default" />
                </EmptyState>
            ) : (
                <>
                    <div className="dashboard-toolbar">
                        <p aria-live="polite" className="text-sm text-muted-foreground">
                            {matches.length} {matches.length === 1 ? 'provider' : 'providers'}
                        </p>
                        <div className="flex flex-wrap items-center gap-2">
                            <Input
                                type="search"
                                aria-label="Search providers"
                                placeholder="Search providers"
                                value={query}
                                onChange={(event) => setQuery(event.target.value)}
                                className="w-full sm:w-56"
                            />
                            <div role="group" aria-label="Provider view" className="flex gap-1">
                                <Button
                                    variant={grid ? 'outline' : 'secondary'}
                                    size="icon"
                                    aria-label="List view"
                                    aria-pressed={!grid}
                                    onClick={() => setGrid(false)}
                                >
                                    <ListIcon aria-hidden />
                                </Button>
                                <Button
                                    variant={grid ? 'secondary' : 'outline'}
                                    size="icon"
                                    aria-label="Grid view"
                                    aria-pressed={grid}
                                    onClick={() => setGrid(true)}
                                >
                                    <Grid2x2Icon aria-hidden />
                                </Button>
                            </div>
                            <RequestProvider />
                        </div>
                    </div>
                    {categoryList.length > 1 && (
                        <CategoryFilter
                            categories={categoryList}
                            total={rows.size}
                            selected={category}
                            onSelect={setCategory}
                        />
                    )}
                    {matches.length === 0 ? (
                        <EmptyState
                            title={
                                query.trim()
                                    ? `No providers match “${query.trim()}”`
                                    : 'No providers in this category yet'
                            }
                        >
                            <RequestProvider />
                        </EmptyState>
                    ) : (
                        <ul
                            className={
                                grid
                                    ? 'grid gap-4 sm:grid-cols-2 lg:grid-cols-3 2xl:grid-cols-4'
                                    : 'surface-frame divide-y divide-border bg-card'
                            }
                        >
                            {matches.map((row) => (
                                <ProviderItem key={row.id} row={row} grid={grid} canManage={can_manage} />
                            ))}
                        </ul>
                    )}
                </>
            )}
        </>
    );
}

function ProviderItem({ row, grid, canManage }: { row: ProviderRow; grid: boolean; canManage: boolean }) {
    const { id, name, provider, saved } = row;
    const state = saved && keyStatuses[saved.state];

    return (
        <li
            className={cn(
                'grid min-w-0 items-center gap-x-3 gap-y-2 p-3',
                grid
                    ? 'surface-frame grid-cols-[minmax(0,1fr)_auto] bg-card'
                    : 'grid-cols-[minmax(0,1fr)_auto] sm:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_6rem]',
            )}
        >
            <div className={cn('flex min-w-0 items-center gap-3', grid && 'col-span-2')}>
                <ProviderLogo id={id} name={name} />
                <div className="min-w-0">
                    <div className="flex flex-wrap items-center gap-x-2 gap-y-1 text-sm font-medium wrap-break-word">
                        {name}
                        {provider && <RegionBadge region={provider.data_region} />}
                    </div>
                    <div className="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-muted-foreground">
                        {provider ? (
                            <span>
                                {[
                                    `${provider.tool_count} ${provider.tool_count === 1 ? 'tool' : 'tools'}`,
                                    provider.categories.map(({ label }) => label).join(', '),
                                ]
                                    .filter(Boolean)
                                    .join(' · ')}
                            </span>
                        ) : (
                            'No longer available'
                        )}
                    </div>
                </div>
            </div>
            <div
                className={cn(
                    'flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-muted-foreground',
                    !grid && 'order-last col-span-2 sm:order-none sm:col-span-1',
                )}
            >
                {saved && state ? (
                    <>
                        <StatusBadge status={state.status} label={state.label} />
                        {saved.checking ? (
                            <span>Checking with the provider…</span>
                        ) : saved.state === 'unverified' && saved.verified_at ? (
                            <span>Worked before, confirmed on the next call</span>
                        ) : (
                            'detail' in state && <span>{state.detail}</span>
                        )}
                        {saved.last_used_at ? (
                            <span>Last used {formatLastUsed(saved.last_used_at)}</span>
                        ) : (
                            <span>Never used</span>
                        )}
                        {saved.hint && (
                            <span>
                                Key <span className="font-mono">{saved.hint}</span>
                            </span>
                        )}
                    </>
                ) : (
                    'Not connected'
                )}
            </div>
            {canManage && (
                <div className="justify-self-end">
                    {saved ? (
                        <KeyActions saved={saved} provider={provider} />
                    ) : (
                        provider && <Connect provider={provider} />
                    )}
                </div>
            )}
        </li>
    );
}

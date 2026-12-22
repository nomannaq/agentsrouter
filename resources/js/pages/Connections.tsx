import { usePage, usePoll } from '@inertiajs/react';
import {
    Buildings2Icon,
    CameraIcon,
    Cart3Icon,
    ChartSquareIcon,
    ChatRoundDotsIcon,
    CodeIcon,
    Grid2x2Icon,
    LetterIcon,
    ListIcon,
    MagnifierIcon,
    MapPointIcon,
    PhoneIcon,
    UsersGroupRoundedIcon,
    WidgetIcon,
} from '@solar-icons/react/linear';
import { useEffect, useState } from 'react';

import { Connect, ConnectionActions, RequestProvider } from '@/components/connections/dialogs';
import { ProviderLogo, type Connection, type Provider } from '@/components/connections/provider';
import { EmptyState } from '@/components/empty-state';
import { StatusBadge } from '@/components/status-badge';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { cn } from '@/lib/utils';

const connectionStatuses = {
    unverified: { status: 'pending', label: 'Saved', detail: 'Not yet verified' },
    active: { status: 'active', label: 'Verified' },
    invalid: { status: 'declined', label: 'Rejected', detail: 'By provider' },
    disabled: { status: 'revoked', label: 'Disabled' },
} as const;

type Props = { connections: Connection[]; providers: Provider[]; can_manage: boolean };
type ProviderRow = { id: string; name: string; provider?: Provider; connection?: Connection };

const relativeTime = new Intl.RelativeTimeFormat(undefined, { style: 'short' });

function formatLastUsed(value: string) {
    const minutes = Math.max(0, Math.floor((Date.now() - new Date(value).getTime()) / 60_000));
    if (minutes === 0) return 'just now';
    if (minutes < 60) return relativeTime.format(-minutes, 'minute');
    if (minutes < 1440) return relativeTime.format(-Math.floor(minutes / 60), 'hour');
    return relativeTime.format(-Math.floor(minutes / 1440), 'day');
}

export default function Connections({ connections, providers, can_manage }: Props) {
    const { flash } = usePage();
    const checking = connections.some((connection) => connection.checking);
    const { start, stop } = usePoll(3000, { only: ['connections'] }, { autoStart: false });
    useEffect(() => (checking ? start() : stop()), [checking, start, stop]);
    const [query, setQuery] = useState('');
    const [grid, setGrid] = useState(false);
    const [category, setCategory] = useState('');
    const rows = new Map<string, ProviderRow>(
        providers.map((provider) => [provider.id, { id: provider.id, name: provider.name, provider }]),
    );
    for (const connection of connections) {
        const id = connection.provider_id;
        const provider = rows.get(id)?.provider;
        rows.set(id, { id, name: provider?.name ?? connection.provider_name, provider, connection });
    }

    // Each category with how many listed providers have a tool in it, most common first.
    const categories = new Map<string, { label: string; count: number }>();
    for (const { provider } of rows.values()) {
        for (const { value, label } of provider?.categories ?? []) {
            categories.set(value, { label, count: (categories.get(value)?.count ?? 0) + 1 });
        }
    }
    const categoryList = [...categories.entries()].sort(
        ([, a], [, b]) => b.count - a.count || a.label.localeCompare(b.label),
    );

    const search = query.trim().toLocaleLowerCase();
    const matches = [...rows.values()]
        .filter(({ name }) => name.toLocaleLowerCase().includes(search))
        .filter(({ provider }) => !category || provider?.categories.some(({ value }) => value === category))
        .sort((a, b) => Number(Boolean(b.connection)) - Number(Boolean(a.connection)) || a.name.localeCompare(b.name));

    return (
        <>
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
                        <div role="group" aria-label="Filter by category" className="flex flex-wrap gap-2">
                            <CategoryButton
                                icon={WidgetIcon}
                                label="All"
                                count={rows.size}
                                selected={!category}
                                onClick={() => setCategory('')}
                            />
                            {categoryList.map(([value, { label, count }]) => (
                                <CategoryButton
                                    key={value}
                                    icon={categoryIcons[value]}
                                    label={label}
                                    count={count}
                                    selected={category === value}
                                    onClick={() => setCategory(category === value ? '' : value)}
                                />
                            ))}
                        </div>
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
    const { id, name, provider, connection } = row;
    const state = connection && connectionStatuses[connection.state];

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
                    <div className="text-sm font-medium wrap-break-word">{name}</div>
                    <div className="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-muted-foreground">
                        {provider ? (
                            <>
                                <span>
                                    {provider.tool_count} {provider.tool_count === 1 ? 'tool' : 'tools'}
                                </span>
                                {provider.data_region === 'eu' && <span>· EU</span>}
                                {provider.categories.length > 0 && (
                                    <span>· {provider.categories.map(({ label }) => label).join(', ')}</span>
                                )}
                            </>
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
                {connection && state ? (
                    <>
                        <StatusBadge status={state.status} label={state.label} />
                        {connection.checking ? (
                            <span>Checking with the provider…</span>
                        ) : (
                            'detail' in state && <span>{state.detail}</span>
                        )}
                        {connection.last_used_at ? (
                            <span>Last used {formatLastUsed(connection.last_used_at)}</span>
                        ) : (
                            <span>Never used</span>
                        )}
                        {connection.hint && <span className="font-mono">{connection.hint}</span>}
                    </>
                ) : (
                    'Not connected'
                )}
            </div>
            {canManage && (
                <div className="justify-self-end">
                    {connection ? (
                        <ConnectionActions connection={connection} provider={provider} />
                    ) : (
                        provider && <Connect provider={provider} />
                    )}
                </div>
            )}
        </li>
    );
}

// Keyed by catalog.Category; a category without an entry shows no icon.
const categoryIcons: Record<string, typeof MagnifierIcon> = {
    search: MagnifierIcon,
    scraping: CodeIcon,
    screenshots: CameraIcon,
    people: UsersGroupRoundedIcon,
    'email-verification': LetterIcon,
    phone: PhoneIcon,
    companies: Buildings2Icon,
    ecommerce: Cart3Icon,
    social: ChatRoundDotsIcon,
    finance: ChartSquareIcon,
    location: MapPointIcon,
};

function CategoryButton({
    icon: Icon,
    label,
    count,
    selected,
    onClick,
}: {
    icon?: typeof MagnifierIcon;
    label: string;
    count: number;
    selected: boolean;
    onClick: () => void;
}) {
    return (
        <Button variant={selected ? 'secondary' : 'outline'} size="sm" aria-pressed={selected} onClick={onClick}>
            {Icon && <Icon data-icon="inline-start" />}
            {label}
            <span className="text-muted-foreground tabular-nums">{count}</span>
        </Button>
    );
}

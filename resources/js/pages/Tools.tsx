import { router, usePage } from '@inertiajs/react';
import { useEffect, useId, useRef, useState } from 'react';

import { CategoryFilter, type CountedCategory } from '@/components/category-filter';
import { PlugIcon } from '@/components/icons';
import { FillIcon } from '@/components/motion';
import { RequestProvider } from '@/components/providers/dialogs';
import { ProviderLogo, type ProviderKey } from '@/components/providers/provider';
import { type CatalogProvider, ProviderAccess, useKeyCheckPoll } from '@/components/providers/provider-access';
import { ProviderList, type ProviderRow, providerRowId } from '@/components/providers/provider-list';
import { ProviderPanel } from '@/components/providers/provider-panel';
import { EmptyState } from '@/components/empty-state';
import { EuFlag, RegionBadge } from '@/components/region-badge';
import { PageTabs, toolsTabs } from '@/components/page-tabs';
import { countTools, type ListedTool, ToolLink, ToolPrice } from '@/components/tools/tool';
import type { ShownTool } from '@/components/tools/tool-details';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { cn } from '@/lib/utils';

/** provider and tool are what the panel shows, and empty when it is closed. They don't narrow the list. */
type Filters = { q: string; category: string; connected: boolean; eu: boolean; provider: string; tool: string };

type Props = {
    /** The open tool. Null when none is. */
    tool: ShownTool | null;
    tools: ListedTool[];
    /** How many tools match when no category is chosen. */
    total: number;
    categories: CountedCategory[];
    providers: Record<string, CatalogProvider>;
    /** The saved provider keys, also of providers that left the catalog. */
    keys: ProviderKey[];
    filters: Filters;
    can_manage: boolean;
};

// The filters and what is open live in the URL, so a view can be shared and survives a reload.
function visit({ q, category, connected, eu, provider, tool }: Filters) {
    router.get(
        '/tools',
        // One letter is never searched for, so show everything until there are two.
        {
            ...(q.trim().length > 1 && { q }),
            ...(category && { category }),
            ...(connected && { connected: 'true' }),
            ...(eu && { eu: 'true' }),
            ...(provider && { provider }),
            ...(tool && { tool }),
        },
        {
            preserveState: true,
            preserveScroll: true,
            replace: true,
            only: ['tool', 'tools', 'total', 'categories', 'filters'],
        },
    );
}

export default function Tools({ tool, tools, total, categories, providers, keys, filters, can_manage }: Props) {
    const { flash } = usePage();
    // What was chosen last. The props lag behind it until the server answers.
    const [chosen, setChosen] = useState(filters);
    const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
    useEffect(() => {
        const cancel = () => clearTimeout(timer.current);
        // A search still waiting would cancel the page someone just clicked. Polling is async and may go on.
        const off = router.on('before', ({ detail: { visit } }) => {
            if (!visit.async) cancel();
        });
        return () => {
            off();
            cancel();
        };
    }, []);
    useKeyCheckPoll(
        Object.values(providers).some((provider) => provider.checking),
        'providers',
        'keys',
    );

    function change(next: Partial<Filters>, delay = 0) {
        // A filter changes the list, so what was open doesn't come back with it.
        const all = { ...chosen, provider: '', tool: '', ...next };
        setChosen(all);
        clearTimeout(timer.current);
        timer.current = setTimeout(() => visit(all), delay);
    }

    // Without a search or category, people look around by provider. With one they compare tools, best match first.
    const browsing = !filters.q.trim() && !filters.category;
    const rows = browsing ? providerRows(tools, providers, keys, filters) : [];

    // The panel opens at once with what the list knows. The rest of a tool follows from the server.
    function openPanel() {
        const provider = providers[chosen.provider];
        const row = rows.find(({ id }) => id === chosen.provider);
        const isChosen = ({ provider_id, id }: ListedTool) => provider_id === chosen.provider && id === chosen.tool;
        const details = tool && isChosen(tool) ? tool : undefined;
        const listed = details ?? tools.find(isChosen);
        if (!provider || !(row || listed)) return null;

        return {
            provider,
            saved: keys.find(({ provider_id }) => provider_id === chosen.provider),
            tools: row?.tools,
            tool: listed,
            details,
            from: row || !listed ? providerRowId(chosen.provider) : toolRowId(listed),
        };
    }
    const openTool = (opened: ListedTool) => change({ provider: opened.provider_id, tool: opened.id });

    return (
        <>
            <PageTabs tabs={toolsTabs} active="Tools" />
            {typeof flash.error === 'string' && (
                <p role="alert" className="rounded-lg border px-3 py-2 text-sm text-destructive">
                    {flash.error}
                </p>
            )}
            <div className="dashboard-toolbar">
                <p className="max-w-prose text-sm text-muted-foreground">
                    Calls use your own provider keys and accounts, so each provider bills you. The prices here count
                    against your budgets.
                    {!can_manage && ' Ask an owner or admin of this workspace to connect a provider.'}
                </p>
                <RequestProvider />
            </div>
            <div className="grid gap-3">
                <div className="dashboard-toolbar">
                    <Input
                        type="search"
                        aria-label="Search tools"
                        placeholder="Search tools"
                        maxLength={200}
                        value={chosen.q}
                        onChange={(event) => change({ q: event.target.value }, 250)}
                        className="w-full sm:w-80"
                    />
                    <div role="group" aria-label="Narrow the list" className="flex flex-wrap gap-2">
                        <Button
                            variant={chosen.eu ? 'secondary' : 'outline'}
                            aria-pressed={chosen.eu}
                            onClick={() => change({ eu: !chosen.eu })}
                        >
                            <span data-icon="inline-start" aria-hidden>
                                <EuFlag />
                            </span>
                            EU data only
                        </Button>
                        <Button
                            variant={chosen.connected ? 'secondary' : 'outline'}
                            aria-pressed={chosen.connected}
                            onClick={() => change({ connected: !chosen.connected })}
                        >
                            <FillIcon icon={PlugIcon} on={chosen.connected} data-icon="inline-start" />
                            Connected only
                        </Button>
                    </div>
                </div>
                {categories.length > 0 && (
                    <CategoryFilter
                        categories={categories}
                        total={total}
                        selected={chosen.category}
                        onSelect={(category) => change({ category })}
                    />
                )}
            </div>
            <p aria-live="polite" className="sr-only">
                {countTools(tools)}
            </p>
            {tools.length === 0 ? (
                <NoTools filters={filters} />
            ) : browsing ? (
                <ProviderList rows={rows} canManage={can_manage} onOpen={(provider) => change({ provider })} />
            ) : (
                <ToolList
                    title={(filters.category && tools[0].category.label) || 'Best matches'}
                    tools={tools}
                    providers={providers}
                    canManage={can_manage}
                    showCategory={!filters.category}
                    onOpen={openTool}
                />
            )}
            <ProviderPanel
                open={openPanel()}
                canManage={can_manage}
                onTool={(opened) => (opened ? openTool(opened) : change({ provider: chosen.provider }))}
                onClose={() => change({})}
            />
        </>
    );
}

// The providers of the listed tools: those with a saved key or account first, then by name.
function providerRows(
    tools: ListedTool[],
    providers: Record<string, CatalogProvider>,
    keys: ProviderKey[],
    { connected, eu }: Filters,
) {
    const rows = new Map<string, ProviderRow>();
    for (const tool of tools) {
        const provider = providers[tool.provider_id];
        const row = rows.get(provider.id) ?? { id: provider.id, name: provider.name, provider, tools: [] };
        row.tools.push(tool);
        rows.set(provider.id, row);
    }
    for (const saved of keys) {
        const row = rows.get(saved.provider_id);
        if (row) row.saved = saved;
        // A key whose provider left the catalog has no tools to filter by, but people can still delete it.
        else if (!providers[saved.provider_id] && !connected && !eu)
            rows.set(saved.provider_id, { id: saved.provider_id, name: saved.provider_name, tools: [], saved });
    }
    const inUse = ({ saved, provider }: ProviderRow) => Number(Boolean(saved || provider?.connected));

    return [...rows.values()].sort((a, b) => inUse(b) - inUse(a) || a.name.localeCompare(b.name));
}

function NoTools({ filters: { q, category, connected, eu } }: { filters: Filters }) {
    const which = `${eu ? ' with EU data' : ''}${category ? ' in this category' : ''}`;
    if (connected && !q.trim()) {
        return (
            <EmptyState
                title={`No connected tools${which}`}
                description="Connect a provider with your own key, or an app with your account, and its tools appear here."
            />
        );
    }

    return (
        <EmptyState
            title={
                q.trim()
                    ? `No tools match “${q.trim()}”${category || connected || eu ? ' with these filters' : ''}`
                    : `No tools${which} yet`
            }
            description="Try other words, or tell us which provider you need."
        >
            <RequestProvider />
        </EmptyState>
    );
}

// The heading row and the tools share these columns, so prices line up under their label.
const columns =
    'grid grid-cols-[minmax(0,1fr)_auto] items-center gap-x-4 gap-y-2 px-3 sm:grid-cols-[minmax(0,1fr)_9rem_7rem]';

function ToolList({
    title,
    tools,
    providers,
    canManage,
    showCategory = false,
    onOpen,
}: {
    title: string;
    tools: ListedTool[];
    providers: Record<string, CatalogProvider>;
    canManage: boolean;
    showCategory?: boolean;
    onOpen: (tool: ListedTool) => void;
}) {
    const id = useId();

    return (
        <section aria-labelledby={id} className="surface-frame bg-card">
            <div className={cn(columns, 'border-b bg-muted/50 py-2')}>
                <h2 id={id} className="text-sm font-medium">
                    {title} <span className="font-normal text-muted-foreground tabular-nums">{tools.length}</span>
                </h2>
                <span aria-hidden className="hidden text-right text-xs text-muted-foreground sm:block">
                    Price per call
                </span>
            </div>
            <ul className="divide-y divide-border">
                {tools.map((tool) => (
                    <ToolRow
                        key={`${tool.provider_id}/${tool.id}`}
                        tool={tool}
                        provider={providers[tool.provider_id]}
                        canManage={canManage}
                        showCategory={showCategory}
                        onOpen={onOpen}
                    />
                ))}
            </ul>
        </section>
    );
}

/** The id of a tool's row, which the panel grows out of. */
const toolRowId = ({ provider_id, id }: ListedTool) => `tool-${provider_id}-${id}`;

// The whole row opens the tool: the link covers it, and the action sits above the link.
function ToolRow({
    tool,
    provider,
    canManage,
    showCategory,
    onOpen,
}: {
    tool: ListedTool;
    provider: CatalogProvider;
    canManage: boolean;
    showCategory: boolean;
    onOpen: (tool: ListedTool) => void;
}) {
    return (
        <li id={toolRowId(tool)} className={cn(columns, 'relative py-2.5 hover:bg-muted/50')}>
            <div className="col-span-2 flex min-w-0 items-center gap-3 sm:col-span-1">
                <ProviderLogo id={provider.id} name={provider.name} />
                <div className="grid min-w-0 gap-0.5">
                    <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
                        <ToolLink tool={tool} onOpen={onOpen} />
                        <span className="text-sm">{provider.name}</span>
                        {showCategory && <span className="text-xs text-muted-foreground">{tool.category.label}</span>}
                        <RegionBadge region={provider.data_region} />
                    </div>
                    <p className="text-sm text-muted-foreground">{tool.description}</p>
                </div>
            </div>
            <ToolPrice tool={tool} underHeading />
            <div className="relative justify-self-end">
                <ProviderAccess provider={provider} canManage={canManage} />
            </div>
        </li>
    );
}

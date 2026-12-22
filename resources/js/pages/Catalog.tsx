import { Link, router } from '@inertiajs/react';
import { PlugCircleIcon } from '@solar-icons/react/linear';
import { useEffect, useId, useRef, useState } from 'react';

import { CategoryFilter, type CountedCategory } from '@/components/category-filter';
import { RequestProvider } from '@/components/connections/dialogs';
import { ProviderLogo } from '@/components/connections/provider';
import { type CatalogProvider, ProviderAccess, useKeyCheckPoll } from '@/components/connections/provider-access';
import { EmptyState } from '@/components/empty-state';
import { RegionBadge } from '@/components/region-badge';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { type Currency, formatMoney } from '@/lib/money';
import { cn } from '@/lib/utils';

export type ListedTool = {
    id: string;
    provider_id: string;
    name: string;
    description: string;
    category: { value: string; label: string };
    currency: Currency;
    /** Every call costs the same. */
    fixed_price: boolean;
    /** The most the example call can cost. */
    example_charge_micro: number;
};

type Filters = { q: string; category: string; connected: boolean };

type Props = {
    tools: ListedTool[];
    /** How many tools match when no category is chosen. */
    total: number;
    categories: CountedCategory[];
    providers: Record<string, CatalogProvider>;
    filters: Filters;
    can_manage: boolean;
};

// The filters live in the URL, so a view can be shared and survives a reload.
function visit({ q, category, connected }: Filters) {
    router.get(
        '/catalog',
        // Shorter words are never searched for, so show everything until there are three letters.
        { ...(q.trim().length > 2 && { q }), ...(category && { category }), ...(connected && { connected: 'true' }) },
        { preserveState: true, preserveScroll: true, replace: true, only: ['tools', 'total', 'categories', 'filters'] },
    );
}

export default function Catalog({ tools, total, categories, providers, filters, can_manage }: Props) {
    // What was chosen last. The props lag behind it until the server answers.
    const [chosen, setChosen] = useState(filters);
    const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
    useEffect(() => () => clearTimeout(timer.current), []);
    useKeyCheckPoll(
        Object.values(providers).some((provider) => provider.checking),
        'providers',
    );

    function change(next: Partial<Filters>, delay = 0) {
        const all = { ...chosen, ...next };
        setChosen(all);
        clearTimeout(timer.current);
        timer.current = setTimeout(() => visit(all), delay);
    }

    // A search is one list, best match first. Headings would break that order.
    const grouped = !filters.q.trim() && !filters.category;

    return (
        <>
            <div className="dashboard-toolbar">
                <p className="max-w-prose text-sm text-muted-foreground">
                    Calls use your own provider keys, so each provider bills you. The prices here count against your
                    budgets.{!can_manage && ' Ask an owner or admin of this workspace to connect a provider.'}
                </p>
                <div className="flex flex-wrap items-center gap-2">
                    <Input
                        type="search"
                        aria-label="Search tools"
                        placeholder="Search tools"
                        maxLength={200}
                        value={chosen.q}
                        onChange={(event) => change({ q: event.target.value }, 250)}
                        className="w-full sm:w-56"
                    />
                    <RequestProvider />
                </div>
            </div>
            <div className="flex flex-wrap items-start gap-x-4 gap-y-2">
                {/* Without a width of its own it wraps its buttons, and "Connected only" stays on the first line. */}
                <div className="min-w-0 basis-full sm:flex-1 sm:basis-0">
                    {categories.length > 0 && (
                        <CategoryFilter
                            categories={categories}
                            total={total}
                            selected={chosen.category}
                            onSelect={(category) => change({ category })}
                        />
                    )}
                </div>
                <Button
                    variant={chosen.connected ? 'secondary' : 'outline'}
                    size="sm"
                    aria-pressed={chosen.connected}
                    onClick={() => change({ connected: !chosen.connected })}
                >
                    <PlugCircleIcon data-icon="inline-start" aria-hidden />
                    Connected only
                </Button>
            </div>
            <p aria-live="polite" className="sr-only">
                {tools.length} {tools.length === 1 ? 'tool' : 'tools'}
            </p>
            {tools.length === 0 ? (
                <NoTools filters={filters} />
            ) : grouped ? (
                <div className="grid gap-6">
                    {categories.map(({ value, label }) => (
                        <ToolList
                            key={value}
                            title={label}
                            tools={tools.filter(({ category }) => category.value === value)}
                            providers={providers}
                            canManage={can_manage}
                        />
                    ))}
                </div>
            ) : (
                <ToolList
                    title={(filters.category && tools[0].category.label) || 'Best matches'}
                    tools={tools}
                    providers={providers}
                    canManage={can_manage}
                    showCategory={!filters.category}
                />
            )}
        </>
    );
}

function NoTools({ filters: { q, category, connected } }: { filters: Filters }) {
    if (connected && !q.trim()) {
        return (
            <EmptyState
                title={category ? 'No connected tools in this category' : 'No connected tools'}
                description="Connect a provider with your own key, and its tools appear here."
            />
        );
    }

    return (
        <EmptyState
            title={
                q.trim()
                    ? `No tools match “${q.trim()}”${category || connected ? ' with these filters' : ''}`
                    : 'No tools in this category yet'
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
}: {
    title: string;
    tools: ListedTool[];
    providers: Record<string, CatalogProvider>;
    canManage: boolean;
    showCategory?: boolean;
}) {
    const id = useId();

    return (
        <section aria-labelledby={id} className="surface-frame bg-card">
            <div className={cn(columns, 'rounded-t-xl border-b bg-muted/50 py-2')}>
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
                    />
                ))}
            </ul>
        </section>
    );
}

// The whole row opens the tool: the link covers it, and the action sits above the link.
function ToolRow({
    tool,
    provider,
    canManage,
    showCategory,
}: {
    tool: ListedTool;
    provider: CatalogProvider;
    canManage: boolean;
    showCategory: boolean;
}) {
    return (
        <li className={cn(columns, 'relative py-2.5 last:rounded-b-xl hover:bg-muted/50')}>
            <div className="col-span-2 flex min-w-0 items-center gap-3 sm:col-span-1">
                <ProviderLogo id={provider.id} name={provider.name} />
                <div className="grid min-w-0 gap-0.5">
                    <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
                        <Link
                            href={`/catalog/${provider.id}/${tool.id}`}
                            className="text-sm font-medium after:absolute after:inset-0"
                        >
                            {tool.name}
                        </Link>
                        <span className="text-sm">{provider.name}</span>
                        {showCategory && <span className="text-xs text-muted-foreground">{tool.category.label}</span>}
                        <RegionBadge region={provider.data_region} />
                    </div>
                    <p className="text-sm text-muted-foreground">{tool.description}</p>
                </div>
            </div>
            <ToolPrice tool={tool} />
            <div className="relative justify-self-end">
                <ProviderAccess provider={provider} canManage={canManage} />
            </div>
        </li>
    );
}

// The price of a tool without a fixed one is the most its example call can cost.
function ToolPrice({ tool }: { tool: ListedTool }) {
    return (
        <div className="text-sm whitespace-nowrap tabular-nums sm:text-right">
            {!tool.fixed_price && <span className="text-xs text-muted-foreground">Varies, e.g. </span>}
            {formatMoney(tool.example_charge_micro, tool.currency)}
            <span className="text-xs text-muted-foreground sm:sr-only"> per call</span>
        </div>
    );
}

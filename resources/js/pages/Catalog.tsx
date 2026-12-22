import { Link, router } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';

import { CategoryFilter, type CountedCategory } from '@/components/category-filter';
import { RequestProvider } from '@/components/connections/dialogs';
import { ProviderLogo } from '@/components/connections/provider';
import { type CatalogProvider, ProviderAccess, useKeyCheckPoll } from '@/components/connections/provider-access';
import { EmptyState } from '@/components/empty-state';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { type Currency, formatMoney } from '@/lib/money';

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
                <p className="max-w-md text-sm text-muted-foreground">
                    Calls use your own provider keys, so each provider bills you. The prices here count against your
                    budgets.{!can_manage && ' Ask an owner or admin of this workspace to connect a provider.'}
                </p>
                <div className="flex flex-wrap items-center gap-2">
                    <Input
                        type="search"
                        aria-label="Search tools"
                        placeholder="What should the tool do?"
                        maxLength={200}
                        value={chosen.q}
                        onChange={(event) => change({ q: event.target.value }, 250)}
                        className="w-full sm:w-64"
                    />
                    <Button
                        variant={chosen.connected ? 'secondary' : 'outline'}
                        aria-pressed={chosen.connected}
                        onClick={() => change({ connected: !chosen.connected })}
                    >
                        Connected only
                    </Button>
                    <RequestProvider />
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
            <p aria-live="polite" className="sr-only">
                {tools.length} {tools.length === 1 ? 'tool' : 'tools'}
            </p>
            {tools.length === 0 ? (
                <NoTools filters={filters} />
            ) : grouped ? (
                categories.map(({ value, label }) => (
                    <section key={value} aria-labelledby={`category-${value}`} className="grid gap-2">
                        <h2 id={`category-${value}`} className="text-base font-medium">
                            {label}
                        </h2>
                        <ToolList
                            tools={tools.filter(({ category }) => category.value === value)}
                            providers={providers}
                            canManage={can_manage}
                        />
                    </section>
                ))
            ) : (
                <ToolList tools={tools} providers={providers} canManage={can_manage} showCategory={!filters.category} />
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

function ToolList({
    tools,
    providers,
    canManage,
    showCategory = false,
}: {
    tools: ListedTool[];
    providers: Record<string, CatalogProvider>;
    canManage: boolean;
    showCategory?: boolean;
}) {
    return (
        <ul className="surface-frame divide-y divide-border bg-card">
            {tools.map((tool) => {
                const provider = providers[tool.provider_id];

                return (
                    <li
                        key={`${provider.id}/${tool.id}`}
                        className="grid grid-cols-[minmax(0,1fr)_auto] items-center gap-x-4 gap-y-2 p-3 sm:grid-cols-[minmax(0,1fr)_10rem_9rem]"
                    >
                        <div className="col-span-2 flex min-w-0 items-center gap-3 sm:col-span-1">
                            <ProviderLogo id={provider.id} name={provider.name} />
                            <div className="min-w-0">
                                <div className="flex flex-wrap items-baseline gap-x-2">
                                    <Link
                                        href={`/catalog/${provider.id}/${tool.id}`}
                                        className="text-sm font-medium underline-offset-4 hover:underline"
                                    >
                                        {tool.name}
                                    </Link>
                                    <span className="text-xs text-muted-foreground">
                                        {provider.name}
                                        {provider.data_region === 'eu' && ' · EU'}
                                        {showCategory && ` · ${tool.category.label}`}
                                    </span>
                                </div>
                                <p className="text-sm text-muted-foreground">{tool.description}</p>
                            </div>
                        </div>
                        <ToolPrice tool={tool} />
                        <div className="justify-self-end">
                            <ProviderAccess provider={provider} canManage={canManage} />
                        </div>
                    </li>
                );
            })}
        </ul>
    );
}

function ToolPrice({ tool }: { tool: ListedTool }) {
    const price = formatMoney(tool.example_charge_micro, tool.currency);

    return (
        <div className="text-sm tabular-nums sm:text-right">
            {tool.fixed_price ? price : `Up to ${price}`}
            <span className="block text-xs text-muted-foreground">
                {tool.fixed_price ? 'per call' : 'for the example call'}
            </span>
        </div>
    );
}

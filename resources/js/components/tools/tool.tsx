import { Link } from '@inertiajs/react';

import { CategoryIcon } from '@/components/category-filter';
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

/** A tool its provider doesn't charge for. */
export function isFree({ fixed_price, example_charge_micro }: ListedTool) {
    return fixed_price && example_charge_micro === 0;
}

export function countTools(tools: ListedTool[]) {
    return `${tools.length} ${tools.length === 1 ? 'tool' : 'tools'}`;
}

/** The categories of these tools, each once. */
export function categoryNames(tools: ListedTool[]) {
    return [...new Set(tools.map(({ category }) => category.label))].sort().join(', ');
}

/** Opens a tool in the panel, from anywhere in its row. A click for a new tab or window goes to the tool's own page. */
export function ToolLink({ tool, onOpen }: { tool: ListedTool; onOpen: (tool: ListedTool) => void }) {
    return (
        <Link
            href={`/tools/${tool.provider_id}/${tool.id}`}
            onClick={(event) => {
                if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
                event.preventDefault();
                onOpen(tool);
            }}
            className="text-sm font-medium after:absolute after:inset-0"
        >
            {tool.name}
        </Link>
    );
}

const logoFiles = import.meta.glob('../../../images/platforms/*.{svg,png,webp,ico}', {
    eager: true,
    import: 'default',
});
// google-maps.svg is for tools whose name starts with "Google Maps". The longest comes first, so "Google" doesn't win.
const platforms = Object.entries(logoFiles)
    .map(([path, url]) => ({
        name: path.slice(path.lastIndexOf('/') + 1, path.lastIndexOf('.')).replaceAll('-', ' '),
        url: url as string,
    }))
    .sort((a, b) => b.name.length - a.name.length);

/** The logo of the platform a tool reads, such as YouTube, or its category's icon. */
export function ToolIcon({ tool }: { tool: ListedTool }) {
    const platform = platforms.find(({ name }) => `${tool.name.toLowerCase()} `.startsWith(`${name} `));

    return (
        <span
            aria-hidden
            className="grid size-8 shrink-0 place-items-center rounded-md border bg-muted text-muted-foreground"
        >
            {platform ? (
                <img src={platform.url} alt="" loading="lazy" className="size-5 object-contain" />
            ) : (
                <CategoryIcon category={tool.category.value} className="size-4" />
            )}
        </span>
    );
}

/** The price of a call. Without a fixed one, it is the most the tool's example call can cost. */
export function ToolPrice({ tool, underHeading = false }: { tool: ListedTool; underHeading?: boolean }) {
    if (isFree(tool)) return <div className="text-sm sm:text-right">Free</div>;

    return (
        <div className="text-sm whitespace-nowrap tabular-nums sm:text-right">
            {!tool.fixed_price && <span className="text-xs text-muted-foreground">Varies, e.g. </span>}
            {formatMoney(tool.example_charge_micro, tool.currency)}
            <span className={cn('text-xs text-muted-foreground', underHeading && 'sm:sr-only')}> per call</span>
        </div>
    );
}

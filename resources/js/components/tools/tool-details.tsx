import { CopyButton } from '@/components/copy-button';
import { TextLink } from '@/components/text-link';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { formatMoney } from '@/lib/money';
import { applies, type PriceLine, priceName } from '@/lib/price-lines';

import { isFree, type ListedTool } from './tool';

type Param = {
    /** Nested parameters are named like place.city or urls[]. */
    name: string;
    type: 'string' | 'integer' | 'boolean' | 'array' | 'object';
    description: string;
    required: boolean;
    default: unknown;
    enum: string[] | null;
    min: number | null;
    max: number | null;
    max_length: number | null;
    min_items: number | null;
    max_items: number | null;
};

export type ShownTool = ListedTool & {
    timeout_seconds: number;
    price_lines: PriceLine[];
    params: Param[];
    example: Record<string, unknown>;
    call_url: string;
};

/** How to call a tool and what it costs, on its own page and in the panel on Tools. */
export function ToolDetails({ tool, providerName }: { tool: ShownTool; providerName: string }) {
    return (
        <div className="flex min-w-0 flex-col gap-6">
            <Example tool={tool} />
            <section aria-labelledby="parameters" className="grid gap-2">
                <h3 id="parameters" className="text-base font-medium">
                    Parameters
                </h3>
                {tool.params.length === 0 ? (
                    <p className="text-sm text-muted-foreground">This tool takes no parameters.</p>
                ) : (
                    <Params params={tool.params} />
                )}
            </section>
            <Prices tool={tool} providerName={providerName} />
        </div>
    );
}

// Quotes for a POSIX shell: a single quote ends the string, is escaped, and starts it again.
function shellQuote(text: string) {
    return `'${text.replaceAll("'", `'\\''`)}'`;
}

function Example({ tool }: { tool: ShownTool }) {
    const command = [
        `curl ${tool.call_url}`,
        `-H "Authorization: Bearer YOUR_API_KEY"`,
        `-H "Content-Type: application/json"`,
        `-d ${shellQuote(JSON.stringify(tool.example))}`,
    ].join(' \\\n  ');

    return (
        <section aria-labelledby="example" className="grid gap-2">
            <div className="flex items-center justify-between gap-4">
                <h3 id="example" className="text-base font-medium">
                    Example call
                </h3>
                <CopyButton text={command} what="example call" variant="outline" size="sm" />
            </div>
            <pre className="surface-frame overflow-x-auto bg-card p-3 font-mono text-xs">{command}</pre>
            <p className="text-sm text-muted-foreground">
                Use one of your <TextLink href="/keys">API keys</TextLink>. A call can take up to {tool.timeout_seconds}{' '}
                seconds.
            </p>
        </section>
    );
}

const number = new Intl.NumberFormat();

function range(min: number | null, max: number | null, unit = '') {
    if (max == null) return null;
    if (min == null) return `Up to ${number.format(max)}${unit}`;
    return min === max ? `${number.format(max)}${unit}` : `${number.format(min)} to ${number.format(max)}${unit}`;
}

function limits(param: Param) {
    return [
        param.enum?.length && `One of ${param.enum.join(', ')}`,
        range(param.min, param.max),
        range(null, param.max_length, ' characters'),
        range(param.min_items, param.max_items, ' items'),
        param.default != null && `Default ${JSON.stringify(param.default)}`,
    ].filter(Boolean);
}

function Params({ params }: { params: Param[] }) {
    return (
        <Table>
            <TableHeader>
                <TableRow>
                    <TableHead>Name</TableHead>
                    <TableHead>Type</TableHead>
                    <TableHead>Description</TableHead>
                </TableRow>
            </TableHeader>
            <TableBody>
                {params.map((param) => (
                    <TableRow key={param.name}>
                        <TableCell className="align-top">
                            <span className="font-mono text-xs">{param.name}</span>
                            {param.required && <span className="block text-xs text-muted-foreground">Required</span>}
                        </TableCell>
                        <TableCell className="align-top text-muted-foreground">{param.type}</TableCell>
                        <TableCell className="min-w-64 align-top whitespace-normal">
                            {param.description}
                            <span className="block text-xs text-muted-foreground">{limits(param).join(' · ')}</span>
                        </TableCell>
                    </TableRow>
                ))}
            </TableBody>
        </Table>
    );
}

function Prices({ tool, providerName }: { tool: ShownTool; providerName: string }) {
    const money = (micro: number) => formatMoney(micro, tool.currency);

    if (isFree(tool)) {
        return (
            <section aria-labelledby="price" className="grid gap-2">
                <h3 id="price" className="text-base font-medium">
                    Price
                </h3>
                <p className="text-sm text-muted-foreground">
                    Free. {providerName} doesn’t charge for it, and it counts nothing against your budgets.
                </p>
            </section>
        );
    }

    return (
        <section aria-labelledby="price" className="grid gap-2">
            <h3 id="price" className="text-base font-medium">
                Price
            </h3>
            <Table>
                <TableHeader>
                    <TableRow>
                        <TableHead>For</TableHead>
                        <TableHead>Applies</TableHead>
                        <TableHead className="text-right">Price</TableHead>
                    </TableRow>
                </TableHeader>
                <TableBody>
                    {tool.price_lines.map((line) => (
                        <TableRow key={line.name}>
                            <TableCell>{priceName(line.name)}</TableCell>
                            <TableCell className="min-w-64 whitespace-normal text-muted-foreground">
                                {applies(line)}
                            </TableCell>
                            <TableCell className="text-right tabular-nums">{money(line.amount_micro)}</TableCell>
                        </TableRow>
                    ))}
                </TableBody>
            </Table>
            <p className="max-w-prose text-sm text-muted-foreground">
                {tool.fixed_price
                    ? 'Every call costs the same. '
                    : `The lines that apply add up. The example call costs at most ${money(tool.example_charge_micro)}. `}
                This is what a call counts against your budgets. {providerName} bills you for the call itself, and its
                price for you may differ.
            </p>
        </section>
    );
}

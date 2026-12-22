import { router, usePage } from '@inertiajs/react';
import { CheckIcon, CopyIcon } from '@solar-icons/react/linear';
import { useState } from 'react';

import { ProviderLogo } from '@/components/connections/provider';
import { type CatalogProvider, ProviderAccess, useKeyCheckPoll } from '@/components/connections/provider-access';
import { RegionBadge } from '@/components/region-badge';
import { TextLink } from '@/components/text-link';
import { Button } from '@/components/ui/button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { formatMoney } from '@/lib/money';
import type { ListedTool } from '@/pages/Tools';

type PriceLine = {
    name: string;
    amount_micro: number;
    when?: { param: string; in: string[] };
    units?: { param: string; free: number; per: number };
};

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

type Props = {
    tool: ListedTool & {
        timeout_seconds: number;
        price_lines: PriceLine[];
        params: Param[];
        example: Record<string, unknown>;
        call_url: string;
    };
    provider: CatalogProvider;
    can_manage: boolean;
    /** The workspace this link was made for, when it isn't the current one. Its id is 0 when you aren't in it. */
    linked_workspace: { id: number; name: string } | null;
};

export default function Tool({ tool, provider, can_manage, linked_workspace }: Props) {
    useKeyCheckPoll(provider.checking, 'provider');

    return (
        <>
            <TextLink href="/tools" className="w-fit text-sm">
                All tools
            </TextLink>
            {linked_workspace && <OtherWorkspace workspace={linked_workspace} />}
            <div className="flex flex-wrap items-center justify-between gap-x-4 gap-y-3">
                <div className="flex min-w-0 items-center gap-3">
                    <ProviderLogo id={provider.id} name={provider.name} />
                    <div className="min-w-0">
                        <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
                            <h2 className="text-lg font-medium">{tool.name}</h2>
                            <RegionBadge region={provider.data_region} />
                        </div>
                        <p className="text-sm text-muted-foreground">
                            {provider.name} · {tool.category.label}
                        </p>
                    </div>
                </div>
                {!linked_workspace && <ProviderAccess provider={provider} canManage={can_manage} />}
            </div>
            <p className="max-w-prose text-sm">{tool.description}</p>
            {!linked_workspace && !provider.connected && (
                <p className="max-w-prose text-sm text-muted-foreground">
                    {can_manage
                        ? `Calls need your own ${provider.name} key.`
                        : `Calls need a ${provider.name} key. Ask an owner or admin of this workspace to connect it.`}
                </p>
            )}
            <div className="flex flex-col gap-6">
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
                <Prices tool={tool} provider={provider} />
            </div>
        </>
    );
}

// Connecting is hidden while this shows, so a key can't end up in the wrong workspace.
function OtherWorkspace({ workspace }: { workspace: { id: number; name: string } }) {
    const { orgs, current_org_id } = usePage().props;
    const current = orgs?.find(({ id }) => id === current_org_id)?.name;

    return (
        <div className="surface-frame flex flex-wrap items-center justify-between gap-x-4 gap-y-2 bg-card p-3">
            {workspace.id === 0 ? (
                <p className="text-sm">
                    This link is for a workspace you aren’t in. Ask someone there to invite you or to connect the
                    provider.
                </p>
            ) : (
                <>
                    <p className="text-sm wrap-anywhere">
                        This link is for <span className="font-medium">{workspace.name}</span>
                        {current && `, and you’re in ${current}`}. Switch to connect the provider there.
                    </p>
                    <Button size="sm" onClick={() => router.post(`/orgs/${workspace.id}/switch?back`)}>
                        Switch workspace
                    </Button>
                </>
            )}
        </div>
    );
}

// Quotes for a POSIX shell: a single quote ends the string, is escaped, and starts it again.
function shellQuote(text: string) {
    return `'${text.replaceAll("'", `'\\''`)}'`;
}

function Example({ tool }: Pick<Props, 'tool'>) {
    const [copied, setCopied] = useState(false);
    const command = [
        `curl ${tool.call_url}`,
        `-H "Authorization: Bearer YOUR_API_KEY"`,
        `-H "Content-Type: application/json"`,
        `-d ${shellQuote(JSON.stringify(tool.example))}`,
    ].join(' \\\n  ');

    async function copy() {
        try {
            await navigator.clipboard.writeText(command);
            setCopied(true);
        } catch {
            setCopied(false);
        }
    }

    return (
        <section aria-labelledby="example" className="grid gap-2">
            <div className="flex items-center justify-between gap-4">
                <h3 id="example" className="text-base font-medium">
                    Example call
                </h3>
                <Button variant="outline" size="sm" onClick={copy}>
                    {copied ? (
                        <CheckIcon data-icon="inline-start" aria-hidden />
                    ) : (
                        <CopyIcon data-icon="inline-start" aria-hidden />
                    )}
                    {copied ? 'Copied' : 'Copy'}
                </Button>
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

function priceName(name: string) {
    const words = name.replaceAll('_', ' ');
    return words.charAt(0).toUpperCase() + words.slice(1);
}

function applies({ when, units }: PriceLine) {
    const parts = [];
    if (units) {
        parts.push(units.per === 1 ? 'for each' : `for every ${number.format(units.per)}, or part of it`);
        if (units.free > 0) parts.push(`after the first ${number.format(units.free)}`);
        parts.push(`up to your ${units.param}`);
    } else {
        parts.push('once per call');
    }
    if (when) parts.push(`when ${when.param} is ${when.in.join(' or ')}`);
    const text = parts.join(', ');
    return text.charAt(0).toUpperCase() + text.slice(1);
}

function Prices({ tool, provider }: Pick<Props, 'tool' | 'provider'>) {
    const money = (micro: number) => formatMoney(micro, tool.currency);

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
                This is what a call counts against your budgets. {provider.name} bills you for the call itself, and its
                price for you may differ.
            </p>
        </section>
    );
}

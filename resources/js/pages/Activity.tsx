import { Link, router, usePage, usePoll } from '@inertiajs/react';
import { type FormEvent, useEffect } from 'react';

import { type Call, CallStatus, countedPrice, failure, formatDuration } from '@/components/activity/call';
import { CallSheet, type ShownCall } from '@/components/activity/call-sheet';
import { EmptyState } from '@/components/empty-state';
import { ProviderLogo } from '@/components/providers/provider';
import { TextLink } from '@/components/text-link';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { formatWhen } from '@/lib/dates';
import { type Currency, formatMoney } from '@/lib/money';

type Range = '24h' | '7d' | '30d';
type Option = { id: number | string; name: string };
type Totals = { currency: Currency; calls: number; failed: number; counted_micro: number };

type Props = {
    calls: { data: Call[]; next_cursor: string | null; prev_cursor: string | null };
    /** One entry for each currency, because they can't be added up. */
    totals: Totals[];
    /** The opened call. Null when none is, or when the workspace has no such call. */
    call: ShownCall | null;
    /** key is 0 and provider empty when they don't filter. call is 0 when none is asked for. */
    filters: { range: Range; failed: boolean; key: number; provider: string; call: number };
    keys: Option[];
    providers: Option[];
};

const ranges: Record<Range, string> = { '24h': 'Last 24 hours', '7d': 'Last 7 days', '30d': 'Last 30 days' };

const number = new Intl.NumberFormat();

// The filters, the page and the open call live in the URL, so a view can be shared and survives a reload.
function useHref() {
    const { url } = usePage();

    return (changes: Record<string, string | null>) => {
        const query = new URLSearchParams(url.split('?')[1]);
        for (const [name, value] of Object.entries(changes)) {
            if (value) query.set(name, value);
            else query.delete(name);
        }

        return `/activity${query.size > 0 ? `?${query}` : ''}`;
    };
}

export default function Activity({ calls, totals, call, filters, keys, providers }: Props) {
    const { url } = usePage();
    const href = useHref();
    const newest = !new URLSearchParams(url.split('?')[1]).has('cursor');
    const filtered = filters.failed || filters.key !== 0 || filters.provider !== '';

    // Only the newest calls change. The list also stays still while someone reads one.
    const live = newest && call == null;
    const { start, stop } = usePoll(5000, { only: ['calls', 'totals'] }, { autoStart: false });
    useEffect(() => (live ? start() : stop()), [live, start, stop]);
    // A refresh still under way when the address changes would bring back the previous list.
    useEffect(() => () => router.cancelAll({ sync: false, prefetch: false }), [url]);

    function filter(name: string, value: string | null) {
        router.get(
            href({ [name]: value, cursor: null, call: null }),
            {},
            { preserveState: true, preserveScroll: true },
        );
    }

    return (
        <>
            <p className="max-w-prose text-sm text-muted-foreground">
                Every call your apps and API keys sent to a provider, whether it worked, and what it counted against
                your budgets. New calls appear by themselves.
            </p>
            <div className="grid gap-3">
                <div className="dashboard-toolbar">
                    <div role="group" aria-label="Narrow the list" className="flex flex-wrap gap-2">
                        <Choice
                            label="Time"
                            value={filters.range}
                            options={Object.entries(ranges).map(([id, name]) => ({ id, name }))}
                            onChange={(range) => filter('range', range === '7d' ? null : range)}
                        />
                        <Choice
                            label="App or key"
                            all="All apps and keys"
                            value={filters.key ? String(filters.key) : ''}
                            options={keys}
                            onChange={(key) => filter('key', key)}
                        />
                        <Choice
                            label="Provider"
                            all="All providers"
                            value={filters.provider}
                            options={providers}
                            onChange={(provider) => filter('provider', provider)}
                        />
                        <Button
                            variant={filters.failed ? 'secondary' : 'outline'}
                            aria-pressed={filters.failed}
                            onClick={() => filter('failed', filters.failed ? null : 'true')}
                        >
                            Failed only
                        </Button>
                    </div>
                    <FindCall missing={filters.call !== 0 && call == null ? filters.call : 0} />
                </div>
                <Summary totals={totals} />
            </div>
            {calls.data.length === 0 ? (
                <NoCalls filtered={filtered} newest={newest} range={filters.range} />
            ) : (
                <CallTable calls={calls.data} href={href} />
            )}
            {(!newest || calls.next_cursor) && (
                <nav aria-label="Pages" className="flex flex-wrap justify-end gap-2">
                    {!newest && <PageLink href={href({ cursor: null, call: null })}>Newest</PageLink>}
                    {!newest && calls.prev_cursor && (
                        <PageLink href={href({ cursor: calls.prev_cursor, call: null })}>Newer</PageLink>
                    )}
                    {calls.next_cursor && (
                        <PageLink href={href({ cursor: calls.next_cursor, call: null })}>Older</PageLink>
                    )}
                </nav>
            )}
            <CallSheet
                call={call}
                onClose={() =>
                    router.replace<Props>({
                        url: href({ call: null }),
                        props: (props) => ({ ...props, call: null, filters: { ...props.filters, call: 0 } }),
                        preserveState: true,
                        preserveScroll: true,
                    })
                }
            />
        </>
    );
}

function Choice({
    label,
    all,
    value,
    options,
    onChange,
}: {
    label: string;
    /** The choice that doesn't filter, when there is one. */
    all?: string;
    value: string;
    options: Option[];
    onChange: (value: string | null) => void;
}) {
    const names = new Map(options.map(({ id, name }) => [String(id), name]));

    return (
        <Select value={value} onValueChange={(next) => onChange(next || null)}>
            <SelectTrigger aria-label={label} className="max-w-56">
                <SelectValue>{(chosen: string) => names.get(chosen) ?? all}</SelectValue>
            </SelectTrigger>
            <SelectContent>
                {all && <SelectItem value="">{all}</SelectItem>}
                {[...names].map(([id, name]) => (
                    <SelectItem key={id} value={id}>
                        {name}
                    </SelectItem>
                ))}
            </SelectContent>
        </Select>
    );
}

// Agents get the call's ID with each answer, so someone can look up the one that went wrong.
function FindCall({ missing }: { missing: number }) {
    const href = useHref();

    function find(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        const id = new FormData(event.currentTarget).get('call');
        if (typeof id === 'string' && id.trim())
            router.get(href({ call: id.trim() }), {}, { preserveState: true, preserveScroll: true });
    }

    return (
        <form onSubmit={find} className="flex flex-wrap items-center gap-2">
            <p role="status" className="text-sm text-destructive">
                {missing !== 0 && `No call ${missing} in this workspace.`}
            </p>
            <Input
                type="search"
                name="call"
                inputMode="numeric"
                pattern="\s*[0-9]{1,15}\s*"
                title="A call ID is a number"
                aria-label="Find a call by its ID"
                placeholder="Call ID"
                className="w-32"
            />
            <Button type="submit" variant="outline">
                Find
            </Button>
        </form>
    );
}

function Summary({ totals }: { totals: Totals[] }) {
    if (totals.length === 0) return null;
    const calls = totals.reduce((sum, total) => sum + total.calls, 0);
    const failed = totals.reduce((sum, total) => sum + total.failed, 0);

    return (
        <p className="text-sm tabular-nums">
            <span className="font-medium">
                {number.format(calls)} {calls === 1 ? 'call' : 'calls'}
            </span>
            {' · '}
            {number.format(failed)} failed{' · '}
            {totals.map(({ currency, counted_micro }) => formatMoney(counted_micro, currency)).join(' and ')} counted
            against budgets
        </p>
    );
}

function NoCalls({ filtered, newest, range }: { filtered: boolean; newest: boolean; range: Range }) {
    if (filtered || !newest) {
        return (
            <EmptyState title="No calls match" description="Try a longer time, or show every call.">
                <Button variant="outline" render={<Link href="/activity" />} nativeButton={false}>
                    Clear filters
                </Button>
            </EmptyState>
        );
    }

    return (
        <EmptyState
            title={`No calls in the ${ranges[range].toLowerCase()}`}
            description="Connect an app or create an API key. Each call it makes appears here."
        >
            <p className="flex gap-4 text-sm">
                <TextLink href="/connections">Connect an app</TextLink>
                <TextLink href="/keys">API keys</TextLink>
            </p>
        </EmptyState>
    );
}

function CallTable({ calls, href }: { calls: Call[]; href: ReturnType<typeof useHref> }) {
    return (
        <Table>
            <TableHeader>
                <TableRow>
                    <TableHead>Time</TableHead>
                    <TableHead>Tool</TableHead>
                    <TableHead>Result</TableHead>
                    <TableHead>App or key</TableHead>
                    <TableHead className="text-right">Duration</TableHead>
                    <TableHead className="text-right">Price</TableHead>
                </TableRow>
            </TableHeader>
            <TableBody>
                {calls.map((call) => (
                    // The whole row opens the call: the link covers it.
                    <TableRow key={call.id} className="relative">
                        <TableCell className="text-muted-foreground tabular-nums">
                            {formatWhen(call.created_at)}
                        </TableCell>
                        <TableCell>
                            <div className="flex items-center gap-2">
                                <ProviderLogo id={call.provider_id} name={call.provider_name} />
                                <div>
                                    <Link
                                        href={href({ call: String(call.id) })}
                                        only={['call', 'filters']}
                                        preserveState
                                        preserveScroll
                                        className="font-medium after:absolute after:inset-0"
                                    >
                                        {call.tool_name}
                                    </Link>
                                    <span className="block text-xs text-muted-foreground">{call.provider_name}</span>
                                </div>
                            </div>
                        </TableCell>
                        <TableCell>
                            <span className="flex items-center gap-2">
                                <CallStatus call={call} />
                                <span className="text-muted-foreground">{failure(call)}</span>
                            </span>
                        </TableCell>
                        <TableCell className="max-w-56 truncate">
                            {call.key_name || <span className="text-muted-foreground">A deleted key</span>}
                        </TableCell>
                        <TableCell className="text-right tabular-nums">{formatDuration(call.duration_ms)}</TableCell>
                        <TableCell className="text-right tabular-nums">{countedPrice(call)}</TableCell>
                    </TableRow>
                ))}
            </TableBody>
        </Table>
    );
}

function PageLink({ href, children }: { href: string; children: string }) {
    return (
        <Button variant="outline" size="sm" render={<Link href={href} preserveState />} nativeButton={false}>
            {children}
        </Button>
    );
}

import { type InertiaLinkProps, Link } from '@inertiajs/react';
import { useId, useState } from 'react';

import { ChevronRightIcon } from '@/components/icons';
import { Reveal } from '@/components/motion';
import { ProviderLogo } from '@/components/providers/provider';
import { TextLink } from '@/components/text-link';
import { formatWhen } from '@/lib/dates';
import { type Currency, formatMoney } from '@/lib/money';
import { cn } from '@/lib/utils';

import { type Call, callRowId, CallStatus, countedPrice, failure } from './call';

/** A provider with its latest calls. The totals count all of them, one entry for each currency. */
export type Group = {
    provider_id: string;
    provider_name: string;
    last_call_at: string;
    totals: { currency: Currency; calls: number; failed: number; counted_micro: number }[];
    calls: Call[];
};

const number = new Intl.NumberFormat();

// The provider's row and its calls share these columns, so times and prices line up.
const columns =
    'relative grid grid-cols-[minmax(0,1fr)_auto] items-center gap-x-4 gap-y-1 px-3 text-sm sm:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_11rem_6rem]';

type Links = {
    /** How to open a call. */
    link: (call: Call) => InertiaLinkProps;
    /** The address of all calls to a provider. */
    more: (providerId: string) => string;
};

/** Providers that open to show their latest calls. */
export function ProviderGroups({ groups, link, more }: { groups: Group[] } & Links) {
    const id = useId();

    return (
        <section aria-labelledby={id} className="surface-frame bg-card">
            <h2 id={id} className="border-b bg-muted/50 px-3 py-2 text-sm font-medium">
                Providers <span className="font-normal text-muted-foreground tabular-nums">{groups.length}</span>
            </h2>
            <ul className="divide-y divide-border">
                {groups.map((group) => (
                    <ProviderGroup key={group.provider_id} group={group} link={link} more={more} />
                ))}
            </ul>
        </section>
    );
}

// The whole row opens the provider: the button covers it.
function ProviderGroup({ group, link, more }: { group: Group } & Links) {
    const { provider_id, provider_name, last_call_at, totals, calls } = group;
    const [open, setOpen] = useState(false);
    const listId = useId();
    const made = totals.reduce((sum, total) => sum + total.calls, 0);
    const failed = totals.reduce((sum, total) => sum + total.failed, 0);

    return (
        <li>
            <div className={cn(columns, 'py-3 hover:bg-muted/50')}>
                <div className="flex min-w-0 items-center gap-3">
                    <ChevronRightIcon
                        className={cn(
                            'size-4 shrink-0 text-muted-foreground transition-transform motion-reduce:transition-none',
                            open && 'rotate-90',
                        )}
                    />
                    <ProviderLogo id={provider_id} name={provider_name} />
                    <button
                        type="button"
                        aria-expanded={open}
                        aria-controls={open ? listId : undefined}
                        onClick={() => setOpen(!open)}
                        className="min-w-0 cursor-pointer text-left font-medium wrap-break-word after:absolute after:inset-0"
                    >
                        {provider_name}
                    </button>
                </div>
                <p className="order-last col-span-2 ps-18 text-muted-foreground tabular-nums sm:order-none sm:col-span-1 sm:ps-0">
                    {number.format(made)} {made === 1 ? 'call' : 'calls'}
                    {failed > 0 && ` · ${number.format(failed)} failed`}
                </p>
                <p className="hidden text-muted-foreground tabular-nums sm:block">{formatWhen(last_call_at)}</p>
                <p className="text-right tabular-nums">
                    {totals.map(({ currency, counted_micro }) => formatMoney(counted_micro, currency)).join(' and ')}
                </p>
            </div>
            <Reveal show={open}>
                <div id={listId} className="border-t bg-muted/30">
                    <ul aria-label={`Latest ${provider_name} calls`} className="divide-y divide-border">
                        {calls.map((call) => (
                            <li
                                key={call.id}
                                id={callRowId(call.id)}
                                className={cn(columns, 'py-2.5 hover:bg-muted/50')}
                            >
                                <div className="min-w-0 ps-7">
                                    <Link {...link(call)} className="font-medium after:absolute after:inset-0">
                                        {call.tool_name}
                                    </Link>
                                    <p className="truncate text-xs text-muted-foreground">
                                        {call.key_name || 'A deleted key'}
                                    </p>
                                </div>
                                <p className="order-last col-span-2 flex flex-wrap items-center gap-2 ps-7 sm:order-none sm:col-span-1 sm:ps-0">
                                    <CallStatus call={call} />
                                    <span className="text-muted-foreground">{failure(call)}</span>
                                </p>
                                <p className="hidden text-muted-foreground tabular-nums sm:block">
                                    {formatWhen(call.created_at)}
                                </p>
                                <p className="text-right tabular-nums">{countedPrice(call)}</p>
                            </li>
                        ))}
                    </ul>
                    {made > calls.length && (
                        <p className="border-t py-2.5 ps-10 pe-3 text-sm">
                            <TextLink href={more(provider_id)} aria-label={`View more ${provider_name} calls`}>
                                View more
                            </TextLink>
                        </p>
                    )}
                </div>
            </Reveal>
        </li>
    );
}

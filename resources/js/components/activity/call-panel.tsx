import { type ReactNode, useState } from 'react';

import { CopyButton } from '@/components/copy-button';
import { MorphPanel, MorphPanelBody, MorphPanelClose } from '@/components/morph';
import { ProviderLogo } from '@/components/providers/provider';
import { TextLink } from '@/components/text-link';
import { DialogDescription, DialogTitle } from '@/components/ui/dialog';
import { formatExactly } from '@/lib/dates';
import { formatMoney } from '@/lib/money';
import { applies, type PriceLine, priceName } from '@/lib/price-lines';

import { type Call, callRowId, CallStatus, countedPrice, duration, failure, failureHelp, refused } from './call';

export type ShownCall = Call & {
    /** Empty when the tool is no longer offered. */
    tool_url: string;
    price_lines: PriceLine[];
};

/** One call in the middle of the window. It is open while there is a call. */
export function CallPanel({ call, onClose }: { call: ShownCall | null; onClose: () => void }) {
    // The last call stays in the panel while it closes.
    const [shown, setShown] = useState(call);
    if (call && call !== shown) setShown(call);

    return (
        <MorphPanel open={call != null} from={shown ? callRowId(shown.id) : ''} onClose={onClose}>
            {shown && <Details call={shown} />}
        </MorphPanel>
    );
}

function Details({ call }: { call: ShownCall }) {
    const money = (micro: number) => formatMoney(micro, call.currency);

    return (
        <>
            <header className="flex items-center gap-3 border-b p-3">
                <ProviderLogo id={call.provider_id} name={call.provider_name} />
                <div className="grid min-w-0 flex-1 gap-1">
                    <DialogTitle>
                        {call.tool_url ? <TextLink href={call.tool_url}>{call.tool_name}</TextLink> : call.tool_name}
                    </DialogTitle>
                    <DialogDescription className="text-xs">{call.provider_name}</DialogDescription>
                </div>
                <MorphPanelClose />
            </header>
            <MorphPanelBody>
                <div className="grid gap-6 p-3">
                    <div className="grid gap-2">
                        <div className="flex flex-wrap items-center gap-2">
                            <CallStatus call={call} />
                            <span>{failure(call)}</span>
                        </div>
                        {!call.succeeded && <p className="text-muted-foreground">{failureHelp(call)}</p>}
                        {call.outcome === 'no_provider_key' && (
                            <TextLink href={call.tool_url || '/tools'} className="w-fit">
                                Connect it
                            </TextLink>
                        )}
                        {call.outcome === 'over_budget' && (
                            <TextLink href="/billing" className="w-fit">
                                Budgets
                            </TextLink>
                        )}
                    </div>
                    <Rows>
                        <Row label="Call ID">
                            <span className="font-mono text-xs">{call.id}</span>
                            <CopyButton text={String(call.id)} what="call ID" label="" variant="ghost" size="icon-sm" />
                        </Row>
                        <Row label="Time">{formatExactly(call.created_at)}</Row>
                        <Row label="Agent or key">{call.key_name || 'A deleted key'}</Row>
                        <Row label="Duration">{duration(call)}</Row>
                        <Row label="Provider status">{call.status ?? (refused(call) ? 'Not sent' : 'No answer')}</Row>
                        <Row label="Prompt injection">
                            {call.status == null ? 'No result to check' : guard[call.guard]}
                        </Row>
                    </Rows>
                    <section aria-labelledby="call-cost" className="grid gap-2">
                        <h3 id="call-cost" className="font-medium">
                            Cost
                        </h3>
                        <Rows>
                            <Row label="Counted against budgets">
                                <span className="font-medium tabular-nums">{countedPrice(call)}</span>
                            </Row>
                            <Row label="Most it could cost">
                                <span className="tabular-nums">{money(call.maximum_micro)}</span>
                            </Row>
                        </Rows>
                        <p className="text-muted-foreground">{costHelp(call)}</p>
                    </section>
                    {call.price_lines.length > 0 && (
                        <section aria-labelledby="call-prices" className="grid gap-2">
                            <h3 id="call-prices" className="font-medium">
                                Prices at the time
                            </h3>
                            <Rows>
                                {call.price_lines.map((line) => (
                                    <Row
                                        key={line.name}
                                        label={
                                            <>
                                                <span className="block text-foreground">{priceName(line.name)}</span>
                                                <span className="text-xs">{applies(line)}</span>
                                            </>
                                        }
                                    >
                                        <span className="tabular-nums">{money(line.amount_micro)}</span>
                                    </Row>
                                ))}
                            </Rows>
                        </section>
                    )}
                    <p className="text-xs text-muted-foreground">
                        We don’t store what was sent or what came back, so they can’t be shown here.
                    </p>
                </div>
            </MorphPanelBody>
        </>
    );
}

const guard: Record<Call['guard'], string> = {
    clean: 'Nothing found',
    flagged: 'Flagged, agent warned',
    unscanned: 'Not checked, or only in part',
};

function costHelp({ actual_micro, counted_micro, maximum_micro, provider_name }: Call) {
    if (maximum_micro === 0) return 'This tool is free.';
    if (counted_micro == null) return 'This call was made before we recorded this.';
    if (actual_micro != null) {
        return counted_micro === 0
            ? 'Nothing in this answer has a price, so it counts nothing.'
            : `${provider_name} bills you for the call itself, and its price for you may differ.`;
    }
    return counted_micro === 0
        ? 'The call never reached the provider, so it counts nothing.'
        : 'We couldn’t work out the price from the answer, so the most it could cost is counted.';
}

function Rows({ children }: { children: ReactNode }) {
    return <dl className="divide-y rounded-lg border">{children}</dl>;
}

function Row({ label, children }: { label: ReactNode; children: ReactNode }) {
    return (
        <div className="flex min-h-10 items-center justify-between gap-4 px-3 py-1.5">
            <dt className="text-muted-foreground">{label}</dt>
            <dd className="flex min-w-0 items-center gap-1 text-right wrap-anywhere">{children}</dd>
        </div>
    );
}

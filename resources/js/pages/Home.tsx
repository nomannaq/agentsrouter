import { Link, usePoll } from '@inertiajs/react';
import type { ReactNode } from 'react';

import type { Call } from '@/components/activity/call';
import { CallTable } from '@/components/activity/call-table';
import { ConnectAgent } from '@/components/agents/connect-agent';
import { CopyCode } from '@/components/copy-code';
import { CheckCircleIcon, CircleIcon, PlusIcon, WarningIcon } from '@/components/icons';
import { Banner } from '@/components/home/banner';
import { Pop } from '@/components/motion';
import { ProviderLogo } from '@/components/providers/provider';
import { type CatalogProvider, ProviderAccess } from '@/components/providers/provider-access';
import { TextLink } from '@/components/text-link';
import { Button } from '@/components/ui/button';
import { type Currency, formatMoney } from '@/lib/money';

type SetupStep = { title: string; href: string; done: boolean };
type Warning = { text: string; href: string; action: string };
type Prompt = { label: string; text: string; provider: CatalogProvider };
type Totals = { currency: Currency; calls: number; failed: number; counted_micro: number };

type Props = {
    can_connect: boolean;
    can_manage_providers: boolean;
    mcp_url: string;
    /** The latest few. Empty until the workspace makes its first call. */
    calls: Call[];
    /** This month, one entry for each currency, because they can't be added up. */
    totals: Totals[];
    attention: Warning[];
    /** The steps this person may do. Done is worked out on the server from what exists. */
    setup: SetupStep[];
    prompts: Prompt[];
};

const number = new Intl.NumberFormat();

export default function Home(props: Props) {
    const { can_connect, can_manage_providers, mcp_url, calls, totals, attention, setup, prompts } = props;
    const started = calls.length > 0;
    const steps = setup.some((step) => !step.done) && <GetStarted setup={setup} />;
    const examples = prompts.length > 0 && <TryAsking prompts={prompts} canManage={can_manage_providers} />;

    // Keys and agents are often connected elsewhere, and calls come from agents, so the page notices by itself.
    usePoll(5000, { only: ['calls', 'totals', 'attention', 'setup', 'prompts'] });

    if (!started) {
        return (
            <>
                <Banner />
                <p className="max-w-prose text-sm text-muted-foreground">
                    This page changes when your first call arrives.
                </p>
                <Attention warnings={attention} />
                {steps}
                {can_connect && (
                    <Section id="connect" title="Connect an agent">
                        <ConnectAgent url={mcp_url} className="sm:grid-cols-2 xl:grid-cols-3" />
                        <p className="max-w-prose text-sm text-muted-foreground">
                            Calling the API from your own code? Use an <TextLink href="/keys">API key</TextLink>.
                        </p>
                    </Section>
                )}
                {examples}
            </>
        );
    }

    return (
        <>
            <Banner />
            <div className="dashboard-toolbar">
                <p className="max-w-prose text-sm text-muted-foreground">
                    What your agents did lately, and what needs your attention.
                </p>
                {can_connect && (
                    <Button nativeButton={false} render={<Link href="/keys/agents" />}>
                        <PlusIcon data-icon="inline-start" />
                        Connect an agent
                    </Button>
                )}
            </div>
            <Attention warnings={attention} />
            <ThisMonth totals={totals} />
            <Section id="latest" title="Latest calls" more={<TextLink href="/activity">All activity</TextLink>}>
                <CallTable calls={calls} link={(call) => ({ href: `/activity?call=${call.id}` })} />
            </Section>
            {steps}
            {examples}
        </>
    );
}

function Section({ id, title, more, children }: { id: string; title: string; more?: ReactNode; children: ReactNode }) {
    return (
        <section aria-labelledby={`${id}-title`} id={id} className="grid scroll-mt-4 gap-3 pt-2">
            <div className="flex items-baseline justify-between gap-4">
                <h2 id={`${id}-title`} className="text-base font-medium">
                    {title}
                </h2>
                {more && <span className="text-sm">{more}</span>}
            </div>
            {children}
        </section>
    );
}

function Attention({ warnings }: { warnings: Warning[] }) {
    if (warnings.length === 0) return null;

    return (
        <Section id="attention" title="Needs attention">
            <ul className="surface-frame divide-y bg-card text-sm">
                {warnings.map((warning) => (
                    <li key={warning.text} className="flex items-start gap-2 px-3 py-2.5">
                        <WarningIcon aria-hidden className="mt-0.5 size-4 shrink-0 text-warning" />
                        <span className="min-w-0 flex-1 wrap-anywhere">{warning.text}</span>
                        <TextLink href={warning.href} className="shrink-0">
                            {warning.action}
                        </TextLink>
                    </li>
                ))}
            </ul>
        </Section>
    );
}

function ThisMonth({ totals }: { totals: Totals[] }) {
    const sum = (of: (total: Totals) => number) => totals.reduce((all, total) => all + of(total), 0);
    const spent = totals.map(({ currency, counted_micro }) => formatMoney(counted_micro, currency)).join(' and ');

    return (
        <Section id="month" title="This month" more={<TextLink href="/billing">Budgets</TextLink>}>
            <dl className="surface-frame grid divide-y bg-card sm:grid-cols-3 sm:divide-x sm:divide-y-0">
                <Figure label="Calls" value={number.format(sum((total) => total.calls))} />
                <Figure label="Failed" value={number.format(sum((total) => total.failed))} />
                <Figure label="Counted against budgets" value={spent || 'Nothing yet'} />
            </dl>
        </Section>
    );
}

function Figure({ label, value }: { label: string; value: string }) {
    return (
        <div className="dither-corner grid gap-1 p-4">
            <dt className="text-sm text-muted-foreground">{label}</dt>
            <dd className="text-xl font-medium tabular-nums">{value}</dd>
        </div>
    );
}

function GetStarted({ setup }: { setup: SetupStep[] }) {
    return (
        <Section id="setup" title="Get started">
            <ol className="surface-frame divide-y bg-card text-sm">
                {setup.map((step) => (
                    <li key={step.title} className="flex items-center gap-2 px-3 py-2.5">
                        <Pop done={step.done}>
                            {step.done ? (
                                <CheckCircleIcon className="size-4 text-success" />
                            ) : (
                                <CircleIcon className="size-4 text-muted-foreground" />
                            )}
                        </Pop>
                        {step.done ? (
                            <>
                                <span className="text-muted-foreground">{step.title}</span>
                                <span className="sr-only">, done</span>
                            </>
                        ) : (
                            <TextLink href={step.href}>{step.title}</TextLink>
                        )}
                    </li>
                ))}
            </ol>
        </Section>
    );
}

function TryAsking({ prompts, canManage }: { prompts: Prompt[]; canManage: boolean }) {
    return (
        <Section id="try" title="Try asking">
            <p className="max-w-prose text-sm text-muted-foreground">
                Paste one into an agent that is connected to this workspace. Each needs its provider connected.
            </p>
            <ul className="grid gap-3 lg:grid-cols-2">
                {prompts.map(({ label, text, provider }) => (
                    <li key={label} className="surface-frame flex min-w-0 flex-col gap-3 bg-card p-3">
                        <div className="flex items-center gap-3">
                            <ProviderLogo id={provider.id} name={provider.name} />
                            <div className="min-w-0 flex-1">
                                <p className="text-sm font-medium">{label}</p>
                                <p className="text-xs text-muted-foreground">With {provider.name}</p>
                            </div>
                            <ProviderAccess provider={provider} canManage={canManage} />
                        </div>
                        <CopyCode code={text} label="question" />
                    </li>
                ))}
            </ul>
        </Section>
    );
}

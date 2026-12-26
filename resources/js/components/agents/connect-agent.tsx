import { useState } from 'react';

import { CopyCode } from '@/components/copy-code';
import { PlugIcon } from '@/components/icons';
import { Morph, MorphContent, MorphDescription, MorphTitle, MorphTrigger } from '@/components/morph';
import { Button } from '@/components/ui/button';
import { DialogHeader } from '@/components/ui/dialog';
import { cn } from '@/lib/utils';

import { type Guide, guides, type Logo } from './guides';

/** An agent such as Claude that someone connected by signing in. */
export type ConnectedAgent = {
    id: number;
    name: string;
    host: string;
    owner_name: string | null;
    created_at: string;
    last_used_at: string | null;
    /** The kinds of tools it may use. Empty for every tool. */
    only: string[];
    /** The only sites it may send data to. Empty for every site. */
    sites: string[];
};

// Works before any provider is connected.
const firstPrompt = 'Use AgentsRouter to find a tool that searches the web, and tell me what it costs.';

/** The agents we have steps for, each with a button that shows them. */
export function ConnectAgent({ url, className }: { url: string; className?: string }) {
    return (
        <div className="grid gap-2">
            <ul className={cn('grid gap-3', className)}>
                {guides.map((guide) => (
                    <li key={guide.name} className="surface-frame flex min-w-0 items-center gap-3 bg-card p-3">
                        <AgentLogo logo={guide.logo} />
                        <div className="min-w-0 flex-1">
                            <p className="text-sm font-medium">{guide.name}</p>
                            <p className="text-xs text-muted-foreground">{guide.kind}</p>
                        </div>
                        <Steps guide={guide} url={url} />
                    </li>
                ))}
            </ul>
            <p className="text-xs text-muted-foreground">
                Names and logos belong to their owners. We are not affiliated with them.
            </p>
        </div>
    );
}

function AgentLogo({ logo }: { logo?: Logo }) {
    if (!logo) {
        return (
            <span className="grid size-10 shrink-0 place-items-center text-muted-foreground">
                <PlugIcon size={24} />
            </span>
        );
    }
    // A spaced file is drawn larger, so that its logo is as big as the others. The space
    // reaches into the row's padding and gap, which are wider, so it stays empty.
    const size = logo.spaced ? 'size-14 -m-2 max-w-none shrink-0' : 'size-8 m-1 shrink-0';

    return (
        <>
            <img src={logo.src} alt="" className={cn(size, logo.dark && 'dark:hidden')} />
            {logo.dark && <img src={logo.dark} alt="" className={cn(size, 'hidden dark:block')} />}
        </>
    );
}

function Steps({ guide, url }: { guide: Guide; url: string }) {
    const [open, setOpen] = useState(false);

    return (
        <Morph open={open} onOpenChange={setOpen}>
            <MorphTrigger render={<Button variant="outline" size="sm" aria-label={`Connect ${guide.name}`} />}>
                Connect
            </MorphTrigger>
            <MorphContent className="sm:w-lg sm:max-w-lg">
                <DialogHeader>
                    <MorphTitle>Connect {guide.name}</MorphTitle>
                    {guide.note && <MorphDescription>{guide.note}</MorphDescription>}
                </DialogHeader>
                <ol className="grid min-w-0 list-decimal gap-4 ps-5 text-sm marker:text-muted-foreground">
                    {guide.steps(url).map((step, index) => (
                        <li key={index} className="ps-1">
                            <div className="grid min-w-0 gap-2">
                                <p>{step.text}</p>
                                {step.code && <CopyCode code={step.code} label={step.label ?? 'code'} />}
                            </div>
                        </li>
                    ))}
                </ol>
                <div className="grid min-w-0 gap-2 border-t border-dashed pt-4 text-sm">
                    <p className="text-muted-foreground">Then try asking:</p>
                    <CopyCode code={firstPrompt} label="question" />
                </div>
            </MorphContent>
        </Morph>
    );
}

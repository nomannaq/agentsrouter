import { Link } from '@inertiajs/react';
import { motion } from 'motion/react';
import { type ReactNode, useEffect, useRef, useState } from 'react';

import { ArrowLeftIcon, ChevronRightIcon, MaximizeIcon, XIcon } from '@/components/icons';
import { MorphPanel } from '@/components/morph';
import { RegionBadge } from '@/components/region-badge';
import { categoryNames, countTools, type ListedTool, ToolIcon, ToolLink, ToolPrice } from '@/components/tools/tool';
import { type ShownTool, ToolDetails } from '@/components/tools/tool-details';
import { Button } from '@/components/ui/button';
import { DialogClose, DialogDescription, DialogTitle } from '@/components/ui/dialog';
import { Skeleton } from '@/components/ui/skeleton';

import { KeyActions } from './dialogs';
import { ProviderLogo, type ProviderKey } from './provider';
import { type CatalogProvider, ProviderAccess, ProviderNeeds } from './provider-access';
import { KeyStatus } from './provider-list';

export type OpenProvider = {
    provider: CatalogProvider;
    saved?: ProviderKey;
    /** The provider's tools. Undefined when a search listed one of them, so there is no provider to go back to. */
    tools?: ListedTool[];
    /** The chosen tool. Without it the panel lists the tools. */
    tool?: ListedTool;
    /** The rest about the chosen tool, once the server sent it. */
    details?: ShownTool;
    /** The id of the row it grows out of. */
    from: string;
};

/** A provider and its tools in the middle of the window. It is open while there is a provider. */
export function ProviderPanel({
    open,
    canManage,
    onTool,
    onClose,
}: {
    open: OpenProvider | null;
    canManage: boolean;
    /** Shows a tool, or the list of tools without one. */
    onTool: (tool?: ListedTool) => void;
    onClose: () => void;
}) {
    // The last provider stays in the panel while it closes.
    const [shown, setShown] = useState(open);
    if (open && open !== shown) setShown(open);

    // Always there, because a panel that starts out open wouldn't grow.
    return (
        <MorphPanel open={open != null} from={shown?.from ?? ''} onClose={onClose}>
            {shown && <Contents shown={shown} canManage={canManage} onTool={onTool} />}
        </MorphPanel>
    );
}

function Contents({
    shown: { provider, saved, tools, tool, details },
    canManage,
    onTool,
}: {
    shown: OpenProvider;
    canManage: boolean;
    onTool: (tool?: ListedTool) => void;
}) {
    return (
        <>
            <header className="flex items-center gap-3 border-b p-3">
                {tool && tools && (
                    <Button
                        variant="ghost"
                        size="icon-sm"
                        aria-label={`All ${provider.name} tools`}
                        onClick={() => onTool()}
                    >
                        <ArrowLeftIcon />
                    </Button>
                )}
                <ProviderLogo id={provider.id} name={provider.name} />
                <div className="grid min-w-0 flex-1 gap-1">
                    <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
                        <DialogTitle>{tool ? tool.name : provider.name}</DialogTitle>
                        <RegionBadge region={provider.data_region} />
                    </div>
                    <DialogDescription className="text-xs">
                        {tool
                            ? `${provider.name} · ${tool.category.label}`
                            : `${countTools(tools ?? [])} · ${categoryNames(tools ?? [])}`}
                    </DialogDescription>
                </div>
                <div className="flex shrink-0 self-start">
                    {tool && (
                        <Button
                            variant="ghost"
                            size="icon-sm"
                            nativeButton={false}
                            render={<Link href={`/tools/${provider.id}/${tool.id}`} />}
                            aria-label={`Open ${tool.name} on its own page`}
                        >
                            <MaximizeIcon />
                        </Button>
                    )}
                    <DialogClose render={<Button variant="ghost" size="icon-sm" />} aria-label="Close">
                        <XIcon />
                    </DialogClose>
                </div>
            </header>
            <View key={tool?.id}>
                <div className="flex flex-wrap items-center justify-between gap-x-4 gap-y-2 border-b p-3">
                    <div className="flex min-w-0 flex-1 flex-wrap items-center gap-x-2 gap-y-1 text-xs text-muted-foreground">
                        {saved ? (
                            <KeyStatus saved={saved} full />
                        ) : (
                            <ProviderNeeds provider={provider} canManage={canManage} />
                        )}
                    </div>
                    {saved && canManage ? (
                        <KeyActions saved={saved} provider={provider} />
                    ) : (
                        !saved && <ProviderAccess provider={provider} canManage={canManage} />
                    )}
                </div>
                {tool ? (
                    <div className="grid gap-6 p-3">
                        <p className="max-w-prose">{tool.description}</p>
                        {details ? <ToolDetails tool={details} providerName={provider.name} /> : <Loading />}
                    </div>
                ) : (
                    <ul aria-label={`${provider.name} tools`} className="divide-y divide-border">
                        {tools?.map((listed) => (
                            <PanelTool key={listed.id} tool={listed} onOpen={onTool} />
                        ))}
                    </ul>
                )}
            </View>
        </>
    );
}

// What scrolls below the header. It takes the focus each time it changes, because the button that was clicked is gone,
// and the arrow keys then scroll it.
function View({ children }: { children: ReactNode }) {
    const view = useRef<HTMLDivElement>(null);
    useEffect(() => view.current?.focus({ preventScroll: true }), []);

    return (
        <div ref={view} tabIndex={-1} className="min-h-0 overflow-y-auto overscroll-contain">
            <motion.div initial={{ opacity: 0 }} animate={{ opacity: 1 }}>
                {children}
            </motion.div>
        </div>
    );
}

// The whole row opens the tool: the link covers it.
function PanelTool({ tool, onOpen }: { tool: ListedTool; onOpen: (tool: ListedTool) => void }) {
    return (
        <li className="group relative grid grid-cols-[minmax(0,1fr)_auto] items-center gap-x-4 gap-y-1 p-3 hover:bg-muted/50 sm:grid-cols-[minmax(0,1fr)_auto_auto]">
            <div className="flex min-w-0 items-center gap-3">
                <ToolIcon tool={tool} />
                <div className="grid min-w-0 gap-0.5">
                    <ToolLink tool={tool} onOpen={onOpen} />
                    <p className="line-clamp-2 text-muted-foreground">{tool.description}</p>
                </div>
            </div>
            {/* On a phone the price goes below, in line with the name. */}
            <div className="order-last col-span-2 ps-11 sm:order-none sm:col-span-1 sm:ps-0">
                <ToolPrice tool={tool} />
            </div>
            <ChevronRightIcon
                aria-hidden
                className="size-4 text-muted-foreground transition-transform group-hover:translate-x-0.5 motion-reduce:transition-none"
            />
        </li>
    );
}

function Loading() {
    return (
        <div role="status" aria-label="Loading the tool" className="grid gap-3">
            <Skeleton className="h-5 w-28" />
            <Skeleton className="h-24" />
            <Skeleton className="h-5 w-28" />
            <Skeleton className="h-40" />
        </div>
    );
}

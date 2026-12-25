import { Link, usePoll } from '@inertiajs/react';
import { useEffect } from 'react';

import { CheckCircleIcon, ClockIcon } from '@/components/icons';
import { TextLink } from '@/components/text-link';
import { Button } from '@/components/ui/button';
import { cn } from '@/lib/utils';

import { Connect } from './dialogs';
import type { ProviderKey } from './provider';

export type CatalogProvider = {
    id: string;
    name: string;
    homepage: string;
    key_hint?: string;
    data_region: string;
    /** People sign in to it on the Apps tab. Then connected is about the person looking. */
    uses_account: boolean;
    /** Empty when the workspace has no key for the provider. */
    key_state: ProviderKey['state'] | '';
    connected: boolean;
    /** The provider's key check is probably still running. */
    checking: boolean;
};

/** Whether calls can use the provider, and what to do when they can't. */
export function ProviderAccess({ provider, canManage }: { provider: CatalogProvider; canManage: boolean }) {
    if (provider.connected) {
        const Icon = provider.checking ? ClockIcon : CheckCircleIcon;

        // Text and not a badge: "Connected" doesn't fit one, and it repeats on every tool of the provider.
        return (
            <span
                className={cn('flex items-center gap-1.5 text-sm', provider.checking ? 'text-warning' : 'text-success')}
            >
                <Icon aria-hidden className="size-4 shrink-0" />
                {provider.checking ? 'Checking' : 'Connected'}
            </span>
        );
    }
    if (!canManage) {
        return <span className="text-sm text-muted-foreground">Not connected</span>;
    }
    if (provider.uses_account) {
        return (
            <Button
                variant="outline"
                size="sm"
                nativeButton={false}
                render={<Link href="/tools/apps" />}
                aria-label={`Connect ${provider.name}`}
            >
                Connect
            </Button>
        );
    }
    if (provider.key_state === 'invalid') {
        return <Connect provider={provider} replace />;
    }
    if (provider.key_state === 'disabled') {
        return (
            <TextLink href="/tools" aria-label={`Manage the disabled ${provider.name} key`} className="text-sm">
                Manage
            </TextLink>
        );
    }

    return <Connect provider={provider} />;
}

/** What is still missing before a call works. */
export function ProviderNeeds({ provider, canManage }: { provider: CatalogProvider; canManage: boolean }) {
    if (!provider.uses_account && provider.connected) return null;

    return (
        <p className="max-w-prose text-sm text-muted-foreground">
            {provider.uses_account ? (
                <>
                    Calls read the {provider.name} account of the person who made the API key or connected the agent,
                    and only if they allowed it. <TextLink href="/tools/apps">Choose which may use yours</TextLink>
                </>
            ) : canManage ? (
                `Calls need your own ${provider.name} key.`
            ) : (
                `Calls need a ${provider.name} key. Ask an owner or admin of this workspace to connect it.`
            )}
        </p>
    );
}

/** Reloads these props until the provider has checked the saved key. */
export function useKeyCheckPoll(checking: boolean, ...props: string[]) {
    const { start, stop } = usePoll(3000, { only: props }, { autoStart: false });
    useEffect(() => (checking ? start() : stop()), [checking, start, stop]);
}

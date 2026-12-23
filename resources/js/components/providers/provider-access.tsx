import { Link, usePoll } from '@inertiajs/react';
import { CheckCircleIcon, ClockCircleIcon } from '@solar-icons/react/linear';
import { useEffect } from 'react';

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
        const Icon = provider.checking ? ClockCircleIcon : CheckCircleIcon;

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
            <TextLink
                href="/tools/providers"
                aria-label={`Manage the disabled ${provider.name} key`}
                className="text-sm"
            >
                Manage
            </TextLink>
        );
    }

    return <Connect provider={provider} />;
}

/** Reloads a prop until the provider has checked the saved key. */
export function useKeyCheckPoll(checking: boolean, prop: string) {
    const { start, stop } = usePoll(3000, { only: [prop] }, { autoStart: false });
    useEffect(() => (checking ? start() : stop()), [checking, start, stop]);
}

import { usePoll } from '@inertiajs/react';
import { useEffect } from 'react';

import { StatusBadge } from '@/components/status-badge';
import { TextLink } from '@/components/text-link';

import { Connect } from './dialogs';
import type { Connection } from './provider';

export type CatalogProvider = {
    id: string;
    name: string;
    homepage: string;
    key_hint?: string;
    data_region: string;
    /** Empty when the workspace has no key for the provider. */
    key_state: Connection['state'] | '';
    connected: boolean;
    /** The provider's key check is probably still running. */
    checking: boolean;
};

/** Whether calls can use the provider, and what to do when they can't. */
export function ProviderAccess({ provider, canManage }: { provider: CatalogProvider; canManage: boolean }) {
    if (provider.connected) {
        return (
            <StatusBadge
                status={provider.checking ? 'pending' : 'active'}
                label={provider.checking ? 'Checking' : 'Connected'}
            />
        );
    }
    if (!canManage) {
        return <span className="text-sm text-muted-foreground">Not connected</span>;
    }
    if (provider.key_state === 'invalid') {
        return <Connect provider={provider} replace />;
    }
    if (provider.key_state === 'disabled') {
        return (
            <TextLink
                href="/connections"
                aria-label={`Manage the disabled ${provider.name} connection`}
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

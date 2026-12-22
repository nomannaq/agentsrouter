import { router, usePage } from '@inertiajs/react';
import { useEffect } from 'react';

/** Tells the server which workspace this page shows, so it can refuse a change after a switch in another tab. */
export function useWorkspaceHeader() {
    const { current_org_id } = usePage().props;

    useEffect(
        () =>
            router.on('before', ({ detail: { visit } }) => {
                if (current_org_id) visit.headers['X-Workspace'] = String(current_org_id);
            }),
        [current_org_id],
    );
}

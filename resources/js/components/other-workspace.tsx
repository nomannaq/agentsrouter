import { router, usePage } from '@inertiajs/react';

import { Button } from '@/components/ui/button';

/** Asks before switching when a link was made for another workspace than the current one. */
export function OtherWorkspace() {
    const { orgs, current_org_id, linked_workspace: linked } = usePage().props;
    const current = orgs?.find(({ id }) => id === current_org_id)?.name;
    if (!linked) return null;

    return (
        <div className="surface-frame flex flex-wrap items-center justify-between gap-x-4 gap-y-2 bg-card p-3">
            {linked.id === 0 ? (
                <p className="text-sm">
                    This link is for a workspace you aren’t in. Ask someone there to invite you or to make the change.
                </p>
            ) : (
                <>
                    <p className="text-sm wrap-anywhere">
                        This link is for <span className="font-medium">{linked.name}</span>
                        {current && `, and you’re in ${current}`}. Switch to make the change there.
                    </p>
                    <Button size="sm" onClick={() => router.post(`/orgs/${linked.id}/switch?back`)}>
                        Switch workspace
                    </Button>
                </>
            )}
        </div>
    );
}

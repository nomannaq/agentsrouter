import { Link, usePage } from '@inertiajs/react';
import { Fragment, type ReactNode } from 'react';

import { Arrival } from '@/components/pixel-reveal';
import { useWorkspaceHeader } from '@/hooks/use-workspace-header';

export default function AuthLayout({ children }: { children: ReactNode }) {
    useWorkspaceHeader();
    const { component, flash, props } = usePage();
    const status = typeof flash.status === 'string' ? flash.status : props.status;

    // A workspace was just created. Signing in and consent stay still.
    const place = component.startsWith('onboarding/') ? `onboarding:${props.current_org_id}` : null;

    return (
        // The clip is for Arrival's halo.
        <div className="overflow-clip">
            <main className="mx-auto flex min-h-svh w-full max-w-md flex-col justify-center gap-6 p-6">
                <Link href="/" className="self-center font-semibold">
                    agentsrouter
                </Link>
                {status && (
                    <p role="status" className="rounded-lg border px-3 py-2 text-sm">
                        {status}
                    </p>
                )}
                <Arrival place={place}>
                    <div className="surface-frame bg-card p-4 sm:p-5">
                        <Fragment key={props.current_org_id}>{children}</Fragment>
                    </div>
                </Arrival>
            </main>
        </div>
    );
}

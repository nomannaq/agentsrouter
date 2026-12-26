import { Link, usePage } from '@inertiajs/react';
import { Fragment, type ReactNode, useEffect } from 'react';

import { Arrival } from '@/components/arrival';
import { useWorkspaceHeader } from '@/hooks/use-workspace-header';
import { expectWelcome } from '@/lib/welcome';

export default function AuthLayout({ children }: { children: ReactNode }) {
    useWorkspaceHeader();
    const { component, flash, props } = usePage();
    const status = typeof flash.status === 'string' ? flash.status : props.status;

    // Logging in and signing up lead to Home, which then plays its picture once. Invitations and consent don't count.
    const signingIn = component.startsWith('auth/') || component.startsWith('onboarding/');
    useEffect(() => {
        if (signingIn) expectWelcome();
    }, [signingIn]);

    // A workspace was just created. Signing in and consent stay still.
    const place = component.startsWith('onboarding/') ? `onboarding:${props.current_org_id}` : null;

    return (
        <>
            <main className="mx-auto flex min-h-svh w-full max-w-md flex-col justify-center gap-6 p-6">
                <Link href="/" className="self-center font-semibold">
                    agentsrouter
                </Link>
                {status && (
                    <p role="status" className="rounded-lg border px-3 py-2 text-sm">
                        {status}
                    </p>
                )}
                <div className="surface-frame bg-card p-4 sm:p-5">
                    <Fragment key={props.current_org_id}>{children}</Fragment>
                </div>
            </main>
            <Arrival place={place} />
        </>
    );
}

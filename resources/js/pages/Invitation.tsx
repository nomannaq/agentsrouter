import { Form, Link, usePage } from '@inertiajs/react';
import { CheckIcon, Logout2Icon } from '@solar-icons/react/linear';

import { TextLink } from '@/components/text-link';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Spinner } from '@/components/ui/spinner';
import { roleLabel } from '@/lib/roles';

// Auth layout (app.tsx): this route is not behind orgs.Member, so the invitee may have no current org for the sidebar.

type InvitationState = 'pending' | 'accepted' | 'declined' | 'revoked' | 'expired';

type InvitationDetails = {
    org_name: string;
    role: string;
    state: InvitationState;
    expires_at: string;
};

type Props = {
    invitation: InvitationDetails | null;
    wrong_account?: boolean;
    signed_in_as?: string;
    guest?: boolean;
    has_account?: boolean;
};

const closedMessage: Record<Exclude<InvitationState, 'pending'>, string> = {
    accepted: 'This invitation has already been accepted.',
    declined: 'You declined this invitation.',
    revoked: 'This invitation was revoked.',
    expired: 'This invitation has expired.',
};

const dateTimeFormat = new Intl.DateTimeFormat(undefined, { dateStyle: 'medium', timeStyle: 'short' });

function formatWhen(value: string) {
    return dateTimeFormat.format(new Date(value));
}

export default function Invitation({ invitation, wrong_account, signed_in_as, guest, has_account }: Props) {
    if (guest) {
        return <Guest hasAccount={has_account ?? false} />;
    }

    if (wrong_account && signed_in_as) {
        return <WrongAccount email={signed_in_as} />;
    }

    if (!invitation) {
        return <Invalid />;
    }

    return (
        <section className="grid gap-4">
            <div className="grid gap-2">
                <h1 className="text-xl font-semibold">Join {invitation.org_name}</h1>
                <p className="text-sm text-muted-foreground">
                    You've been invited as <Badge variant="secondary">{roleLabel(invitation.role)}</Badge>.
                </p>
                {invitation.state === 'pending' && (
                    <p className="text-sm text-muted-foreground">Expires {formatWhen(invitation.expires_at)}.</p>
                )}
            </div>
            {invitation.state === 'pending' ? <Accept /> : <Closed state={invitation.state} />}
        </section>
    );
}

// A dead end still needs a way out: the dashboard when signed in, logging in otherwise.
function Invalid() {
    const { user } = usePage<{ user: { name: string; email: string } | null }>().props;

    return (
        <section className="grid gap-4">
            <div className="grid gap-2">
                <h1 className="text-xl font-semibold">This invitation isn't valid</h1>
                <p className="text-sm text-muted-foreground">
                    The link may be wrong, or the invitation was revoked or has expired. Ask the person who invited you
                    to send a new one.
                </p>
            </div>
            {user ? (
                <Button nativeButton={false} render={<Link href="/overview" />}>
                    Go to dashboard
                </Button>
            ) : (
                <Button nativeButton={false} render={<Link href="/login" />}>
                    Log in
                </Button>
            )}
        </section>
    );
}

// The server says whether the invited email has an account, so only the step that can work is offered.
function Guest({ hasAccount }: { hasAccount: boolean }) {
    return (
        <section className="grid gap-4">
            <div className="grid gap-2">
                <h1 className="text-xl font-semibold">You've been invited to join an organisation on agentsrouter</h1>
                <p className="text-sm text-muted-foreground">
                    {hasAccount
                        ? 'Log in with the email address this invitation was sent to.'
                        : 'Create an account with the email address this invitation was sent to.'}
                </p>
            </div>
            {hasAccount ? (
                <Button nativeButton={false} render={<Link href="/login" />}>
                    Log in
                </Button>
            ) : (
                <Button nativeButton={false} render={<Link href="/register" />}>
                    Create account
                </Button>
            )}
        </section>
    );
}

function WrongAccount({ email }: { email: string }) {
    const { url } = usePage();

    return (
        <section className="grid gap-4">
            <div className="grid gap-2">
                <h1 className="text-xl font-semibold">This invitation is for a different account</h1>
                <p className="text-sm text-muted-foreground">
                    You're signed in as <strong>{email}</strong>. This invitation was sent to another email address.
                </p>
            </div>
            <div className="grid gap-3">
                <Form action={`${url}/switch`} method="post">
                    {({ processing }) => (
                        <Button type="submit" disabled={processing}>
                            {processing ? (
                                <Spinner data-icon="inline-start" />
                            ) : (
                                <Logout2Icon data-icon="inline-start" />
                            )}
                            Sign out and switch account
                        </Button>
                    )}
                </Form>
                <TextLink href="/overview">Go to dashboard</TextLink>
            </div>
        </section>
    );
}

function Accept() {
    const { url } = usePage();

    return (
        <div className="grid gap-3">
            <div className="flex gap-2">
                <Form action={url} method="post">
                    {({ processing }) => (
                        <Button type="submit" disabled={processing}>
                            {processing ? <Spinner data-icon="inline-start" /> : <CheckIcon data-icon="inline-start" />}
                            Accept
                        </Button>
                    )}
                </Form>
                <Form action={`${url}/decline`} method="post">
                    {({ processing }) => (
                        <Button type="submit" variant="outline" disabled={processing}>
                            Decline
                        </Button>
                    )}
                </Form>
            </div>
            <TextLink href="/overview">Decide later</TextLink>
        </div>
    );
}

function Closed({ state }: { state: Exclude<InvitationState, 'pending'> }) {
    return (
        <div className="grid gap-3">
            <p className="text-sm">{closedMessage[state]}</p>
            {(state === 'revoked' || state === 'expired') && (
                <p className="text-sm text-muted-foreground">Ask the person who invited you to send a new one.</p>
            )}
            <TextLink href="/overview">Go to the dashboard</TextLink>
        </div>
    );
}

import { Form, usePage } from '@inertiajs/react';
import { CheckIcon } from 'lucide-react';

import { EmptyState } from '@/components/empty-state';
import { TextLink } from '@/components/text-link';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Spinner } from '@/components/ui/spinner';
import { roleLabel } from '@/lib/roles';

// Auth layout (app.tsx): this route is not behind orgs.Member, so the invitee may have no current org for the sidebar.

type InvitationState = 'pending' | 'accepted' | 'revoked' | 'expired';

type InvitationDetails = {
    org_name: string;
    role: string;
    state: InvitationState;
    expires_at: string;
};

type Props = {
    invitation: InvitationDetails | null;
};

const closedMessage: Record<Exclude<InvitationState, 'pending'>, string> = {
    accepted: 'This invitation has already been accepted.',
    revoked: 'This invitation was revoked.',
    expired: 'This invitation has expired.',
};

const dateTimeFormat = new Intl.DateTimeFormat(undefined, { dateStyle: 'medium', timeStyle: 'short' });

function formatWhen(value: string) {
    return dateTimeFormat.format(new Date(value));
}

export default function Invitation({ invitation }: Props) {
    if (!invitation) {
        return (
            <EmptyState
                title="This invitation isn't valid"
                description="It may have expired, or it was sent to a different email address than the one you're signed in with."
            />
        );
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

function Accept() {
    const { url } = usePage();

    return (
        <Form action={url} method="post">
            {({ processing }) => (
                <Button type="submit" disabled={processing}>
                    {processing ? <Spinner data-icon="inline-start" /> : <CheckIcon data-icon="inline-start" />}
                    Accept
                </Button>
            )}
        </Form>
    );
}

function Closed({ state }: { state: Exclude<InvitationState, 'pending'> }) {
    return (
        <div className="grid gap-3">
            <p className="text-sm">{closedMessage[state]}</p>
            <TextLink href="/overview">Go to the dashboard</TextLink>
        </div>
    );
}

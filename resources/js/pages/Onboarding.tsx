import { Form } from '@inertiajs/react';

import { FormField } from '@/components/form-field';
import { TextLink } from '@/components/text-link';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardAction, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Spinner } from '@/components/ui/spinner';
import { roleLabel } from '@/lib/roles';

type PendingInvitation = { id: number; org_name: string; role: string; expires_at: string };

type Props = { suggested_name: string; invitations: PendingInvitation[] };

const dateFormat = new Intl.DateTimeFormat(undefined, { dateStyle: 'medium' });

export default function Onboarding({ suggested_name, invitations }: Props) {
    const invited = invitations.length > 0;

    return (
        <>
            {invited && (
                <section className="grid gap-3">
                    <div className="grid gap-1">
                        <h1 className="text-xl font-semibold">You've been invited</h1>
                        <p className="text-sm text-muted-foreground">Join an organisation your team already uses.</p>
                    </div>
                    {invitations.map((invitation) => (
                        <Invitation key={invitation.id} invitation={invitation} />
                    ))}
                </section>
            )}
            <div className="grid gap-1">
                {!invited && <p className="text-sm text-muted-foreground">Step 1 of 3</p>}
                <h2 className={invited ? 'text-base font-semibold' : 'text-xl font-semibold'}>
                    {invited ? 'Or create your own organisation' : 'Create your organisation'}
                </h2>
                <p className="text-sm text-muted-foreground">
                    Your organisation holds your API keys, balance and team. You can rename it and invite people later.
                </p>
            </div>
            <Form action="/onboarding" method="post" className="grid gap-4">
                {({ errors, processing }) => (
                    <>
                        <FormField
                            label="Organisation name"
                            name="name"
                            defaultValue={suggested_name}
                            maxLength={100}
                            required
                            autoFocus={!invited}
                            error={errors.name}
                        />
                        <Button
                            type="submit"
                            variant={invited ? 'outline' : 'default'}
                            className="w-full"
                            disabled={processing}
                        >
                            {processing && <Spinner data-icon="inline-start" />}
                            {invited ? 'Create organisation' : 'Continue'}
                        </Button>
                    </>
                )}
            </Form>
            <p className="text-sm text-muted-foreground">
                <TextLink href="/logout" method="post">
                    Log out
                </TextLink>
            </p>
        </>
    );
}

function Invitation({ invitation }: { invitation: PendingInvitation }) {
    const action = `/onboarding/invitations/${invitation.id}`;

    return (
        <Card size="sm">
            <CardHeader>
                <CardTitle>{invitation.org_name}</CardTitle>
                <CardDescription>
                    <Badge variant="secondary">{roleLabel(invitation.role)}</Badge> · Expires{' '}
                    {dateFormat.format(new Date(invitation.expires_at))}
                </CardDescription>
                <CardAction className="flex gap-2">
                    <Form action={`${action}/decline`} method="post">
                        {({ processing }) => (
                            <Button type="submit" variant="ghost" size="sm" disabled={processing}>
                                Decline
                            </Button>
                        )}
                    </Form>
                    <Form action={action} method="post">
                        {({ processing }) => (
                            <Button type="submit" size="sm" disabled={processing}>
                                {processing && <Spinner data-icon="inline-start" />}
                                Join
                            </Button>
                        )}
                    </Form>
                </CardAction>
            </CardHeader>
        </Card>
    );
}

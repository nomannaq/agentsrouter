import { Form } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Spinner } from '@/components/ui/spinner';

export default function VerifyEmail({ email }: { email: string }) {
    return (
        <>
            <div className="grid gap-1">
                <h1 className="text-xl font-semibold">Check your inbox</h1>
                <p className="text-sm text-muted-foreground">
                    We sent a link to {email}. Open it to verify your email and continue.
                </p>
            </div>
            <div className="flex gap-2">
                <Form action="/email/verification-notification" method="post">
                    {({ processing }) => (
                        <Button type="submit" disabled={processing}>
                            {processing && <Spinner data-icon="inline-start" />}
                            Send a new link
                        </Button>
                    )}
                </Form>
                <Form action="/logout" method="post">
                    <Button type="submit" variant="outline">
                        Log out
                    </Button>
                </Form>
            </div>
        </>
    );
}

import { Form } from '@inertiajs/react';

import { FormField } from '@/components/form-field';
import { TextLink } from '@/components/text-link';
import { Button } from '@/components/ui/button';
import { Spinner } from '@/components/ui/spinner';

export default function ForgotPassword() {
    return (
        <div className="grid gap-6">
            <header className="grid gap-2 text-center">
                <h1 className="text-xl font-semibold text-balance">Forgot your password?</h1>
                <p className="text-sm text-balance text-muted-foreground">
                    Enter your email and we'll send you a link to reset it.
                </p>
            </header>
            <Form action="/forgot-password" method="post" className="grid gap-4">
                {({ errors, processing }) => (
                    <>
                        <FormField
                            label="Email"
                            name="email"
                            type="email"
                            autoComplete="username"
                            required
                            autoFocus
                            error={errors.email}
                        />
                        <Button type="submit" disabled={processing}>
                            {processing && <Spinner data-icon="inline-start" />}
                            Send reset link
                        </Button>
                    </>
                )}
            </Form>
            <TextLink href="/login" className="justify-self-center text-sm">
                Back to log in
            </TextLink>
        </div>
    );
}

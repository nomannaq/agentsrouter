import { Form } from '@inertiajs/react';

import { FormField } from '@/components/form-field';
import { Button } from '@/components/ui/button';
import { Spinner } from '@/components/ui/spinner';

export default function ResetPassword({ token, email }: { token: string; email: string }) {
    return (
        <>
            <h1 className="text-xl font-semibold">Choose a new password</h1>
            <Form
                action="/reset-password"
                method="post"
                resetOnError={['password', 'password_confirmation']}
                className="grid gap-4"
            >
                {({ errors, processing }) => (
                    <>
                        <input type="hidden" name="token" value={token} />
                        <FormField
                            label="Email"
                            name="email"
                            type="email"
                            autoComplete="username"
                            defaultValue={email}
                            readOnly
                            error={errors.email}
                        />
                        <FormField
                            label="New password"
                            name="password"
                            type="password"
                            minLength={8}
                            autoComplete="new-password"
                            required
                            autoFocus
                            error={errors.password}
                        />
                        <FormField
                            label="Confirm new password"
                            name="password_confirmation"
                            type="password"
                            autoComplete="new-password"
                            required
                            error={errors.password_confirmation}
                        />
                        <Button type="submit" disabled={processing}>
                            {processing && <Spinner data-icon="inline-start" />}
                            Reset password
                        </Button>
                    </>
                )}
            </Form>
        </>
    );
}

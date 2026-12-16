import { Form, Link } from '@inertiajs/react';

import { FormField } from '@/components/form-field';
import { Button } from '@/components/ui/button';

export default function ForgotPassword() {
    return (
        <>
            <div className="grid gap-1">
                <h1 className="text-xl font-semibold">Forgot your password?</h1>
                <p className="text-sm text-muted-foreground">Enter your email and we'll send you a link to reset it.</p>
            </div>
            <Form action="/forgot-password" method="post" className="grid gap-4">
                {({ errors, processing }) => (
                    <>
                        <FormField
                            label="Email"
                            name="email"
                            type="email"
                            autoComplete="username"
                            required
                            error={errors.email}
                        />
                        <Button type="submit" disabled={processing}>
                            Send reset link
                        </Button>
                    </>
                )}
            </Form>
            <Link href="/login" className="text-sm underline underline-offset-4">
                Back to log in
            </Link>
        </>
    );
}

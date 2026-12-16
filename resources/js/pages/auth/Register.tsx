import { Form, Link } from '@inertiajs/react';

import { FormField } from '@/components/form-field';
import { Button } from '@/components/ui/button';

export default function Register() {
    return (
        <>
            <h1 className="text-xl font-semibold">Create your account</h1>
            <Form
                action="/register"
                method="post"
                resetOnError={['password', 'password_confirmation']}
                className="grid gap-4"
            >
                {({ errors, processing }) => (
                    <>
                        <FormField label="Name" name="name" autoComplete="name" required error={errors.name} />
                        <FormField
                            label="Email"
                            name="email"
                            type="email"
                            autoComplete="username"
                            required
                            error={errors.email}
                        />
                        <FormField
                            label="Password"
                            name="password"
                            type="password"
                            autoComplete="new-password"
                            required
                            error={errors.password}
                        />
                        <FormField
                            label="Confirm password"
                            name="password_confirmation"
                            type="password"
                            autoComplete="new-password"
                            required
                            error={errors.password_confirmation}
                        />
                        <Button type="submit" disabled={processing}>
                            Sign up
                        </Button>
                    </>
                )}
            </Form>
            <p className="text-sm text-muted-foreground">
                Already have an account?{' '}
                <Link href="/login" className="text-foreground underline underline-offset-4">
                    Log in
                </Link>
            </p>
        </>
    );
}

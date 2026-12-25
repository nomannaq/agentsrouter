import { Form } from '@inertiajs/react';

import { FormField } from '@/components/form-field';
import { TextLink } from '@/components/text-link';
import { Button } from '@/components/ui/button';
import { Spinner } from '@/components/ui/spinner';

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
                        <FormField
                            label="Name"
                            name="name"
                            autoComplete="name"
                            required
                            maxLength={255}
                            autoFocus
                            error={errors.name}
                        />
                        <FormField
                            label="Email"
                            name="email"
                            type="email"
                            autoComplete="username"
                            required
                            maxLength={255}
                            error={errors.email}
                        />
                        <FormField
                            label="Password"
                            name="password"
                            type="password"
                            minLength={8}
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
                            {processing && <Spinner data-icon="inline-start" />}
                            Sign up
                        </Button>
                    </>
                )}
            </Form>
            <p className="text-sm text-muted-foreground">
                Already have an account? <TextLink href="/login">Log in</TextLink>
            </p>
        </>
    );
}

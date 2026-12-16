import { Form, Link } from '@inertiajs/react';

import { FormField } from '@/components/form-field';
import { Button } from '@/components/ui/button';

export default function Login() {
    return (
        <>
            <h1 className="text-xl font-semibold">Log in</h1>
            <Form action="/login" method="post" resetOnError={['password']} className="grid gap-4">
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
                        <FormField
                            label="Password"
                            name="password"
                            type="password"
                            autoComplete="current-password"
                            required
                            error={errors.password}
                        />
                        <div className="flex items-center justify-between text-sm">
                            <label className="flex items-center gap-2">
                                <input type="checkbox" name="remember" value="true" className="accent-primary" />
                                Remember me
                            </label>
                            <Link href="/forgot-password" className="underline underline-offset-4">
                                Forgot password?
                            </Link>
                        </div>
                        <Button type="submit" disabled={processing}>
                            Log in
                        </Button>
                    </>
                )}
            </Form>
            <p className="text-sm text-muted-foreground">
                No account yet?{' '}
                <Link href="/register" className="text-foreground underline underline-offset-4">
                    Sign up
                </Link>
            </p>
        </>
    );
}

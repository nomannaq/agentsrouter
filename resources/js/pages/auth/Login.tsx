import { Form, Link } from '@inertiajs/react';

import { FormField } from '@/components/form-field';
import { TextLink } from '@/components/text-link';
import { Button } from '@/components/ui/button';
import { Spinner } from '@/components/ui/spinner';

export default function Login() {
    return (
        <div className="grid gap-6">
            <h1 className="text-center text-xl font-semibold">Log in</h1>
            <Form action="/login" method="post" resetOnError={['password']} className="grid gap-4">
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
                        <FormField
                            label="Password"
                            name="password"
                            type="password"
                            autoComplete="current-password"
                            required
                            error={errors.password}
                        />
                        {/*
                        <Label>
                            <Checkbox name="remember" value="true" />
                            Remember me
                        </Label>
                        */}
                        <TextLink href="/forgot-password" className="justify-self-center text-sm">
                            Forgot password?
                        </TextLink>
                        <Button type="submit" className="h-10" disabled={processing}>
                            {processing && <Spinner data-icon="inline-start" />}
                            Log in
                        </Button>
                    </>
                )}
            </Form>
            <div className="grid gap-4">
                <div className="flex items-center gap-3 text-xs font-medium text-muted-foreground before:flex-1 before:border-t before:border-dotted before:border-border after:flex-1 after:border-t after:border-dotted after:border-border">
                    OR
                </div>
                <Button variant="outline" className="h-10" render={<Link href="/register" />} nativeButton={false}>
                    Sign up
                </Button>
            </div>
        </div>
    );
}

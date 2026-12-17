import { Form } from '@inertiajs/react';

import { FormField } from '@/components/form-field';
import { TextLink } from '@/components/text-link';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import { Label } from '@/components/ui/label';
import { Spinner } from '@/components/ui/spinner';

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
                        <div className="flex items-center justify-between text-sm">
                            <Label>
                                <Checkbox name="remember" value="true" />
                                Remember me
                            </Label>
                            <TextLink href="/forgot-password">Forgot password?</TextLink>
                        </div>
                        <Button type="submit" disabled={processing}>
                            {processing && <Spinner data-icon="inline-start" />}
                            Log in
                        </Button>
                    </>
                )}
            </Form>
            <p className="text-sm text-muted-foreground">
                No account yet? <TextLink href="/register">Sign up</TextLink>
            </p>
        </>
    );
}

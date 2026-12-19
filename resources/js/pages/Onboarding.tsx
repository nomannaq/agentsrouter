import { Form } from '@inertiajs/react';

import { FormField } from '@/components/form-field';
import { TextLink } from '@/components/text-link';
import { Button } from '@/components/ui/button';
import { Spinner } from '@/components/ui/spinner';

export default function Onboarding({ suggested_name }: { suggested_name: string }) {
    return (
        <>
            <div className="grid gap-1">
                <p className="text-sm text-muted-foreground">Step 1 of 3</p>
                <h1 className="text-xl font-semibold">Create your organisation</h1>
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
                            autoFocus
                            error={errors.name}
                        />
                        <Button type="submit" className="w-full" disabled={processing}>
                            {processing && <Spinner data-icon="inline-start" />}
                            Continue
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

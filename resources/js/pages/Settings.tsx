import { Form, usePage } from '@inertiajs/react';

import { FormField } from '@/components/form-field';
import { ThemeToggle } from '@/components/theme-toggle';
import { Button } from '@/components/ui/button';
import { Spinner } from '@/components/ui/spinner';

type Props = {
    org_name: string;
    can_rename: boolean;
};

export default function Settings({ org_name, can_rename }: Props) {
    const { errors } = usePage().props;

    return (
        <div className="grid max-w-sm gap-8">
            <section className="grid gap-4">
                <h2 className="text-sm font-medium">Organisation</h2>
                {can_rename ? (
                    <Form action="/org" method="patch" className="grid gap-4">
                        {({ processing }) => (
                            <>
                                <FormField
                                    label="Name"
                                    name="name"
                                    required
                                    maxLength={100}
                                    defaultValue={org_name}
                                    error={errors.name}
                                />
                                <Button type="submit" disabled={processing}>
                                    {processing && <Spinner data-icon="inline-start" />}
                                    Save
                                </Button>
                            </>
                        )}
                    </Form>
                ) : (
                    <div className="grid gap-2">
                        <p className="text-sm">{org_name}</p>
                        <p className="text-sm text-muted-foreground">Only owners can rename the organisation.</p>
                    </div>
                )}
            </section>
            <ThemeToggle />
        </div>
    );
}

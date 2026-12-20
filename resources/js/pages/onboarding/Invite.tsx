import { Form, Link } from '@inertiajs/react';
import { CheckIcon } from '@solar-icons/react/linear';

import { FieldControl, FormField } from '@/components/form-field';
import { RoleLabel } from '@/components/role-label';
import { Button } from '@/components/ui/button';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Spinner } from '@/components/ui/spinner';
import { atLeast } from '@/lib/roles';

const roles = ['owner', 'admin', 'member'] as const;

export default function Invite({ invited, my_role }: { invited: string[]; my_role: string }) {
    const roleOptions = roles.filter((option) => atLeast(my_role, option));

    return (
        <>
            <div className="grid gap-1">
                <p className="text-sm text-muted-foreground">Step 2 of 3</p>
                <h1 className="text-xl font-semibold">Invite your team</h1>
                <p className="text-sm text-muted-foreground">
                    They get an email with a link to join. You can also do this later from Members.
                </p>
            </div>
            <Form action="/onboarding/invite" method="post" className="grid gap-4" resetOnSuccess={['email']}>
                {({ errors, processing }) => (
                    <>
                        <FormField
                            label="Email"
                            name="email"
                            type="email"
                            required
                            maxLength={255}
                            autoFocus
                            error={errors.email}
                        />
                        <FieldControl id="role" label="Role" error={errors.role}>
                            <Select name="role" defaultValue="member">
                                <SelectTrigger
                                    id="role"
                                    className="w-full"
                                    aria-invalid={Boolean(errors.role)}
                                    aria-describedby={errors.role ? 'role-error' : undefined}
                                >
                                    <SelectValue>{(value: string) => <RoleLabel role={value} />}</SelectValue>
                                </SelectTrigger>
                                <SelectContent>
                                    {roleOptions.map((option) => (
                                        <SelectItem key={option} value={option}>
                                            <RoleLabel role={option} />
                                        </SelectItem>
                                    ))}
                                </SelectContent>
                            </Select>
                        </FieldControl>
                        <Button type="submit" variant="outline" className="w-full" disabled={processing}>
                            {processing && <Spinner data-icon="inline-start" />}
                            Send invitation
                        </Button>
                    </>
                )}
            </Form>
            {invited.length > 0 && (
                <ul className="grid gap-1 text-sm">
                    {invited.map((email) => (
                        <li key={email} className="flex items-center gap-2 text-muted-foreground">
                            <CheckIcon className="size-4" />
                            {email}
                        </li>
                    ))}
                </ul>
            )}
            <Button className="w-full" nativeButton={false} render={<Link href="/onboarding/key" />}>
                {invited.length > 0 ? 'Continue' : 'Skip for now'}
            </Button>
        </>
    );
}

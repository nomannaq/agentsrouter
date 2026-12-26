import { Form, usePage } from '@inertiajs/react';

import { FormField } from '@/components/form-field';
import { ThemeToggle } from '@/components/theme-toggle';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import { Label } from '@/components/ui/label';
import { Spinner } from '@/components/ui/spinner';

type Props = {
    org_name: string;
    can_rename: boolean;
    refuse_secrets: boolean;
    remove_secrets: boolean;
    warn_injection: boolean;
    has_detector: boolean;
    can_manage_security: boolean;
};

export default function Settings({
    org_name,
    can_rename,
    refuse_secrets,
    remove_secrets,
    warn_injection,
    has_detector,
    can_manage_security,
}: Props) {
    const { errors, linked_workspace } = usePage().props;

    return (
        <div className="grid max-w-sm gap-8">
            <section className="grid gap-4">
                <h2 className="text-sm font-medium">Workspace</h2>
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
                        <p className="text-sm text-muted-foreground">Only owners can rename the workspace.</p>
                    </div>
                )}
            </section>
            <section className="grid gap-4">
                <div className="grid gap-1">
                    <h2 className="text-sm font-medium">Tool calls</h2>
                    <p className="text-sm text-muted-foreground">
                        A tricked agent can try to send your API keys and other secrets out through a tool. We refuse
                        calls when we’re sure they contain one, before anything is sent.
                    </p>
                    <p className="text-sm text-muted-foreground">
                        Results can also contain secrets that someone left on a page. Your agents don’t need them. This
                        also removes hidden text. We list what we find under Security.
                    </p>
                    <p className="text-sm text-muted-foreground">
                        A page can also hold instructions written to trick an agent. We can’t catch all of them, so we
                        only warn: the agent still gets the result.{' '}
                        {has_detector
                            ? 'A long result can take a few seconds longer.'
                            : 'This isn’t available yet, so for now nobody is warned.'}
                    </p>
                </div>
                {/* No switches while the page asks to switch workspace, so nobody turns a check off in the wrong one. */}
                {can_manage_security && !linked_workspace ? (
                    <Form action="/settings" method="patch" className="grid gap-4">
                        {({ processing }) => (
                            <>
                                <Label>
                                    <Checkbox
                                        name="refuse_secrets"
                                        value="true"
                                        uncheckedValue="false"
                                        defaultChecked={refuse_secrets}
                                    />
                                    Refuse calls that contain secrets
                                </Label>
                                <Label>
                                    <Checkbox
                                        name="remove_secrets"
                                        value="true"
                                        uncheckedValue="false"
                                        defaultChecked={remove_secrets}
                                    />
                                    Remove secrets from results
                                </Label>
                                <Label>
                                    <Checkbox
                                        name="warn_injection"
                                        value="true"
                                        uncheckedValue="false"
                                        defaultChecked={warn_injection}
                                    />
                                    Warn agents about instructions in results
                                </Label>
                                <Button type="submit" disabled={processing}>
                                    {processing && <Spinner data-icon="inline-start" />}
                                    Save
                                </Button>
                            </>
                        )}
                    </Form>
                ) : (
                    <p className="text-sm">
                        {refuse_secrets
                            ? 'Calls that contain secrets are refused.'
                            : 'Calls that contain secrets are not refused.'}{' '}
                        {remove_secrets ? 'Secrets are removed from results.' : 'Secrets are not removed from results.'}{' '}
                        {warn_injection && has_detector
                            ? 'Agents are warned about instructions in results.'
                            : 'Agents are not warned about instructions in results.'}
                    </p>
                )}
            </section>
            <ThemeToggle />
        </div>
    );
}

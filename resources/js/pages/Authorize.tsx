import { Form, usePage } from '@inertiajs/react';

import { FieldControl } from '@/components/form-field';
import { TextLink } from '@/components/text-link';
import { Button } from '@/components/ui/button';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Spinner } from '@/components/ui/spinner';

// Auth layout (app.tsx): the person picks the workspace here, so there may be no current one for the sidebar.

type App = { name: string; host: string; return_host: string; local: boolean };
type Workspace = { id: number; name: string; can_connect: boolean };
type Problem = { message: string; return_url: string };

type Props = {
    problem?: Problem;
    app?: App;
    workspaces?: Workspace[];
    /** 0 when the person may not connect agents in any workspace. */
    suggested?: number;
    deny_url?: string;
};

export default function Authorize({ problem, app, workspaces = [], suggested = 0, deny_url }: Props) {
    if (problem || !app) {
        return <CannotConnect problem={problem} />;
    }

    return (
        <section className="grid gap-5">
            <div className="grid gap-2">
                <h1 className="text-xl font-semibold wrap-anywhere">Connect {app.name}?</h1>
                <p className="text-sm text-muted-foreground">
                    It will find and call tools for you, with the providers connected to your workspace. Budgets limit
                    what it can spend. It can't see your keys or change settings.
                </p>
            </div>
            <Origin app={app} />
            {suggested === 0 ? (
                <p className="text-sm">
                    Only owners and admins can connect agents. Ask one of them to connect it, or to change your role.
                </p>
            ) : (
                <Allow workspaces={workspaces} suggested={suggested} />
            )}
            {/* Leaves our site, so not an Inertia link. */}
            <Button variant="outline" className="w-full" nativeButton={false} render={<a href={deny_url} />}>
                {suggested === 0 ? `Back to ${app.name}` : 'Deny'}
            </Button>
        </section>
    );
}

// Anyone can publish an app called Claude, but not at claude.ai.
function Origin({ app }: { app: App }) {
    const { user } = usePage<{ user: { email: string } | null }>().props;

    return (
        <>
            <dl className="grid grid-cols-[auto_1fr] gap-x-4 gap-y-1 text-sm">
                <dt className="text-muted-foreground">Agent from</dt>
                <dd className="font-medium wrap-anywhere">{app.host}</dd>
                <dt className="text-muted-foreground">Returns to</dt>
                <dd className="font-medium wrap-anywhere">
                    {app.local ? `this computer (${app.return_host})` : app.return_host}
                </dd>
                <dt className="text-muted-foreground">Signed in as</dt>
                <dd className="wrap-anywhere">{user?.email}</dd>
            </dl>
            {app.local && (
                <p role="note" className="text-sm text-warning">
                    This agent runs on your computer, where any program could use its name. Only continue if you just
                    started connecting it yourself.
                </p>
            )}
        </>
    );
}

function Allow({ workspaces, suggested }: { workspaces: Workspace[]; suggested: number }) {
    const { url } = usePage();
    const names = new Map(workspaces.map((workspace) => [String(workspace.id), workspace.name]));

    return (
        <Form action={url} method="post" className="grid gap-4">
            {({ errors, processing }) => (
                <>
                    <FieldControl id="workspace" label="Workspace" error={errors.workspace}>
                        <Select name="workspace" defaultValue={String(suggested)}>
                            <SelectTrigger
                                id="workspace"
                                className="w-full"
                                aria-invalid={Boolean(errors.workspace)}
                                aria-describedby={errors.workspace ? 'workspace-error' : undefined}
                            >
                                <SelectValue>{(value: string) => names.get(value)}</SelectValue>
                            </SelectTrigger>
                            <SelectContent>
                                {workspaces.map((workspace) => (
                                    <SelectItem
                                        key={workspace.id}
                                        value={String(workspace.id)}
                                        disabled={!workspace.can_connect}
                                    >
                                        {workspace.name}
                                        {!workspace.can_connect && ' (ask an admin)'}
                                    </SelectItem>
                                ))}
                            </SelectContent>
                        </Select>
                    </FieldControl>
                    <Button type="submit" className="w-full" disabled={processing}>
                        {processing && <Spinner data-icon="inline-start" />}
                        Allow
                    </Button>
                </>
            )}
        </Form>
    );
}

function CannotConnect({ problem }: { problem?: Problem }) {
    return (
        <section className="grid gap-4">
            <div className="grid gap-2">
                <h1 className="text-xl font-semibold">This app can't be connected</h1>
                <p className="text-sm text-muted-foreground wrap-anywhere">{problem?.message}</p>
                <p className="text-sm text-muted-foreground">Try again from the app, or connect it with an API key.</p>
            </div>
            {problem?.return_url && (
                <Button variant="outline" nativeButton={false} render={<a href={problem.return_url} />}>
                    Back to the app
                </Button>
            )}
            <TextLink href="/overview">Go to dashboard</TextLink>
        </section>
    );
}

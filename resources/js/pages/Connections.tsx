import { Form, usePoll } from '@inertiajs/react';

import { LastUsed } from '@/components/activity/last-used';
import { ConnectApp, type ConnectedApp } from '@/components/connections/connect-app';
import { EmptyState } from '@/components/empty-state';
import { CanUse, EditTools, type ToolCategory } from '@/components/keys/tool-rules';
import { TextLink } from '@/components/text-link';
import {
    AlertDialog,
    AlertDialogAction,
    AlertDialogCancel,
    AlertDialogContent,
    AlertDialogDescription,
    AlertDialogFooter,
    AlertDialogHeader,
    AlertDialogTitle,
    AlertDialogTrigger,
} from '@/components/ui/alert-dialog';
import { Button } from '@/components/ui/button';
import { Spinner } from '@/components/ui/spinner';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { formatWhen } from '@/lib/dates';

type Props = { apps: ConnectedApp[]; categories: ToolCategory[]; mcp_url: string; can_manage: boolean };

export default function Connections({ apps, categories, mcp_url, can_manage }: Props) {
    // People finish connecting in the app, so it shows up here by itself.
    usePoll(4000, { only: ['apps'] });

    return (
        <>
            <p className="max-w-prose text-sm text-muted-foreground">
                Use your tools from the AI apps you work in. They sign in to this workspace, and budgets limit what they
                can spend.
            </p>
            {apps.length > 0 && <Connected apps={apps} categories={categories} canManage={can_manage} />}
            {can_manage ? (
                <section aria-labelledby="connect" className="grid gap-3">
                    <h2 id="connect" className="text-base font-medium">
                        Connect an app
                    </h2>
                    <ConnectApp url={mcp_url} className="sm:grid-cols-2 xl:grid-cols-3" />
                    <p className="max-w-prose text-sm text-muted-foreground">
                        Calling the API from your own code? Use an <TextLink href="/keys">API key</TextLink>.
                    </p>
                </section>
            ) : (
                apps.length === 0 && (
                    <EmptyState
                        title="No apps connected yet"
                        description="Owners and admins of this workspace can connect apps such as Claude and ChatGPT."
                    />
                )
            )}
        </>
    );
}

function Connected({
    apps,
    categories,
    canManage,
}: {
    apps: ConnectedApp[];
    categories: ToolCategory[];
    canManage: boolean;
}) {
    return (
        <section aria-labelledby="connected" className="grid gap-3">
            <h2 id="connected" className="text-base font-medium">
                Connected apps
            </h2>
            <Table>
                <TableHeader>
                    <TableRow>
                        <TableHead>Name</TableHead>
                        <TableHead>From</TableHead>
                        <TableHead>Can use</TableHead>
                        <TableHead>Connected by</TableHead>
                        <TableHead>Connected</TableHead>
                        <TableHead>Last used</TableHead>
                        {canManage && (
                            <TableHead>
                                <span className="sr-only">Actions</span>
                            </TableHead>
                        )}
                    </TableRow>
                </TableHeader>
                <TableBody>
                    {apps.map((app) => (
                        <TableRow key={app.id}>
                            <TableCell>{app.name}</TableCell>
                            <TableCell>{app.host}</TableCell>
                            <TableCell>
                                <CanUse only={app.only} categories={categories} />
                            </TableCell>
                            <TableCell>{app.owner_name}</TableCell>
                            <TableCell>{formatWhen(app.created_at)}</TableCell>
                            <TableCell>
                                <LastUsed id={app.id} name={app.name} at={app.last_used_at} />
                            </TableCell>
                            {canManage && (
                                <TableCell className="text-right">
                                    <EditTools id={app.id} name={app.name} only={app.only} categories={categories} />
                                    <Disconnect app={app} />
                                </TableCell>
                            )}
                        </TableRow>
                    ))}
                </TableBody>
            </Table>
            <p className="max-w-prose text-sm text-muted-foreground">
                Limit what one can spend in <TextLink href="/billing">Billing</TextLink>.
            </p>
        </section>
    );
}

function Disconnect({ app }: { app: ConnectedApp }) {
    return (
        <AlertDialog>
            <AlertDialogTrigger render={<Button variant="ghost" size="sm" />}>Disconnect</AlertDialogTrigger>
            <AlertDialogContent>
                <AlertDialogHeader>
                    <AlertDialogTitle>Disconnect {app.name}?</AlertDialogTitle>
                    <AlertDialogDescription>
                        It will stop working immediately, on every device where {app.owner_name ?? 'its owner'} signed
                        in.
                    </AlertDialogDescription>
                </AlertDialogHeader>
                <AlertDialogFooter>
                    <AlertDialogCancel>Cancel</AlertDialogCancel>
                    <Form action={`/connections/${app.id}`} method="delete">
                        {({ processing }) => (
                            <AlertDialogAction type="submit" variant="destructive" disabled={processing}>
                                {processing && <Spinner data-icon="inline-start" />}
                                Disconnect
                            </AlertDialogAction>
                        )}
                    </Form>
                </AlertDialogFooter>
            </AlertDialogContent>
        </AlertDialog>
    );
}

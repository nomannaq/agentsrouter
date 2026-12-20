import { Form, router, usePage } from '@inertiajs/react';
import { AddIcon, MenuDotsIcon } from '@solar-icons/react/linear';
import { useRef, useState } from 'react';

import { EmptyState } from '@/components/empty-state';
import { FieldControl, FormField } from '@/components/form-field';
import {
    AlertDialog,
    AlertDialogAction,
    AlertDialogCancel,
    AlertDialogContent,
    AlertDialogDescription,
    AlertDialogFooter,
    AlertDialogHeader,
    AlertDialogTitle,
} from '@/components/ui/alert-dialog';
import { Button } from '@/components/ui/button';
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Spinner } from '@/components/ui/spinner';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';

const statusLabels = {
    unverified: 'Saved · not yet verified',
    active: 'Verified',
    invalid: 'Rejected by provider',
    disabled: 'Disabled',
};

type Connection = {
    id: number;
    provider_id: string;
    provider_name: string;
    hint: string;
    state: keyof typeof statusLabels;
    created_at: string;
    updated_at: string;
    last_used_at: string | null;
    verified_at: string | null;
};

type Provider = { id: string; name: string };
type Props = { connections: Connection[]; providers: Provider[]; can_manage: boolean };

const dateTimeFormat = new Intl.DateTimeFormat(undefined, { dateStyle: 'medium', timeStyle: 'short' });

export default function Connections({ connections, providers, can_manage }: Props) {
    const { flash } = usePage();
    const addConnection = can_manage && providers.length > 0 && <AddConnection providers={providers} />;

    return (
        <>
            {typeof flash.error === 'string' && (
                <p role="alert" className="rounded-lg border px-3 py-2 text-sm text-destructive">
                    {flash.error}
                </p>
            )}
            {connections.length === 0 ? (
                providers.length === 0 ? (
                    <EmptyState
                        title="No providers accept your own key yet"
                        description="When a provider allows it, you can connect your own key here and calls will run on your account."
                    >
                        <RequestProvider variant="default" />
                    </EmptyState>
                ) : (
                    <EmptyState title="No connections yet">
                        <div className="flex flex-wrap justify-center gap-2">
                            {addConnection}
                            <RequestProvider />
                        </div>
                    </EmptyState>
                )
            ) : (
                <>
                    <div className="dashboard-toolbar">
                        <p className="max-w-prose text-sm text-muted-foreground">
                            Provider keys let calls run on your own accounts.
                        </p>
                        <div className="flex flex-wrap gap-2">
                            {addConnection}
                            <RequestProvider />
                        </div>
                    </div>
                    <Table>
                        <TableHeader>
                            <TableRow>
                                <TableHead>Provider</TableHead>
                                <TableHead>Key</TableHead>
                                <TableHead>Status</TableHead>
                                <TableHead>Last used</TableHead>
                                {can_manage && (
                                    <TableHead>
                                        <span className="sr-only">Actions</span>
                                    </TableHead>
                                )}
                            </TableRow>
                        </TableHeader>
                        <TableBody>
                            {connections.map((connection) => (
                                <TableRow key={connection.id}>
                                    <TableCell>{connection.provider_name}</TableCell>
                                    <TableCell>
                                        {connection.hint ? (
                                            <span className="font-mono">{connection.hint}</span>
                                        ) : (
                                            'Saved'
                                        )}
                                    </TableCell>
                                    <TableCell>{statusLabels[connection.state]}</TableCell>
                                    <TableCell>
                                        {connection.last_used_at
                                            ? dateTimeFormat.format(new Date(connection.last_used_at))
                                            : 'Never'}
                                    </TableCell>
                                    {can_manage && (
                                        <TableCell className="text-right">
                                            <ConnectionActions connection={connection} />
                                        </TableCell>
                                    )}
                                </TableRow>
                            ))}
                        </TableBody>
                    </Table>
                </>
            )}
        </>
    );
}

function AddConnection({ providers }: { providers: Provider[] }) {
    const [open, setOpen] = useState(false);

    return (
        <Dialog open={open} onOpenChange={setOpen}>
            <DialogTrigger render={<Button />}>
                <AddIcon data-icon="inline-start" />
                Add connection
            </DialogTrigger>
            <DialogContent>
                <DialogHeader>
                    <DialogTitle>Add connection</DialogTitle>
                    <DialogDescription>Choose the provider that issued your key.</DialogDescription>
                </DialogHeader>
                <Form action="/connections" method="post" className="grid gap-4" onSuccess={() => setOpen(false)}>
                    {({ errors, processing }) => (
                        <>
                            <FieldControl id="connection-provider" label="Provider" error={errors.provider_id}>
                                <Select
                                    name="provider_id"
                                    items={providers.map(({ id, name }) => ({ value: id, label: name }))}
                                    required
                                >
                                    <SelectTrigger
                                        id="connection-provider"
                                        aria-invalid={Boolean(errors.provider_id)}
                                        aria-describedby={errors.provider_id ? 'connection-provider-error' : undefined}
                                    >
                                        <SelectValue placeholder="Select provider" />
                                    </SelectTrigger>
                                    <SelectContent>
                                        {providers.map(({ id, name }) => (
                                            <SelectItem key={id} value={id}>
                                                {name}
                                            </SelectItem>
                                        ))}
                                    </SelectContent>
                                </Select>
                            </FieldControl>
                            <div className="grid gap-2">
                                <FormField
                                    label="Provider key"
                                    name="key"
                                    type="password"
                                    autoComplete="off"
                                    required
                                    maxLength={4096}
                                    error={errors.key}
                                    aria-describedby="connection-key-help"
                                />
                                <p id="connection-key-help" className="text-sm text-muted-foreground">
                                    Your key is stored encrypted and never shown again.
                                </p>
                            </div>
                            <DialogFooter>
                                <Button type="submit" disabled={processing}>
                                    {processing && <Spinner data-icon="inline-start" />}
                                    Save key
                                </Button>
                            </DialogFooter>
                        </>
                    )}
                </Form>
            </DialogContent>
        </Dialog>
    );
}

function RequestProvider({ variant = 'outline' }: { variant?: 'default' | 'outline' }) {
    const [open, setOpen] = useState(false);

    return (
        <Dialog open={open} onOpenChange={setOpen}>
            <DialogTrigger render={<Button variant={variant} />}>Request a provider</DialogTrigger>
            <DialogContent>
                <DialogHeader>
                    <DialogTitle>Request a provider</DialogTitle>
                    <DialogDescription>Tell us which provider you’d like to connect.</DialogDescription>
                </DialogHeader>
                <Form action="/provider-requests" method="post" className="grid gap-4" onSuccess={() => setOpen(false)}>
                    {({ errors, processing }) => (
                        <>
                            <FormField
                                label="Provider name"
                                name="provider_name"
                                required
                                maxLength={100}
                                error={errors.provider_name}
                            />
                            <FormField
                                label="What would you use it for?"
                                name="use_case"
                                placeholder="Optional"
                                maxLength={1000}
                                error={errors.use_case}
                            />
                            <DialogFooter>
                                <Button type="submit" disabled={processing}>
                                    {processing && <Spinner data-icon="inline-start" />}
                                    Send request
                                </Button>
                            </DialogFooter>
                        </>
                    )}
                </Form>
            </DialogContent>
        </Dialog>
    );
}

function ConnectionActions({ connection }: { connection: Connection }) {
    const [deleteOpen, setDeleteOpen] = useState(false);
    const [updating, setUpdating] = useState(false);
    const menuTrigger = useRef<HTMLButtonElement>(null);
    const enabled = connection.state !== 'disabled';
    const action = `/connections/${connection.id}`;

    return (
        <>
            <DropdownMenu>
                <DropdownMenuTrigger
                    ref={menuTrigger}
                    render={<Button variant="ghost" size="icon-sm" />}
                    aria-label={`Actions for ${connection.provider_name}`}
                    disabled={updating}
                >
                    <MenuDotsIcon aria-hidden />
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end">
                    <DropdownMenuItem
                        onClick={() =>
                            router.patch(
                                action,
                                { enabled: !enabled },
                                {
                                    preserveScroll: true,
                                    onStart: () => setUpdating(true),
                                    onFinish: () => setUpdating(false),
                                },
                            )
                        }
                    >
                        {enabled ? 'Disable' : 'Enable'}
                    </DropdownMenuItem>
                    <DropdownMenuItem variant="destructive" onClick={() => setDeleteOpen(true)}>
                        Delete
                    </DropdownMenuItem>
                </DropdownMenuContent>
            </DropdownMenu>
            <AlertDialog open={deleteOpen} onOpenChange={setDeleteOpen}>
                <AlertDialogContent finalFocus={menuTrigger}>
                    <AlertDialogHeader>
                        <AlertDialogTitle>Delete the {connection.provider_name} connection?</AlertDialogTitle>
                        <AlertDialogDescription>
                            This removes the saved key. Calls can no longer use this connection.
                        </AlertDialogDescription>
                    </AlertDialogHeader>
                    <AlertDialogFooter>
                        <AlertDialogCancel>Cancel</AlertDialogCancel>
                        <Form action={action} method="delete" onSuccess={() => setDeleteOpen(false)}>
                            {({ processing }) => (
                                <AlertDialogAction type="submit" variant="destructive" disabled={processing}>
                                    {processing && <Spinner data-icon="inline-start" />}
                                    Delete
                                </AlertDialogAction>
                            )}
                        </Form>
                    </AlertDialogFooter>
                </AlertDialogContent>
            </AlertDialog>
        </>
    );
}

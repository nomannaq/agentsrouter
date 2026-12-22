import { Form, router } from '@inertiajs/react';
import { CheckIcon, CopyIcon, AddIcon } from '@solar-icons/react/linear';
import { useEffect, useRef, useState } from 'react';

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
    AlertDialogTrigger,
} from '@/components/ui/alert-dialog';
import { StatusBadge } from '@/components/status-badge';
import { TextLink } from '@/components/text-link';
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
import { Input } from '@/components/ui/input';
import { Spinner } from '@/components/ui/spinner';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';

type KeyRow = {
    id: number;
    name: string;
    display_prefix: string;
    created_at: string;
    last_used_at: string | null;
    revoked_at: string | null;
};

type IssuedKey = {
    id: number;
    name: string;
    key: string;
};

type Props = {
    keys: KeyRow[];
    can_manage: boolean;
    new_key?: IssuedKey | null;
};

const dateTimeFormat = new Intl.DateTimeFormat(undefined, { dateStyle: 'medium', timeStyle: 'short' });

function formatWhen(value: string) {
    return dateTimeFormat.format(new Date(value));
}

export default function Keys({ keys, can_manage, new_key }: Props) {
    const [createOpen, setCreateOpen] = useState(false);
    const [revealOpen, setRevealOpen] = useState(new_key != null);
    const [copied, setCopied] = useState(false);
    const droppedKey = useRef(false);

    useEffect(() => {
        setCreateOpen(false);
        setCopied(false);
        droppedKey.current = false;
        setRevealOpen(new_key != null);
    }, [new_key]);

    function dismissReveal() {
        if (droppedKey.current) return;
        droppedKey.current = true;
        setRevealOpen(false);
        // A partial reload keeps props it did not ask for, so this replaces the page and drops the secret.
        router.reload();
    }

    async function copy(value: string) {
        try {
            await navigator.clipboard.writeText(value);
            setCopied(true);
        } catch {
            setCopied(false);
        }
    }

    return (
        <>
            <div className="dashboard-toolbar">
                <p className="max-w-prose text-sm text-muted-foreground">
                    For your own code, and for apps that can't sign in. Connect the others in{' '}
                    <TextLink href="/connections">Connections</TextLink>. A new key is shown only once.
                </p>
                {can_manage && (
                    <Dialog open={createOpen} onOpenChange={setCreateOpen}>
                        <DialogTrigger render={<Button />}>
                            <AddIcon data-icon="inline-start" />
                            Create key
                        </DialogTrigger>
                        <DialogContent>
                            <DialogHeader>
                                <DialogTitle>Create key</DialogTitle>
                                <DialogDescription>A name so you can tell this key apart later.</DialogDescription>
                            </DialogHeader>
                            <Form action="/keys" method="post" className="grid gap-4">
                                {({ errors, processing }) => (
                                    <>
                                        <FormField
                                            label="Name"
                                            name="name"
                                            required
                                            maxLength={100}
                                            autoFocus
                                            error={errors.name}
                                        />
                                        <DialogFooter>
                                            <Button type="submit" disabled={processing}>
                                                {processing && <Spinner data-icon="inline-start" />}
                                                Create key
                                            </Button>
                                        </DialogFooter>
                                    </>
                                )}
                            </Form>
                        </DialogContent>
                    </Dialog>
                )}
            </div>
            {keys.length === 0 ? (
                <EmptyState title="No API keys yet" description="Keys you create for your agents will appear here." />
            ) : (
                <Table>
                    <TableHeader>
                        <TableRow>
                            <TableHead>Name</TableHead>
                            <TableHead>Key</TableHead>
                            <TableHead>Created</TableHead>
                            <TableHead>Last used</TableHead>
                            <TableHead>Status</TableHead>
                            {can_manage && (
                                <TableHead>
                                    <span className="sr-only">Revoke</span>
                                </TableHead>
                            )}
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {keys.map((key) => (
                            <TableRow key={key.id}>
                                <TableCell>{key.name}</TableCell>
                                <TableCell className="font-mono">
                                    {key.display_prefix}
                                    {'…'}
                                </TableCell>
                                <TableCell>{formatWhen(key.created_at)}</TableCell>
                                <TableCell>{key.last_used_at ? formatWhen(key.last_used_at) : 'Never'}</TableCell>
                                <TableCell>
                                    <StatusBadge status={key.revoked_at ? 'revoked' : 'active'} />
                                </TableCell>
                                {can_manage && (
                                    <TableCell className="text-right">
                                        {!key.revoked_at && (
                                            <AlertDialog>
                                                <AlertDialogTrigger render={<Button variant="ghost" size="sm" />}>
                                                    Revoke
                                                </AlertDialogTrigger>
                                                <AlertDialogContent>
                                                    <AlertDialogHeader>
                                                        <AlertDialogTitle>Revoke {key.name}?</AlertDialogTitle>
                                                        <AlertDialogDescription>
                                                            Agents using the key will stop working immediately.
                                                        </AlertDialogDescription>
                                                    </AlertDialogHeader>
                                                    <AlertDialogFooter>
                                                        <AlertDialogCancel>Cancel</AlertDialogCancel>
                                                        <Form action={`/keys/${key.id}`} method="delete">
                                                            {({ processing }) => (
                                                                <AlertDialogAction
                                                                    type="submit"
                                                                    variant="destructive"
                                                                    disabled={processing}
                                                                >
                                                                    {processing && <Spinner data-icon="inline-start" />}
                                                                    Revoke
                                                                </AlertDialogAction>
                                                            )}
                                                        </Form>
                                                    </AlertDialogFooter>
                                                </AlertDialogContent>
                                            </AlertDialog>
                                        )}
                                    </TableCell>
                                )}
                            </TableRow>
                        ))}
                    </TableBody>
                </Table>
            )}
            <Dialog
                open={revealOpen && new_key != null}
                onOpenChange={(open) => {
                    if (!open) dismissReveal();
                }}
            >
                <DialogContent className="sm:max-w-lg">
                    <DialogHeader>
                        <DialogTitle>{new_key?.name ?? 'New key'}</DialogTitle>
                        <DialogDescription>Copy this key now. You won't be able to see it again.</DialogDescription>
                    </DialogHeader>
                    {new_key && revealOpen && (
                        <>
                            <FieldControl id="issued-api-key" label="API key">
                                <Input id="issued-api-key" readOnly value={new_key.key} className="font-mono" />
                            </FieldControl>
                            <DialogFooter>
                                <Button type="button" onClick={() => void copy(new_key.key)}>
                                    {copied ? (
                                        <CheckIcon data-icon="inline-start" />
                                    ) : (
                                        <CopyIcon data-icon="inline-start" />
                                    )}
                                    {copied ? 'Copied' : 'Copy'}
                                </Button>
                            </DialogFooter>
                        </>
                    )}
                </DialogContent>
            </Dialog>
        </>
    );
}

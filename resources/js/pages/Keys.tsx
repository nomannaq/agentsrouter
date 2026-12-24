import { Form, router } from '@inertiajs/react';
import { AddIcon } from '@solar-icons/react/linear';
import { useEffect, useRef, useState } from 'react';

import { CopyButton } from '@/components/copy-button';
import { LastUsed } from '@/components/activity/last-used';
import { EmptyState } from '@/components/empty-state';
import { FieldControl, FormField } from '@/components/form-field';
import { AddressChoice, addressesData, EditAddresses, fromAnywhere, UsedFrom } from '@/components/keys/key-addresses';
import {
    CanUse,
    EditTools,
    everyTool,
    type ToolCategory,
    ToolChoice,
    toolRulesData,
} from '@/components/keys/tool-rules';
import { accessTabs, PageTabs } from '@/components/page-tabs';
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
import { formatWhen } from '@/lib/dates';

type KeyRow = {
    id: number;
    name: string;
    display_prefix: string;
    created_at: string;
    last_used_at: string | null;
    revoked_at: string | null;
    /** The kinds of tools it may use. Empty for every tool. */
    only: string[];
    /** Where it may be used from. Empty for anywhere. */
    addresses: string[];
};

type IssuedKey = {
    id: number;
    name: string;
    key: string;
};

type Props = {
    keys: KeyRow[];
    categories: ToolCategory[];
    can_manage: boolean;
    new_key?: IssuedKey | null;
};

export default function Keys({ keys, categories, can_manage, new_key }: Props) {
    const [createOpen, setCreateOpen] = useState(false);
    const [revealOpen, setRevealOpen] = useState(new_key != null);
    const [rules, setRules] = useState(everyTool);
    const [addresses, setAddresses] = useState(fromAnywhere);
    const droppedKey = useRef(false);

    useEffect(() => {
        setCreateOpen(false);
        setRules(everyTool);
        setAddresses(fromAnywhere);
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

    return (
        <>
            <PageTabs tabs={accessTabs} active="API keys" />
            <div className="dashboard-toolbar">
                <p className="max-w-prose text-sm text-muted-foreground">
                    For your own code, and for agents that can't sign in. Connect Claude, ChatGPT and others under{' '}
                    <TextLink href="/keys/agents">Agents</TextLink>. A new key is shown only once.
                </p>
                {can_manage && (
                    <Dialog open={createOpen} onOpenChange={setCreateOpen}>
                        <DialogTrigger render={<Button />}>
                            <AddIcon data-icon="inline-start" />
                            Create key
                        </DialogTrigger>
                        <DialogContent className="max-h-[calc(100svh-2rem)] overflow-y-auto">
                            <DialogHeader>
                                <DialogTitle>Create key</DialogTitle>
                                <DialogDescription>
                                    Name it so you can tell it apart later, and choose what it may use and from where.
                                </DialogDescription>
                            </DialogHeader>
                            <Form
                                action="/keys"
                                method="post"
                                transform={(data) => ({
                                    ...data,
                                    ...toolRulesData(rules),
                                    ...addressesData(addresses),
                                })}
                                className="grid gap-4"
                            >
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
                                        <ToolChoice
                                            categories={categories}
                                            rules={rules}
                                            onChange={setRules}
                                            error={errors.categories}
                                        />
                                        <AddressChoice
                                            value={addresses}
                                            onChange={setAddresses}
                                            error={errors.addresses}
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
                            <TableHead>Can use</TableHead>
                            <TableHead>Created</TableHead>
                            <TableHead>Last used</TableHead>
                            <TableHead>Status</TableHead>
                            {can_manage && (
                                <TableHead>
                                    <span className="sr-only">Actions</span>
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
                                <TableCell>
                                    <CanUse only={key.only} categories={categories} />
                                    <UsedFrom addresses={key.addresses} />
                                </TableCell>
                                <TableCell>{formatWhen(key.created_at)}</TableCell>
                                <TableCell>
                                    <LastUsed id={key.id} name={key.name} at={key.last_used_at} />
                                </TableCell>
                                <TableCell>
                                    <StatusBadge status={key.revoked_at ? 'revoked' : 'active'} />
                                </TableCell>
                                {can_manage && (
                                    <TableCell className="text-right">
                                        {!key.revoked_at && (
                                            <EditTools
                                                id={key.id}
                                                name={key.name}
                                                only={key.only}
                                                categories={categories}
                                            />
                                        )}
                                        {!key.revoked_at && (
                                            <EditAddresses id={key.id} name={key.name} addresses={key.addresses} />
                                        )}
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
                                <CopyButton text={new_key.key} what="API key" />
                            </DialogFooter>
                        </>
                    )}
                </DialogContent>
            </Dialog>
        </>
    );
}

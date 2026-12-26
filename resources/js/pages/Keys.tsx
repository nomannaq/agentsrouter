import { Form, router } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';

import { CopyButton } from '@/components/copy-button';
import { LastUsed } from '@/components/activity/last-used';
import { EmptyState } from '@/components/empty-state';
import { FieldControl, FormField } from '@/components/form-field';
import { PlusIcon } from '@/components/icons';
import { AddressChoice, addressesData, EditAddresses, UsedFrom } from '@/components/keys/key-addresses';
import { ConfirmDelete } from '@/components/keys/delete-key';
import { ExpiryChoice, expiryData, neverExpires } from '@/components/keys/key-expiry';
import { KeyName } from '@/components/keys/key-name';
import { EditSites, SendsTo, SiteChoice, sitesData } from '@/components/keys/key-sites';
import {
    CanUse,
    EditTools,
    everyTool,
    type ToolCategory,
    ToolChoice,
    toolRulesData,
} from '@/components/keys/tool-rules';
import { noLimit } from '@/components/keys/typed-list';
import { accessTabs, PageTabs } from '@/components/page-tabs';
import { Morph, MorphContent, MorphDescription, MorphTitle, MorphTrigger } from '@/components/morph';
import { Person } from '@/components/person';
import { type Controlled, RowMenu } from '@/components/row-menu';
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
} from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Spinner } from '@/components/ui/spinner';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { formatDay } from '@/lib/dates';

type KeyRow = {
    id: number;
    name: string;
    display_prefix: string;
    created_at: string;
    /** Null when that person's account was deleted. */
    created_by_name: string | null;
    last_used_at: string | null;
    status: 'active' | 'disabled' | 'expired';
    /** Null when it never expires. */
    expires_at: string | null;
    /** The kinds of tools it may use. Empty for every tool. */
    only: string[];
    /** Where it may be used from. Empty for anywhere. */
    addresses: string[];
    /** The only sites it may send data to. Empty for every site. */
    sites: string[];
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

/** What can be done to a key. One that expired can only be deleted. */
function KeyMenu({ row, categories }: { row: KeyRow; categories: ToolCategory[] }) {
    const remove = {
        label: 'Delete',
        destructive: true,
        dialog: (controlled: Controlled) => <ConfirmDelete {...row} {...controlled} />,
    };
    if (row.status === 'expired') return <RowMenu name={row.name} items={[remove]} />;

    const enabled = row.status === 'active';
    return (
        <RowMenu
            name={row.name}
            items={[
                {
                    label: 'Edit tools',
                    dialog: (controlled) => <EditTools {...row} {...controlled} categories={categories} />,
                },
                { label: 'Edit sites', dialog: (controlled) => <EditSites {...row} {...controlled} /> },
                { label: 'Edit addresses', dialog: (controlled) => <EditAddresses {...row} {...controlled} /> },
                {
                    label: enabled ? 'Disable' : 'Enable',
                    onSelect: () =>
                        router.patch(`/keys/${row.id}/enabled`, { enabled: !enabled }, { preserveScroll: true }),
                },
                remove,
            ]}
        />
    );
}

export default function Keys({ keys, categories, can_manage, new_key }: Props) {
    const [createOpen, setCreateOpen] = useState(false);
    const [revealOpen, setRevealOpen] = useState(new_key != null);
    const [rules, setRules] = useState(everyTool);
    const [addresses, setAddresses] = useState(noLimit);
    const [sites, setSites] = useState(noLimit);
    const [expiry, setExpiry] = useState(neverExpires);
    const droppedKey = useRef(false);

    useEffect(() => {
        setCreateOpen(false);
        setRules(everyTool);
        setAddresses(noLimit);
        setSites(noLimit);
        setExpiry(neverExpires);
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
                    <Morph open={createOpen} onOpenChange={setCreateOpen}>
                        <MorphTrigger render={<Button />}>
                            <PlusIcon data-icon="inline-start" />
                            Create key
                        </MorphTrigger>
                        <MorphContent primary>
                            <DialogHeader>
                                <MorphTitle>Create key</MorphTitle>
                                <MorphDescription>
                                    Name it so you can tell it apart later, and choose what it may use, with which
                                    sites, from where and until when.
                                </MorphDescription>
                            </DialogHeader>
                            <Form
                                action="/keys"
                                method="post"
                                transform={(data) => ({
                                    ...data,
                                    ...toolRulesData(rules),
                                    ...addressesData(addresses),
                                    ...sitesData(sites),
                                    ...expiryData(expiry),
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
                                        <SiteChoice value={sites} onChange={setSites} error={errors.sites} />
                                        <AddressChoice
                                            value={addresses}
                                            onChange={setAddresses}
                                            error={errors.addresses}
                                        />
                                        <ExpiryChoice value={expiry} onChange={setExpiry} error={errors.expires_at} />
                                        <DialogFooter>
                                            <Button type="submit" disabled={processing}>
                                                {processing && <Spinner data-icon="inline-start" />}
                                                Create key
                                            </Button>
                                        </DialogFooter>
                                    </>
                                )}
                            </Form>
                        </MorphContent>
                    </Morph>
                )}
            </div>
            {keys.length === 0 ? (
                <EmptyState title="No API keys yet" description="Keys you create for your agents will appear here." />
            ) : (
                <Table>
                    <TableHeader>
                        <TableRow>
                            <TableHead>Name</TableHead>
                            <TableHead>Status</TableHead>
                            <TableHead>Can use</TableHead>
                            <TableHead>Last used</TableHead>
                            <TableHead>Expires</TableHead>
                            <TableHead>Created</TableHead>
                            <TableHead>Created by</TableHead>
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
                                <TableCell>
                                    <KeyName
                                        name={key.name}
                                        code={`${key.display_prefix}…`}
                                        hint="For security, we show a full key only once, when you create it. If you lost it, create a new one."
                                    />
                                </TableCell>
                                <TableCell>
                                    <StatusBadge status={key.status} />
                                </TableCell>
                                <TableCell>
                                    <CanUse only={key.only} categories={categories} />
                                    <SendsTo sites={key.sites} />
                                    <UsedFrom addresses={key.addresses} />
                                </TableCell>
                                <TableCell className="text-muted-foreground">
                                    <LastUsed id={key.id} name={key.name} at={key.last_used_at} />
                                </TableCell>
                                <TableCell className="text-muted-foreground">
                                    {key.expires_at ? formatDay(key.expires_at) : 'Never'}
                                </TableCell>
                                <TableCell className="text-muted-foreground">{formatDay(key.created_at)}</TableCell>
                                <TableCell>
                                    <Person name={key.created_by_name} />
                                </TableCell>
                                {can_manage && (
                                    <TableCell className="text-right">
                                        <KeyMenu row={key} categories={categories} />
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

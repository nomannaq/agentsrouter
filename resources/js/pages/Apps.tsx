import { Form, router, usePage } from '@inertiajs/react';
import { useId, useState } from 'react';

import { EmptyState } from '@/components/empty-state';
import { Reveal } from '@/components/motion';
import { RequestProvider } from '@/components/providers/dialogs';
import { ProviderLogo } from '@/components/providers/provider';
import { StatusBadge } from '@/components/status-badge';
import { TextLink } from '@/components/text-link';
import { PageTabs, toolsTabs } from '@/components/page-tabs';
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
import { Checkbox } from '@/components/ui/checkbox';
import { Label } from '@/components/ui/label';
import { Spinner } from '@/components/ui/spinner';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { formatWhen } from '@/lib/dates';

type Account = {
    id: number;
    app_name: string;
    owner_name: string;
    /** The account's name at the app. */
    label: string;
    state: 'active' | 'expired';
    /** The keys and agents that may use it. Always empty for someone else's. */
    key_ids: number[];
    /** Those of them that may also send data out. */
    send_out_key_ids: number[];
    created_at: string;
    last_used_at: string | null;
};

type App = {
    id: string;
    name: string;
    access: string;
    tool_count: number;
    manage_url: string;
    account: Account | null;
};

type Key = { id: number; name: string; kind: 'key' | 'app' };

type Props = {
    apps: App[];
    /** Other people's accounts, for owners and admins. */
    others: Account[];
    keys: Key[];
    can_manage: boolean;
    waiting_for_approval: boolean;
};

export default function Apps({ apps, others, keys, can_manage, waiting_for_approval }: Props) {
    const { flash } = usePage();

    return (
        <>
            <PageTabs tabs={toolsTabs} active="Apps" />
            {typeof flash.error === 'string' && (
                <p role="alert" className="rounded-lg border px-3 py-2 text-sm text-destructive">
                    {flash.error}
                </p>
            )}
            {waiting_for_approval && (
                <p role="status" className="max-w-prose rounded-lg border px-3 py-2 text-sm">
                    Waiting for approval. An owner of that organisation has to approve the request at GitHub before your
                    agents can read its private repositories.
                </p>
            )}
            <div className="dashboard-toolbar">
                <p className="max-w-prose text-sm text-muted-foreground">
                    Sign in with your own account, then choose which of your agents may read it. Nobody else in this
                    workspace can use it.
                    {!can_manage && ' Only owners and admins of this workspace can connect an account.'}
                </p>
                <RequestProvider />
            </div>
            {apps.length === 0 ? (
                <EmptyState title="No apps yet" description="Tell us which app your agents should be able to read." />
            ) : (
                <ul className="grid gap-4">
                    {apps.map((app) => (
                        <AppItem key={app.id} app={app} keys={keys} canManage={can_manage} />
                    ))}
                </ul>
            )}
            {others.length > 0 && <Others accounts={others} />}
        </>
    );
}

function AppItem({ app, keys, canManage }: { app: App; keys: Key[]; canManage: boolean }) {
    const { account } = app;

    return (
        <li className="surface-frame grid gap-4 bg-card p-4">
            <div className="flex flex-wrap items-start justify-between gap-x-4 gap-y-3">
                <div className="flex min-w-0 items-start gap-3">
                    <ProviderLogo id={app.id} name={app.name} />
                    <div className="grid min-w-0 gap-1">
                        <div className="flex flex-wrap items-center gap-2">
                            <h2 className="text-base font-medium">{app.name}</h2>
                            {account && <StatusBadge status={account.state} />}
                        </div>
                        <p className="max-w-prose text-sm text-muted-foreground">{app.access}</p>
                        <p className="text-sm">
                            <TextLink href={`/tools?q=${encodeURIComponent(app.name)}`}>
                                See its {app.tool_count} tools
                            </TextLink>
                        </p>
                    </div>
                </div>
                <div className="flex gap-2">
                    {canManage && (!account || account.state === 'expired') && (
                        <Connect app={app} again={account != null} />
                    )}
                    {account && <Disconnect account={account} own />}
                </div>
            </div>
            {account && (
                <div className="grid gap-4 border-t pt-4">
                    <p className="text-sm wrap-anywhere">
                        Signed in as <span className="font-medium">{account.label}</span>
                        <span className="text-muted-foreground">
                            {' · '}
                            {account.last_used_at ? `Last used ${formatWhen(account.last_used_at)}` : 'Never used'}
                        </span>
                    </p>
                    {account.state === 'expired' ? (
                        <p className="max-w-prose text-sm text-muted-foreground">
                            {app.name} no longer accepts this sign-in. Sign in again and your choices below keep
                            working.
                        </p>
                    ) : (
                        app.manage_url && (
                            <p className="max-w-prose text-sm text-muted-foreground">
                                Public repositories work right away. For private ones,{' '}
                                <a
                                    href={app.manage_url}
                                    target="_blank"
                                    rel="noreferrer"
                                    className="text-foreground underline underline-offset-4"
                                >
                                    choose repositories at {app.name}
                                </a>
                                . In a company, an owner there may have to approve it.
                            </p>
                        )
                    )}
                    {/* A new choice starts from what is saved. */}
                    <AllowedKeys
                        key={`${account.id}:${account.key_ids.join()}:${account.send_out_key_ids.join()}`}
                        account={account}
                        keys={keys}
                    />
                </div>
            )}
        </li>
    );
}

function AllowedKeys({ account, keys }: { account: Account; keys: Key[] }) {
    const id = useId();
    const { errors } = usePage().props;
    const [chosen, setChosen] = useState(account.key_ids);
    const [sendOut, setSendOut] = useState(account.send_out_key_ids);
    const [saving, setSaving] = useState(false);
    const changed = !sameKeys(chosen, account.key_ids) || !sameKeys(sendOut, account.send_out_key_ids);

    if (keys.length === 0) {
        return (
            <p className="max-w-prose text-sm text-muted-foreground">
                Nothing can use it yet. <TextLink href="/keys/agents">Connect an agent</TextLink> such as Claude, or
                create an <TextLink href="/keys">API key</TextLink>, and choose it here.
            </p>
        );
    }

    function save() {
        router.patch(
            `/tools/apps/${account.id}`,
            { key_ids: chosen, send_out_key_ids: sendOut },
            { preserveScroll: true, onStart: () => setSaving(true), onFinish: () => setSaving(false) },
        );
    }

    return (
        <fieldset className="grid" aria-describedby={errors.key_ids ? `${id}-error` : undefined}>
            <legend className="mb-3 text-sm font-medium">
                Which of your agents and keys may read this account?
                {account.key_ids.length === 0 && (
                    <span className="font-normal text-muted-foreground"> None yet, so nothing can use it.</span>
                )}
            </legend>
            <div className="grid gap-3">
                {keys.map((key) => (
                    <div key={key.id}>
                        <div className="flex items-center gap-2">
                            <Checkbox
                                id={`${id}-${key.id}`}
                                checked={chosen.includes(key.id)}
                                onCheckedChange={(on) => {
                                    setChosen(toggle(chosen, key.id, on));
                                    if (!on) setSendOut(toggle(sendOut, key.id, false));
                                }}
                            />
                            <Label htmlFor={`${id}-${key.id}`} className="font-normal wrap-anywhere">
                                {key.name}
                                <span className="text-muted-foreground">
                                    {key.kind === 'app' ? 'Agent' : 'API key'}
                                </span>
                            </Label>
                        </div>
                        <Reveal show={chosen.includes(key.id)}>
                            <div className="flex items-center gap-2 ps-6 pt-3">
                                <Checkbox
                                    id={`${id}-${key.id}-out`}
                                    checked={sendOut.includes(key.id)}
                                    onCheckedChange={(on) => setSendOut(toggle(sendOut, key.id, on))}
                                    aria-describedby={`${id}-risk`}
                                />
                                <Label htmlFor={`${id}-${key.id}-out`} className="font-normal">
                                    May also send data out, for example open web pages or check email addresses
                                    <span className="sr-only">: {key.name}</span>
                                </Label>
                            </div>
                        </Reveal>
                    </div>
                ))}
            </div>
            <Reveal show={chosen.length > 0}>
                <p id={`${id}-risk`} className="max-w-prose pt-3 text-sm text-muted-foreground">
                    Allow that only when an agent needs both. Text that someone else wrote, such as an issue, could
                    trick it into sending your private data out. This covers the tools here, not a browser the agent has
                    itself.
                </p>
            </Reveal>
            <Reveal show={Boolean(errors.key_ids)}>
                <p id={`${id}-error`} role="alert" className="pt-3 text-sm text-destructive">
                    {errors.key_ids}
                </p>
            </Reveal>
            <Button size="sm" className="mt-3 w-fit" disabled={!changed || saving} onClick={save}>
                {saving && <Spinner data-icon="inline-start" />}
                Save
            </Button>
        </fieldset>
    );
}

function toggle(ids: number[], id: number, on: boolean) {
    return on ? [...ids, id] : ids.filter((other) => other !== id);
}

function sameKeys(a: number[], b: number[]) {
    return a.length === b.length && a.every((id) => b.includes(id));
}

// The answer is a redirect to the app, which Inertia follows as a full page visit.
function Connect({ app, again }: { app: App; again: boolean }) {
    return (
        <Form action={`/tools/apps/${app.id}`} method="post">
            {({ processing }) => (
                <Button
                    type="submit"
                    size="sm"
                    disabled={processing}
                    aria-label={again ? undefined : `Connect ${app.name}`}
                >
                    {processing && <Spinner data-icon="inline-start" />}
                    {again ? 'Sign in again' : 'Connect'}
                </Button>
            )}
        </Form>
    );
}

function Disconnect({ account, own = false }: { account: Account; own?: boolean }) {
    return (
        <AlertDialog>
            <AlertDialogTrigger render={<Button variant={own ? 'outline' : 'ghost'} size="sm" />}>
                Disconnect
            </AlertDialogTrigger>
            <AlertDialogContent>
                <AlertDialogHeader>
                    <AlertDialogTitle>
                        Disconnect {own ? account.app_name : `${account.owner_name}’s ${account.app_name} account`}?
                    </AlertDialogTitle>
                    <AlertDialogDescription>
                        Agents stop being able to read it immediately, and we delete the sign-in.
                    </AlertDialogDescription>
                </AlertDialogHeader>
                <AlertDialogFooter>
                    <AlertDialogCancel>Cancel</AlertDialogCancel>
                    <Form action={`/tools/apps/${account.id}`} method="delete">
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

function Others({ accounts }: { accounts: Account[] }) {
    return (
        <section aria-labelledby="others" className="grid gap-3">
            <h2 id="others" className="text-base font-medium">
                Connected by others
            </h2>
            <Table>
                <TableHeader>
                    <TableRow>
                        <TableHead>Person</TableHead>
                        <TableHead>App</TableHead>
                        <TableHead>Account</TableHead>
                        <TableHead>Connected</TableHead>
                        <TableHead>Last used</TableHead>
                        <TableHead>
                            <span className="sr-only">Disconnect</span>
                        </TableHead>
                    </TableRow>
                </TableHeader>
                <TableBody>
                    {accounts.map((account) => (
                        <TableRow key={account.id}>
                            <TableCell>{account.owner_name}</TableCell>
                            <TableCell>{account.app_name}</TableCell>
                            <TableCell>{account.label}</TableCell>
                            <TableCell>{formatWhen(account.created_at)}</TableCell>
                            <TableCell>{account.last_used_at ? formatWhen(account.last_used_at) : 'Never'}</TableCell>
                            <TableCell className="text-right">
                                <Disconnect account={account} />
                            </TableCell>
                        </TableRow>
                    ))}
                </TableBody>
            </Table>
            <p className="max-w-prose text-sm text-muted-foreground">
                You can’t use these accounts or see what is in them, but you can disconnect them.
            </p>
        </section>
    );
}

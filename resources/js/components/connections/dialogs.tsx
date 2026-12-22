import { Form, router } from '@inertiajs/react';
import { MenuDotsIcon } from '@solar-icons/react/linear';
import { useId, useRef, useState } from 'react';

import { FormField } from '@/components/form-field';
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
import { Spinner } from '@/components/ui/spinner';

import { ProviderLogo, type Connection, type Provider } from './provider';

type KeyProvider = Pick<Provider, 'id' | 'name' | 'homepage' | 'key_hint'>;

export function Connect({ provider, replace = false }: { provider: KeyProvider; replace?: boolean }) {
    const [open, setOpen] = useState(false);

    return (
        <Dialog open={open} onOpenChange={setOpen}>
            <DialogTrigger
                render={
                    <Button
                        variant="outline"
                        size="sm"
                        aria-label={replace ? `Replace the ${provider.name} key` : `Connect ${provider.name}`}
                    />
                }
            >
                {replace ? 'Replace key' : 'Connect'}
            </DialogTrigger>
            <ProviderKeyForm provider={provider} replace={replace} onSuccess={() => setOpen(false)} />
        </Dialog>
    );
}

function ProviderKeyForm({
    provider,
    replace = false,
    finalFocus,
    onSuccess,
}: {
    provider: KeyProvider;
    replace?: boolean;
    finalFocus?: React.RefObject<HTMLButtonElement | null>;
    onSuccess: () => void;
}) {
    const keyField = useRef<HTMLInputElement>(null);
    const helpId = useId();

    return (
        <DialogContent initialFocus={keyField} finalFocus={finalFocus}>
            <DialogHeader className="flex-row items-center pe-8">
                <ProviderLogo id={provider.id} name={provider.name} />
                <DialogTitle>{replace ? `Replace ${provider.name} key` : `Connect ${provider.name}`}</DialogTitle>
            </DialogHeader>
            <Form
                action="/connections"
                method="post"
                options={{ preserveScroll: true }}
                className="grid gap-4"
                onSuccess={onSuccess}
            >
                {({ errors, processing }) => (
                    <>
                        <input type="hidden" name="provider_id" value={provider.id} />
                        <div className="grid gap-2">
                            <FormField
                                ref={keyField}
                                label="Provider key"
                                name="key"
                                type="password"
                                autoComplete="off"
                                required
                                maxLength={4096}
                                error={errors.key}
                                aria-describedby={helpId}
                            />
                            <p id={helpId} className="text-sm text-muted-foreground">
                                {provider.key_hint && <span className="block">{provider.key_hint}</span>}
                                Stored encrypted. You won't see it again.
                            </p>
                            {errors.provider_id && (
                                <p role="alert" className="text-sm text-destructive">
                                    {errors.provider_id}
                                </p>
                            )}
                            <a
                                className="w-fit text-sm text-brand underline underline-offset-2"
                                href={provider.homepage}
                                target="_blank"
                                rel="noopener noreferrer"
                            >
                                Get a key from {provider.name}
                            </a>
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
    );
}

export function RequestProvider({ variant = 'outline' }: { variant?: 'default' | 'outline' }) {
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

export function ConnectionActions({ connection, provider }: { connection: Connection; provider?: Provider }) {
    const [replaceOpen, setReplaceOpen] = useState(false);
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
                    {provider && <DropdownMenuItem onClick={() => setReplaceOpen(true)}>Replace key</DropdownMenuItem>}
                    {connection.state !== 'invalid' && (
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
                    )}
                    <DropdownMenuItem variant="destructive" onClick={() => setDeleteOpen(true)}>
                        Delete
                    </DropdownMenuItem>
                </DropdownMenuContent>
            </DropdownMenu>
            {provider && (
                <Dialog open={replaceOpen} onOpenChange={setReplaceOpen}>
                    <ProviderKeyForm
                        provider={provider}
                        replace
                        finalFocus={menuTrigger}
                        onSuccess={() => setReplaceOpen(false)}
                    />
                </Dialog>
            )}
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

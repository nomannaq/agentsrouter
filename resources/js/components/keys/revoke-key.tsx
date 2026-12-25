import { Form } from '@inertiajs/react';
import { useState } from 'react';

import type { Controlled } from '@/components/row-menu';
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
import { Spinner } from '@/components/ui/spinner';

/** The button and question that revoke one API key. */
export function RevokeKey({ id, name }: { id: number; name: string }) {
    const [open, setOpen] = useState(false);

    return (
        <>
            <Button variant="ghost" size="sm" aria-label={`Revoke ${name}`} onClick={() => setOpen(true)}>
                Revoke
            </Button>
            <ConfirmRevoke id={id} name={name} open={open} onOpenChange={setOpen} />
        </>
    );
}

/** The question alone, for a menu. */
export function ConfirmRevoke({ id, name, open, onOpenChange, finalFocus }: { id: number; name: string } & Controlled) {
    return (
        <AlertDialog open={open} onOpenChange={onOpenChange}>
            <AlertDialogContent finalFocus={finalFocus}>
                <AlertDialogHeader>
                    <AlertDialogTitle>Revoke {name}?</AlertDialogTitle>
                    <AlertDialogDescription>Agents using the key will stop working immediately.</AlertDialogDescription>
                </AlertDialogHeader>
                <AlertDialogFooter>
                    <AlertDialogCancel>Cancel</AlertDialogCancel>
                    <Form action={`/keys/${id}`} method="delete">
                        {({ processing }) => (
                            <AlertDialogAction type="submit" variant="destructive" disabled={processing}>
                                {processing && <Spinner data-icon="inline-start" />}
                                Revoke
                            </AlertDialogAction>
                        )}
                    </Form>
                </AlertDialogFooter>
            </AlertDialogContent>
        </AlertDialog>
    );
}

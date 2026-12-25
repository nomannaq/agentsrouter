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

/** The button and question that delete one API key. */
export function DeleteKey({ id, name }: { id: number; name: string }) {
    const [open, setOpen] = useState(false);

    return (
        <>
            <Button variant="ghost" size="sm" aria-label={`Delete ${name}`} onClick={() => setOpen(true)}>
                Delete
            </Button>
            <ConfirmDelete id={id} name={name} open={open} onOpenChange={setOpen} />
        </>
    );
}

/** The question alone, for a menu. */
export function ConfirmDelete({
    id,
    name,
    status = 'active',
    open,
    onOpenChange,
    finalFocus,
}: { id: number; name: string; status?: 'active' | 'disabled' | 'expired' } & Controlled) {
    return (
        <AlertDialog open={open} onOpenChange={onOpenChange}>
            <AlertDialogContent finalFocus={finalFocus}>
                <AlertDialogHeader>
                    <AlertDialogTitle className="wrap-anywhere">Delete {name}?</AlertDialogTitle>
                    <AlertDialogDescription>
                        {status === 'active'
                            ? 'Agents using the key will stop working immediately, and you can’t undo this. To stop it only for now, disable it instead.'
                            : 'The key doesn’t work now, and after this nobody can turn it on again.'}
                    </AlertDialogDescription>
                </AlertDialogHeader>
                <AlertDialogFooter>
                    <AlertDialogCancel>Cancel</AlertDialogCancel>
                    <Form action={`/keys/${id}`} method="delete">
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
    );
}

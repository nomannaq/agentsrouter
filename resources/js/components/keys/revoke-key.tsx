import { Form } from '@inertiajs/react';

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

/** The button and question that revoke one API key. */
export function RevokeKey({ id, name }: { id: number; name: string }) {
    return (
        <AlertDialog>
            <AlertDialogTrigger render={<Button variant="ghost" size="sm" aria-label={`Revoke ${name}`} />}>
                Revoke
            </AlertDialogTrigger>
            <AlertDialogContent>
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

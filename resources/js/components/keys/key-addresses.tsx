import { Form } from '@inertiajs/react';
import { useId, useState } from 'react';

import { FormField } from '@/components/form-field';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog';
import { Label } from '@/components/ui/label';
import { Spinner } from '@/components/ui/spinner';

/** Where a key may be used from: anywhere, or the addresses typed. */
export type KeyAddresses = { anywhere: boolean; typed: string };

export const fromAnywhere: KeyAddresses = { anywhere: true, typed: '' };

/** What the server takes. It says "anywhere" out loud, so an empty list never means that. */
export function addressesData({ anywhere, typed }: KeyAddresses) {
    return { from: anywhere ? 'anywhere' : 'listed', addresses: anywhere ? '' : typed };
}

/** Where a key may be used from, in a few words. Nothing when that is anywhere. */
export function UsedFrom({ addresses }: { addresses: string[] }) {
    if (addresses.length === 0) return null;

    return (
        <div className="text-xs text-muted-foreground" title={addresses.join(', ')}>
            only from {addresses[0]}
            {addresses.length > 1 && ` and ${addresses.length - 1} more`}
        </div>
    );
}

export function AddressChoice({
    value,
    onChange,
    error,
}: {
    value: KeyAddresses;
    onChange: (value: KeyAddresses) => void;
    error?: string;
}) {
    const id = useId();

    return (
        <fieldset className="grid gap-3">
            <legend className="mb-3 text-sm font-medium">Where may it be used from?</legend>
            <div className="flex items-center gap-2">
                <Checkbox
                    id={`${id}-anywhere`}
                    checked={value.anywhere}
                    onCheckedChange={(anywhere) => onChange({ ...value, anywhere })}
                />
                <Label htmlFor={`${id}-anywhere`} className="font-normal">
                    Anywhere
                </Label>
            </div>
            {!value.anywhere && (
                <div className="grid gap-2 border-t pt-3">
                    <FormField
                        label="IP addresses or ranges"
                        name="addresses"
                        id={`${id}-addresses`}
                        value={value.typed}
                        onChange={(event) => onChange({ ...value, typed: event.target.value })}
                        required
                        maxLength={2000}
                        autoComplete="off"
                        spellCheck={false}
                        aria-describedby={`${id}-help`}
                        error={error}
                    />
                    <p id={`${id}-help`} className="text-sm text-muted-foreground">
                        The public addresses of your servers, with commas between them, such as 203.0.113.7,
                        198.51.100.0/24.
                    </p>
                </div>
            )}
        </fieldset>
    );
}

/** The button and dialog that change where one key may be used from. */
export function EditAddresses({ id, name, addresses }: { id: number; name: string; addresses: string[] }) {
    const [open, setOpen] = useState(false);
    const [value, setValue] = useState(fromAnywhere);

    function change(next: boolean) {
        // Start from what is saved now, which someone else may have changed.
        setValue({ anywhere: addresses.length === 0, typed: addresses.join(', ') });
        setOpen(next);
    }

    return (
        <Dialog open={open} onOpenChange={change}>
            <DialogTrigger render={<Button variant="ghost" size="sm" aria-label={`Edit addresses of ${name}`} />}>
                Edit addresses
            </DialogTrigger>
            <DialogContent>
                <DialogHeader>
                    <DialogTitle className="wrap-anywhere">Addresses for {name}</DialogTitle>
                    <DialogDescription>
                        Changes apply from its next call. With a list, a stolen key doesn’t work from any other address.
                    </DialogDescription>
                </DialogHeader>
                <Form
                    action={`/keys/${id}`}
                    method="patch"
                    transform={() => addressesData(value)}
                    options={{ preserveScroll: true }}
                    onSuccess={() => setOpen(false)}
                    className="grid gap-4"
                >
                    {({ errors, processing }) => (
                        <>
                            <AddressChoice value={value} onChange={setValue} error={errors.addresses} />
                            <DialogFooter>
                                <Button type="submit" disabled={processing}>
                                    {processing && <Spinner data-icon="inline-start" />}
                                    Save
                                </Button>
                            </DialogFooter>
                        </>
                    )}
                </Form>
            </DialogContent>
        </Dialog>
    );
}

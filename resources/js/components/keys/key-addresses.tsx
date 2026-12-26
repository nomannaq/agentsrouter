import { Form } from '@inertiajs/react';
import { useState } from 'react';

import { ListChoice, type TypedList, typedList } from '@/components/keys/typed-list';
import { MorphContent, MorphDescription, MorphTitle } from '@/components/morph';
import type { Controlled } from '@/components/row-menu';
import { ShortList } from '@/components/short-list';
import { Button } from '@/components/ui/button';
import { Dialog, DialogFooter, DialogHeader } from '@/components/ui/dialog';
import { Spinner } from '@/components/ui/spinner';

/** What the server takes. It says "anywhere" out loud, so an empty list never means that. */
export function addressesData({ all, typed }: TypedList) {
    return { from: all ? 'anywhere' : 'listed', addresses: all ? '' : typed };
}

/** Where a key may be used from, in a few words. Nothing when that is anywhere. */
export function UsedFrom({ addresses }: { addresses: string[] }) {
    if (addresses.length === 0) return null;

    return (
        <div className="text-xs text-muted-foreground">
            {addresses.length === 1 ? (
                `only from ${addresses[0]}`
            ) : (
                <ShortList summary={`only from ${addresses.length} addresses`} items={addresses} />
            )}
        </div>
    );
}

export function AddressChoice(props: { value: TypedList; onChange: (value: TypedList) => void; error?: string }) {
    return (
        <ListChoice
            {...props}
            name="addresses"
            legend="Where may it be used from?"
            all="Anywhere"
            label="IP addresses or ranges"
            help="The public addresses of your servers, one per line, such as 203.0.113.7 or 198.51.100.0/24."
            maxLength={2000}
        />
    );
}

type Edited = { id: number; name: string; addresses: string[] };

/** The dialog that changes where one key may be used from. */
export function EditAddresses({ open, onOpenChange, finalFocus, ...edited }: Edited & Controlled) {
    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <MorphContent finalFocus={finalFocus}>
                <AddressesForm {...edited} onSaved={() => onOpenChange(false)} />
            </MorphContent>
        </Dialog>
    );
}

// It exists only while the dialog is open, so it starts from what is saved then.
function AddressesForm({ id, name, addresses, onSaved }: Edited & { onSaved: () => void }) {
    const [value, setValue] = useState(() => typedList(addresses));

    return (
        <>
            <DialogHeader>
                <MorphTitle className="wrap-anywhere">Addresses for {name}</MorphTitle>
                <MorphDescription>
                    Changes apply from its next call. With a list, a stolen key doesn’t work from any other address.
                </MorphDescription>
            </DialogHeader>
            <Form
                action={`/keys/${id}`}
                method="patch"
                transform={() => addressesData(value)}
                options={{ preserveScroll: true }}
                onSuccess={onSaved}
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
        </>
    );
}

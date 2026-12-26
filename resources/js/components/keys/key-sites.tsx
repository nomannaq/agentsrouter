import { Form } from '@inertiajs/react';
import { useState } from 'react';

import { ListChoice, type TypedList, typedList } from '@/components/keys/typed-list';
import { MorphContent, MorphDescription, MorphTitle } from '@/components/morph';
import type { Controlled } from '@/components/row-menu';
import { ShortList } from '@/components/short-list';
import { TextLink } from '@/components/text-link';
import { Button } from '@/components/ui/button';
import { Dialog, DialogFooter, DialogHeader } from '@/components/ui/dialog';
import { Spinner } from '@/components/ui/spinner';

/** What the server takes. It says "anywhere" out loud, so an empty list never means that. */
export function sitesData({ all, typed }: TypedList) {
    return { reach: all ? 'anywhere' : 'listed', sites: all ? '' : typed };
}

/** Where a key or agent may send data, in a few words. Nothing when that is every site. */
export function SendsTo({ sites }: { sites: string[] }) {
    if (sites.length === 0) return null;

    return (
        <div className="text-xs text-muted-foreground">
            {sites.length === 1 ? (
                `sends only to ${sites[0]}`
            ) : (
                <ShortList summary={`sends only to ${sites.length} sites`} items={sites} />
            )}
        </div>
    );
}

export function SiteChoice(props: { value: TypedList; onChange: (value: TypedList) => void; error?: string }) {
    return (
        <ListChoice
            {...props}
            name="sites"
            legend="Where may it send data?"
            all="Every site"
            label="Sites"
            help="One per line, such as example.com, which includes docs.example.com. It limits tools that open a page or look up an email address or a company’s domain, and not others, such as web search."
            maxLength={10000}
        />
    );
}

type Edited = { id: number; name: string; sites: string[] };

/** The dialog that changes where one key or agent may send data. */
export function EditSites({ open, onOpenChange, finalFocus, ...edited }: Edited & Controlled) {
    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <MorphContent finalFocus={finalFocus}>
                <SitesForm {...edited} onSaved={() => onOpenChange(false)} />
            </MorphContent>
        </Dialog>
    );
}

// It exists only while the dialog is open, so it starts from what is saved then.
function SitesForm({ id, name, sites, onSaved }: Edited & { onSaved: () => void }) {
    const [value, setValue] = useState(() => typedList(sites));

    return (
        <>
            <DialogHeader>
                <MorphTitle className="wrap-anywhere">Sites for {name}</MorphTitle>
                <MorphDescription>
                    Changes apply from its next call. When it can read someone’s account, that person also decides under{' '}
                    <TextLink href="/tools/apps">Apps</TextLink> whether it may send data out.
                </MorphDescription>
            </DialogHeader>
            <Form
                action={`/keys/${id}/sites`}
                method="patch"
                transform={() => sitesData(value)}
                options={{ preserveScroll: true }}
                onSuccess={onSaved}
                className="grid gap-4"
            >
                {({ errors, processing }) => (
                    <>
                        <SiteChoice value={value} onChange={setValue} error={errors.sites} />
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

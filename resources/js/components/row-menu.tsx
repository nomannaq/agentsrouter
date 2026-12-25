import { Fragment, type ReactNode, type RefObject, useRef, useState } from 'react';

import { MoreIcon } from '@/components/icons';
import { Button } from '@/components/ui/button';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';

/** What a dialog needs to be opened by something else, and to give the focus back to it. */
export type Controlled = {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    finalFocus?: RefObject<HTMLButtonElement | null>;
};

/** It opens a dialog, or acts at once. */
type Item = { label: string; destructive?: boolean } & (
    | { dialog: (controlled: Controlled) => ReactNode; onSelect?: never }
    | { onSelect: () => void; dialog?: never }
);

/** The actions of a table row behind one button. */
export function RowMenu({ name, items }: { name: string; items: Item[] }) {
    const [opened, setOpened] = useState<string | null>(null);
    const trigger = useRef<HTMLButtonElement>(null);

    return (
        <>
            <DropdownMenu>
                <DropdownMenuTrigger
                    ref={trigger}
                    render={<Button variant="ghost" size="icon-sm" />}
                    aria-label={`Actions for ${name}`}
                >
                    <MoreIcon aria-hidden />
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end">
                    {items.map(({ label, destructive, onSelect }) => (
                        <DropdownMenuItem
                            key={label}
                            variant={destructive ? 'destructive' : 'default'}
                            onClick={onSelect ?? (() => setOpened(label))}
                        >
                            {label}
                        </DropdownMenuItem>
                    ))}
                </DropdownMenuContent>
            </DropdownMenu>
            {items.map(({ label, dialog }) => (
                <Fragment key={label}>
                    {dialog?.({
                        open: opened === label,
                        onOpenChange: (open) => setOpened(open ? label : null),
                        finalFocus: trigger,
                    })}
                </Fragment>
            ))}
        </>
    );
}

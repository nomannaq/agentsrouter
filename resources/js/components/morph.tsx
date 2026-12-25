import { Dialog as DialogPrimitive } from '@base-ui/react/dialog';
import { Popover } from '@base-ui/react/popover';
import { motion } from 'motion/react';
import {
    type ComponentProps,
    type CSSProperties,
    createContext,
    type ReactNode,
    type RefObject,
    use,
    useEffect,
    useRef,
    useState,
} from 'react';

import { XIcon } from '@/components/icons';
import { Button } from '@/components/ui/button';
import {
    Dialog,
    DialogClose,
    DialogContent,
    DialogDescription,
    DialogOverlay,
    DialogPortal,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog';
import { useIsMobile } from '@/hooks/use-mobile';
import { cn } from '@/lib/utils';

// Inside a plain Dialog the parts are a dialog's, so a form can be opened both ways.
const Mode = createContext<{ dialog: boolean; trigger?: RefObject<HTMLButtonElement | null> }>({ dialog: true });

/** A button that grows into the form it opens. On a phone the form is a dialog. The movement is in design.css. */
export function Morph({
    open,
    onOpenChange,
    children,
}: {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    children: ReactNode;
}) {
    const isMobile = useIsMobile();
    const [dialog, setDialog] = useState(isMobile);
    const trigger = useRef<HTMLButtonElement>(null);

    // An open form stays what it is when the window gets narrower, or it would lose what was typed.
    if (!open && dialog !== isMobile) setDialog(isMobile);

    // The trigger is a new element when that changed, so the focus would have nowhere to return to.
    useEffect(() => {
        if (!open) return;
        return () => {
            requestAnimationFrame(() => {
                if (document.activeElement === document.body) trigger.current?.focus();
            });
        };
    }, [open]);

    const Root = dialog ? Dialog : Popover.Root;

    return (
        <Mode value={{ dialog, trigger }}>
            <Root open={open} onOpenChange={(next: boolean) => onOpenChange(next)}>
                {children}
            </Root>
        </Mode>
    );
}

export function MorphTrigger(props: { render: React.ReactElement; children?: ReactNode }) {
    const { dialog, trigger } = use(Mode);
    const Trigger = dialog ? DialogTrigger : Popover.Trigger;

    return <Trigger ref={trigger} {...props} />;
}

/** primary says the button is filled, so that the panel starts in its colour. */
export function MorphContent({
    primary = false,
    className,
    children,
    ...props
}: { primary?: boolean; className?: string; children: ReactNode } & Pick<
    ComponentProps<typeof Popover.Popup>,
    'initialFocus' | 'finalFocus'
>) {
    if (use(Mode).dialog) {
        return (
            <DialogContent className={cn('max-h-[calc(100svh-2rem)] overflow-y-auto', className)} {...props}>
                {children}
            </DialogContent>
        );
    }

    return (
        <Popover.Portal>
            <Popover.Positioner
                align="end"
                sideOffset={({ anchor }) => -anchor.height}
                // Without room before the sidebar it grows to the other side.
                collisionBoundary={document.querySelector('[data-slot=sidebar-inset]') ?? undefined}
                // It always lies over the button, and scrolls when it is too tall for that.
                collisionAvoidance={{ side: 'flip', align: 'flip', fallbackAxisSide: 'none' }}
                // As high as a dialog, because a panel in the middle can hold the button.
                className="z-50"
            >
                <Popover.Popup
                    data-slot="morph-content"
                    data-primary={primary || undefined}
                    className={cn(
                        'grid max-h-(--available-height) w-96 max-w-(--available-width) gap-4 overflow-auto bg-popover p-4 text-sm text-popover-foreground outline-none',
                        className,
                    )}
                    {...props}
                >
                    {children}
                    <Popover.Close
                        render={<Button variant="ghost" size="icon-sm" className="absolute top-2 right-2" />}
                        aria-label="Close"
                    >
                        <XIcon />
                    </Popover.Close>
                </Popover.Popup>
            </Popover.Positioner>
        </Popover.Portal>
    );
}

/**
 * A panel in the middle of the window that grows out of a row and back into it. from is the id of that row. The first
 * child is the panel's header: it stays visible while the panel moves, so it should look like the start of the row.
 */
export function MorphPanel({
    open,
    from,
    onClose,
    children,
}: {
    open: boolean;
    from: string;
    onClose: () => void;
    children: ReactNode;
}) {
    return (
        <Dialog open={open} onOpenChange={(next) => !next && onClose()}>
            <DialogPortal>
                <DialogOverlay />
                <PanelPopup from={from}>{children}</PanelPopup>
            </DialogPortal>
        </Dialog>
    );
}

// The row is measured while rendering, because its place must be there in the panel's very first frame. Closing renders
// again, so it also goes back to a row that moved in the meantime.
function PanelPopup({ from, children }: { from: string; children: ReactNode }) {
    const row = document.getElementById(from)?.getBoundingClientRect();
    const place = row && {
        '--row-x': `${row.x}px`,
        '--row-y': `${row.y}px`,
        '--row-width': `${row.width}px`,
        '--row-height': `${row.height}px`,
    };

    return (
        <DialogPrimitive.Popup
            data-slot="morph-panel"
            data-from-row={row ? '' : undefined}
            style={place as CSSProperties}
            // What is inside takes the focus itself.
            initialFocus={false}
            finalFocus={() => document.getElementById(from)?.querySelector<HTMLElement>('a, button') ?? true}
            className="fixed inset-x-4 top-(--panel-top) z-50 mx-auto flex max-h-[calc(100svh-2*var(--panel-top))] max-w-2xl flex-col overflow-hidden bg-popover text-sm text-popover-foreground outline-none"
        >
            {children}
        </DialogPrimitive.Popup>
    );
}

/**
 * What scrolls below the panel's header. It takes the focus when it appears, so the arrow keys scroll it. Give it a key
 * when its content can change, because the button that was clicked is then gone.
 */
export function MorphPanelBody({ children }: { children: ReactNode }) {
    const body = useRef<HTMLDivElement>(null);
    useEffect(() => body.current?.focus({ preventScroll: true }), []);

    return (
        <div ref={body} tabIndex={-1} className="min-h-0 overflow-y-auto overscroll-contain">
            <motion.div initial={{ opacity: 0 }} animate={{ opacity: 1 }}>
                {children}
            </motion.div>
        </div>
    );
}

/** Closes the panel, from its header. */
export function MorphPanelClose() {
    return (
        <DialogClose render={<Button variant="ghost" size="icon-sm" />} aria-label="Close">
            <XIcon />
        </DialogClose>
    );
}

export function MorphTitle({ className, ...props }: { className?: string; children: ReactNode }) {
    const Title = use(Mode).dialog ? DialogTitle : Popover.Title;

    return <Title className={cn('pe-8 font-heading text-base leading-none font-medium', className)} {...props} />;
}

export function MorphDescription(props: { children: ReactNode }) {
    const Description = use(Mode).dialog ? DialogDescription : Popover.Description;

    return <Description className="text-sm text-muted-foreground" {...props} />;
}

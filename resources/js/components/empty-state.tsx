import { cn } from '@/lib/utils';

type EmptyStateProps = {
    title?: string;
    description?: string;
    className?: string;
    /** An optional action, such as a button. */
    children?: React.ReactNode;
};

// The one look for "nothing here yet". Without a title it is a plain placeholder box.
export function EmptyState({ title, description, className, children }: EmptyStateProps) {
    return (
        <div
            className={cn(
                'flex min-h-48 flex-1 flex-col items-center justify-center gap-2 rounded-lg border-2 border-dotted border-foreground/20 p-6 text-center text-balance',
                className,
            )}
        >
            {title && <h2 className="text-sm font-medium">{title}</h2>}
            {description && <p className="max-w-sm text-sm text-muted-foreground">{description}</p>}
            {children}
        </div>
    );
}

import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip';

/**
 * A key or agent in a table, with what tells two of the same name apart: how it starts, or where it is from.
 * `hint` explains the code on hover and keyboard focus.
 */
export function KeyName({ name, code, hint }: { name: string; code: string; hint?: string }) {
    const shown = (
        <code
            tabIndex={hint ? 0 : undefined}
            className="max-w-full truncate rounded-md bg-muted px-1.5 py-0.5 font-mono text-xs text-muted-foreground"
        >
            {code}
        </code>
    );

    return (
        <div className="grid max-w-64 justify-items-start gap-1">
            <span className="max-w-full truncate font-medium" title={name}>
                {name}
            </span>
            {hint ? (
                <Tooltip>
                    <TooltipTrigger render={shown} />
                    <TooltipContent>{hint}</TooltipContent>
                </Tooltip>
            ) : (
                shown
            )}
        </div>
    );
}

/** A key or agent in a table, with what tells two of the same name apart: how it starts, or where it is from. */
export function KeyName({ name, code }: { name: string; code: string }) {
    return (
        <div className="grid max-w-64 justify-items-start gap-1">
            <span className="max-w-full truncate font-medium" title={name}>
                {name}
            </span>
            <code className="max-w-full truncate rounded-md bg-muted px-1.5 py-0.5 font-mono text-xs text-muted-foreground">
                {code}
            </code>
        </div>
    );
}

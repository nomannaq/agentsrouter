import { CopyButton } from '@/components/copy-button';

/** A command, address or file to copy. Label says what it is, for screen readers. */
export function CopyCode({ code, label }: { code: string; label: string }) {
    return (
        <div className="flex min-w-0 items-start gap-2 rounded-lg border bg-muted p-2">
            <pre className="min-w-0 flex-1 self-center font-mono text-xs wrap-anywhere whitespace-pre-wrap">{code}</pre>
            <CopyButton text={code} what={label} label="" variant="outline" size="icon-sm" />
        </div>
    );
}

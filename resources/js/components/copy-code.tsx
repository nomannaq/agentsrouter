import { CheckIcon, CopyIcon } from '@solar-icons/react/linear';
import { useState } from 'react';

import { Button } from '@/components/ui/button';

/** A command, address or file to copy. Label says what it is, for screen readers. */
export function CopyCode({ code, label }: { code: string; label: string }) {
    const [copied, setCopied] = useState(false);

    async function copy() {
        try {
            await navigator.clipboard.writeText(code);
            setCopied(true);
        } catch {
            setCopied(false);
        }
    }

    return (
        <div className="flex min-w-0 items-start gap-2 rounded-lg border bg-muted p-2">
            <pre className="min-w-0 flex-1 self-center font-mono text-xs wrap-anywhere whitespace-pre-wrap">{code}</pre>
            <Button
                type="button"
                variant="outline"
                size="icon-sm"
                aria-label={copied ? `Copied the ${label}` : `Copy the ${label}`}
                onClick={() => void copy()}
            >
                {copied ? <CheckIcon aria-hidden /> : <CopyIcon aria-hidden />}
            </Button>
        </div>
    );
}

import * as filled from '@solar-icons/react/bold';
import { CheckIcon, CopyIcon } from '@solar-icons/react/linear';
import { type ComponentProps, useState } from 'react';

import { FillIcon, Pop } from '@/components/motion';
import { Button } from '@/components/ui/button';

type Props = Omit<ComponentProps<typeof Button>, 'onClick' | 'children' | 'aria-label'> & {
    text: string;
    /** What the text is, for screen readers. */
    what: string;
    /** Empty for a button with only the icon. */
    label?: string;
};

/** It remembers the text it copied, so show a secret's button only as long as the secret. */
export function CopyButton({ text, what, label = 'Copy', ...props }: Props) {
    const [copiedText, setCopiedText] = useState<string | null>(null);
    const copied = copiedText === text;

    async function copy() {
        try {
            await navigator.clipboard.writeText(text);
            setCopiedText(text);
        } catch {
            setCopiedText(null);
        }
    }

    return (
        <Button
            type="button"
            aria-label={`${copied ? 'Copied' : 'Copy'} ${what}`}
            onClick={() => void copy()}
            {...props}
        >
            <span data-icon={label ? 'inline-start' : undefined} className="inline-flex">
                <Pop done={copied}>
                    {copied ? <CheckIcon /> : <FillIcon outline={CopyIcon} filled={filled.CopyIcon} />}
                </Pop>
            </span>
            {label && (copied ? 'Copied' : label)}
        </Button>
    );
}

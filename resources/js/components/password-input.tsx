import * as filled from '@solar-icons/react/bold';
import { EyeIcon, EyeClosedIcon } from '@solar-icons/react/linear';
import { type ComponentProps, useState } from 'react';

import { FillIcon } from '@/components/motion';
import { Input } from '@/components/ui/input';
import { cn } from '@/lib/utils';

export function PasswordInput({ className, ...props }: ComponentProps<typeof Input>) {
    const [visible, setVisible] = useState(false);

    return (
        <div className="relative">
            <Input {...props} type={visible ? 'text' : 'password'} className={cn('pe-11', className)} />
            <button
                type="button"
                onClick={() => setVisible(!visible)}
                aria-label={visible ? 'Hide password' : 'Show password'}
                disabled={props.disabled}
                className="absolute inset-y-1 end-1 flex w-9 items-center justify-center rounded-md text-muted-foreground transition-colors hover:text-foreground disabled:opacity-50"
            >
                {visible ? (
                    <EyeClosedIcon className="size-4" />
                ) : (
                    <FillIcon outline={EyeIcon} filled={filled.EyeIcon} className="[&_svg]:size-4" />
                )}
            </button>
        </div>
    );
}

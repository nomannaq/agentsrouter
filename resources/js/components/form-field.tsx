import type { ComponentProps } from 'react';

import { PasswordInput } from '@/components/password-input';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

type FormFieldProps = ComponentProps<typeof Input> & { label: string; name: string; error?: string };

export function FormField({ label, name, error, ...props }: FormFieldProps) {
    const errorId = `${name}-error`;
    const Field = props.type === 'password' ? PasswordInput : Input;

    return (
        <div className="grid gap-2">
            <Label htmlFor={name}>{label}</Label>
            <Field
                id={name}
                name={name}
                aria-invalid={Boolean(error)}
                aria-describedby={error ? errorId : undefined}
                {...props}
            />
            {error && (
                <p id={errorId} className="text-sm text-destructive">
                    {error}
                </p>
            )}
        </div>
    );
}

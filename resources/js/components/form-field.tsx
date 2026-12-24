import type { ComponentProps, ReactNode } from 'react';

import { Reveal } from '@/components/motion';
import { PasswordInput } from '@/components/password-input';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

type FieldControlProps = { id: string; label: string; error?: string; children: ReactNode };

export function FieldControl({ id, label, error, children }: FieldControlProps) {
    return (
        <div className="grid">
            <div data-slot="form-control" className="relative">
                <Label htmlFor={id}>{label}</Label>
                {children}
            </div>
            <Reveal show={Boolean(error)}>
                <p id={`${id}-error`} className="pt-2 text-sm wrap-anywhere text-destructive">
                    {error}
                </p>
            </Reveal>
        </div>
    );
}

type FormFieldProps = ComponentProps<typeof Input> & { label: string; name: string; error?: string };

export function FormField({
    label,
    name,
    id = name,
    error,
    'aria-describedby': describedBy,
    'aria-invalid': invalid,
    ...props
}: FormFieldProps) {
    const Field = props.type === 'password' ? PasswordInput : Input;
    const description = [describedBy, error ? `${id}-error` : undefined].filter(Boolean).join(' ');

    return (
        <FieldControl id={id} label={label} error={error}>
            <Field
                {...props}
                id={id}
                name={name}
                placeholder={props.placeholder ?? (props.readOnly ? undefined : label)}
                data-label-display={props.readOnly ? undefined : 'placeholder'}
                aria-invalid={error ? true : invalid}
                aria-describedby={description || undefined}
            />
        </FieldControl>
    );
}

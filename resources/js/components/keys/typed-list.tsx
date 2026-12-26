import { useId } from 'react';

import { FieldControl } from '@/components/form-field';
import { Reveal } from '@/components/motion';
import { Checkbox } from '@/components/ui/checkbox';
import { Label } from '@/components/ui/label';
import { Textarea } from '@/components/ui/textarea';

/** No limit, or only what someone typed. */
export type TypedList = { all: boolean; typed: string };

export const noLimit: TypedList = { all: true, typed: '' };

/** The list as a form shows it. An empty one means no limit. */
export const typedList = (items: string[]): TypedList => ({ all: items.length === 0, typed: items.join('\n') });

/** A checkbox for no limit, and without it a box to type the list in. */
export function ListChoice({
    name,
    legend,
    all,
    label,
    help,
    maxLength,
    value,
    onChange,
    error,
}: {
    name: string;
    legend: string;
    /** What the checkbox says. */
    all: string;
    label: string;
    help: string;
    maxLength: number;
    value: TypedList;
    onChange: (value: TypedList) => void;
    error?: string;
}) {
    const id = useId();

    return (
        <fieldset className="grid">
            <legend className="mb-3 text-sm font-medium">{legend}</legend>
            <div className="flex items-center gap-2">
                <Checkbox
                    id={`${id}-all`}
                    checked={value.all}
                    onCheckedChange={(checked) => onChange({ ...value, all: checked })}
                />
                <Label htmlFor={`${id}-all`} className="font-normal">
                    {all}
                </Label>
            </div>
            <Reveal show={!value.all}>
                <div className="mt-3 grid gap-2 border-t pt-3">
                    <FieldControl id={`${id}-list`} label={label} error={error}>
                        <Textarea
                            id={`${id}-list`}
                            name={name}
                            value={value.typed}
                            onChange={(event) => onChange({ ...value, typed: event.target.value })}
                            placeholder={label}
                            data-label-display="placeholder"
                            required
                            maxLength={maxLength}
                            autoComplete="off"
                            spellCheck={false}
                            className="max-h-48"
                            aria-invalid={error ? true : undefined}
                            aria-describedby={error ? `${id}-help ${id}-list-error` : `${id}-help`}
                        />
                    </FieldControl>
                    <p id={`${id}-help`} className="text-sm text-muted-foreground">
                        {help}
                    </p>
                </div>
            </Reveal>
        </fieldset>
    );
}

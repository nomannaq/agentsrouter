import { useId } from 'react';

import { FieldControl } from '@/components/form-field';
import { Reveal } from '@/components/motion';
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';

const choices = {
    never: 'Never',
    7: 'In 7 days',
    30: 'In 30 days',
    90: 'In 90 days',
    date: 'After a date I choose',
};

/** When a key stops working by itself. `day` counts only for the choice `date`. */
export type KeyExpiry = { choice: string; day: string };

export const neverExpires: KeyExpiry = { choice: 'never', day: '' };

/** What the server takes. It says "never" out loud, so a missing date never means that. */
export function expiryData({ choice, day }: KeyExpiry) {
    if (choice === 'never') return { expires: 'never', expires_at: null };

    const at = new Date(choice === 'date' ? `${day}T23:59:59` : Date.now() + Number(choice) * 86_400_000);
    return { expires: 'on', expires_at: Number.isNaN(at.getTime()) ? null : at.toISOString() };
}

/** Today where the person is, as a date field writes it. */
function today() {
    const now = new Date();
    return new Date(now.getTime() - now.getTimezoneOffset() * 60_000).toISOString().slice(0, 10);
}

export function ExpiryChoice({
    value,
    onChange,
    error,
}: {
    value: KeyExpiry;
    onChange: (value: KeyExpiry) => void;
    error?: string;
}) {
    const id = useId();
    const onDate = value.choice === 'date';

    return (
        <div className="grid">
            <FieldControl id={`${id}-expires`} label="Expires" error={onDate ? undefined : error}>
                <Select
                    value={value.choice}
                    onValueChange={(choice) => onChange({ ...value, choice: choice ?? 'never' })}
                >
                    <SelectTrigger id={`${id}-expires`} className="w-full">
                        <SelectValue>{(choice: keyof typeof choices) => choices[choice]}</SelectValue>
                    </SelectTrigger>
                    <SelectContent>
                        {['never', '7', '30', '90', 'date'].map((choice) => (
                            <SelectItem key={choice} value={choice}>
                                {choices[choice as keyof typeof choices]}
                            </SelectItem>
                        ))}
                    </SelectContent>
                </Select>
            </FieldControl>
            <Reveal show={onDate}>
                <div className="pt-4">
                    <FieldControl id={`${id}-day`} label="Last day it works" error={error}>
                        <Input
                            id={`${id}-day`}
                            type="date"
                            min={today()}
                            max="9999-12-31"
                            required
                            value={value.day}
                            onChange={(event) => onChange({ ...value, day: event.target.value })}
                            aria-invalid={error ? true : undefined}
                            aria-describedby={error ? `${id}-day-error` : undefined}
                        />
                    </FieldControl>
                </div>
            </Reveal>
        </div>
    );
}

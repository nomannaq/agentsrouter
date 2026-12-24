import { router } from '@inertiajs/react';
import { useId, useState } from 'react';

import { Reveal } from '@/components/motion';
import { ShortList } from '@/components/short-list';
import { TextLink } from '@/components/text-link';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog';
import { Label } from '@/components/ui/label';
import { Spinner } from '@/components/ui/spinner';

export type ToolCategory = { value: string; label: string };

/** Which tools a key or agent may use: every one, or those of the chosen kinds. */
export type ToolRules = { every: boolean; chosen: string[] };

export const everyTool: ToolRules = { every: true, chosen: [] };

/** What the server takes. It says "every" out loud, so an empty choice never means that. */
export function toolRulesData({ every, chosen }: ToolRules) {
    return { tools: every ? 'every' : 'chosen', categories: every ? [] : chosen };
}

/** What a key may use, in a few words. An empty list means every tool. */
export function CanUse({ only, categories }: { only: string[]; categories: ToolCategory[] }) {
    if (only.length === 0) return 'Every tool';
    const names = only.map((value) => categories.find((category) => category.value === value)?.label ?? value);
    if (names.length <= 2) return names.join(', ');

    return <ShortList summary={`${names[0]} and ${names.length - 1} more`} items={names} />;
}

export function ToolChoice({
    categories,
    rules,
    onChange,
    error,
}: {
    categories: ToolCategory[];
    rules: ToolRules;
    onChange: (rules: ToolRules) => void;
    error?: string;
}) {
    const id = useId();

    return (
        <fieldset className="grid" aria-describedby={error ? `${id}-error` : undefined}>
            <legend className="mb-3 text-sm font-medium">What may it use?</legend>
            <div className="flex items-center gap-2">
                <Checkbox
                    id={`${id}-every`}
                    checked={rules.every}
                    onCheckedChange={(every) => onChange({ ...rules, every })}
                />
                <Label htmlFor={`${id}-every`} className="font-normal">
                    Every tool, also new ones
                </Label>
            </div>
            <Reveal show={!rules.every}>
                <div className="mt-3 grid gap-3 border-t pt-3 sm:grid-cols-2">
                    {categories.map(({ value, label }) => (
                        <div key={value} className="flex items-center gap-2">
                            <Checkbox
                                id={`${id}-${value}`}
                                checked={rules.chosen.includes(value)}
                                onCheckedChange={(on) =>
                                    onChange({
                                        ...rules,
                                        chosen: on
                                            ? [...rules.chosen, value]
                                            : rules.chosen.filter((other) => other !== value),
                                    })
                                }
                            />
                            <Label htmlFor={`${id}-${value}`} className="font-normal">
                                {label}
                            </Label>
                        </div>
                    ))}
                </div>
            </Reveal>
            <Reveal show={Boolean(error)}>
                <p id={`${id}-error`} role="alert" className="pt-3 text-sm text-destructive">
                    {error}
                </p>
            </Reveal>
        </fieldset>
    );
}

/** The button and dialog that change what one key or agent may use. */
export function EditTools({
    id,
    name,
    only,
    categories,
}: {
    id: number;
    name: string;
    only: string[];
    categories: ToolCategory[];
}) {
    const [open, setOpen] = useState(false);
    const [rules, setRules] = useState(everyTool);
    const [error, setError] = useState<string>();
    const [saving, setSaving] = useState(false);

    function change(next: boolean) {
        // Start from what is saved now, which someone else may have changed.
        setRules({ every: only.length === 0, chosen: only });
        setError(undefined);
        setOpen(next);
    }

    function save() {
        router.patch(`/keys/${id}/tools`, toolRulesData(rules), {
            preserveScroll: true,
            preserveState: true,
            onStart: () => setSaving(true),
            onFinish: () => setSaving(false),
            onSuccess: () => setOpen(false),
            onError: (errors) => setError(errors.categories ?? errors.tools),
        });
    }

    return (
        <Dialog open={open} onOpenChange={change}>
            <DialogTrigger render={<Button variant="ghost" size="sm" aria-label={`Edit tools of ${name}`} />}>
                Edit tools
            </DialogTrigger>
            <DialogContent>
                <DialogHeader>
                    <DialogTitle className="wrap-anywhere">Tools for {name}</DialogTitle>
                    <DialogDescription>
                        Changes apply from its next call. When it can read someone’s account, that person also decides
                        under <TextLink href="/tools/apps">Apps</TextLink> whether it may send data out.
                    </DialogDescription>
                </DialogHeader>
                <ToolChoice categories={categories} rules={rules} onChange={setRules} error={error} />
                <DialogFooter>
                    <Button disabled={saving} onClick={save}>
                        {saving && <Spinner data-icon="inline-start" />}
                        Save
                    </Button>
                </DialogFooter>
            </DialogContent>
        </Dialog>
    );
}

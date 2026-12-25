import { Form } from '@inertiajs/react';
import { type ReactElement, useId, useState } from 'react';

import { EmptyState } from '@/components/empty-state';
import { FieldControl, FormField } from '@/components/form-field';
import { PlusIcon } from '@/components/icons';
import { Morph, MorphContent, MorphDescription, MorphTitle, MorphTrigger } from '@/components/morph';
import { StatusBadge } from '@/components/status-badge';
import {
    AlertDialog,
    AlertDialogAction,
    AlertDialogCancel,
    AlertDialogContent,
    AlertDialogDescription,
    AlertDialogFooter,
    AlertDialogHeader,
    AlertDialogTitle,
    AlertDialogTrigger,
} from '@/components/ui/alert-dialog';
import { Button } from '@/components/ui/button';
import { DialogFooter, DialogHeader } from '@/components/ui/dialog';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Spinner } from '@/components/ui/spinner';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { currencies, type Currency, decimal, formatMoney } from '@/lib/money';

type Budget = {
    /** 0 when no limit is set. */
    id: number;
    /** 0 for the workspace. */
    api_key_id: number;
    key_name: string;
    key_revoked: boolean;
    currency: Currency;
    limit_micro: number | null;
    remaining_micro: number | null;
    reserved_micro: number;
    spent_micro: number;
    resets_at: string;
};

type KeyOption = { id: number; name: string };

type Props = {
    budgets: Budget[];
    keys: KeyOption[];
    can_manage: boolean;
};

const resetFormat = new Intl.DateTimeFormat(undefined, { dateStyle: 'long', timeZone: 'UTC' });

function ownerName(budget: Budget) {
    return budget.api_key_id === 0 ? 'Workspace' : budget.key_name;
}

function BudgetDialog({ trigger, keys, budget }: { trigger: ReactElement; keys: KeyOption[]; budget?: Budget }) {
    const [open, setOpen] = useState(false);
    const id = useId();
    const names = new Map([['0', 'Workspace'], ...keys.map((key) => [String(key.id), key.name] as const)]);

    return (
        <Morph open={open} onOpenChange={setOpen}>
            <MorphTrigger render={trigger} />
            <MorphContent primary={!budget}>
                <DialogHeader>
                    <MorphTitle>
                        {budget ? `${ownerName(budget)} budget in ${budget.currency}` : 'Set a budget'}
                    </MorphTitle>
                    <MorphDescription>
                        The most that can be spent each month. Calls that don't fit are refused before they reach the
                        provider. 0 stops every paid call.
                    </MorphDescription>
                </DialogHeader>
                <Form action="/billing/budgets" method="post" className="grid gap-4" onSuccess={() => setOpen(false)}>
                    {({ errors, processing }) => (
                        <>
                            {budget ? (
                                <>
                                    <input type="hidden" name="api_key_id" value={budget.api_key_id} />
                                    <input type="hidden" name="currency" value={budget.currency} />
                                </>
                            ) : (
                                <>
                                    <FieldControl id={`${id}-owner`} label="Applies to" error={errors.api_key_id}>
                                        <Select name="api_key_id" defaultValue="0">
                                            <SelectTrigger
                                                id={`${id}-owner`}
                                                className="w-full"
                                                aria-invalid={Boolean(errors.api_key_id)}
                                                aria-describedby={errors.api_key_id ? `${id}-owner-error` : undefined}
                                            >
                                                <SelectValue>{(value: string) => names.get(value)}</SelectValue>
                                            </SelectTrigger>
                                            <SelectContent>
                                                {[...names].map(([value, name]) => (
                                                    <SelectItem key={value} value={value}>
                                                        {name}
                                                    </SelectItem>
                                                ))}
                                            </SelectContent>
                                        </Select>
                                    </FieldControl>
                                    <FieldControl id={`${id}-currency`} label="Currency" error={errors.currency}>
                                        <Select name="currency" defaultValue={currencies[0]}>
                                            <SelectTrigger
                                                id={`${id}-currency`}
                                                className="w-full"
                                                aria-invalid={Boolean(errors.currency)}
                                                aria-describedby={errors.currency ? `${id}-currency-error` : undefined}
                                            >
                                                <SelectValue />
                                            </SelectTrigger>
                                            <SelectContent>
                                                {currencies.map((currency) => (
                                                    <SelectItem key={currency} value={currency}>
                                                        {currency}
                                                    </SelectItem>
                                                ))}
                                            </SelectContent>
                                        </Select>
                                    </FieldControl>
                                </>
                            )}
                            <FormField
                                id={`${id}-limit`}
                                label="Monthly limit"
                                name="limit"
                                type="number"
                                inputMode="decimal"
                                min={0}
                                max={1_000_000}
                                step={0.01}
                                // Scrolling over a focused number field would change the amount unnoticed.
                                onWheel={(event) => event.currentTarget.blur()}
                                className="[appearance:textfield] [&::-webkit-inner-spin-button]:appearance-none"
                                autoComplete="off"
                                required
                                autoFocus
                                defaultValue={budget?.limit_micro == null ? undefined : decimal(budget.limit_micro)}
                                error={errors.limit ?? (budget && (errors.api_key_id ?? errors.currency))}
                            />
                            <DialogFooter>
                                <Button type="submit" disabled={processing}>
                                    {processing && <Spinner data-icon="inline-start" />}
                                    Save budget
                                </Button>
                            </DialogFooter>
                        </>
                    )}
                </Form>
            </MorphContent>
        </Morph>
    );
}

function RemoveBudget({ budget }: { budget: Budget }) {
    return (
        <AlertDialog>
            <AlertDialogTrigger render={<Button variant="ghost" size="sm" />}>Remove</AlertDialogTrigger>
            <AlertDialogContent>
                <AlertDialogHeader>
                    <AlertDialogTitle>
                        Remove {budget.api_key_id === 0 ? "the workspace's" : `${budget.key_name}'s`} {budget.currency}{' '}
                        budget?
                    </AlertDialogTitle>
                    <AlertDialogDescription>
                        {budget.api_key_id === 0
                            ? `Only budgets on API keys and agents will limit ${budget.currency} calls.`
                            : 'Only the workspace budget will limit it, if there is one.'}
                    </AlertDialogDescription>
                </AlertDialogHeader>
                <AlertDialogFooter>
                    <AlertDialogCancel>Cancel</AlertDialogCancel>
                    <Form action={`/billing/budgets/${budget.id}`} method="delete">
                        {({ processing }) => (
                            <AlertDialogAction type="submit" variant="destructive" disabled={processing}>
                                {processing && <Spinner data-icon="inline-start" />}
                                Remove
                            </AlertDialogAction>
                        )}
                    </Form>
                </AlertDialogFooter>
            </AlertDialogContent>
        </AlertDialog>
    );
}

function BudgetsTable({ budgets, keys, can_manage }: Props) {
    return (
        <Table>
            <TableHeader>
                <TableRow>
                    <TableHead>Applies to</TableHead>
                    <TableHead>Currency</TableHead>
                    <TableHead className="text-right">Spent</TableHead>
                    <TableHead className="text-right">Running calls</TableHead>
                    <TableHead className="text-right">Budget</TableHead>
                    <TableHead className="text-right">Left</TableHead>
                    {can_manage && (
                        <TableHead>
                            <span className="sr-only">Change</span>
                        </TableHead>
                    )}
                </TableRow>
            </TableHeader>
            <TableBody>
                {budgets.map((budget) => (
                    <TableRow key={`${budget.api_key_id}-${budget.currency}`}>
                        <TableCell>
                            <span className="flex items-center gap-2">
                                {ownerName(budget)}
                                {budget.key_revoked && <StatusBadge status="deleted" label="Removed" />}
                            </span>
                        </TableCell>
                        <TableCell>{budget.currency}</TableCell>
                        <TableCell className="text-right tabular-nums">
                            {formatMoney(budget.spent_micro, budget.currency)}
                        </TableCell>
                        <TableCell className="text-right tabular-nums">
                            {formatMoney(budget.reserved_micro, budget.currency)}
                        </TableCell>
                        <TableCell className="text-right tabular-nums">
                            {budget.limit_micro == null ? (
                                <span className="text-muted-foreground">No limit</span>
                            ) : (
                                formatMoney(budget.limit_micro, budget.currency)
                            )}
                        </TableCell>
                        <TableCell className="text-right tabular-nums">
                            {budget.remaining_micro == null
                                ? '–'
                                : formatMoney(budget.remaining_micro, budget.currency)}
                        </TableCell>
                        {can_manage && (
                            <TableCell className="text-right">
                                {!budget.key_revoked && (
                                    <BudgetDialog
                                        trigger={
                                            <Button variant="ghost" size="sm">
                                                {budget.id === 0 ? 'Set budget' : 'Change'}
                                            </Button>
                                        }
                                        keys={keys}
                                        budget={budget}
                                    />
                                )}
                                {budget.id !== 0 && <RemoveBudget budget={budget} />}
                            </TableCell>
                        )}
                    </TableRow>
                ))}
            </TableBody>
        </Table>
    );
}

// A workspace budget in one currency doesn't limit calls priced in another.
function unlimitedCurrencies(budgets: Budget[]) {
    const limited = budgets
        .filter((budget) => budget.api_key_id === 0 && budget.limit_micro != null)
        .map((budget) => budget.currency);

    return limited.length === 0 ? [] : currencies.filter((currency) => !limited.includes(currency));
}

export default function Billing({ budgets, keys, can_manage }: Props) {
    const unlimited = unlimitedCurrencies(budgets);

    return (
        <>
            <div className="dashboard-toolbar">
                <p className="max-w-prose text-sm text-muted-foreground">
                    Spending this month at our catalog prices, in each currency. A provider's own invoice may differ.
                    {budgets.length > 0 &&
                        ` Resets on ${resetFormat.format(new Date(budgets[0].resets_at))} at 00:00 UTC.`}
                </p>
                {can_manage && (
                    <BudgetDialog
                        trigger={
                            <Button>
                                <PlusIcon data-icon="inline-start" />
                                Set budget
                            </Button>
                        }
                        keys={keys}
                    />
                )}
            </div>
            {unlimited.length > 0 && (
                <p role="note" className="text-sm text-warning">
                    The workspace has no {unlimited.join(' or ')} budget, so calls priced in {unlimited.join(' or ')}{' '}
                    aren't limited by it.
                </p>
            )}
            {budgets.length === 0 ? (
                <EmptyState
                    title="No spending this month"
                    description="Spending and budgets for the workspace, its API keys and agents will appear here. Without a budget, calls aren't limited."
                />
            ) : (
                <BudgetsTable budgets={budgets} keys={keys} can_manage={can_manage} />
            )}
            <div className="grid gap-4 lg:grid-cols-2">
                <EmptyState
                    title="No balance yet"
                    description="Your balance will appear here after your first top-up."
                    className="min-h-28 px-4 py-5"
                />
                <EmptyState
                    title="No history yet"
                    description="Your top-ups and charges will appear here."
                    className="min-h-28 px-4 py-5"
                />
            </div>
        </>
    );
}

import type { ReactNode } from 'react';

import { EmptyState } from '@/components/empty-state';
import { Person } from '@/components/person';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { type Currency, formatMoney } from '@/lib/money';
import { roleLabel } from '@/lib/roles';
import { formatWhen } from '@/lib/dates';

type BudgetChange = {
    /** 0 for the workspace. */
    api_key_id: number;
    currency: Currency;
    old_limit_micro: number | null;
    new_limit_micro: number | null;
};

/** What a key was limited to. Empty for no limit. */
type ListChange = { before: string[]; after: string[] };

type AuditEvent = {
    id: number;
    action: string;
    actor_name: string | null;
    target_label: string | null;
    role: string | null;
    /** Whose account it was, when not the actor's own. */
    owner_name: string | null;
    budget: BudgetChange | null;
    list: ListChange | null;
    created_at: string;
};

type Props = {
    events: AuditEvent[];
};

function named(label: string | null, missing: string) {
    if (label == null) {
        return <span className="text-muted-foreground">{missing}</span>;
    }

    return <span className="font-medium">{label}</span>;
}

function describeBudget(budget: BudgetChange, keyName: string | null): ReactNode {
    const { currency, old_limit_micro: before, new_limit_micro: after } = budget;
    const owner = budget.api_key_id === 0 ? 'the workspace' : named(keyName, 'a deleted key');
    if (after == null) {
        return (
            <>
                removed the monthly budget of {owner}
                {before != null && ` (${formatMoney(before, currency)})`}
            </>
        );
    }

    return (
        <>
            set the monthly budget of {owner} to {formatMoney(after, currency)}
            {before != null && ` (was ${formatMoney(before, currency)})`}
        </>
    );
}

function describeList({ before, after }: ListChange, keyName: string | null, unlimited: string): ReactNode {
    const key = named(keyName, 'a deleted key');
    if (after.length === 0) {
        return (
            <>
                let {key} {unlimited} (was only {before.join(', ')})
            </>
        );
    }

    return (
        <>
            limited {key} to {after.join(', ')}
            {before.length > 0 && ` (was ${before.join(', ')})`}
        </>
    );
}

function describe(event: AuditEvent): ReactNode {
    const role = event.role == null ? '' : roleLabel(event.role);
    switch (event.action) {
        case 'org.created':
            return <>created the workspace {named(event.target_label, 'a deleted workspace')}</>;
        case 'org.renamed':
            return <>renamed the workspace</>;
        case 'key.created':
            return <>created API key {named(event.target_label, 'a deleted key')}</>;
        case 'key.revoked':
            return <>deleted API key {named(event.target_label, 'a deleted key')}</>;
        case 'key.disabled':
            return <>disabled API key {named(event.target_label, 'a deleted key')}</>;
        case 'key.enabled':
            return <>enabled API key {named(event.target_label, 'a deleted key')}</>;
        case 'key.tools_changed':
            if (event.list) return describeList(event.list, event.target_label, 'use every tool');
            return <>changed which tools {named(event.target_label, 'a deleted key')} may use</>;
        case 'key.addresses_changed':
            if (event.list) return describeList(event.list, event.target_label, 'be used from anywhere');
            return <>changed where {named(event.target_label, 'a deleted key')} may be used from</>;
        case 'key.sites_changed':
            return event.list && describeList(event.list, event.target_label, 'send data to every site');
        case 'key.sending_out_allowed':
            return <>let {named(event.target_label, 'a deleted key')} read their account and also send data out</>;
        case 'app.connected':
            return <>connected the agent {named(event.target_label, 'a deleted agent')}</>;
        case 'app.disconnected':
            return <>disconnected the agent {named(event.target_label, 'a deleted agent')}</>;
        case 'invitation.sent':
            return (
                <>
                    invited {named(event.target_label, 'a deleted invitation')} as {role}
                </>
            );
        case 'invitation.revoked':
            return <>revoked the invitation to {named(event.target_label, 'a deleted invitation')}</>;
        case 'invitation.accepted':
            return (
                <>
                    accepted the invitation to {named(event.target_label, 'a deleted invitation')} as {role}
                </>
            );
        case 'invitation.declined':
            return <>declined the invitation to {named(event.target_label, 'a deleted invitation')}</>;
        case 'member.role_changed':
            return (
                <>
                    changed {named(event.target_label, 'a deleted user')}'s role to {role}
                </>
            );
        case 'member.removed':
            return <>removed {named(event.target_label, 'a deleted user')}</>;
        case 'member.left':
            return <>left the workspace</>;
        case 'provider_key.created':
            return <>connected {named(event.target_label, 'an unknown provider')}</>;
        case 'provider_key.replaced':
            return <>replaced the {named(event.target_label, 'provider')} key</>;
        case 'provider_key.disabled':
            return <>disabled the {named(event.target_label, 'provider')} key</>;
        case 'provider_key.enabled':
            return <>enabled the {named(event.target_label, 'provider')} key</>;
        case 'provider_key.deleted':
            return <>deleted the {named(event.target_label, 'provider')} key</>;
        case 'account.linked':
            return <>signed in to {named(event.target_label, 'an app')} for their agents</>;
        case 'account.unlinked':
            return (
                <>
                    disconnected {event.owner_name == null ? 'their' : <>{named(event.owner_name, '')}’s</>}{' '}
                    {named(event.target_label, 'app')} account
                </>
            );
        case 'budget.set':
        case 'budget.removed':
            return event.budget ? describeBudget(event.budget, event.target_label) : event.action;
        case 'secret_removal.enabled':
            return <>turned on removing secrets from tool results</>;
        case 'secret_removal.disabled':
            return <>turned off removing secrets from tool results</>;
        case 'secret_refusal.enabled':
            return <>turned on refusing calls that contain secrets</>;
        case 'secret_refusal.disabled':
            return <>turned off refusing calls that contain secrets</>;
        case 'injection_warning.enabled':
            return <>turned on warnings about instructions in tool results</>;
        case 'injection_warning.disabled':
            return <>turned off warnings about instructions in tool results</>;
        default:
            return event.action;
    }
}

export default function Audit({ events }: Props) {
    return (
        <>
            <p className="max-w-prose text-sm text-muted-foreground">Changes in this workspace, newest first.</p>
            {events.length === 0 ? (
                <EmptyState title="No audit events" description="Changes in this workspace will appear here." />
            ) : (
                <Table>
                    <TableHeader>
                        <TableRow>
                            <TableHead>When</TableHead>
                            <TableHead>Who</TableHead>
                            <TableHead>What</TableHead>
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {events.map((event) => (
                            <TableRow key={event.id}>
                                <TableCell>{formatWhen(event.created_at)}</TableCell>
                                <TableCell>
                                    <Person name={event.actor_name} />
                                </TableCell>
                                <TableCell className="min-w-64 whitespace-normal">{describe(event)}</TableCell>
                            </TableRow>
                        ))}
                    </TableBody>
                </Table>
            )}
        </>
    );
}

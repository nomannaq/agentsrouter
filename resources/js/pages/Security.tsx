import { EmptyState } from '@/components/empty-state';
import { DeleteKey } from '@/components/keys/delete-key';
import { StatusBadge } from '@/components/status-badge';
import { TextLink } from '@/components/text-link';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { formatWhen } from '@/lib/dates';

type RefusedUse = {
    key_id: number;
    key_name: string;
    status: 'active' | 'disabled' | 'expired' | 'deleted';
    /** An IPv4 address, or an IPv6 range. */
    network: string;
    first_seen_at: string;
    last_seen_at: string;
};

type Props = { can_manage: boolean; refused: RefusedUse[] };

export default function Security({ can_manage, refused }: Props) {
    return (
        <>
            {can_manage && <RefusedUses refused={refused} />}
            <section aria-labelledby="flagged" className="grid gap-3">
                <h2 id="flagged" className="text-sm font-medium">
                    Prompt injection
                </h2>
                <EmptyState
                    title="Nothing flagged yet"
                    description="Tool results flagged for prompt injection will appear here."
                />
            </section>
        </>
    );
}

function RefusedUses({ refused }: { refused: RefusedUse[] }) {
    return (
        <section aria-labelledby="refused" className="grid gap-3">
            <div className="grid gap-1">
                <h2 id="refused" className="text-sm font-medium">
                    Keys used from the wrong address
                </h2>
                <p className="max-w-prose text-sm text-muted-foreground">
                    We refused these because the key’s list doesn’t have the address. If you don’t know it, someone else
                    may have the key: delete it. If it’s yours, add it under <TextLink href="/keys">API keys</TextLink>.
                    You see the latest 10 of each key, for 90 days.
                </p>
            </div>
            {refused.length === 0 ? (
                <EmptyState
                    title="No refused addresses"
                    description="When a key that is limited to certain addresses is used from another one, it will appear here."
                />
            ) : (
                <Table>
                    <TableHeader>
                        <TableRow>
                            <TableHead>API key</TableHead>
                            <TableHead>Address</TableHead>
                            <TableHead>First seen</TableHead>
                            <TableHead>Last seen</TableHead>
                            <TableHead>
                                <span className="sr-only">Actions</span>
                            </TableHead>
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {refused.map((use) => (
                            <TableRow key={`${use.key_id} ${use.network}`}>
                                <TableCell>{use.key_name}</TableCell>
                                <TableCell className="font-mono">{use.network}</TableCell>
                                <TableCell>{formatWhen(use.first_seen_at)}</TableCell>
                                <TableCell>{formatWhen(use.last_seen_at)}</TableCell>
                                <TableCell className="text-right">
                                    {use.status === 'active' ? (
                                        <DeleteKey id={use.key_id} name={use.key_name} />
                                    ) : (
                                        <StatusBadge status={use.status} />
                                    )}
                                </TableCell>
                            </TableRow>
                        ))}
                    </TableBody>
                </Table>
            )}
        </section>
    );
}

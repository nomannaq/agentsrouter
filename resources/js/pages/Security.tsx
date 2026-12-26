import { EmptyState } from '@/components/empty-state';
import { DeleteKey } from '@/components/keys/delete-key';
import { StatusBadge } from '@/components/status-badge';
import { TextLink } from '@/components/text-link';
import { Badge } from '@/components/ui/badge';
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

type Finding = {
    call_id: number;
    created_at: string;
    /** Empty for a key that was deleted. */
    key_name: string;
    provider_name: string;
    tool_name: string;
    rule: string;
    /** Where in the input or the result: a path in its JSON, "header", or empty for other text. */
    place: string;
    /** For an input it means that the call was refused. */
    removed: boolean;
    in_input: boolean;
};

type Props = {
    can_manage: boolean;
    refused: RefusedUse[];
    findings: Finding[];
    flagged: Finding[];
    has_detector: boolean;
    warn_injection: boolean;
};

export default function Security({ can_manage, refused, findings, flagged, has_detector, warn_injection }: Props) {
    return (
        <>
            {can_manage && <RefusedUses refused={refused} />}
            {can_manage && <Findings findings={findings} />}
            <Flagged flagged={flagged} available={has_detector} on={warn_injection} />
        </>
    );
}

function Flagged({ flagged, available, on }: { flagged: Finding[]; available: boolean; on: boolean }) {
    let title = 'Nothing flagged yet';
    let description = 'Tool results flagged for prompt injection will appear here.';
    if (!available) {
        title = 'Not available yet';
        description = 'We don’t check results for prompt injection yet, so agents get no warning.';
    } else if (!on) {
        title = 'Turned off';
        description = 'Results aren’t checked for prompt injection. Owners and admins can turn it on in Settings.';
    }

    return (
        <section aria-labelledby="flagged" className="grid gap-3">
            <div className="grid gap-1">
                <h2 id="flagged" className="text-sm font-medium">
                    Prompt injection
                </h2>
                <p className="max-w-prose text-sm text-muted-foreground">
                    Results that may hold instructions written to trick an agent. The agent got them with a warning.
                    This can be a false alarm, and we don’t catch every attack. We never keep the text. You see the
                    latest 100.
                </p>
            </div>
            {flagged.length === 0 ? (
                <EmptyState title={title} description={description} />
            ) : (
                <Table>
                    <TableHeader>
                        <TableRow>
                            <TableHead>When</TableHead>
                            <TableHead>Tool</TableHead>
                            <TableHead>Key</TableHead>
                            <TableHead>Starts near</TableHead>
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {flagged.map((finding) => (
                            <TableRow key={finding.call_id}>
                                <FindingCells finding={finding} />
                                <Place place={finding.place} />
                            </TableRow>
                        ))}
                    </TableBody>
                </Table>
            )}
        </section>
    );
}

/** When, with which tool and by which key. */
function FindingCells({ finding }: { finding: Finding }) {
    return (
        <>
            <TableCell>
                <TextLink href={`/activity?call=${finding.call_id}`}>{formatWhen(finding.created_at)}</TextLink>
            </TableCell>
            <TableCell>
                {finding.provider_name}: {finding.tool_name}
            </TableCell>
            <TableCell>{finding.key_name || 'Deleted key'}</TableCell>
        </>
    );
}

function Place({ place }: { place: string }) {
    return (
        <TableCell className="max-w-64 truncate font-mono" title={place}>
            {place === 'header' ? 'In a header' : place || 'In the text'}
        </TableCell>
    );
}

function whatWeDid({ in_input, removed }: Finding) {
    if (in_input) return removed ? 'Refused' : 'Sent';
    return removed ? 'Removed' : 'Not removed';
}

function Findings({ findings }: { findings: Finding[] }) {
    return (
        <section aria-labelledby="findings" className="grid gap-3">
            <div className="grid gap-1">
                <h2 id="findings" className="text-sm font-medium">
                    Secrets in calls
                </h2>
                <p className="max-w-prose text-sm text-muted-foreground">
                    API keys and other secrets in what your agents sent and what tools returned. When we’re sure about
                    one, we refuse the call, or remove it from the result together with hidden text. We never keep the
                    secret itself. If one is yours, replace it. You see the latest 100.
                </p>
            </div>
            {findings.length === 0 ? (
                <EmptyState
                    title="No secrets found"
                    description="When a call or its result contains an API key or another secret, it will appear here."
                />
            ) : (
                <Table>
                    <TableHeader>
                        <TableRow>
                            <TableHead>When</TableHead>
                            <TableHead>Tool</TableHead>
                            <TableHead>Key</TableHead>
                            <TableHead>Found</TableHead>
                            <TableHead>In</TableHead>
                            <TableHead>Place</TableHead>
                            <TableHead>
                                <span className="sr-only">What we did</span>
                            </TableHead>
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {findings.map((finding, index) => (
                            <TableRow key={`${finding.call_id} ${index}`}>
                                <FindingCells finding={finding} />
                                <TableCell className="font-mono">{finding.rule}</TableCell>
                                <TableCell>{finding.in_input ? 'Input' : 'Result'}</TableCell>
                                <Place place={finding.place} />
                                <TableCell className="text-right">
                                    <Badge variant="outline">{whatWeDid(finding)}</Badge>
                                </TableCell>
                            </TableRow>
                        ))}
                    </TableBody>
                </Table>
            )}
        </section>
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

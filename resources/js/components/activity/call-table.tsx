import { type InertiaLinkProps, Link } from '@inertiajs/react';

import { ProviderLogo } from '@/components/providers/provider';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { formatWhen } from '@/lib/dates';

import { type Call, callRowId, CallStatus, countedPrice, duration, failure } from './call';

/** Calls, newest first. link says how to open one. */
export function CallTable({ calls, link }: { calls: Call[]; link: (call: Call) => InertiaLinkProps }) {
    return (
        <Table>
            <TableHeader>
                <TableRow>
                    <TableHead>Time</TableHead>
                    <TableHead>Tool</TableHead>
                    <TableHead>Result</TableHead>
                    <TableHead>Agent or key</TableHead>
                    <TableHead className="text-right">Duration</TableHead>
                    <TableHead className="text-right">Price</TableHead>
                </TableRow>
            </TableHeader>
            <TableBody>
                {calls.map((call) => (
                    // The whole row opens the call: the link covers it.
                    <TableRow key={call.id} id={callRowId(call.id)} className="relative">
                        <TableCell className="text-muted-foreground tabular-nums">
                            {formatWhen(call.created_at)}
                        </TableCell>
                        <TableCell>
                            <div className="flex items-center gap-2">
                                <ProviderLogo id={call.provider_id} name={call.provider_name} />
                                <div>
                                    <Link {...link(call)} className="font-medium after:absolute after:inset-0">
                                        {call.tool_name}
                                    </Link>
                                    <span className="block text-xs text-muted-foreground">{call.provider_name}</span>
                                </div>
                            </div>
                        </TableCell>
                        <TableCell>
                            <span className="flex items-center gap-2">
                                <CallStatus call={call} />
                                <span className="text-muted-foreground">{failure(call)}</span>
                            </span>
                        </TableCell>
                        <TableCell className="max-w-56 truncate">
                            {call.key_name || <span className="text-muted-foreground">A deleted key</span>}
                        </TableCell>
                        <TableCell className="text-right tabular-nums">{duration(call)}</TableCell>
                        <TableCell className="text-right tabular-nums">{countedPrice(call)}</TableCell>
                    </TableRow>
                ))}
            </TableBody>
        </Table>
    );
}

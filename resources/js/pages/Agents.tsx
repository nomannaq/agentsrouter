import { Form, usePoll } from '@inertiajs/react';

import { LastUsed } from '@/components/activity/last-used';
import { ConnectAgent, type ConnectedAgent } from '@/components/agents/connect-agent';
import { EmptyState } from '@/components/empty-state';
import { CanUse, EditTools, type ToolCategory } from '@/components/keys/tool-rules';
import { accessTabs, PageTabs } from '@/components/page-tabs';
import { TextLink } from '@/components/text-link';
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
import { Spinner } from '@/components/ui/spinner';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { formatWhen } from '@/lib/dates';

type Props = { agents: ConnectedAgent[]; categories: ToolCategory[]; mcp_url: string; can_manage: boolean };

export default function Agents({ agents, categories, mcp_url, can_manage }: Props) {
    // People finish connecting in the agent, so it shows up here by itself.
    usePoll(4000, { only: ['agents'] });

    return (
        <>
            <PageTabs tabs={accessTabs} active="Agents" />
            <p className="max-w-prose text-sm text-muted-foreground">
                Most agents, such as Claude and ChatGPT, sign in to this workspace and need no API key. Budgets limit
                what they can spend.
            </p>
            {agents.length > 0 && <Connected agents={agents} categories={categories} canManage={can_manage} />}
            {can_manage ? (
                <section aria-labelledby="connect" className="grid gap-3">
                    <h2 id="connect" className="text-base font-medium">
                        Connect an agent
                    </h2>
                    <ConnectAgent url={mcp_url} className="sm:grid-cols-2 xl:grid-cols-3" />
                    <p className="max-w-prose text-sm text-muted-foreground">
                        Calling the API from your own code? Use an <TextLink href="/keys">API key</TextLink>.
                    </p>
                </section>
            ) : (
                agents.length === 0 && (
                    <EmptyState
                        title="No agents connected yet"
                        description="Owners and admins of this workspace can connect agents such as Claude and ChatGPT."
                    />
                )
            )}
        </>
    );
}

function Connected({
    agents,
    categories,
    canManage,
}: {
    agents: ConnectedAgent[];
    categories: ToolCategory[];
    canManage: boolean;
}) {
    return (
        <section aria-labelledby="connected" className="grid gap-3">
            <h2 id="connected" className="text-base font-medium">
                Connected agents
            </h2>
            <Table>
                <TableHeader>
                    <TableRow>
                        <TableHead>Name</TableHead>
                        <TableHead>From</TableHead>
                        <TableHead>Can use</TableHead>
                        <TableHead>Connected by</TableHead>
                        <TableHead>Connected</TableHead>
                        <TableHead>Last used</TableHead>
                        {canManage && (
                            <TableHead>
                                <span className="sr-only">Actions</span>
                            </TableHead>
                        )}
                    </TableRow>
                </TableHeader>
                <TableBody>
                    {agents.map((agent) => (
                        <TableRow key={agent.id}>
                            <TableCell>{agent.name}</TableCell>
                            <TableCell>{agent.host}</TableCell>
                            <TableCell>
                                <CanUse only={agent.only} categories={categories} />
                            </TableCell>
                            <TableCell>{agent.owner_name}</TableCell>
                            <TableCell>{formatWhen(agent.created_at)}</TableCell>
                            <TableCell>
                                <LastUsed id={agent.id} name={agent.name} at={agent.last_used_at} />
                            </TableCell>
                            {canManage && (
                                <TableCell className="text-right">
                                    <EditTools
                                        id={agent.id}
                                        name={agent.name}
                                        only={agent.only}
                                        categories={categories}
                                    />
                                    <Disconnect agent={agent} />
                                </TableCell>
                            )}
                        </TableRow>
                    ))}
                </TableBody>
            </Table>
            <p className="max-w-prose text-sm text-muted-foreground">
                Limit what one can spend in <TextLink href="/billing">Billing</TextLink>.
            </p>
        </section>
    );
}

function Disconnect({ agent }: { agent: ConnectedAgent }) {
    return (
        <AlertDialog>
            <AlertDialogTrigger render={<Button variant="ghost" size="sm" />}>Disconnect</AlertDialogTrigger>
            <AlertDialogContent>
                <AlertDialogHeader>
                    <AlertDialogTitle>Disconnect {agent.name}?</AlertDialogTitle>
                    <AlertDialogDescription>
                        It will stop working immediately, on every device where {agent.owner_name ?? 'its owner'} signed
                        in.
                    </AlertDialogDescription>
                </AlertDialogHeader>
                <AlertDialogFooter>
                    <AlertDialogCancel>Cancel</AlertDialogCancel>
                    <Form action={`/keys/agents/${agent.id}`} method="delete">
                        {({ processing }) => (
                            <AlertDialogAction type="submit" variant="destructive" disabled={processing}>
                                {processing && <Spinner data-icon="inline-start" />}
                                Disconnect
                            </AlertDialogAction>
                        )}
                    </Form>
                </AlertDialogFooter>
            </AlertDialogContent>
        </AlertDialog>
    );
}

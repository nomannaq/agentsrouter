import { Form, usePoll } from '@inertiajs/react';

import { LastUsed } from '@/components/activity/last-used';
import { ConnectAgent, type ConnectedAgent } from '@/components/agents/connect-agent';
import { EmptyState } from '@/components/empty-state';
import { KeyName } from '@/components/keys/key-name';
import { EditSites, SendsTo } from '@/components/keys/key-sites';
import { CanUse, EditTools, type ToolCategory } from '@/components/keys/tool-rules';
import { accessTabs, PageTabs } from '@/components/page-tabs';
import { Person } from '@/components/person';
import { type Controlled, RowMenu } from '@/components/row-menu';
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
} from '@/components/ui/alert-dialog';
import { Spinner } from '@/components/ui/spinner';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { formatDay } from '@/lib/dates';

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
                        <TableHead>Can use</TableHead>
                        <TableHead>Last used</TableHead>
                        <TableHead>Connected</TableHead>
                        <TableHead>Connected by</TableHead>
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
                            <TableCell>
                                <KeyName name={agent.name} code={agent.host} />
                            </TableCell>
                            <TableCell>
                                <CanUse only={agent.only} categories={categories} />
                                <SendsTo sites={agent.sites} />
                            </TableCell>
                            <TableCell className="text-muted-foreground">
                                <LastUsed id={agent.id} name={agent.name} at={agent.last_used_at} />
                            </TableCell>
                            <TableCell className="text-muted-foreground">{formatDay(agent.created_at)}</TableCell>
                            <TableCell>
                                <Person name={agent.owner_name} />
                            </TableCell>
                            {canManage && (
                                <TableCell className="text-right">
                                    <RowMenu
                                        name={agent.name}
                                        items={[
                                            {
                                                label: 'Edit tools',
                                                dialog: (controlled) => (
                                                    <EditTools {...agent} {...controlled} categories={categories} />
                                                ),
                                            },
                                            {
                                                label: 'Edit sites',
                                                dialog: (controlled) => <EditSites {...agent} {...controlled} />,
                                            },
                                            {
                                                label: 'Disconnect',
                                                destructive: true,
                                                dialog: (controlled) => <Disconnect agent={agent} {...controlled} />,
                                            },
                                        ]}
                                    />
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

function Disconnect({ agent, open, onOpenChange, finalFocus }: { agent: ConnectedAgent } & Controlled) {
    return (
        <AlertDialog open={open} onOpenChange={onOpenChange}>
            <AlertDialogContent finalFocus={finalFocus}>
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

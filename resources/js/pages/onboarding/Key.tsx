import { Form, Link, usePoll } from '@inertiajs/react';
import { CheckCircleIcon } from '@solar-icons/react/linear';

import { ConnectAgent, type ConnectedAgent } from '@/components/agents/connect-agent';
import { CopyButton } from '@/components/copy-button';
import { FieldControl, FormField } from '@/components/form-field';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Spinner } from '@/components/ui/spinner';

type IssuedKey = { id: number; name: string; key: string };

type Props = { agents?: ConnectedAgent[]; mcp_url?: string; new_key?: IssuedKey | null; key_url?: string };

export default function Key({ agents = [], mcp_url = '', new_key, key_url }: Props) {
    if (new_key && key_url) {
        return (
            <>
                <div className="grid gap-1">
                    <p className="text-sm text-muted-foreground">Step 3 of 3</p>
                    <h1 className="text-xl font-semibold">Your API key</h1>
                </div>
                <Issued issued={new_key} keyURL={key_url} />
            </>
        );
    }

    return <Connect agents={agents} url={mcp_url} />;
}

function Connect({ agents, url }: { agents: ConnectedAgent[]; url: string }) {
    // People finish connecting in the agent, so this page notices by itself.
    usePoll(4000, { only: ['agents'] });
    const connected = agents.length > 0;

    return (
        <div className="grid gap-6">
            <div className="grid gap-1">
                <p className="text-sm text-muted-foreground">Step 3 of 3</p>
                <h1 className="text-xl font-semibold">Connect your first agent</h1>
                <p className="text-sm text-muted-foreground">
                    Use your tools from Claude, ChatGPT or another agent. You can also do this later, under Keys &
                    agents.
                </p>
            </div>
            <p role="status" className={connected ? 'flex items-center gap-1.5 text-sm text-success' : 'sr-only'}>
                {connected && (
                    <>
                        <CheckCircleIcon aria-hidden className="size-4 shrink-0" />
                        {agents[0].name} is connected.
                    </>
                )}
            </p>
            <ConnectAgent url={url} />
            <section aria-labelledby="create-key" className="grid gap-3 border-t border-dashed pt-6">
                <h2 id="create-key" className="text-sm font-medium">
                    Or create an API key for your own code
                </h2>
                <Form action="/onboarding/key" method="post" className="grid gap-4">
                    {({ errors, processing }) => (
                        <>
                            <FormField
                                label="Name"
                                name="name"
                                defaultValue="Default key"
                                required
                                maxLength={100}
                                error={errors.name}
                            />
                            <Button type="submit" variant="outline" className="w-full" disabled={processing}>
                                {processing && <Spinner data-icon="inline-start" />}
                                Create key
                            </Button>
                        </>
                    )}
                </Form>
            </section>
            <Button
                variant={connected ? 'default' : 'ghost'}
                className="w-full"
                nativeButton={false}
                render={<Link href="/overview" />}
            >
                {connected ? 'Go to dashboard' : 'Skip for now'}
            </Button>
        </div>
    );
}

function Issued({ issued, keyURL }: { issued: IssuedKey; keyURL: string }) {
    const example = `curl ${keyURL} \\\n  -H "Authorization: Bearer ${issued.key}"`;

    return (
        <>
            <div className="grid gap-2">
                <p className="text-sm">Copy this key now. You won't be able to see it again.</p>
                <FieldControl id="onboarding-api-key" label="API key">
                    <Input id="onboarding-api-key" readOnly value={issued.key} className="pe-24 font-mono" />
                    <CopyButton
                        text={issued.key}
                        what="API key"
                        variant="ghost"
                        size="sm"
                        className="absolute inset-y-0 end-1 my-auto w-20"
                    />
                </FieldControl>
            </div>
            <div className="grid gap-2">
                <p className="text-sm">Try it:</p>
                <pre className="overflow-x-auto rounded-lg border bg-muted p-3 font-mono text-xs">{example}</pre>
                <CopyButton text={example} what="command" label="Copy command" variant="outline" size="sm" />
            </div>
            {/* Leaving replaces the page, so the secret is not kept in history state. */}
            <Button className="w-full" nativeButton={false} render={<Link href="/overview" replace />}>
                Go to dashboard
            </Button>
        </>
    );
}

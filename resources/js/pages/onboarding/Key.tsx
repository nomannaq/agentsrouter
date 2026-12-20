import { Form, Link } from '@inertiajs/react';
import { CheckIcon, CopyIcon } from '@solar-icons/react/linear';
import { useState } from 'react';

import { FieldControl, FormField } from '@/components/form-field';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Spinner } from '@/components/ui/spinner';

type IssuedKey = { id: number; name: string; key: string };

export default function Key({ new_key, key_url }: { new_key?: IssuedKey | null; key_url?: string }) {
    return (
        <>
            <div className="grid gap-1">
                <p className="text-sm text-muted-foreground">Step 3 of 3</p>
                <h1 className="text-xl font-semibold">Create an API key</h1>
                <p className="text-sm text-muted-foreground">
                    Your agents use it to call tools. You can also create keys later from API keys.
                </p>
            </div>
            {new_key && key_url ? (
                <Issued issued={new_key} keyURL={key_url} />
            ) : (
                <>
                    <Form action="/onboarding/key" method="post" className="grid gap-4">
                        {({ errors, processing }) => (
                            <>
                                <FormField
                                    label="Name"
                                    name="name"
                                    defaultValue="Default key"
                                    required
                                    maxLength={100}
                                    autoFocus
                                    error={errors.name}
                                />
                                <Button type="submit" className="w-full" disabled={processing}>
                                    {processing && <Spinner data-icon="inline-start" />}
                                    Create key
                                </Button>
                            </>
                        )}
                    </Form>
                    <Button
                        variant="outline"
                        className="w-full"
                        nativeButton={false}
                        render={<Link href="/overview" />}
                    >
                        Skip for now
                    </Button>
                </>
            )}
        </>
    );
}

function Issued({ issued, keyURL }: { issued: IssuedKey; keyURL: string }) {
    const [copied, setCopied] = useState<string | null>(null);
    const example = `curl ${keyURL} \\\n  -H "Authorization: Bearer ${issued.key}"`;

    async function copy(label: string, value: string) {
        try {
            await navigator.clipboard.writeText(value);
            setCopied(label);
        } catch {
            setCopied(null);
        }
    }

    return (
        <>
            <div className="grid gap-2">
                <p className="text-sm">Copy this key now. You won't be able to see it again.</p>
                <FieldControl id="onboarding-api-key" label="API key">
                    <Input id="onboarding-api-key" readOnly value={issued.key} className="pe-24 font-mono" />
                    <Button
                        type="button"
                        variant="ghost"
                        size="sm"
                        className="absolute inset-y-0 end-1 my-auto w-20"
                        aria-label={copied === 'key' ? 'API key copied' : 'Copy API key'}
                        onClick={() => void copy('key', issued.key)}
                    >
                        {copied === 'key' ? (
                            <CheckIcon data-icon="inline-start" />
                        ) : (
                            <CopyIcon data-icon="inline-start" />
                        )}
                        {copied === 'key' ? 'Copied' : 'Copy'}
                    </Button>
                </FieldControl>
            </div>
            <div className="grid gap-2">
                <p className="text-sm">Try it:</p>
                <pre className="overflow-x-auto rounded-lg border bg-muted p-3 font-mono text-xs">{example}</pre>
                <Button type="button" variant="outline" size="sm" onClick={() => void copy('example', example)}>
                    {copied === 'example' ? (
                        <CheckIcon data-icon="inline-start" />
                    ) : (
                        <CopyIcon data-icon="inline-start" />
                    )}
                    {copied === 'example' ? 'Copied' : 'Copy command'}
                </Button>
            </div>
            {/* Leaving replaces the page, so the secret is not kept in history state. */}
            <Button className="w-full" nativeButton={false} render={<Link href="/overview" replace />}>
                Go to dashboard
            </Button>
        </>
    );
}

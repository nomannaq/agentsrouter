import { CheckCircleIcon, CircleIcon } from '@solar-icons/react/linear';

import { EmptyState } from '@/components/empty-state';
import { TextLink } from '@/components/text-link';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';

type SetupStep = { title: string; href: string; done: boolean };

export default function Overview({ setup }: { setup: SetupStep[] }) {
    return (
        <>
            {setup.some((step) => !step.done) && <GetStarted setup={setup} />}
            <div className="grid gap-4 md:grid-cols-3">
                <EmptyState />
                <EmptyState />
                <EmptyState />
            </div>
            <EmptyState />
        </>
    );
}

// Shown until every step is done. Done is worked out on the server from what exists.
function GetStarted({ setup }: { setup: SetupStep[] }) {
    return (
        <Card>
            <CardHeader>
                <CardTitle>Get started</CardTitle>
                <CardDescription>A few steps to set up this organisation.</CardDescription>
            </CardHeader>
            <CardContent>
                <ul className="grid gap-2 text-sm">
                    {setup.map((step) => (
                        <li key={step.href} className="flex items-center gap-2">
                            {step.done ? (
                                <>
                                    <CheckCircleIcon className="size-4 text-muted-foreground" />
                                    <span className="text-muted-foreground line-through">{step.title}</span>
                                </>
                            ) : (
                                <>
                                    <CircleIcon className="size-4" />
                                    <TextLink href={step.href}>{step.title}</TextLink>
                                </>
                            )}
                        </li>
                    ))}
                </ul>
            </CardContent>
        </Card>
    );
}

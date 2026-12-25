import { router, usePage } from '@inertiajs/react';

import { ProviderLogo } from '@/components/providers/provider';
import {
    type CatalogProvider,
    ProviderAccess,
    ProviderNeeds,
    useKeyCheckPoll,
} from '@/components/providers/provider-access';
import { RegionBadge } from '@/components/region-badge';
import { TextLink } from '@/components/text-link';
import { type ShownTool, ToolDetails } from '@/components/tools/tool-details';
import { Button } from '@/components/ui/button';

type Props = {
    tool: ShownTool;
    provider: CatalogProvider;
    can_manage: boolean;
    /** The workspace this link was made for, when it isn't the current one. Its id is 0 when you aren't in it. */
    linked_workspace: { id: number; name: string } | null;
};

export default function Tool({ tool, provider, can_manage, linked_workspace }: Props) {
    useKeyCheckPoll(provider.checking, 'provider');

    return (
        <>
            <TextLink href="/tools" className="w-fit text-sm">
                All tools
            </TextLink>
            {linked_workspace && <OtherWorkspace workspace={linked_workspace} />}
            <div className="flex flex-wrap items-center justify-between gap-x-4 gap-y-3">
                <div className="flex min-w-0 items-center gap-3">
                    <ProviderLogo id={provider.id} name={provider.name} />
                    <div className="min-w-0">
                        <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
                            <h2 className="text-lg font-medium">{tool.name}</h2>
                            <RegionBadge region={provider.data_region} />
                        </div>
                        <p className="text-sm text-muted-foreground">
                            {provider.name} · {tool.category.label}
                        </p>
                    </div>
                </div>
                {!linked_workspace && <ProviderAccess provider={provider} canManage={can_manage} />}
            </div>
            <p className="max-w-prose text-sm">{tool.description}</p>
            {!linked_workspace && <ProviderNeeds provider={provider} canManage={can_manage} />}
            <ToolDetails tool={tool} providerName={provider.name} />
        </>
    );
}

// Connecting is hidden while this shows, so a key can't end up in the wrong workspace.
function OtherWorkspace({ workspace }: { workspace: { id: number; name: string } }) {
    const { orgs, current_org_id } = usePage().props;
    const current = orgs?.find(({ id }) => id === current_org_id)?.name;

    return (
        <div className="surface-frame flex flex-wrap items-center justify-between gap-x-4 gap-y-2 bg-card p-3">
            {workspace.id === 0 ? (
                <p className="text-sm">
                    This link is for a workspace you aren’t in. Ask someone there to invite you or to connect the
                    provider.
                </p>
            ) : (
                <>
                    <p className="text-sm wrap-anywhere">
                        This link is for <span className="font-medium">{workspace.name}</span>
                        {current && `, and you’re in ${current}`}. Switch to connect the provider there.
                    </p>
                    <Button size="sm" onClick={() => router.post(`/orgs/${workspace.id}/switch?back`)}>
                        Switch workspace
                    </Button>
                </>
            )}
        </div>
    );
}

import { usePage } from '@inertiajs/react';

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

type Props = {
    tool: ShownTool;
    provider: CatalogProvider;
    can_manage: boolean;
};

export default function Tool({ tool, provider, can_manage }: Props) {
    // Connecting is hidden while the page asks to switch, so a key can't end up in the wrong workspace.
    const { linked_workspace } = usePage().props;
    useKeyCheckPoll(provider.checking, 'provider');

    return (
        <>
            <TextLink href="/tools" className="w-fit text-sm">
                All tools
            </TextLink>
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

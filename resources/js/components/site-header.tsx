import { usePage } from '@inertiajs/react';

import { Separator } from '@/components/ui/separator';
import { SidebarTrigger } from '@/components/ui/sidebar';
import { isActive, nav } from '@/lib/nav';

export function SiteHeader() {
    const { url } = usePage();
    const title = nav.flatMap((group) => group.items).find((item) => isActive(url, item.url))?.title;

    return (
        <header data-slot="dashboard-header" className="flex min-w-0 shrink-0 items-center gap-2 border-b">
            <SidebarTrigger />
            <Separator orientation="vertical" className="data-vertical:h-4 data-vertical:self-auto" />
            <h1 className="truncate text-sm font-medium">{title}</h1>
        </header>
    );
}

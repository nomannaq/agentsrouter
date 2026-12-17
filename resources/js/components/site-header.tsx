import { usePage } from '@inertiajs/react';

import { Separator } from '@/components/ui/separator';
import { SidebarTrigger } from '@/components/ui/sidebar';
import { isActive, nav } from '@/lib/nav';

export function SiteHeader() {
    const { url } = usePage();
    const title = nav.flatMap((group) => group.items).find((item) => isActive(url, item.url))?.title;

    return (
        <header className="flex h-14 shrink-0 items-center gap-2 border-b px-4 transition-[height] ease-linear group-has-data-[collapsible=icon]/sidebar-wrapper:h-12">
            <SidebarTrigger className="-ml-1" />
            <Separator orientation="vertical" className="mr-2 data-vertical:h-4 data-vertical:self-auto" />
            <h1 className="text-sm">{title}</h1>
        </header>
    );
}

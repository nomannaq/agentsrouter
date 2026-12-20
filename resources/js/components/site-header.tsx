import { usePage } from '@inertiajs/react';

import { SidebarTrigger } from '@/components/ui/sidebar';
import { isActive, nav } from '@/lib/nav';

export function SiteHeader() {
    const { url } = usePage();
    const title = nav.flatMap((group) => group.items).find((item) => isActive(url, item.url))?.title;

    return (
        <header className="flex min-w-0 shrink-0 items-center gap-2">
            <SidebarTrigger className="md:hidden" aria-label="Open navigation" />
            <h1 className="truncate text-base font-semibold">{title}</h1>
        </header>
    );
}

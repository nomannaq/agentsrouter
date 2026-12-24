import { usePage } from '@inertiajs/react';
import { Fragment, type ReactNode } from 'react';

import { AppSidebar } from '@/components/app-sidebar';
import { Arrival } from '@/components/pixel-reveal';
import { SiteHeader } from '@/components/site-header';
import { SidebarInset, SidebarProvider } from '@/components/ui/sidebar';
import { useWorkspaceHeader } from '@/hooks/use-workspace-header';
import { isActive, nav, workspacePages } from '@/lib/nav';

// The sidebar saves this cookie, but doesn't read it back.
const sidebarOpen = typeof document === 'undefined' || !document.cookie.includes('sidebar_state=false');

export default function AppLayout({ children }: { children: ReactNode }) {
    useWorkspaceHeader();
    const { url, flash, props } = usePage();
    const status = typeof flash.status === 'string' ? flash.status : props.status;
    const pages = [...nav.flatMap((group) => group.items), ...workspacePages];
    const title = pages.find((item) => isActive(url, item.url))?.title;

    return (
        <SidebarProvider defaultOpen={sidebarOpen} className="flex flex-col">
            <SiteHeader />
            <div className="flex flex-1">
                <AppSidebar />
                {/* Without min-w-0 a wide table widens the page instead of scrolling. */}
                <SidebarInset className="min-w-0">
                    <div className="flex flex-1 flex-col gap-4 p-6">
                        {/* The sidebar already shows the page, except on a phone, where it is closed. */}
                        {title && <h1 className="text-2xl md:sr-only">{title}</h1>}
                        {status && (
                            <p role="status" className="border px-3 py-2 text-sm">
                                {status}
                            </p>
                        )}
                        {/* The content reaches the edges, so there is no room for a halo. */}
                        <Arrival
                            place={`dashboard:${props.current_org_id}`}
                            haloSize={0}
                            className="flex flex-1 flex-col"
                            contentClassName="flex flex-1 flex-col gap-4"
                        >
                            {/* Another workspace starts the page afresh, so no open form carries over to it. */}
                            <Fragment key={props.current_org_id}>{children}</Fragment>
                        </Arrival>
                    </div>
                </SidebarInset>
            </div>
        </SidebarProvider>
    );
}

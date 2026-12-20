import { usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { AppSidebar } from '@/components/app-sidebar';
import { SiteHeader } from '@/components/site-header';
import { SidebarInset, SidebarProvider } from '@/components/ui/sidebar';
import { isActive, nav } from '@/lib/nav';

// The sidebar saves this cookie, but doesn't read it back.
const sidebarOpen = typeof document === 'undefined' || !document.cookie.includes('sidebar_state=false');

// Carbon-style shell: a full-width header, the sidebar under it, then the page.
export default function AppLayout({ children }: { children: ReactNode }) {
    const { url, flash, props } = usePage();
    const status = typeof flash.status === 'string' ? flash.status : props.status;
    const title = nav.flatMap((group) => group.items).find((item) => isActive(url, item.url))?.title;

    return (
        <div className="[--header-height:--spacing(12)]">
            <SidebarProvider defaultOpen={sidebarOpen} className="flex flex-col">
                <SiteHeader />
                <div className="flex flex-1">
                    <AppSidebar />
                    <SidebarInset>
                        <div className="flex flex-1 flex-col gap-4 p-6">
                            {title && <h1 className="text-2xl">{title}</h1>}
                            {status && (
                                <p role="status" className="border px-3 py-2 text-sm">
                                    {status}
                                </p>
                            )}
                            {children}
                        </div>
                    </SidebarInset>
          </div>

            </SidebarProvider>
        </div>
    );
}

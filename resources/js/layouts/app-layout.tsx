import { usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { AppSidebar } from '@/components/app-sidebar';
import { SiteHeader } from '@/components/site-header';
import { SidebarInset, SidebarProvider } from '@/components/ui/sidebar';

// The sidebar saves this cookie, but doesn't read it back.
const sidebarOpen = typeof document === 'undefined' || !document.cookie.includes('sidebar_state=false');

export default function AppLayout({ children }: { children: ReactNode }) {
    const { flash, props } = usePage();
    const status = typeof flash.status === 'string' ? flash.status : props.status;

    return (
        <SidebarProvider defaultOpen={sidebarOpen}>
            <AppSidebar />
            <SidebarInset className="min-w-0">
                <SiteHeader />
                <div data-slot="dashboard-content" className="flex min-w-0 flex-1 flex-col gap-4">
                    {status && (
                        <p role="status" className="rounded-lg border px-3 py-2 text-sm">
                            {status}
                        </p>
                    )}
                    {children}
                </div>
            </SidebarInset>
        </SidebarProvider>
    );
}

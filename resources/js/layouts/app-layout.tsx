import type { ReactNode } from 'react';

import { AppSidebar } from '@/components/app-sidebar';
import { SiteHeader } from '@/components/site-header';
import { SidebarInset, SidebarProvider } from '@/components/ui/sidebar';

// The sidebar saves this cookie, but doesn't read it back.
const sidebarOpen = typeof document === 'undefined' || !document.cookie.includes('sidebar_state=false');

export default function AppLayout({ children }: { children: ReactNode }) {
    return (
        <SidebarProvider defaultOpen={sidebarOpen}>
            <AppSidebar />
            <SidebarInset>
                <SiteHeader />
                <div className="flex flex-1 flex-col gap-4 p-4">{children}</div>
            </SidebarInset>
        </SidebarProvider>
    );
}

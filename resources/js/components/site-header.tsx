import { SidebarTrigger } from '@/components/ui/sidebar';

export function SiteHeader() {
    return (
        <header className="flex h-12 shrink-0 items-center px-4 md:hidden">
            <SidebarTrigger aria-label="Open navigation" />
        </header>
    );
}

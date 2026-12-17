import { Link, usePage } from '@inertiajs/react';

import { NavUser } from '@/components/nav-user';
import {
    Sidebar,
    SidebarContent,
    SidebarFooter,
    SidebarGroup,
    SidebarGroupLabel,
    SidebarHeader,
    SidebarMenu,
    SidebarMenuButton,
    SidebarMenuItem,
    SidebarRail,
} from '@/components/ui/sidebar';
import { isActive, nav } from '@/lib/nav';

export function AppSidebar() {
    const { url, props } = usePage();
    return (
        <Sidebar collapsible="icon">
            <SidebarHeader>
                <span className="truncate px-2 py-1 font-semibold group-data-[collapsible=icon]:hidden">
                    agentsrouter
                </span>
            </SidebarHeader>
            <SidebarContent>
                {nav.map(({ label, items }) => (
                    <SidebarGroup key={label ?? 'overview'}>
                        {label && <SidebarGroupLabel>{label}</SidebarGroupLabel>}
                        <SidebarMenu>
                            {items.map((item) => (
                                <SidebarMenuItem key={item.url}>
                                    <SidebarMenuButton
                                        tooltip={item.title}
                                        isActive={isActive(url, item.url)}
                                        render={<Link href={item.url} prefetch />}
                                    >
                                        <item.icon />
                                        <span>{item.title}</span>
                                    </SidebarMenuButton>
                                </SidebarMenuItem>
                            ))}
                        </SidebarMenu>
                    </SidebarGroup>
                ))}
            </SidebarContent>
            <SidebarFooter>{props.user && <NavUser user={props.user} />}</SidebarFooter>
            <SidebarRail />
        </Sidebar>
    );
}

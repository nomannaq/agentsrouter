import { Link, usePage } from '@inertiajs/react';
import { useEffect, useRef } from 'react';

import { ActiveLink, FillIcon } from '@/components/motion';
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
    useSidebar,
} from '@/components/ui/sidebar';
import { WorkspaceMenu } from '@/components/workspace-menu';
import { isActive, nav } from '@/lib/nav';

export function AppSidebar() {
    const { url, props } = usePage();
    const { setOpenMobile } = useSidebar();
    const lastActive = useRef<number>(null);
    // The layout stays between pages, so on a phone the sidebar would keep covering the new one.
    useEffect(() => setOpenMobile(false), [url, props.current_org_id, setOpenMobile]);
    const orgs = props.orgs ?? [];
    const current = orgs.find((org) => org.id === props.current_org_id);
    const groups = nav
        .map((group) => ({
            ...group,
            items: group.items.filter(
                (item) => item.roles === undefined || (current !== undefined && item.roles.includes(current.role)),
            ),
        }))
        .filter((group) => group.items.length > 0);

    return (
        <Sidebar>
            <SidebarHeader>
                <Link href="/home" className="self-start rounded-sm px-2 font-semibold">
                    agentsrouter
                </Link>
            </SidebarHeader>
            <SidebarContent>
                <div data-sidebar-nav>
                    {groups.map(({ label, items }) => (
                        <SidebarGroup key={label ?? 'home'}>
                            {label && <SidebarGroupLabel>{label}</SidebarGroupLabel>}
                            <SidebarMenu>
                                {items.map((item) => (
                                    <SidebarMenuItem key={item.url} className="isolate">
                                        {isActive(url, item.url) && <ActiveLink last={lastActive} />}
                                        <SidebarMenuButton
                                            tooltip={item.title}
                                            isActive={isActive(url, item.url)}
                                            render={<Link href={item.url} prefetch />}
                                        >
                                            <FillIcon
                                                outline={item.icon}
                                                filled={item.filled}
                                                on={isActive(url, item.url)}
                                            />
                                            <span>{item.title}</span>
                                        </SidebarMenuButton>
                                    </SidebarMenuItem>
                                ))}
                            </SidebarMenu>
                        </SidebarGroup>
                    ))}
                </div>
            </SidebarContent>
            <SidebarFooter>
                {props.user && current && <WorkspaceMenu user={props.user} orgs={orgs} current={current} />}
            </SidebarFooter>
        </Sidebar>
    );
}

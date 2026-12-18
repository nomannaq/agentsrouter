import { Link, router, usePage } from '@inertiajs/react';
import { ChevronsUpDownIcon } from 'lucide-react';

import { NavUser } from '@/components/nav-user';
import { Avatar, AvatarFallback } from '@/components/ui/avatar';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuRadioGroup,
    DropdownMenuRadioItem,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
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
    useSidebar,
} from '@/components/ui/sidebar';
import { isActive, nav } from '@/lib/nav';
import { roleLabel } from '@/lib/roles';
import type { OrgSummary } from '@/types/inertia';

function OrgSwitcher({ orgs, currentID }: { orgs: OrgSummary[] | null; currentID: number | null }) {
    const { isMobile } = useSidebar();
    const list = orgs ?? [];
    const current = list.find((org) => org.id === currentID) ?? list[0];
    if (!current) {
        return null;
    }

    const label = (
        <>
            <Avatar>
                <AvatarFallback>{current.name.slice(0, 2).toUpperCase()}</AvatarFallback>
            </Avatar>
            <div className="grid flex-1 text-left text-sm leading-tight">
                <span className="truncate font-medium">{current.name}</span>
                <span className="truncate text-xs text-muted-foreground">{roleLabel(current.role)}</span>
            </div>
        </>
    );

    return (
        <SidebarMenu>
            <SidebarMenuItem>
                {list.length < 2 ? (
                    <SidebarMenuButton size="lg">{label}</SidebarMenuButton>
                ) : (
                    <DropdownMenu>
                        <DropdownMenuTrigger
                            render={<SidebarMenuButton size="lg" className="aria-expanded:bg-muted" />}
                        >
                            {label}
                            <ChevronsUpDownIcon className="ml-auto size-4" />
                        </DropdownMenuTrigger>
                        <DropdownMenuContent side={isMobile ? 'bottom' : 'right'} align="end" sideOffset={4}>
                            <DropdownMenuRadioGroup
                                value={String(current.id)}
                                onValueChange={(value) => {
                                    if (value !== String(current.id)) {
                                        router.post(`/orgs/${value}/switch`);
                                    }
                                }}
                            >
                                {list.map((org) => (
                                    <DropdownMenuRadioItem key={org.id} value={String(org.id)}>
                                        <span className="grid text-left leading-tight">
                                            <span className="truncate font-medium">{org.name}</span>
                                            <span className="truncate text-xs text-muted-foreground">
                                                {roleLabel(org.role)}
                                            </span>
                                        </span>
                                    </DropdownMenuRadioItem>
                                ))}
                            </DropdownMenuRadioGroup>
                        </DropdownMenuContent>
                    </DropdownMenu>
                )}
            </SidebarMenuItem>
        </SidebarMenu>
    );
}

export function AppSidebar() {
    const { url, props } = usePage();
    return (
        <Sidebar collapsible="icon">
            <SidebarHeader>
                <OrgSwitcher orgs={props.orgs} currentID={props.current_org_id} />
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

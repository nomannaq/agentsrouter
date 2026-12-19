import { Form, Link, router, usePage } from '@inertiajs/react';
import { ChevronsUpDownIcon, PlusIcon } from 'lucide-react';
import { useState } from 'react';

import { FormField } from '@/components/form-field';
import { NavUser } from '@/components/nav-user';
import { Button } from '@/components/ui/button';
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from '@/components/ui/dialog';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuLabel,
    DropdownMenuRadioGroup,
    DropdownMenuRadioItem,
    DropdownMenuSeparator,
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
import { Spinner } from '@/components/ui/spinner';
import { isActive, nav } from '@/lib/nav';
import { roleLabel } from '@/lib/roles';
import type { OrgSummary } from '@/types/inertia';

function initial(name: string) {
    return name.slice(0, 1).toUpperCase();
}

function OrgSwitcher({ orgs, currentID }: { orgs: OrgSummary[] | null; currentID: number | null }) {
    const { isMobile } = useSidebar();
    const [createOpen, setCreateOpen] = useState(false);
    const list = orgs ?? [];
    const current = list.find((org) => org.id === currentID) ?? list[0];
    if (!current) {
        return null;
    }

    return (
        <SidebarMenu>
            <SidebarMenuItem>
                <DropdownMenu>
                    <DropdownMenuTrigger render={<SidebarMenuButton size="lg" className="aria-expanded:bg-muted" />}>
                        <span className="flex aspect-square size-8 items-center justify-center rounded-lg bg-sidebar-primary text-sidebar-primary-foreground">
                            {initial(current.name)}
                        </span>
                        <div className="grid flex-1 text-left text-sm leading-tight">
                            <span className="truncate font-medium">{current.name}</span>
                            <span className="truncate text-xs text-muted-foreground">{roleLabel(current.role)}</span>
                        </div>
                        <ChevronsUpDownIcon className="ml-auto size-4" />
                    </DropdownMenuTrigger>
                    <DropdownMenuContent
                        className="min-w-56"
                        side={isMobile ? 'bottom' : 'right'}
                        align="end"
                        sideOffset={4}
                    >
                        <DropdownMenuRadioGroup
                            value={String(current.id)}
                            onValueChange={(value) => {
                                if (value !== String(current.id)) {
                                    router.post(`/orgs/${value}/switch`);
                                }
                            }}
                        >
                            <DropdownMenuLabel>Organisations</DropdownMenuLabel>
                            {list.map((org) => (
                                <DropdownMenuRadioItem key={org.id} value={String(org.id)}>
                                    <span className="flex size-6 items-center justify-center rounded-md border text-xs">
                                        {initial(org.name)}
                                    </span>
                                    <span className="truncate">{org.name}</span>
                                </DropdownMenuRadioItem>
                            ))}
                        </DropdownMenuRadioGroup>
                        <DropdownMenuSeparator />
                        <DropdownMenuItem onClick={() => setCreateOpen(true)}>
                            <PlusIcon />
                            Create organisation
                        </DropdownMenuItem>
                    </DropdownMenuContent>
                </DropdownMenu>
                <Dialog open={createOpen} onOpenChange={setCreateOpen}>
                    <DialogContent>
                        <DialogHeader>
                            <DialogTitle>Create organisation</DialogTitle>
                            <DialogDescription>
                                You'll be its owner. You can invite people from Members.
                            </DialogDescription>
                        </DialogHeader>
                        <Form
                            action="/orgs"
                            method="post"
                            className="grid gap-4"
                            onSuccess={() => setCreateOpen(false)}
                        >
                            {({ errors, processing }) => (
                                <>
                                    <FormField
                                        label="Name"
                                        name="name"
                                        required
                                        maxLength={100}
                                        autoFocus
                                        error={errors.name}
                                    />
                                    <DialogFooter>
                                        <Button type="submit" disabled={processing}>
                                            {processing && <Spinner data-icon="inline-start" />}
                                            Create
                                        </Button>
                                    </DialogFooter>
                                </>
                            )}
                        </Form>
                    </DialogContent>
                </Dialog>
            </SidebarMenuItem>
        </SidebarMenu>
    );
}

export function AppSidebar() {
    const { url, props } = usePage();
    const role = (props.orgs ?? []).find((org) => org.id === props.current_org_id)?.role;
    const groups = nav
        .map((group) => ({
            ...group,
            items: group.items.filter(
                (item) => item.roles === undefined || (role !== undefined && item.roles.includes(role)),
            ),
        }))
        .filter((group) => group.items.length > 0);

    return (
        <Sidebar collapsible="icon">
            <SidebarHeader>
                <OrgSwitcher orgs={props.orgs} currentID={props.current_org_id} />
            </SidebarHeader>
            <SidebarContent>
                {groups.map(({ label, items }) => (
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

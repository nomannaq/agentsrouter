import { Form, Link, router, usePage } from '@inertiajs/react';
import { GradientAvatar } from '@outpacelabs/avatars';
import * as filled from '@solar-icons/react/bold';
import { AddIcon, Logout2Icon } from '@solar-icons/react/linear';
import { useState } from 'react';

import { FormField } from '@/components/form-field';
import { FillIcon } from '@/components/motion';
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
import { SidebarMenu, SidebarMenuButton, SidebarMenuItem } from '@/components/ui/sidebar';
import { Spinner } from '@/components/ui/spinner';
import { isActive, workspacePages } from '@/lib/nav';
import { roleLabel } from '@/lib/roles';
import type { OrgSummary, User } from '@/types/inertia';

// Prefetched pages must not outlive the login session.
function logOut() {
    router.flushAll();
    router.post('/logout');
}

// Seeded by id, so the avatar survives a rename and two orgs with one name differ.
function OrgAvatar({ id, size }: { id: number; size: number }) {
    return (
        <span className="shrink-0 overflow-hidden rounded-sm">
            <GradientAvatar seed={`org:${id}`} size={size} pattern="dither" radius={0} />
        </span>
    );
}

/** Everything about the workspace and the person using it, at the bottom of the sidebar. */
export function WorkspaceMenu({ user, orgs, current }: { user: User; orgs: OrgSummary[]; current: OrgSummary }) {
    const { url } = usePage();
    const [createOpen, setCreateOpen] = useState(false);

    return (
        <SidebarMenu>
            <SidebarMenuItem>
                <DropdownMenu>
                    <DropdownMenuTrigger
                        render={
                            <SidebarMenuButton
                                size="lg"
                                className="aria-expanded:bg-muted"
                                isActive={workspacePages.some((page) => isActive(url, page.url))}
                            />
                        }
                    >
                        <OrgAvatar id={current.id} size={36} />
                        <div className="grid min-w-0 flex-1 text-left leading-tight">
                            <span className="truncate font-medium group-focus-visible/menu-button:underline">
                                {current.name}
                            </span>
                            <span className="truncate text-[0.8125rem] text-muted-foreground">
                                {roleLabel(current.role)} · {user.name}
                            </span>
                        </div>
                    </DropdownMenuTrigger>
                    <DropdownMenuContent side="top" className="**:[[role^=menuitem]]:py-1.5">
                        <div className="flex items-center gap-2 px-1.5 py-1 text-[0.8125rem] text-muted-foreground">
                            <span className="min-w-0 flex-1 truncate">{user.email}</span>
                            {/* The browser gets no user id (see share()); the email is just as stable. */}
                            <GradientAvatar seed={user.email} size={24} pattern="dither" />
                        </div>
                        <DropdownMenuSeparator />
                        <DropdownMenuRadioGroup
                            // A long list scrolls by itself, so that Log out stays in view.
                            className="max-h-48 overflow-y-auto"
                            value={String(current.id)}
                            onValueChange={(value) => {
                                if (value !== String(current.id)) {
                                    router.post(`/orgs/${value}/switch`);
                                }
                            }}
                        >
                            <DropdownMenuLabel>Workspaces</DropdownMenuLabel>
                            {orgs.map((org) => (
                                <DropdownMenuRadioItem key={org.id} value={String(org.id)} closeOnClick>
                                    <OrgAvatar id={org.id} size={16} />
                                    <span className="truncate">{org.name}</span>
                                </DropdownMenuRadioItem>
                            ))}
                        </DropdownMenuRadioGroup>
                        <DropdownMenuItem onClick={() => setCreateOpen(true)}>
                            <AddIcon />
                            New workspace
                        </DropdownMenuItem>
                        <DropdownMenuSeparator />
                        {workspacePages.map((page) => (
                            <DropdownMenuItem
                                key={page.url}
                                className="aria-[current=page]:bg-accent/50 aria-[current=page]:font-medium"
                                render={
                                    <Link href={page.url} aria-current={isActive(url, page.url) ? 'page' : undefined} />
                                }
                            >
                                <FillIcon outline={page.icon} filled={page.filled} on={isActive(url, page.url)} />
                                {page.title}
                            </DropdownMenuItem>
                        ))}
                        <DropdownMenuSeparator />
                        <DropdownMenuItem onClick={logOut}>
                            <FillIcon outline={Logout2Icon} filled={filled.Logout2Icon} />
                            Log out
                        </DropdownMenuItem>
                    </DropdownMenuContent>
                </DropdownMenu>
                <CreateWorkspace open={createOpen} onOpenChange={setCreateOpen} />
            </SidebarMenuItem>
        </SidebarMenu>
    );
}

function CreateWorkspace({ open, onOpenChange }: { open: boolean; onOpenChange: (open: boolean) => void }) {
    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogContent>
                <DialogHeader>
                    <DialogTitle>New workspace</DialogTitle>
                    <DialogDescription>You'll be its owner. You can invite people from Members.</DialogDescription>
                </DialogHeader>
                <Form action="/orgs" method="post" className="grid gap-4" onSuccess={() => onOpenChange(false)}>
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
    );
}

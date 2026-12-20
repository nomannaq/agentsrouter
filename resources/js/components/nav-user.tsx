import { router } from '@inertiajs/react';
import { GradientAvatar } from '@outpacelabs/avatars';
import { SortVerticalIcon, Logout2Icon } from '@solar-icons/react/linear';

import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { SidebarMenu, SidebarMenuButton, SidebarMenuItem, useSidebar } from '@/components/ui/sidebar';
import type { User } from '@/types/inertia';

// Prefetched pages must not outlive the login session.
function logOut() {
    router.flushAll();
    router.post('/logout');
}

export function NavUser({ user }: { user: User }) {
    const { isMobile } = useSidebar();

    return (
        <SidebarMenu>
            <SidebarMenuItem>
                <DropdownMenu>
                    <DropdownMenuTrigger render={<SidebarMenuButton size="lg" className="aria-expanded:bg-muted" />}>
                        {/* The browser gets no user id (see share()); the email is just as stable. */}
                        <GradientAvatar seed={user.email} size={32} pattern="dither" className="shrink-0" />
                        <div className="grid flex-1 text-left text-sm leading-tight">
                            <span className="truncate font-medium">{user.name}</span>
                            <span className="truncate text-xs">{user.email}</span>
                        </div>
                        <SortVerticalIcon className="ml-auto size-4" />
                    </DropdownMenuTrigger>
                    <DropdownMenuContent side={isMobile ? 'bottom' : 'right'} align="end" sideOffset={4}>
                        <DropdownMenuItem onClick={logOut}>
                            <Logout2Icon />
                            Log out
                        </DropdownMenuItem>
                    </DropdownMenuContent>
                </DropdownMenu>
            </SidebarMenuItem>
        </SidebarMenu>
    );
}

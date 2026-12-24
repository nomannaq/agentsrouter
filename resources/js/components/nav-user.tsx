import { router } from '@inertiajs/react';
import { GradientAvatar } from '@outpacelabs/avatars';
import { Logout2Icon } from '@solar-icons/react/linear';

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
                        <span className="shrink-0">
                            <GradientAvatar seed={user.email} size={36} pattern="dither" />
                        </span>
                        <div className="grid min-w-0 flex-1 text-left leading-tight">
                            <span className="truncate font-medium group-focus-visible/menu-button:underline">
                                {user.name}
                            </span>
                            <span className="truncate text-[0.8125rem] text-muted-foreground">{user.email}</span>
                        </div>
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

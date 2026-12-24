import type { IconProps } from '@solar-icons/react/lib/types';
import type { ComponentType } from 'react';
import {
    PulseIcon,
    LayersIcon,
    CardIcon,
    KeyIcon,
    HomeIcon,
    ClipboardListIcon,
    SettingsIcon,
    ShieldIcon,
    UsersGroupRoundedIcon,
} from '@solar-icons/react/linear';

type NavItem = { title: string; url: string; icon: ComponentType<IconProps>; roles?: string[] };

export type NavGroup = { label?: string; items: NavItem[] };

export const nav: NavGroup[] = [
    {
        items: [{ title: 'Home', url: '/home', icon: HomeIcon }],
    },
    {
        label: 'Build',
        items: [
            { title: 'Tools', url: '/tools', icon: LayersIcon },
            { title: 'Keys & Agents', url: '/keys', icon: KeyIcon },
        ],
    },
    {
        label: 'Manage',
        items: [
            { title: 'Activity', url: '/activity', icon: PulseIcon },
            { title: 'Security', url: '/security', icon: ShieldIcon },
            { title: 'Audit log', url: '/audit', icon: ClipboardListIcon, roles: ['owner', 'admin'] },
            { title: 'Billing', url: '/billing', icon: CardIcon },
        ],
    },
];

/** Pages about the workspace itself. They are in the menu at the bottom of the sidebar. */
export const workspacePages: NavItem[] = [
    { title: 'Members', url: '/members', icon: UsersGroupRoundedIcon },
    { title: 'Settings', url: '/settings', icon: SettingsIcon },
];

// url is Inertia's page URL: a path that may carry a query string and a hash.
export function isActive(url: string, itemUrl: string) {
    const path = url.split(/[?#]/)[0];
    return path === itemUrl || path.startsWith(itemUrl + '/');
}

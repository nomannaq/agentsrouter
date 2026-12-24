import * as filled from '@solar-icons/react/bold';
import type { IconProps } from '@solar-icons/react/lib/types';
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
import type { ComponentType } from 'react';

type NavItem = {
    title: string;
    url: string;
    icon: ComponentType<IconProps>;
    filled: ComponentType<IconProps>;
    roles?: string[];
};

export type NavGroup = { label?: string; items: NavItem[] };

export const nav: NavGroup[] = [
    {
        items: [{ title: 'Home', url: '/home', icon: HomeIcon, filled: filled.HomeIcon }],
    },
    {
        label: 'Build',
        items: [
            { title: 'Tools', url: '/tools', icon: LayersIcon, filled: filled.LayersIcon },
            { title: 'Keys & Agents', url: '/keys', icon: KeyIcon, filled: filled.KeyIcon },
        ],
    },
    {
        label: 'Manage',
        items: [
            { title: 'Activity', url: '/activity', icon: PulseIcon, filled: filled.PulseIcon },
            { title: 'Security', url: '/security', icon: ShieldIcon, filled: filled.ShieldIcon },
            {
                title: 'Audit log',
                url: '/audit',
                icon: ClipboardListIcon,
                filled: filled.ClipboardListIcon,
                roles: ['owner', 'admin'],
            },
            { title: 'Billing', url: '/billing', icon: CardIcon, filled: filled.CardIcon },
        ],
    },
];

/** Pages about the workspace itself. They are in the menu at the bottom of the sidebar. */
export const workspacePages: NavItem[] = [
    { title: 'Members', url: '/members', icon: UsersGroupRoundedIcon, filled: filled.UsersGroupRoundedIcon },
    { title: 'Settings', url: '/settings', icon: SettingsIcon, filled: filled.SettingsIcon },
];

// url is Inertia's page URL: a path that may carry a query string and a hash.
export function isActive(url: string, itemUrl: string) {
    const path = url.split(/[?#]/)[0];
    return path === itemUrl || path.startsWith(itemUrl + '/');
}

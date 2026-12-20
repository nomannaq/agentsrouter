import type { IconProps } from '@solar-icons/react/lib/types';
import type { ComponentType } from 'react';
import {
    PulseIcon,
    LayersIcon,
    PlugIcon,
    CardIcon,
    KeyIcon,
    WidgetIcon,
    ClipboardListIcon,
    SettingsIcon,
    ShieldIcon,
    UsersGroupRoundedIcon,
} from '@solar-icons/react/linear';

export type NavGroup = {
    label?: string;
    items: { title: string; url: string; icon: ComponentType<IconProps>; roles?: string[] }[];
};

export const nav: NavGroup[] = [
    {
        items: [{ title: 'Overview', url: '/overview', icon: WidgetIcon }],
    },
    {
        label: 'Build',
        items: [
            { title: 'Catalog', url: '/catalog', icon: LayersIcon },
            { title: 'Connections', url: '/connections', icon: PlugIcon },
        ],
    },
    {
        label: 'Monitor',
        items: [
            { title: 'Activity', url: '/activity', icon: PulseIcon },
            { title: 'Security', url: '/security', icon: ShieldIcon },
        ],
    },
    {
        label: 'Account',
        items: [
            { title: 'API keys', url: '/keys', icon: KeyIcon },
            { title: 'Members', url: '/members', icon: UsersGroupRoundedIcon },
            { title: 'Audit log', url: '/audit', icon: ClipboardListIcon, roles: ['owner', 'admin'] },
            { title: 'Billing', url: '/billing', icon: CardIcon },
            { title: 'Settings', url: '/settings', icon: SettingsIcon },
        ],
    },
];

// url is Inertia's page URL: a path that may carry a query string.
export function isActive(url: string, itemUrl: string) {
    const path = url.split('?')[0];
    return path === itemUrl || path.startsWith(itemUrl + '/');
}

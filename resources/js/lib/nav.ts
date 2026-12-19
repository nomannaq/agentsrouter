import {
    ActivityIcon,
    BlocksIcon,
    CableIcon,
    CreditCardIcon,
    KeyRoundIcon,
    LayoutDashboardIcon,
    type LucideIcon,
    ScrollTextIcon,
    SettingsIcon,
    ShieldIcon,
    UsersIcon,
} from 'lucide-react';

export type NavGroup = {
    label?: string;
    items: { title: string; url: string; icon: LucideIcon; roles?: string[] }[];
};

export const nav: NavGroup[] = [
    {
        items: [{ title: 'Overview', url: '/overview', icon: LayoutDashboardIcon }],
    },
    {
        label: 'Build',
        items: [
            { title: 'Catalog', url: '/catalog', icon: BlocksIcon },
            { title: 'Connections', url: '/connections', icon: CableIcon },
        ],
    },
    {
        label: 'Monitor',
        items: [
            { title: 'Activity', url: '/activity', icon: ActivityIcon },
            { title: 'Security', url: '/security', icon: ShieldIcon },
        ],
    },
    {
        label: 'Account',
        items: [
            { title: 'API keys', url: '/keys', icon: KeyRoundIcon },
            { title: 'Members', url: '/members', icon: UsersIcon },
            { title: 'Audit log', url: '/audit', icon: ScrollTextIcon, roles: ['owner', 'admin'] },
            { title: 'Billing', url: '/billing', icon: CreditCardIcon },
            { title: 'Settings', url: '/settings', icon: SettingsIcon },
        ],
    },
];

// url is Inertia's page URL: a path that may carry a query string.
export function isActive(url: string, itemUrl: string) {
    const path = url.split('?')[0];
    return path === itemUrl || path.startsWith(itemUrl + '/');
}

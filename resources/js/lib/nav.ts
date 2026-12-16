import {
    ActivityIcon,
    BlocksIcon,
    CableIcon,
    CreditCardIcon,
    KeyRoundIcon,
    LayoutDashboardIcon,
    type LucideIcon,
    SettingsIcon,
    ShieldIcon,
    WalletIcon,
} from 'lucide-react';

export type NavGroup = {
    label?: string;
    items: { title: string; url: string; icon: LucideIcon }[];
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
            { title: 'Budgets', url: '/budgets', icon: WalletIcon },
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

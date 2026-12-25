import {
    ActivityIcon,
    ClipboardIcon,
    CreditCardIcon,
    HomeIcon,
    type Icon,
    KeyIcon,
    LayersIcon,
    SettingsIcon,
    ShieldIcon,
    UsersIcon,
} from '@/components/icons';

type NavItem = {
    title: string;
    url: string;
    icon: Icon;
    roles?: string[];
};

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
            { title: 'Activity', url: '/activity', icon: ActivityIcon },
            { title: 'Security', url: '/security', icon: ShieldIcon },
            {
                title: 'Audit log',
                url: '/audit',
                icon: ClipboardIcon,
                roles: ['owner', 'admin'],
            },
            { title: 'Billing', url: '/billing', icon: CreditCardIcon },
        ],
    },
];

/** Pages about the workspace itself. They are in the menu at the bottom of the sidebar. */
export const workspacePages: NavItem[] = [
    { title: 'Members', url: '/members', icon: UsersIcon },
    { title: 'Settings', url: '/settings', icon: SettingsIcon },
];

// url is Inertia's page URL: a path that may carry a query string and a hash.
export function isActive(url: string, itemUrl: string) {
    const path = url.split(/[?#]/)[0];
    return path === itemUrl || path.startsWith(itemUrl + '/');
}

import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';
import { ThemeProvider } from 'next-themes';

import { TooltipProvider } from '@/components/ui/tooltip';
import AppLayout from '@/layouts/app-layout';
import AuthLayout from '@/layouts/auth-layout';

// Pages without a layout. The rest get the dashboard's, or the one for auth/.
const standalone = ['Error'];

function layoutFor(name: string) {
    if (standalone.includes(name)) return null;
    // Invitation and Onboarding are outside orgs.Member, so there may be no current org for the sidebar.
    if (name.startsWith('auth/') || name === 'Invitation' || name === 'Onboarding') return AuthLayout;
    return AppLayout;
}

void createInertiaApp({
    serverHead: true,
    layout: layoutFor,
    withApp: (app) => (
        <ThemeProvider attribute="class" defaultTheme="system" enableSystem>
            <TooltipProvider>{app}</TooltipProvider>
        </ThemeProvider>
    ),
});

import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';
import { ThemeProvider } from 'next-themes';

import { MotionDefaults } from '@/components/motion';
import { TooltipProvider } from '@/components/ui/tooltip';
import AppLayout from '@/layouts/app-layout';
import AuthLayout from '@/layouts/auth-layout';

// Pages without a layout. The rest get the dashboard's, or the one for auth/.
const standalone = ['Error'];

function layoutFor(name: string) {
    if (standalone.includes(name)) return null;
    // Authorize, Invitation and Onboarding are outside orgs.Member, so there may be no current org for the sidebar.
    // The optional onboarding/ steps have one, but keep the same focused layout as the first step.
    if (
        name.startsWith('auth/') ||
        name.startsWith('onboarding/') ||
        ['Authorize', 'Invitation', 'Onboarding'].includes(name)
    )
        return AuthLayout;
    return AppLayout;
}

void createInertiaApp({
    serverHead: true,
    layout: layoutFor,
    withApp: (app) => (
        <ThemeProvider attribute="class" defaultTheme="system" enableSystem>
            <MotionDefaults>
                <TooltipProvider>{app}</TooltipProvider>
            </MotionDefaults>
        </ThemeProvider>
    ),
});

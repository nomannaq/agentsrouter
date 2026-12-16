import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';
import { ThemeProvider } from 'next-themes';

import { TooltipProvider } from '@/components/ui/tooltip';
import AppLayout from '@/layouts/app-layout';
import AuthLayout from '@/layouts/auth-layout';

// Pages without a layout. The rest get the dashboard's, or the one for auth/.
const standalone = ['Home', 'Error'];

function layoutFor(name: string) {
    if (standalone.includes(name)) return null;
    return name.startsWith('auth/') ? AuthLayout : AppLayout;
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

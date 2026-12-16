import '@inertiajs/core';

export interface User {
    name: string;
    email: string;
}

declare module '@inertiajs/core' {
    export interface InertiaConfig {
        // What share() in bootstrap/app.go sends with every page.
        sharedPageProps: {
            name: string;
            status: string | null;
            user: User | null;
        };
    }
}

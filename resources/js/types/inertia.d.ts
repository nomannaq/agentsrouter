import '@inertiajs/core';

export interface User {
    name: string;
    email: string;
}

export interface OrgSummary {
    id: number;
    name: string;
    role: string;
}

declare module '@inertiajs/core' {
    export interface InertiaConfig {
        // What share() in bootstrap/app.go sends with every page.
        // errors comes from the Inertia middleware, as each field's first message.
        sharedPageProps: {
            name: string;
            status: string | null;
            user: User | null;
            errors: Record<string, string>;
            orgs: OrgSummary[] | null;
            current_org_id: number | null;
        };
    }
}

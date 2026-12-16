import { EmptyState } from '@/components/empty-state';

export default function Billing() {
    return (
        <>
            <EmptyState title="No balance yet" description="Your balance will appear here after your first top-up." />
            <EmptyState title="No budgets yet" description="Spending limits you set will appear here." />
            <EmptyState title="No history yet" description="Your top-ups and charges will appear here." />
        </>
    );
}

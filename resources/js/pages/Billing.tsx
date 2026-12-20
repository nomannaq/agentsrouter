import { EmptyState } from '@/components/empty-state';

export default function Billing() {
    return (
        <div className="grid gap-4 lg:grid-cols-2">
            <EmptyState
                title="No balance yet"
                description="Your balance will appear here after your first top-up."
                className="min-h-28 px-4 py-5"
            />
            <EmptyState
                title="No budgets yet"
                description="Spending limits you set will appear here."
                className="min-h-28 px-4 py-5"
            />
            <EmptyState
                title="No history yet"
                description="Your top-ups and charges will appear here."
                className="min-h-32 px-4 py-5 lg:col-span-2"
            />
        </div>
    );
}

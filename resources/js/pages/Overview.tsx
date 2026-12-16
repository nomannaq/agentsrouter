import { EmptyState } from '@/components/empty-state';

export default function Overview() {
    return (
        <>
            <div className="grid gap-4 md:grid-cols-3">
                <EmptyState />
                <EmptyState />
                <EmptyState />
            </div>
            <EmptyState />
        </>
    );
}

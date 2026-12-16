import { EmptyState } from '@/components/empty-state';

export default function Security() {
    return (
        <EmptyState
            title="Nothing flagged yet"
            description="Tool results flagged for prompt injection will appear here."
        />
    );
}

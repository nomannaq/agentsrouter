import { Badge } from '@/components/ui/badge';

const labels = {
    active: 'Active',
    pending: 'Pending',
    declined: 'Declined',
    expired: 'Expired',
    refused: 'Refused',
    disabled: 'Disabled',
    deleted: 'Deleted',
};

export function StatusBadge({ status, label }: { status: keyof typeof labels; label?: string }) {
    return (
        <Badge variant="outline" data-status={status}>
            {label ?? labels[status]}
        </Badge>
    );
}

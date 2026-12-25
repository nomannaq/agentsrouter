import {
    CheckCircleIcon,
    ClockIcon,
    ForbiddenIcon,
    HistoryIcon,
    MinusCircleIcon,
    XCircleIcon,
} from '@/components/icons';
import { Badge } from '@/components/ui/badge';

const statuses = {
    active: { label: 'Active', Icon: CheckCircleIcon },
    pending: { label: 'Pending', Icon: ClockIcon },
    declined: { label: 'Declined', Icon: XCircleIcon },
    expired: { label: 'Expired', Icon: HistoryIcon },
    refused: { label: 'Refused', Icon: ForbiddenIcon },
    revoked: { label: 'Revoked', Icon: MinusCircleIcon },
};

export function StatusBadge({ status, label }: { status: keyof typeof statuses; label?: string }) {
    const { label: defaultLabel, Icon } = statuses[status];

    return (
        <Badge variant="outline" data-status={status}>
            <Icon aria-hidden className="shrink-0" />
            <span className="truncate">{label ?? defaultLabel}</span>
        </Badge>
    );
}

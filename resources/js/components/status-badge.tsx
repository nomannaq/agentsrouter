import {
    CheckCircleIcon,
    ClockCircleIcon,
    CloseCircleIcon,
    ForbiddenCircleIcon,
    History2Icon,
    MinusCircleIcon,
} from '@solar-icons/react/linear';

import { Badge } from '@/components/ui/badge';

const statuses = {
    active: { label: 'Active', Icon: CheckCircleIcon },
    pending: { label: 'Pending', Icon: ClockCircleIcon },
    declined: { label: 'Declined', Icon: CloseCircleIcon },
    expired: { label: 'Expired', Icon: History2Icon },
    refused: { label: 'Refused', Icon: ForbiddenCircleIcon },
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

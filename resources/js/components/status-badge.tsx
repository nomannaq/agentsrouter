import {
    CheckCircleIcon,
    ClockCircleIcon,
    CloseCircleIcon,
    History2Icon,
    MinusCircleIcon,
} from '@solar-icons/react/linear';

import { Badge } from '@/components/ui/badge';

const statuses = {
    active: { label: 'Active', Icon: CheckCircleIcon },
    pending: { label: 'Pending', Icon: ClockCircleIcon },
    declined: { label: 'Declined', Icon: CloseCircleIcon },
    expired: { label: 'Expired', Icon: History2Icon },
    revoked: { label: 'Revoked', Icon: MinusCircleIcon },
};

export function StatusBadge({ status }: { status: keyof typeof statuses }) {
    const { label, Icon } = statuses[status];

    return (
        <Badge variant="outline" data-status={status}>
            <Icon aria-hidden className="shrink-0" />
            <span className="truncate">{label}</span>
        </Badge>
    );
}

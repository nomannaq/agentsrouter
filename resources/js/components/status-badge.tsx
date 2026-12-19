import {
    CheckCircleIcon,
    ClockCircleIcon,
    CloseCircleIcon,
    History2Icon,
    MinusCircleIcon,
} from '@solar-icons/react/linear';

import { Badge } from '@/components/ui/badge';

const statuses = {
    active: { label: 'Active', Icon: CheckCircleIcon, iconColor: 'text-success' },
    pending: { label: 'Pending', Icon: ClockCircleIcon, iconColor: 'text-warning' },
    declined: { label: 'Declined', Icon: CloseCircleIcon, iconColor: 'text-destructive' },
    expired: { label: 'Expired', Icon: History2Icon, iconColor: 'text-muted-foreground' },
    revoked: { label: 'Revoked', Icon: MinusCircleIcon, iconColor: 'text-muted-foreground' },
};

export function StatusBadge({ status }: { status: keyof typeof statuses }) {
    const { label, Icon, iconColor } = statuses[status];

    return (
        <Badge variant="outline">
            <Icon aria-hidden data-icon="inline-start" className={iconColor} />
            {label}
        </Badge>
    );
}

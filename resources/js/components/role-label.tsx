import { CrownIcon, ShieldCheckIcon, UserIcon } from '@/components/icons';
import { Badge } from '@/components/ui/badge';
import { roleLabel } from '@/lib/roles';
import { cn } from '@/lib/utils';

const roleIcons = {
    owner: CrownIcon,
    admin: ShieldCheckIcon,
    member: UserIcon,
};

export function RoleIcon({ role }: { role: string }) {
    const Icon = Object.hasOwn(roleIcons, role) ? roleIcons[role as keyof typeof roleIcons] : undefined;
    return Icon ? <Icon aria-hidden className="size-3 shrink-0 text-muted-foreground" /> : null;
}

export function RoleLabel({ role, className }: { role: string; className?: string }) {
    return (
        <span className={cn('inline-flex min-w-0 items-center gap-1', className)}>
            <RoleIcon role={role} />
            <span className="truncate">{roleLabel(role)}</span>
        </span>
    );
}

export function RoleBadge({ role }: { role: string }) {
    return (
        <Badge variant="outline" data-role={role}>
            <span className="truncate">{roleLabel(role)}</span>
        </Badge>
    );
}

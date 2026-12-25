import { Avatar, AvatarFallback } from '@/components/ui/avatar';

/** Someone's initials and name. The name is null when their account was deleted. */
export function Person({ name }: { name: string | null }) {
    if (!name) return <span className="text-muted-foreground">Deleted account</span>;
    const words = name.trim().split(/\s+/);
    const initials = [words[0], ...words.slice(1).slice(-1)].map((word) => word.match(/^./u)?.[0]).join('');

    return (
        <span className="flex items-center gap-2">
            <Avatar size="sm" aria-hidden>
                <AvatarFallback className="bg-foreground font-medium text-background uppercase">
                    {initials}
                </AvatarFallback>
            </Avatar>
            {name}
        </span>
    );
}

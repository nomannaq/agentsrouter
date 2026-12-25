import { GradientAvatar, seedFromString } from '@outpacelabs/avatars';

import { Avatar, AvatarFallback } from '@/components/ui/avatar';

// Two light shades of one colour, close together: with more contrast the squares make the letters hard to read.
const shades = [
    ['#bfdbfe', '#93c5fd'], // blue
    ['#ddd6fe', '#c4b5fd'], // violet
    ['#f5d0fe', '#f0abfc'], // fuchsia
    ['#fecdd3', '#fda4af'], // rose
    ['#fde68a', '#fcd34d'], // amber
    ['#a7f3d0', '#6ee7b7'], // green
    ['#a5f3fc', '#67e8f9'], // cyan
];

/**
 * Someone's initials on their own dither pattern, the same on every page. Show the name or email beside it:
 * screen readers skip it. The pattern comes from the name, so two people with one name look the same.
 */
export function PersonAvatar({ name }: { name: string }) {
    const words = name.trim().split(/\s+/);
    const initials = [words[0], ...words.slice(1).slice(-1)].map((word) => word.match(/^./u)?.[0]).join('');

    return (
        <Avatar aria-hidden className="size-7 after:hidden">
            <GradientAvatar
                seed={name}
                size={28}
                pattern="dither"
                colors={shades[seedFromString(name) % shades.length]}
            />
            <AvatarFallback className="absolute inset-0 bg-transparent text-xs font-bold text-neutral-950 uppercase">
                {initials}
            </AvatarFallback>
        </Avatar>
    );
}

/** Someone's avatar and name. The name is null when their account was deleted. */
export function Person({ name }: { name: string | null }) {
    if (!name) return <span className="text-muted-foreground">Deleted account</span>;

    return (
        <span className="flex items-center gap-2">
            <PersonAvatar name={name} />
            {name}
        </span>
    );
}

import { cn } from '@/lib/utils';

/** The workspace's saved key for one provider. */
export type ProviderKey = {
    id: number;
    provider_id: string;
    provider_name: string;
    hint: string;
    state: 'unverified' | 'active' | 'invalid' | 'disabled';
    last_used_at: string | null;
    /** When this key first worked. Replacing the key clears it. */
    verified_at: string | null;
    /** The provider's key check is probably still running. */
    checking: boolean;
};

export type Provider = {
    id: string;
    name: string;
    homepage: string;
    key_hint?: string;
    data_region: string;
    tool_count: number;
    categories: { value: string; label: string }[];
};

const logoFiles = import.meta.glob('../../../images/providers/*.{svg,png}', { eager: true, import: 'default' });
const logos = new Map(
    Object.entries(logoFiles).map(([path, url]) => [path.slice(path.lastIndexOf('/') + 1, -4), url as string]),
);

// Marks without a background of their own that one theme would hide. They get a tile or are inverted there.
const tiles: Record<string, string> = {
    airscale: 'dark:bg-white dark:p-1',
    github: 'dark:invert',
    scrapedo: 'bg-neutral-900 p-1 dark:bg-transparent dark:p-0',
};

export function ProviderLogo({ id, name }: { id: string; name: string }) {
    const url = logos.get(id);

    // Logos are shown as the providers publish them: no frame, fill or shadow, unless one can't be seen.
    if (url) {
        return (
            <img
                src={url}
                alt=""
                aria-hidden
                loading="lazy"
                className={cn('size-8 shrink-0 object-contain', tiles[id])}
            />
        );
    }

    return (
        <span
            aria-hidden
            className="grid size-8 shrink-0 place-items-center rounded-md bg-muted text-sm font-medium text-muted-foreground"
        >
            {name.charAt(0).toUpperCase()}
        </span>
    );
}

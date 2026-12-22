export type Connection = {
    id: number;
    provider_id: string;
    provider_name: string;
    hint: string;
    state: 'unverified' | 'active' | 'invalid' | 'disabled';
    last_used_at: string | null;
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

export function ProviderLogo({ id, name }: { id: string; name: string }) {
    const url = logos.get(id);

    // Logos are shown as the providers publish them: no frame, fill or shadow.
    if (url) {
        return <img src={url} alt="" aria-hidden loading="lazy" className="size-8 shrink-0 object-contain" />;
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

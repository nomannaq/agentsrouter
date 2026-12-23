import { TextLink } from '@/components/text-link';
import { formatWhen } from '@/lib/dates';

/** When a key or connected app was last used, as a link to its calls. */
export function LastUsed({ id, name, at }: { id: number; name: string; at: string | null }) {
    if (!at) return 'Never';

    return (
        <TextLink href={`/activity?key=${id}&range=30d`} title={`See the calls of ${name}`}>
            {formatWhen(at)}
        </TextLink>
    );
}

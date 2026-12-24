import * as filled from '@solar-icons/react/bold';
import {
    Buildings2Icon,
    CameraIcon,
    Cart3Icon,
    ChartSquareIcon,
    ChatRoundDotsIcon,
    CodeIcon,
    GitBranchIcon,
    LetterIcon,
    MagnifierIcon,
    MapPointIcon,
    PhoneIcon,
    UsersGroupRoundedIcon,
    WidgetIcon,
} from '@solar-icons/react/linear';

import { FillIcon } from '@/components/motion';
import { Button } from '@/components/ui/button';

// Keyed by catalog.Category; a category without an entry shows no icon in the filter.
const categoryIcons: Record<string, [outline: typeof MagnifierIcon, filled: typeof MagnifierIcon]> = {
    search: [MagnifierIcon, filled.MagnifierIcon],
    scraping: [CodeIcon, filled.CodeIcon],
    screenshots: [CameraIcon, filled.CameraIcon],
    people: [UsersGroupRoundedIcon, filled.UsersGroupRoundedIcon],
    'email-verification': [LetterIcon, filled.LetterIcon],
    phone: [PhoneIcon, filled.PhoneIcon],
    companies: [Buildings2Icon, filled.Buildings2Icon],
    ecommerce: [Cart3Icon, filled.Cart3Icon],
    social: [ChatRoundDotsIcon, filled.ChatRoundDotsIcon],
    finance: [ChartSquareIcon, filled.ChartSquareIcon],
    location: [MapPointIcon, filled.MapPointIcon],
    code: [GitBranchIcon, filled.GitBranchIcon],
};

export function CategoryIcon({ category, className }: { category: string; className?: string }) {
    const [Icon] = categoryIcons[category] ?? [WidgetIcon];

    return <Icon aria-hidden className={className} />;
}

export type CountedCategory = { value: string; label: string; count: number };

/** Buttons that narrow a list to one category. An empty selection means all. */
export function CategoryFilter({
    categories,
    total,
    selected,
    onSelect,
}: {
    categories: CountedCategory[];
    total: number;
    selected: string;
    onSelect: (category: string) => void;
}) {
    return (
        <div role="group" aria-label="Filter by category" className="flex flex-wrap gap-2">
            <CategoryButton
                icons={[WidgetIcon, filled.WidgetIcon]}
                label="All"
                count={total}
                selected={!selected}
                onClick={() => onSelect('')}
            />
            {categories.map(({ value, label, count }) => (
                <CategoryButton
                    key={value}
                    icons={categoryIcons[value]}
                    label={label}
                    count={count}
                    selected={selected === value}
                    onClick={() => onSelect(selected === value ? '' : value)}
                />
            ))}
        </div>
    );
}

function CategoryButton({
    icons,
    label,
    count,
    selected,
    onClick,
}: {
    icons?: (typeof categoryIcons)[string];
    label: string;
    count: number;
    selected: boolean;
    onClick: () => void;
}) {
    return (
        <Button variant={selected ? 'secondary' : 'outline'} size="sm" aria-pressed={selected} onClick={onClick}>
            {icons && <FillIcon outline={icons[0]} filled={icons[1]} on={selected} data-icon="inline-start" />}
            {label}
            <span className="text-muted-foreground tabular-nums">{count}</span>
        </Button>
    );
}

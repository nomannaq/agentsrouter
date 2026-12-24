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

import { Button } from '@/components/ui/button';

// Keyed by catalog.Category; a category without an entry shows no icon in the filter.
const categoryIcons: Record<string, typeof MagnifierIcon> = {
    search: MagnifierIcon,
    scraping: CodeIcon,
    screenshots: CameraIcon,
    people: UsersGroupRoundedIcon,
    'email-verification': LetterIcon,
    phone: PhoneIcon,
    companies: Buildings2Icon,
    ecommerce: Cart3Icon,
    social: ChatRoundDotsIcon,
    finance: ChartSquareIcon,
    location: MapPointIcon,
    code: GitBranchIcon,
};

export function CategoryIcon({ category, className }: { category: string; className?: string }) {
    const Icon = categoryIcons[category] ?? WidgetIcon;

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
                icon={WidgetIcon}
                label="All"
                count={total}
                selected={!selected}
                onClick={() => onSelect('')}
            />
            {categories.map(({ value, label, count }) => (
                <CategoryButton
                    key={value}
                    icon={categoryIcons[value]}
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
    icon: Icon,
    label,
    count,
    selected,
    onClick,
}: {
    icon?: typeof MagnifierIcon;
    label: string;
    count: number;
    selected: boolean;
    onClick: () => void;
}) {
    return (
        <Button variant={selected ? 'secondary' : 'outline'} size="sm" aria-pressed={selected} onClick={onClick}>
            {Icon && <Icon data-icon="inline-start" />}
            {label}
            <span className="text-muted-foreground tabular-nums">{count}</span>
        </Button>
    );
}

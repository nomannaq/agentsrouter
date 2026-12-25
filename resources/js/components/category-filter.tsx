import {
    BriefcaseIcon,
    CameraIcon,
    ChartPieIcon,
    ChatIcon,
    GitBranchIcon,
    GlobeIcon,
    GridIcon,
    type Icon,
    MailIcon,
    MapPinIcon,
    PhoneIcon,
    SearchIcon,
    ShoppingCartIcon,
    UsersIcon,
} from '@/components/icons';
import { FillIcon } from '@/components/motion';
import { Button } from '@/components/ui/button';

// Keyed by catalog.Category; a category without an entry shows no icon in the filter.
const categoryIcons: Record<string, Icon> = {
    search: SearchIcon,
    scraping: GlobeIcon,
    screenshots: CameraIcon,
    people: UsersIcon,
    'email-verification': MailIcon,
    phone: PhoneIcon,
    companies: BriefcaseIcon,
    ecommerce: ShoppingCartIcon,
    social: ChatIcon,
    finance: ChartPieIcon,
    location: MapPinIcon,
    code: GitBranchIcon,
};

export function CategoryIcon({ category, className }: { category: string; className?: string }) {
    const Icon = categoryIcons[category] ?? GridIcon;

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
                icon={GridIcon}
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
    icon,
    label,
    count,
    selected,
    onClick,
}: {
    icon?: Icon;
    label: string;
    count: number;
    selected: boolean;
    onClick: () => void;
}) {
    return (
        <Button variant={selected ? 'secondary' : 'outline'} size="sm" aria-pressed={selected} onClick={onClick}>
            {icon && <FillIcon icon={icon} on={selected} data-icon="inline-start" />}
            {label}
            <span className="text-muted-foreground tabular-nums">{count}</span>
        </Button>
    );
}

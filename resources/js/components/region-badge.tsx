import { Badge } from '@/components/ui/badge';

/** Marks a provider that processes data in the EU. Other regions show nothing. */
export function RegionBadge({ region }: { region: string }) {
    if (region !== 'eu') return null;

    return (
        <Badge variant="outline">
            {/* The badge makes the icons directly inside it square, and a flag isn't. */}
            <span aria-hidden className="flex shrink-0">
                <EuFlag />
            </span>
            EU data
        </Badge>
    );
}

// Drawn, because Windows shows the flag emoji as the letters "EU". size-auto
// stops a button from making it square.
export function EuFlag() {
    return (
        <svg viewBox="0 0 18 12" className="size-auto h-2.5 w-[15px] rounded-[1px]">
            <path fill="#039" d="M0 0h18v12H0z" />
            <path
                fill="#fc0"
                d="M9.00 1.00L9.22 1.69L9.95 1.69L9.36 2.12L9.59 2.81L9.00 2.38L8.41 2.81L8.64 2.12L8.05 1.69L8.78 1.69zM11.00 1.54L11.22 2.23L11.95 2.23L11.36 2.65L11.59 3.34L11.00 2.92L10.41 3.34L10.64 2.65L10.05 2.23L10.78 2.23zM12.46 3.00L12.69 3.69L13.42 3.69L12.83 4.12L13.05 4.81L12.46 4.38L11.88 4.81L12.10 4.12L11.51 3.69L12.24 3.69zM13.00 5.00L13.22 5.69L13.95 5.69L13.36 6.12L13.59 6.81L13.00 6.38L12.41 6.81L12.64 6.12L12.05 5.69L12.78 5.69zM12.46 7.00L12.69 7.69L13.42 7.69L12.83 8.12L13.05 8.81L12.46 8.38L11.88 8.81L12.10 8.12L11.51 7.69L12.24 7.69zM11.00 8.46L11.22 9.16L11.95 9.16L11.36 9.58L11.59 10.27L11.00 9.85L10.41 10.27L10.64 9.58L10.05 9.16L10.78 9.16zM9.00 9.00L9.22 9.69L9.95 9.69L9.36 10.12L9.59 10.81L9.00 10.38L8.41 10.81L8.64 10.12L8.05 9.69L8.78 9.69zM7.00 8.46L7.22 9.16L7.95 9.16L7.36 9.58L7.59 10.27L7.00 9.85L6.41 10.27L6.64 9.58L6.05 9.16L6.78 9.16zM5.54 7.00L5.76 7.69L6.49 7.69L5.90 8.12L6.12 8.81L5.54 8.38L4.95 8.81L5.17 8.12L4.58 7.69L5.31 7.69zM5.00 5.00L5.22 5.69L5.95 5.69L5.36 6.12L5.59 6.81L5.00 6.38L4.41 6.81L4.64 6.12L4.05 5.69L4.78 5.69zM5.54 3.00L5.76 3.69L6.49 3.69L5.90 4.12L6.12 4.81L5.54 4.38L4.95 4.81L5.17 4.12L4.58 3.69L5.31 3.69zM7.00 1.54L7.22 2.23L7.95 2.23L7.36 2.65L7.59 3.34L7.00 2.92L6.41 3.34L6.64 2.65L6.05 2.23L6.78 2.23z"
            />
        </svg>
    );
}

import { Link } from '@inertiajs/react';

import { EmptyState } from '@/components/empty-state';
import { Button } from '@/components/ui/button';

export default function Playground() {
    return (
        <EmptyState
            title="The playground isn't ready yet"
            description="You will be able to try tools here, without an agent. Until then, you can see what each one does and costs."
        >
            <Button variant="outline" nativeButton={false} render={<Link href="/tools" />} className="mt-2">
                Browse tools
            </Button>
        </EmptyState>
    );
}

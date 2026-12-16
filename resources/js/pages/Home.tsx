import { Link } from '@inertiajs/react';

export default function Home() {
    return (
        <main className="mx-auto w-full max-w-4xl p-8">
            <h1 className="text-3xl font-semibold">agentsrouter</h1>
            <Link href="/overview" className="mt-4 inline-block underline">
                Open dashboard
            </Link>
        </main>
    );
}

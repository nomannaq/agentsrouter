/** A list in one line of a table. It opens with a click, a tap or the keyboard. */
export function ShortList({ summary, items }: { summary: string; items: string[] }) {
    return (
        <details>
            <summary className="cursor-pointer rounded-sm">{summary}</summary>
            <ul className="mt-1 grid gap-0.5 text-muted-foreground">
                {items.map((item) => (
                    <li key={item}>{item}</li>
                ))}
            </ul>
        </details>
    );
}

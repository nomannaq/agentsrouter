import { Link } from '@inertiajs/react';
import { useLayoutEffect, useRef, useState } from 'react';

import { layOut, showScene } from '@/components/home/scene';
import { Button } from '@/components/ui/button';
import { cn } from '@/lib/utils';
import { takeWelcome } from '@/lib/welcome';

type Point = [x: number, y: number];

/** The things in the picture. Each pointer ends at a part, in units of the scene from the middle of the thing. */
const things: { name: string; left: string; leftEnd: Point; right: string; rightEnd: Point }[] = [
    {
        name: 'Key',
        left: 'One key per agent',
        leftEnd: [-1.48, 0.55],
        right: 'Pick what it opens',
        rightEnd: [1.35, -0.35],
    },
    {
        name: 'Guard',
        left: 'Secrets taken out',
        leftEnd: [-0.87, 0.23],
        right: 'Injections flagged',
        rightEnd: [0.56, -0.35],
    },
    {
        name: 'Budget',
        left: 'Every call counted',
        leftEnd: [-1.16, 0.65],
        right: 'Stops at the limit',
        rightEnd: [1.39, -0.32],
    },
];

/** What we do, in one picture: a key, a lock and coins. */
export function Banner() {
    const picture = useRef<HTMLDivElement>(null);
    const [size, setSize] = useState({ width: 0, height: 0 });
    const [labels, setLabels] = useState(things.length);

    useLayoutEffect(() => {
        const box = picture.current!;
        const measure = () => setSize({ width: box.clientWidth, height: box.clientHeight });
        measure();
        const observer = new ResizeObserver(measure);
        observer.observe(box);
        return () => observer.disconnect();
    }, []);

    // Plays on the first visit after logging in. Every other time it is still, and shows how it ends.
    useLayoutEffect(() => {
        const play = takeWelcome() && !matchMedia('(prefers-reduced-motion: reduce)').matches;
        return showScene(picture.current!, play, setLabels);
    }, []);

    const { columns, column, middle, names, unit, pointers } = layOut(size.width, size.height);

    return (
        <section aria-labelledby="banner-title" className="@container surface-frame relative bg-card">
            <div className="relative z-10 flex flex-col items-start gap-3 p-6 @2xl:h-60 @2xl:w-72">
                <h2
                    id="banner-title"
                    className="text-3xl leading-none font-medium tracking-tight text-balance @2xl:text-4xl"
                >
                    One key for every tool
                </h2>
                <p className="text-sm text-pretty text-muted-foreground @2xl:max-w-60">
                    Your agents find tools, call them and stay within one budget.
                </p>
                <Button nativeButton={false} render={<Link href="/playground" />} className="@2xl:mt-auto">
                    Playground
                </Button>
            </div>
            <div
                ref={picture}
                className="relative h-[calc(4rem+21cqw)] overflow-clip @2xl:absolute @2xl:inset-0 @2xl:h-auto"
            >
                {size.width > 0 &&
                    things.map(({ name, left, leftEnd, right, rightEnd }, i) => {
                        const start = columns[i].left;
                        const end = start + column - 24;
                        const at = ([x, y]: Point): Point => [columns[i].middle + x * unit, middle + y * unit];
                        return (
                            <div
                                key={name}
                                className={cn('absolute inset-0 z-10 transition-opacity', labels <= i && 'opacity-0')}
                            >
                                <h3
                                    className="absolute text-lg leading-5 font-medium"
                                    style={{ left: start, top: names }}
                                >
                                    {name}
                                </h3>
                                {pointers && (
                                    <>
                                        <svg aria-hidden className="absolute inset-0 size-full">
                                            <Pointer from={[start + 4.5, 66]} to={at(leftEnd)} />
                                            <Pointer from={[end - 8.5, 42]} to={at(rightEnd)} />
                                        </svg>
                                        <p className={label} style={{ left: start, top: 46 }}>
                                            {left}
                                        </p>
                                        <p className={label} style={{ right: size.width - end, top: 22 }}>
                                            {right}
                                        </p>
                                    </>
                                )}
                            </div>
                        );
                    })}
            </div>
        </section>
    );
}

const label = 'absolute font-mono text-xs whitespace-nowrap text-muted-foreground';

/** A thin line down and then across, with a circle at its end. */
function Pointer({ from: [x, y], to }: { from: Point; to: Point }) {
    // On half pixels a line is one pixel wide.
    const [endX, endY] = [Math.round(to[0]), Math.floor(to[1]) + 0.5];
    return (
        <>
            <path d={`M${Math.floor(x) + 0.5} ${y}V${endY}H${endX}`} className="fill-none stroke-border-strong" />
            <circle cx={endX} cy={endY} r="2.5" className="fill-card stroke-foreground" />
        </>
    );
}

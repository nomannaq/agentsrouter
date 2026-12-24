import { type ReactNode, useLayoutEffect, useRef, useState } from 'react';

import { createPixelReveal, type RevealOptions } from '@/lib/pixel-reveal';
import { cn } from '@/lib/utils';

type Props = RevealOptions & {
    children: ReactNode;
    className?: string;
    contentClassName?: string;
    /** Plays again when it changes. */
    replayKey?: string | number;
};

/** Uncovers its children in pixels. An ancestor must clip the halo where there is no room for it. */
export function PixelReveal({
    children,
    className,
    contentClassName,
    replayKey = 0,
    duration,
    cellSize,
    haloSize,
    coverColor,
    accentColor,
    secondaryColor,
}: Props) {
    const content = useRef<HTMLDivElement>(null);
    const canvas = useRef<HTMLCanvasElement>(null);

    useLayoutEffect(() => {
        if (!content.current || !canvas.current) return;
        const effect = createPixelReveal(content.current, canvas.current, {
            duration,
            cellSize,
            haloSize,
            coverColor,
            accentColor,
            secondaryColor,
        });
        effect.play();
        return () => effect.dispose();
    }, [replayKey, duration, cellSize, haloSize, coverColor, accentColor, secondaryColor]);

    return (
        <div className={cn('relative isolate', className)}>
            <div ref={content} className={cn('flow-root', contentClassName)}>
                {children}
            </div>
            <canvas ref={canvas} aria-hidden="true" className="hidden" />
        </div>
    );
}

// What this tab showed last. Undefined after a full page load, so a reload never plays.
let shown: string | null | undefined;

/**
 * Plays when someone arrives somewhere new: place differs from the last one in this tab.
 * Null is a place that never plays, such as the login page.
 */
export function Arrival({
    place,
    ...props
}: {
    place: string | null;
    haloSize?: number;
    children: ReactNode;
    className?: string;
    contentClassName?: string;
}) {
    const [reveal, setReveal] = useState({ count: 0, cover: '#ffffff' });

    // Runs before the browser paints, so the content doesn't flash first.
    useLayoutEffect(() => {
        const arrived = shown !== undefined && place !== null && place !== shown;
        shown = place;
        if (!arrived) return;
        // --background as #RRGGBB. Read here, so that changing the theme later doesn't play it.
        const cover = document.documentElement.classList.contains('dark') ? '#0c0d0f' : '#ffffff';
        setReveal(({ count }) => ({ count: count + 1, cover }));
    }, [place]);

    return (
        <PixelReveal
            {...props}
            replayKey={reveal.count}
            duration={reveal.count === 0 ? 0 : undefined}
            coverColor={reveal.cover}
        />
    );
}

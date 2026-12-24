import { animate } from 'motion/react';
import { useLayoutEffect, useRef } from 'react';

const DURATION = 0.7;
const CELL = 24;
const ACCENT = '#F4A073';
const TINT = 0.08;
/** How much of the time one cell needs to open. The rest is the way from the center to the corners. */
const OPENING = 0.4;

// What this tab showed last. Undefined after a full page load, so a reload never plays.
let shown: string | null | undefined;

/**
 * Covers the whole window with a grid that opens from the center, when someone arrives somewhere new:
 * place differs from the last one in this tab. Null is a place that never plays, such as the login page.
 */
export function Arrival({ place }: { place: string | null }) {
    const canvas = useRef<HTMLCanvasElement>(null);

    // Runs before the browser paints, so the new page doesn't flash first.
    useLayoutEffect(() => {
        const arrived = shown !== undefined && place !== null && place !== shown;
        shown = place;
        if (!arrived || !canvas.current || matchMedia('(prefers-reduced-motion: reduce)').matches) return;
        return openGrid(canvas.current);
    }, [place]);

    return <canvas ref={canvas} aria-hidden hidden className="fixed inset-0 z-100" />;
}

function openGrid(canvas: HTMLCanvasElement) {
    const ctx = canvas.getContext('2d');
    if (!ctx) return;

    const width = (canvas.width = window.innerWidth);
    const height = (canvas.height = window.innerHeight);
    const theme = getComputedStyle(document.documentElement);
    const cover = theme.getPropertyValue('--background');
    const line = theme.getPropertyValue('--border');
    // A cell lies on the center, so the grid is the same on all sides.
    const columns = Math.ceil((width / CELL - 1) / 2);
    const rows = Math.ceil((height / CELL - 1) / 2);

    const draw = (progress: number) => {
        ctx.clearRect(0, 0, width, height);
        for (let row = -rows; row <= rows; row++) {
            for (let column = -columns; column <= columns; column++) {
                const distance = Math.hypot(column, row) / Math.hypot(columns, rows);
                const open = (progress - distance * (1 - OPENING)) / OPENING;
                if (open >= 1) continue;
                const x = Math.round(width / 2 + (column - 0.5) * CELL);
                const y = Math.round(height / 2 + (row - 0.5) * CELL);
                const rest = 1 - Math.max(0, open);
                ctx.globalAlpha = rest;
                ctx.fillStyle = cover;
                ctx.fillRect(x, y, CELL, CELL);
                // A faint warm ring where the cells are opening.
                ctx.globalAlpha = TINT * Math.sin(Math.PI * rest);
                ctx.fillStyle = ACCENT;
                ctx.fillRect(x, y, CELL, CELL);
                // The lines go last, so the grid stays visible for a moment over the page.
                ctx.globalAlpha = Math.sqrt(rest);
                ctx.fillStyle = line;
                ctx.fillRect(x, y, CELL, 1);
                ctx.fillRect(x, y + 1, 1, CELL - 1);
            }
        }
    };

    const close = () => {
        canvas.hidden = true;
    };
    draw(0);
    canvas.hidden = false;
    const animation = animate(0, 1, { duration: DURATION, ease: 'easeInOut', onUpdate: draw, onComplete: close });
    return () => {
        animation.stop();
        close();
    };
}

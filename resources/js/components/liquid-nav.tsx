import { type CSSProperties, type ReactNode, useLayoutEffect, useRef, useState, useSyncExternalStore } from 'react';

// Measure the active link so the highlight stays aligned in both sidebar widths.

type Box = { x: number; y: number; width: number; height: number };

const reducedQuery = '(prefers-reduced-motion: reduce)';

function subscribe(onChange: () => void) {
    const media = window.matchMedia(reducedQuery);
    media.addEventListener('change', onChange);

    return () => media.removeEventListener('change', onChange);
}

function useReducedMotion() {
    return useSyncExternalStore(
        subscribe,
        () => window.matchMedia(reducedQuery).matches,
        () => false,
    );
}

function place(box: Box): CSSProperties {
    return { width: box.width, height: box.height, transform: `translate(${box.x}px, ${box.y}px)` };
}

// activeKey changes when the page does, so the drop is measured again.
export function LiquidNav({ activeKey, children }: { activeKey: string; children: ReactNode }) {
    const ref = useRef<HTMLDivElement>(null);
    const [box, setBox] = useState<Box | null>(null);
    const reduced = useReducedMotion();

    useLayoutEffect(() => {
        const root = ref.current;
        if (!root) return;

        const measure = () => {
            const active = root.querySelector<HTMLElement>('[data-slot="sidebar-menu-button"][data-active]');
            if (!active) {
                setBox(null);
                return;
            }
            const outer = root.getBoundingClientRect();
            const inner = active.getBoundingClientRect();
            setBox({ x: inner.left - outer.left, y: inner.top - outer.top, width: inner.width, height: inner.height });
        };

        measure();
        // Collapsing the sidebar to icons resizes the items.
        const observer = new ResizeObserver(measure);
        observer.observe(root);

        return () => observer.disconnect();
    }, [activeKey]);

    return (
        <div ref={ref} data-sidebar-nav data-has-indicator={box ? '' : undefined} className="relative">
            {box && (
                <div
                    aria-hidden
                    data-slot="sidebar-indicator"
                    data-reduced-motion={reduced ? '' : undefined}
                    className="pointer-events-none absolute top-0 left-0"
                    style={place(box)}
                />
            )}
            <div className="relative">{children}</div>
        </div>
    );
}

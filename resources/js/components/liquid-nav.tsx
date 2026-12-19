import { Liquid } from 'liquid-gooey';
import { type CSSProperties, type ReactNode, useLayoutEffect, useRef, useState, useSyncExternalStore } from 'react';

// The sidebar's signature moment: the active item's background is a liquid drop
// that stretches and trails as it moves to the new item. Everything else in the
// sidebar stays calm. The drop is drawn behind the real, unfiltered links.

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
        <div ref={ref} data-liquid-nav className="relative">
            {box && (
                <div aria-hidden className="pointer-events-none absolute inset-0">
                    {reduced ? (
                        <div className="absolute top-0 left-0 rounded-md bg-sidebar-accent" style={place(box)} />
                    ) : (
                        <Liquid fill="var(--sidebar-accent)" blur={6} style={{ height: '100%' }}>
                            <Liquid.Item effect="move" move={{ springiness: 0.55, wobble: 0, trail: 0 }}>
                                <div
                                    className="absolute top-0 left-0 rounded-md transition-transform duration-(--duration-base) ease-out"
                                    style={place(box)}
                                />
                            </Liquid.Item>
                        </Liquid>
                    )}
                </div>
            )}
            <div className="relative">{children}</div>
        </div>
    );
}

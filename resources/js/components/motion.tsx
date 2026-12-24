import type { IconProps } from '@solar-icons/react/lib/types';
import { AnimatePresence, hover, motion, MotionConfig, useAnimate, useReducedMotion } from 'motion/react';
import {
    type ComponentType,
    type ReactNode,
    type RefObject,
    useEffect,
    useLayoutEffect,
    useRef,
    useState,
} from 'react';

// The timings of design.css, in seconds: --duration-base with --ease-out, and --duration-fast to leave.
const enter = { duration: 0.2, ease: [0.22, 1, 0.36, 1] } as const;
/** For what marks the active link. */
export const slide = { ...enter, duration: 0.26 };
const leave = { duration: 0.12, ease: [0.4, 0, 1, 1] } as const;

/** How everything moves, unless it says otherwise. With reduced motion, the end shows at once, fades included. */
export function MotionDefaults({ children }: { children: ReactNode }) {
    const reduced = useReducedMotion() ?? false;

    return (
        <MotionConfig reducedMotion="user" skipAnimations={reduced} transition={enter}>
            {children}
        </MotionConfig>
    );
}

/** Opens and closes what is inside, and moves what is below it along. Put the space around it inside, as padding. */
export function Reveal({ show, children }: { show: boolean; children: ReactNode }) {
    return (
        <AnimatePresence initial={false}>
            {show && (
                <motion.div
                    key="content"
                    initial={{ height: 0, opacity: 0, overflow: 'hidden' }}
                    animate={{ height: 'auto', opacity: 1, overflow: 'visible' }}
                    // Visible only at the end, so that nothing cuts off a focus ring then.
                    transition={{ ...enter, overflow: { delay: enter.duration, duration: 0 } }}
                    exit={{ height: 0, opacity: 0, overflow: 'hidden', transition: leave }}
                >
                    {children}
                </motion.div>
            )}
        </AnimatePresence>
    );
}

/** An icon that pops in when something gets done, but not when it already was. */
export function Pop({ done, children }: { done: boolean; children: ReactNode }) {
    const [doneBefore] = useState(done);

    return (
        <motion.span
            key={String(done)}
            aria-hidden
            initial={done && !doneBefore ? { scale: 0.4, opacity: 0 } : false}
            animate={{ scale: 1, opacity: 1 }}
            transition={{ type: 'spring', duration: 0.35, bounce: 0.4 }}
            className="inline-flex shrink-0"
        >
            {children}
        </motion.span>
    );
}

/**
 * An outlined icon that fades to its filled version while someone points at the link, button or menu item around it,
 * or reaches it with the keyboard. It stays filled when it is on: the current page, a chosen filter.
 */
export function FillIcon({
    outline: Outline,
    filled: Filled,
    on = false,
    ...props
}: {
    outline: ComponentType<IconProps>;
    filled: ComponentType<IconProps>;
    on?: boolean;
    className?: string;
    'data-icon'?: string;
}) {
    const icon = useRef<HTMLSpanElement>(null);
    const [hovered, setHovered] = useState(false);
    const [focused, setFocused] = useState(false);
    const full = on || hovered || focused;

    useEffect(() => {
        const control = icon.current?.closest<HTMLElement>('a, button, [role^=menuitem]');
        if (!control) return;
        const onFocus = () => setFocused(control.matches(':focus-visible'));
        const onBlur = () => setFocused(false);
        const stopHover = hover(control, () => {
            setHovered(true);
            return () => setHovered(false);
        });
        control.addEventListener('focus', onFocus);
        control.addEventListener('blur', onBlur);
        return () => {
            stopHover();
            control.removeEventListener('focus', onFocus);
            control.removeEventListener('blur', onBlur);
        };
    }, []);

    return (
        <span ref={icon} aria-hidden data-slot="fill-icon" {...props}>
            {/* The outline fades too, because it would show through the gaps of the filled icon. */}
            <motion.span initial={false} animate={{ opacity: full ? 0 : 1 }}>
                <Outline />
            </motion.span>
            <motion.span initial={false} animate={{ opacity: full ? 1 : 0 }}>
                <Filled />
            </motion.span>
        </span>
    );
}

/**
 * The box behind the active link of the sidebar. It slides from the last one, whose place in the list is in last.
 * Not a layoutId: Motion would count the page's scroll, which the sidebar doesn't follow.
 */
export function ActiveLink({ last }: { last: RefObject<number | null> }) {
    const [box, animate] = useAnimate<HTMLSpanElement>();

    useLayoutEffect(() => {
        const list = box.current.closest('[data-sidebar-nav]');
        if (!list) return;
        const top = box.current.getBoundingClientRect().top - list.getBoundingClientRect().top;
        const from = last.current ?? top;
        last.current = top;
        if (from !== top) animate(box.current, { y: [from - top, 0] }, slide);
    }, [box, animate, last]);

    return (
        <span
            ref={box}
            aria-hidden
            data-slot="sidebar-indicator"
            className="pointer-events-none absolute inset-0 -z-10"
        />
    );
}

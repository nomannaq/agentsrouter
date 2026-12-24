export type RevealOptions = {
    /** Milliseconds. 0 shows the content at once. */
    duration?: number;
    cellSize?: number;
    haloSize?: number;
    /** #RRGGBB, like the other colors. The background the content sits on. */
    coverColor?: string;
    accentColor?: string;
    secondaryColor?: string;
};

// An ordered 8×8 grid: it spreads the cells evenly, without random noise.
const BAYER = [
    0, 32, 8, 40, 2, 34, 10, 42, 48, 16, 56, 24, 50, 18, 58, 26, 12, 44, 4, 36, 14, 46, 6, 38, 60, 28, 52, 20, 62, 30,
    54, 22, 3, 35, 11, 43, 1, 33, 9, 41, 51, 19, 59, 27, 49, 17, 57, 25, 15, 47, 7, 39, 13, 45, 5, 37, 63, 31, 55, 23,
    61, 29, 53, 21,
] as const;
const IVORY = [238, 237, 230] as const;

const clamp = (x: number) => Math.min(1, Math.max(0, x));

const smooth = (from: number, to: number, x: number) => {
    const t = clamp((x - from) / (to - from));
    return t * t * (3 - 2 * t);
};

const rgb = (hex: string): [number, number, number] => {
    if (!/^#[0-9a-f]{6}$/i.test(hex)) throw new Error('Colors must be #RRGGBB.');
    const n = parseInt(hex.slice(1), 16);
    return [(n >> 16) & 255, (n >> 8) & 255, n & 255];
};

/**
 * Uncovers target in square cells, from left to right, with a short halo around it.
 * The canvas is its sibling in a relative wrapper that fits it, without padding.
 * Until it ends, target can't be used.
 */
export function createPixelReveal(
    target: HTMLElement,
    canvas: HTMLCanvasElement,
    {
        duration = 2200,
        cellSize = 5,
        haloSize = 100,
        coverColor = '#090909',
        accentColor = '#F4A073',
        secondaryColor = '#6173CF',
    }: RevealOptions = {},
) {
    const ctx = canvas.getContext('2d', { alpha: true });
    if (!ctx) return { play() {}, finish() {}, dispose() {} };

    const cell = Math.max(1, Math.round(cellSize));
    const pad = Math.ceil(Math.max(0, haloSize) / cell) * cell;
    const mask = rgb(coverColor);
    const accent = rgb(accentColor);
    const secondary = rgb(secondaryColor);
    const originalVisibility = target.style.visibility;
    const originalInert = target.inert;
    const motion = matchMedia('(prefers-reduced-motion: reduce)');
    let raf = 0;
    let progress = 1;
    let focused: HTMLElement | null = null;
    let width = 0;
    let height = 0;
    let buffer: ImageData;
    let thresholds: Float32Array;
    let halo: Float32Array;
    let inside: Uint8Array;
    let bayer: Float32Array;

    Object.assign(canvas.style, {
        position: 'absolute',
        left: `-${pad}px`,
        top: `-${pad}px`,
        zIndex: '1',
        pointerEvents: 'none',
        imageRendering: 'pixelated',
        display: 'none',
    });

    function resize() {
        const w = target.offsetWidth;
        const h = target.offsetHeight;
        width = Math.max(1, Math.ceil((w + 2 * pad) / cell));
        height = Math.max(1, Math.ceil((h + 2 * pad) / cell));
        canvas.width = width;
        canvas.height = height;
        canvas.style.width = `${width * cell}px`;
        canvas.style.height = `${height * cell}px`;
        buffer = ctx!.createImageData(width, height);
        thresholds = new Float32Array(width * height);
        halo = new Float32Array(width * height);
        inside = new Uint8Array(width * height);
        bayer = new Float32Array(width * height);
        for (let y = 0; y < height; y++) {
            for (let x = 0; x < width; x++) {
                const i = y * width + x;
                const px = (x + 0.5) * cell - pad;
                const py = (y + 0.5) * cell - pad;
                const dx = Math.max(-px, 0, px - w);
                const dy = Math.max(-py, 0, py - h);
                inside[i] = px >= 0 && px <= w + cell / 2 && py >= 0 && py <= h + cell / 2 ? 1 : 0;
                halo[i] = pad === 0 ? 0 : 1 - smooth(0, pad, Math.hypot(dx, dy));
                const u = clamp(px / Math.max(1, w));
                const v = clamp(py / Math.max(1, h));
                const wave = 0.18 * Math.sin(v * Math.PI * 2 + 0.8) + 0.06 * Math.sin((u + v) * Math.PI * 5);
                bayer[i] = (BAYER[(y % 8) * 8 + (x % 8)] + 0.5) / 64;
                thresholds[i] = clamp(0.19 + 0.42 * u + 0.1 * v + wave * 0.4 + 0.32 * (bayer[i] - 0.5));
            }
        }
    }

    function render(p: number) {
        progress = clamp(p);
        if (progress >= 1) {
            canvas.style.display = 'none';
            target.style.visibility = originalVisibility;
            target.inert = originalInert;
            // A field with autofocus lost it while inert. Someone may have moved on since.
            if (document.activeElement === document.body) focused?.focus({ preventScroll: true });
            focused = null;
            return;
        }
        canvas.style.display = 'block';
        target.style.visibility = progress === 0 ? 'hidden' : originalVisibility;
        target.inert = true;

        const t = smooth(0.08, 0.9, progress);
        const strength = smooth(0.02, 0.2, progress) * (1 - smooth(0.62, 0.99, progress));
        const data = buffer.data;
        for (let i = 0; i < width * height; i++) {
            let color: readonly number[] | undefined;
            if (inside[i] && t < thresholds[i]) {
                const edge = thresholds[i] - t < 0.065 && progress > 0.07 && bayer[i] < 0.48;
                color = edge ? accent : mask;
            } else if (!inside[i] && bayer[i] < halo[i] * strength * 0.34) {
                color = bayer[i] < 0.17 ? IVORY : i % width > width * 0.53 ? accent : secondary;
            }
            const j = 4 * i;
            if (color) {
                data[j] = color[0];
                data[j + 1] = color[1];
                data[j + 2] = color[2];
            }
            data[j + 3] = color ? 255 : 0;
        }
        ctx!.putImageData(buffer, 0, 0);
    }

    function finish() {
        cancelAnimationFrame(raf);
        render(1);
    }

    function play() {
        cancelAnimationFrame(raf);
        if (motion.matches || duration <= 0) {
            finish();
            return;
        }
        const active = document.activeElement;
        focused = active instanceof HTMLElement && target.contains(active) ? active : null;
        resize();
        render(0);
        const start = performance.now();
        const tick = (now: number) => {
            render((now - start) / duration);
            if (progress < 1) raf = requestAnimationFrame(tick);
        };
        raf = requestAnimationFrame(tick);
    }

    const observer = new ResizeObserver(() => {
        if (progress >= 1) return;
        resize();
        render(progress);
    });
    observer.observe(target);
    const onMotionChange = () => {
        if (motion.matches) finish();
    };
    motion.addEventListener('change', onMotionChange);

    return {
        play,
        finish,
        dispose() {
            finish();
            observer.disconnect();
            motion.removeEventListener('change', onMotionChange);
        },
    };
}

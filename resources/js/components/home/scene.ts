import ink from './ink.glsl?raw';
import scene from './scene.glsl?raw';

/** The end of the timeline in scene.glsl, in seconds. */
const END = 5;
/** When the labels of the key, the lock and the coins come up. */
const LABELS = [1.4, 2.4, 3.3];
/** Arrival (components/arrival.tsx) covers the page this long at first. */
const COVERED = 0.7;

/** From these widths the text stands beside the picture, and there is room for the pointers. As in banner.tsx. */
const BESIDE = 672;
const POINTERS = 960;

/** Where things are in a box of this size, in pixels: three columns with the text's place left out. */
export function layOut(width: number, height: number) {
    const beside = width >= BESIDE;
    const left = beside ? 284 : 24;
    const column = (width - left) / 3;
    const unit = Math.min(62, column / 4.2);
    // Below the headings, and in the middle of what is left when the things are small.
    const spare = Math.max(0, (height - 62 - 2.6 * unit) / 2 - 8);
    const middle = height - 14 - 1.71 * unit - spare;
    const pointers = width >= POINTERS;
    return {
        beside,
        pointers,
        unit,
        column,
        /** Where each column starts, and the middle of the thing in it. */
        columns: [0, 1, 2].map((i) => ({ left: left + column * i, middle: left + column * (i + 0.5) - 8 })),
        /** From the top. */
        middle,
        /** The top of the names. Without pointers in between, they stay close to the things. */
        names: pointers ? 20 : Math.max(20, middle - unit - 40),
    };
}

const corners = `#version 300 es
void main() { gl_Position = vec4(vec2(gl_VertexID % 2, gl_VertexID / 2) * 4. - 1., 0, 1); }`;

/**
 * Draws the key, the lock and the coins in box: once as they end up, or with play the whole way there. onLabels gets
 * how many of them have their labels. Returns how to stop. Without WebGL 2 there are only the labels.
 */
export function showScene(box: HTMLElement, play: boolean, onLabels: (count: number) => void) {
    const canvas = document.createElement('canvas');
    canvas.className = 'absolute inset-0 [image-rendering:pixelated]';
    canvas.ariaHidden = 'true';
    const gl = canvas.getContext('webgl2', { antialias: false });
    onLabels(play && gl ? 0 : LABELS.length);
    if (!gl) return () => {};
    box.append(canvas);

    let paint = prepare(gl);
    let time = play ? -COVERED : END;
    let last: number | undefined;
    let slow = 0;
    let labels = 0;
    let frame = 0;

    // One dot is one CSS pixel: larger ones turn a picture this small into noise.
    const draw = () => {
        const { clientWidth: width, clientHeight: height } = box;
        if (width === 0 || height === 0) return;
        if (canvas.width !== width || canvas.height !== height) {
            canvas.width = width;
            canvas.height = height;
        }
        paint(time);
    };

    const tick = (now: number) => {
        const passed = last === undefined ? 0 : now - last;
        // About 30 pictures a second are enough.
        if (last === undefined || passed > 30) {
            last = now;
            // On a device that can't keep up, go to the end instead of holding up the page.
            if (passed > 100) slow++;
            time = slow > 8 ? END : Math.min(END, time + Math.min(passed, 100) / 1000);
            draw();
            const count = LABELS.filter((at) => time >= at).length;
            if (count !== labels) {
                labels = count;
                onLabels(count);
            }
        }
        if (time < END) frame = requestAnimationFrame(tick);
    };

    // The timeline draws by itself. After it, only a new size, theme or context needs a new picture.
    const redraw = () => {
        if (time >= END) draw();
    };
    const size = new ResizeObserver(redraw);
    size.observe(box);
    const theme = new MutationObserver(redraw);
    theme.observe(document.documentElement, { attributeFilter: ['class'] });
    canvas.addEventListener('webglcontextlost', (event) => event.preventDefault());
    canvas.addEventListener('webglcontextrestored', () => {
        paint = prepare(gl);
        redraw();
    });
    if (play) frame = requestAnimationFrame(tick);

    return () => {
        cancelAnimationFrame(frame);
        size.disconnect();
        theme.disconnect();
        canvas.remove();
        gl.getExtension('WEBGL_lose_context')?.loseContext();
    };
}

function prepare(gl: WebGL2RenderingContext) {
    const programs = [scene, ink].map((source) => {
        const program = gl.createProgram();
        for (const [type, code] of [
            [gl.VERTEX_SHADER, corners],
            [gl.FRAGMENT_SHADER, source],
        ] as const) {
            const shader = gl.createShader(type)!;
            gl.shaderSource(shader, code);
            gl.compileShader(shader);
            gl.attachShader(program, shader);
        }
        gl.linkProgram(program);
        return program;
    });
    const target = gl.createFramebuffer();
    const textures = [gl.createTexture(), gl.createTexture()];
    let size = '';

    const resize = (width: number, height: number) => {
        gl.bindFramebuffer(gl.FRAMEBUFFER, target);
        textures.forEach((texture, i) => {
            gl.activeTexture(gl.TEXTURE0 + i);
            gl.bindTexture(gl.TEXTURE_2D, texture);
            gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA8, width, height, 0, gl.RGBA, gl.UNSIGNED_BYTE, null);
            gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.NEAREST);
            gl.framebufferTexture2D(gl.FRAMEBUFFER, gl.COLOR_ATTACHMENT0 + i, gl.TEXTURE_2D, texture, 0);
        });
        gl.drawBuffers([gl.COLOR_ATTACHMENT0, gl.COLOR_ATTACHMENT1]);
        gl.viewport(0, 0, width, height);
    };

    return (time: number) => {
        const { width, height } = gl.canvas;
        const { beside, unit, column, columns, middle } = layOut(width, height);
        if (size !== `${width} ${height}`) {
            size = `${width} ${height}`;
            resize(width, height);
        }
        const [first, second] = programs;
        const uniform = (program: WebGLProgram, name: string) => gl.getUniformLocation(program, name);

        gl.bindFramebuffer(gl.FRAMEBUFFER, target);
        gl.useProgram(first);
        gl.uniform2f(uniform(first, 'origin'), columns[0].middle, height - middle);
        gl.uniform1f(uniform(first, 'column'), column / unit);
        gl.uniform1f(uniform(first, 'scale'), unit);
        gl.uniform1f(uniform(first, 'time'), time);
        gl.drawArrays(gl.TRIANGLES, 0, 3);

        gl.bindFramebuffer(gl.FRAMEBUFFER, null);
        gl.useProgram(second);
        gl.uniform1i(uniform(second, 'surface'), 0);
        gl.uniform1i(uniform(second, 'normals'), 1);
        gl.uniform2f(uniform(second, 'size'), width, height);
        for (const name of ['foreground', 'card', 'success']) gl.uniform3fv(uniform(second, name), themeColor(name));
        gl.uniform1i(uniform(second, 'dark'), document.documentElement.classList.contains('dark') ? 1 : 0);
        gl.uniform1i(uniform(second, 'beside'), beside ? 1 : 0);
        gl.drawArrays(gl.TRIANGLES, 0, 3);
    };
}

/** The theme's colours are OKLCH. A 2D canvas turns one into the RGB that WebGL needs. */
function themeColor(name: string) {
    const pixel = new OffscreenCanvas(1, 1).getContext('2d')!;
    pixel.fillStyle = getComputedStyle(document.documentElement).getPropertyValue(`--${name}`);
    pixel.fillRect(0, 0, 1, 1);
    // Not data.map(), which would make bytes again: only 0 and 1.
    return Array.from(pixel.getImageData(0, 0, 1, 1).data.subarray(0, 3), (part) => part / 255);
}

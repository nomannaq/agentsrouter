/** One line of a tool's price. The lines that apply to a call add up. */
export type PriceLine = {
    name: string;
    amount_micro: number;
    when?: { param: string; in: string[] };
    units?: { param: string; free: number; per: number };
};

const number = new Intl.NumberFormat();

export function priceName(name: string) {
    const words = name.replaceAll('_', ' ');
    return words.charAt(0).toUpperCase() + words.slice(1);
}

/** When a line counts, in words. */
export function applies({ when, units }: PriceLine) {
    const parts = [];
    if (units) {
        parts.push(units.per === 1 ? 'for each' : `for every ${number.format(units.per)}, or part of it`);
        if (units.free > 0) parts.push(`after the first ${number.format(units.free)}`);
        parts.push(`up to your ${units.param}`);
    } else {
        parts.push('once per call');
    }
    if (when) parts.push(`when ${when.param} is ${when.in.join(' or ')}`);
    const text = parts.join(', ');
    return text.charAt(0).toUpperCase() + text.slice(1);
}

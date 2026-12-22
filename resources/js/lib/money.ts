export type Currency = 'USD' | 'EUR';

export const currencies: Currency[] = ['USD', 'EUR'];

// The server sends whole millionths. Splitting them as whole numbers keeps every
// digit, where dividing would round.
export function decimal(micro: number) {
    const amount = BigInt(micro);
    const digits = String(amount % 1_000_000n).padStart(6, '0');

    return `${amount / 1_000_000n}.${digits.slice(0, 2)}${digits.slice(2).replace(/0+$/, '')}`;
}

// At least two decimals, and up to six, so a price below a cent never shows as 0.00.
export function formatMoney(micro: number, currency: Currency) {
    return new Intl.NumberFormat(undefined, {
        style: 'currency',
        currency,
        minimumFractionDigits: 2,
        maximumFractionDigits: 6,
    }).format(decimal(micro) as Intl.StringNumericLiteral);
}

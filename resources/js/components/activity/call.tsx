import { StatusBadge } from '@/components/status-badge';
import { type Currency, formatMoney } from '@/lib/money';

export type Call = {
    id: number;
    created_at: string;
    /** Empty for a key that was deleted. */
    key_name: string;
    provider_id: string;
    provider_name: string;
    tool_name: string;
    succeeded: boolean;
    outcome:
        | 'completed'
        | 'timeout'
        | 'canceled'
        | 'unreachable'
        | 'too_large'
        | 'undecodable'
        | 'no_provider_key'
        | 'over_budget'
        | 'not_allowed'
        | 'site_not_allowed'
        | 'secret_in_input';
    /** The provider's HTTP status, or null when it never answered. */
    status: number | null;
    duration_ms: number;
    currency: Currency;
    maximum_micro: number;
    /** Null when the answer didn't say what the call cost. */
    actual_micro: number | null;
    /** Null for old calls whose price wasn't known. */
    counted_micro: number | null;
    /** Whether the result may have held instructions to the agent. */
    guard: 'clean' | 'flagged' | 'unscanned';
};

const reasons: Record<Exclude<Call['outcome'], 'completed'>, { short: string; long: string }> = {
    timeout: { short: 'Timed out', long: 'The provider didn’t answer in time.' },
    canceled: { short: 'Canceled', long: 'The agent stopped waiting before the answer arrived.' },
    unreachable: { short: 'Couldn’t reach provider', long: 'The connection to the provider failed.' },
    too_large: { short: 'Answer too large', long: 'The answer was larger than 10 MB, so it wasn’t passed on.' },
    undecodable: {
        short: 'Answer unreadable',
        long: 'The answer was compressed in a way we can’t read, so it wasn’t passed on.',
    },
    no_provider_key: {
        short: 'Not connected',
        long: 'There was no working key for this provider, or no account this agent or key may use, so the call wasn’t sent.',
    },
    over_budget: {
        short: 'Over budget',
        long: 'The most this call could cost didn’t fit in a monthly budget, so the call wasn’t sent.',
    },
    not_allowed: {
        short: 'Not allowed',
        long: 'This agent or key may not use this tool, so the call wasn’t sent. Change its tools under Keys & Agents. If it can read someone’s account, that person decides under Apps whether it may also send data out.',
    },
    site_not_allowed: {
        short: 'Site not allowed',
        long: 'This agent or key may send data only to certain sites, and this call went to another one or didn’t say clearly where. So it wasn’t sent. Owners and admins can change the sites under Keys & Agents.',
    },
    secret_in_input: {
        short: 'Secret in the input',
        long: 'The input held a secret, such as an API key, so the call wasn’t sent. Owners and admins see which kind, and where, under Security. They can turn this check off in Settings.',
    },
};

/** The id of a call's row, which its panel grows out of. */
export const callRowId = (id: number) => `call-${id}`;

/** We turned the call away ourselves, before sending it. */
export function refused({ outcome }: Call) {
    return ['no_provider_key', 'over_budget', 'not_allowed', 'site_not_allowed', 'secret_in_input'].includes(outcome);
}

const statusHelp: Record<number, string> = {
    400: 'The provider didn’t accept the arguments.',
    401: 'The provider rejected your key or sign-in. Check it under Tools.',
    402: 'The provider asks for payment. Check your balance or plan there.',
    403: 'The provider refused. Your plan there may not include this tool.',
    404: 'Providers usually send this when they find nothing for the arguments.',
    422: 'The provider didn’t accept the arguments.',
    429: 'You reached the provider’s own limit. Try again later.',
    503: 'The provider was unavailable. Try again later.',
};

/** Why a call failed, in a few words. Empty when it succeeded. */
export function failure({ succeeded, outcome, status }: Call) {
    if (succeeded) return '';
    return outcome === 'completed' ? `Provider error ${status}` : reasons[outcome].short;
}

/** Why a call failed, in a sentence. */
export function failureHelp({ succeeded, outcome, status }: Call) {
    if (succeeded) return '';
    if (outcome !== 'completed') return reasons[outcome].long;
    return statusHelp[status ?? 0] ?? 'The provider answered with an error, which was passed on to the agent.';
}

export function CallStatus({ call }: { call: Call }) {
    if (refused(call)) return <StatusBadge status="refused" />;
    return call.succeeded ? (
        <StatusBadge status="active" label="Success" />
    ) : (
        <StatusBadge status="declined" label="Failed" />
    );
}

/** What the call counted against budgets. */
export function countedPrice({ actual_micro, counted_micro, currency }: Call) {
    if (counted_micro == null) return 'Not known';
    const amount = formatMoney(counted_micro, currency);
    return actual_micro == null && counted_micro > 0 ? `Up to ${amount}` : amount;
}

const milliseconds = new Intl.NumberFormat(undefined, { style: 'unit', unit: 'millisecond' });
const seconds = new Intl.NumberFormat(undefined, { style: 'unit', unit: 'second', maximumFractionDigits: 1 });

/** How long the provider took. */
export function duration(call: Call) {
    const ms = call.duration_ms;
    if (refused(call)) return 'Not sent';
    return ms < 1000 ? milliseconds.format(ms) : seconds.format(ms / 1000);
}

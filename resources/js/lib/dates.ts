const dateTimeFormat = new Intl.DateTimeFormat(undefined, { dateStyle: 'medium', timeStyle: 'short' });
const exactFormat = new Intl.DateTimeFormat(undefined, { dateStyle: 'medium', timeStyle: 'long' });

/** A date and time from the server, in the person's own language and time zone. */
export function formatWhen(value: string) {
    return dateTimeFormat.format(new Date(value));
}

/** Like formatWhen, with the seconds and the time zone, to compare with other logs. */
export function formatExactly(value: string) {
    return exactFormat.format(new Date(value));
}

const dateTimeFormat = new Intl.DateTimeFormat(undefined, { dateStyle: 'medium', timeStyle: 'short' });
const dayFormat = new Intl.DateTimeFormat(undefined, { dateStyle: 'medium' });
const exactFormat = new Intl.DateTimeFormat(undefined, { dateStyle: 'medium', timeStyle: 'long' });

/** A date and time from the server, in the person's own language and time zone. */
export function formatWhen(value: string) {
    return dateTimeFormat.format(new Date(value));
}

/** Only the date, where the time doesn't matter and room is short. */
export function formatDay(value: string) {
    return dayFormat.format(new Date(value));
}

/** Like formatWhen, with the seconds and the time zone, to compare with other logs. */
export function formatExactly(value: string) {
    return exactFormat.format(new Date(value));
}

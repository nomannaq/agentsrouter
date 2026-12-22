const dateTimeFormat = new Intl.DateTimeFormat(undefined, { dateStyle: 'medium', timeStyle: 'short' });

/** A date and time from the server, in the person's own language and time zone. */
export function formatWhen(value: string) {
    return dateTimeFormat.format(new Date(value));
}

// Whether someone has just logged in or signed up, and hasn't seen Home since. It lives as long as the tab's page,
// so a reload forgets it.
let due = false;

export function expectWelcome() {
    due = true;
}

/** True once, on the first visit to Home after logging in. */
export function takeWelcome() {
    const taken = due;
    due = false;
    return taken;
}

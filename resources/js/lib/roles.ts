export function roleLabel(role: string) {
    if (role === 'owner' || role === 'admin' || role === 'member') {
        return role.charAt(0).toUpperCase() + role.slice(1);
    }

    return role;
}

export function rank(role: string) {
    if (role === 'owner') return 3;
    if (role === 'admin') return 2;
    if (role === 'member') return 1;

    return 0;
}

export function atLeast(actor: string, other: string) {
    return rank(actor) >= rank(other) && rank(other) > 0;
}

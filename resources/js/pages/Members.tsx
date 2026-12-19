import { Form, router, usePage } from '@inertiajs/react';
import { MenuDotsIcon, UserPlusIcon } from '@solar-icons/react/linear';
import { useState } from 'react';

import { FormField } from '@/components/form-field';
import {
    AlertDialog,
    AlertDialogAction,
    AlertDialogCancel,
    AlertDialogContent,
    AlertDialogDescription,
    AlertDialogFooter,
    AlertDialogHeader,
    AlertDialogTitle,
    AlertDialogTrigger,
} from '@/components/ui/alert-dialog';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { Label } from '@/components/ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Spinner } from '@/components/ui/spinner';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { atLeast, roleLabel } from '@/lib/roles';

type MemberRow = {
    user_id: number;
    name: string;
    email: string;
    role: string;
    joined_at: string;
};

type InvitationRow = {
    id: number;
    email: string;
    role: string;
    state: 'pending' | 'declined' | 'expired';
    expires_at: string;
    created_at: string;
    updated_at: string;
};

type Props = {
    members: MemberRow[];
    invitations: InvitationRow[];
    can_manage: boolean;
    my_role: string;
    my_user_id: number;
};

const roles = ['owner', 'admin', 'member'] as const;

const dateTimeFormat = new Intl.DateTimeFormat(undefined, { dateStyle: 'medium', timeStyle: 'short' });

function formatWhen(value: string) {
    return dateTimeFormat.format(new Date(value));
}

function canGrant(actor: string, target: string, next: string, owners: number) {
    if (next === target || !atLeast(actor, next) || !atLeast(actor, target)) {
        return false;
    }
    if (target === 'owner' && next !== 'owner' && owners < 2) {
        return false;
    }

    return true;
}

function canRemove(actor: string, target: string, owners: number) {
    if (!atLeast(actor, target)) {
        return false;
    }
    if (target === 'owner' && owners < 2) {
        return false;
    }

    return true;
}

export default function Members({ members, invitations, can_manage, my_role, my_user_id }: Props) {
    const { errors } = usePage().props;
    const [inviteOpen, setInviteOpen] = useState(false);
    const [pending, setPending] = useState<MemberRow | null>(null);
    const owners = members.filter((member) => member.role === 'owner').length;
    const roleOptions = roles.filter((option) => atLeast(my_role, option));
    const leaving = pending != null && pending.user_id === my_user_id;

    return (
        <>
            <div className="flex items-start justify-between gap-4">
                <p className="max-w-prose text-sm text-muted-foreground">
                    People in this organisation, and the invitations sent in the last 30 days.
                </p>
                {can_manage && (
                    <Dialog open={inviteOpen} onOpenChange={setInviteOpen}>
                        <DialogTrigger render={<Button />}>
                            <UserPlusIcon data-icon="inline-start" />
                            Invite
                        </DialogTrigger>
                        <DialogContent>
                            <DialogHeader>
                                <DialogTitle>Invite someone</DialogTitle>
                                <DialogDescription>
                                    They get an email with a link to join this organisation.
                                </DialogDescription>
                            </DialogHeader>
                            <Form
                                action="/members/invitations"
                                method="post"
                                className="grid gap-4"
                                onSuccess={() => setInviteOpen(false)}
                            >
                                {({ errors: formErrors, processing }) => (
                                    <>
                                        <FormField
                                            label="Email"
                                            name="email"
                                            type="email"
                                            required
                                            maxLength={255}
                                            autoFocus
                                            error={formErrors.email}
                                        />
                                        <div className="grid gap-2">
                                            <Label htmlFor="role">Role</Label>
                                            <Select name="role" defaultValue="member">
                                                <SelectTrigger id="role" className="w-full">
                                                    <SelectValue>{(value: string) => roleLabel(value)}</SelectValue>
                                                </SelectTrigger>
                                                <SelectContent>
                                                    {roleOptions.map((option) => (
                                                        <SelectItem key={option} value={option}>
                                                            {roleLabel(option)}
                                                        </SelectItem>
                                                    ))}
                                                </SelectContent>
                                            </Select>
                                            {formErrors.role && (
                                                <p className="text-sm text-destructive">{formErrors.role}</p>
                                            )}
                                        </div>
                                        <DialogFooter>
                                            <Button type="submit" disabled={processing}>
                                                {processing && <Spinner data-icon="inline-start" />}
                                                Send invitation
                                            </Button>
                                        </DialogFooter>
                                    </>
                                )}
                            </Form>
                        </DialogContent>
                    </Dialog>
                )}
            </div>
            {!inviteOpen && errors.email && <p className="text-sm text-destructive">{errors.email}</p>}
            {!inviteOpen && errors.role && <p className="text-sm text-destructive">{errors.role}</p>}
            <Table>
                <TableHeader>
                    <TableRow>
                        <TableHead>Name</TableHead>
                        <TableHead>Role</TableHead>
                        <TableHead>Joined</TableHead>
                        <TableHead>
                            <span className="sr-only">Actions</span>
                        </TableHead>
                    </TableRow>
                </TableHeader>
                <TableBody>
                    {members.map((member) => {
                        const mine = member.user_id === my_user_id;
                        const grants = can_manage
                            ? roles.filter((option) => canGrant(my_role, member.role, option, owners))
                            : [];
                        const canLeaveOrRemove = (mine || can_manage) && canRemove(my_role, member.role, owners);
                        const showMenu = grants.length > 0 || canLeaveOrRemove;

                        return (
                            <TableRow key={member.user_id}>
                                <TableCell>
                                    <div className="font-medium">{member.name}</div>
                                    <div className="text-muted-foreground">{member.email}</div>
                                </TableCell>
                                <TableCell>
                                    <Badge variant="secondary">{roleLabel(member.role)}</Badge>
                                </TableCell>
                                <TableCell>{formatWhen(member.joined_at)}</TableCell>
                                <TableCell className="text-right">
                                    {showMenu && (
                                        <DropdownMenu>
                                            <DropdownMenuTrigger
                                                render={
                                                    <Button
                                                        variant="ghost"
                                                        size="icon-sm"
                                                        aria-label={`Actions for ${member.name}`}
                                                    />
                                                }
                                            >
                                                <MenuDotsIcon />
                                            </DropdownMenuTrigger>
                                            <DropdownMenuContent align="end">
                                                {grants.map((option) => (
                                                    <DropdownMenuItem
                                                        key={option}
                                                        onClick={() =>
                                                            router.patch(
                                                                `/members/${member.user_id}`,
                                                                { role: option },
                                                                { preserveScroll: true },
                                                            )
                                                        }
                                                    >
                                                        Make {roleLabel(option)}
                                                    </DropdownMenuItem>
                                                ))}
                                                {grants.length > 0 && canLeaveOrRemove && <DropdownMenuSeparator />}
                                                {canLeaveOrRemove && (
                                                    <DropdownMenuItem
                                                        variant="destructive"
                                                        onClick={() => setPending(member)}
                                                    >
                                                        {mine ? 'Leave organisation' : 'Remove'}
                                                    </DropdownMenuItem>
                                                )}
                                            </DropdownMenuContent>
                                        </DropdownMenu>
                                    )}
                                </TableCell>
                            </TableRow>
                        );
                    })}
                </TableBody>
            </Table>
            {invitations.length > 0 && (
                <section className="grid gap-2">
                    <h2 className="text-sm font-medium">Invitations</h2>
                    <Table>
                        <TableHeader>
                            <TableRow>
                                <TableHead>Email</TableHead>
                                <TableHead>Role</TableHead>
                                <TableHead>Status</TableHead>
                                {can_manage && (
                                    <TableHead>
                                        <span className="sr-only">Actions</span>
                                    </TableHead>
                                )}
                            </TableRow>
                        </TableHeader>
                        <TableBody>
                            {invitations.map((invitation) => (
                                <TableRow key={invitation.id}>
                                    <TableCell>{invitation.email}</TableCell>
                                    <TableCell>
                                        <Badge variant="secondary">{roleLabel(invitation.role)}</Badge>
                                    </TableCell>
                                    <TableCell>
                                        <InvitationStatus invitation={invitation} />
                                    </TableCell>
                                    {can_manage && (
                                        <TableCell className="text-right">
                                            {invitation.state === 'pending' ? (
                                                <RevokeInvitation invitation={invitation} />
                                            ) : (
                                                <InviteAgain invitation={invitation} />
                                            )}
                                        </TableCell>
                                    )}
                                </TableRow>
                            ))}
                        </TableBody>
                    </Table>
                </section>
            )}
            <AlertDialog
                open={pending != null}
                onOpenChange={(open) => {
                    if (!open) setPending(null);
                }}
            >
                <AlertDialogContent>
                    <AlertDialogHeader>
                        <AlertDialogTitle>
                            {leaving ? 'Leave this organisation?' : `Remove ${pending?.name}?`}
                        </AlertDialogTitle>
                        <AlertDialogDescription>
                            {leaving
                                ? 'You will lose access to this organisation, and the API keys you created here will be revoked.'
                                : 'They will lose access, and the API keys they created in this organisation will be revoked.'}
                        </AlertDialogDescription>
                    </AlertDialogHeader>
                    <AlertDialogFooter>
                        <AlertDialogCancel>Cancel</AlertDialogCancel>
                        {pending && (
                            <Form action={`/members/${pending.user_id}`} method="delete">
                                {({ processing }) => (
                                    <AlertDialogAction type="submit" variant="destructive" disabled={processing}>
                                        {processing && <Spinner data-icon="inline-start" />}
                                        {leaving ? 'Leave organisation' : 'Remove'}
                                    </AlertDialogAction>
                                )}
                            </Form>
                        )}
                    </AlertDialogFooter>
                </AlertDialogContent>
            </AlertDialog>
        </>
    );
}

// Text and a badge, so the state never depends on colour alone.
function InvitationStatus({ invitation }: { invitation: InvitationRow }) {
    switch (invitation.state) {
        case 'pending':
            return (
                <div className="grid gap-1">
                    <Badge variant="secondary">Pending</Badge>
                    <span className="text-muted-foreground">Expires {formatWhen(invitation.expires_at)}</span>
                </div>
            );
        case 'declined':
            return (
                <div className="grid gap-1">
                    <Badge variant="outline">Declined</Badge>
                    <span className="text-muted-foreground">{formatWhen(invitation.updated_at)}</span>
                </div>
            );
        case 'expired':
            return (
                <div className="grid gap-1">
                    <Badge variant="outline">Expired</Badge>
                    <span className="text-muted-foreground">{formatWhen(invitation.expires_at)}</span>
                </div>
            );
    }
}

function RevokeInvitation({ invitation }: { invitation: InvitationRow }) {
    return (
        <AlertDialog>
            <AlertDialogTrigger render={<Button variant="ghost" size="sm" />}>Revoke</AlertDialogTrigger>
            <AlertDialogContent>
                <AlertDialogHeader>
                    <AlertDialogTitle>Revoke invitation?</AlertDialogTitle>
                    <AlertDialogDescription>
                        {invitation.email} will not be able to join with this invitation.
                    </AlertDialogDescription>
                </AlertDialogHeader>
                <AlertDialogFooter>
                    <AlertDialogCancel>Cancel</AlertDialogCancel>
                    <Form action={`/members/invitations/${invitation.id}`} method="delete">
                        {({ processing }) => (
                            <AlertDialogAction type="submit" variant="destructive" disabled={processing}>
                                {processing && <Spinner data-icon="inline-start" />}
                                Revoke
                            </AlertDialogAction>
                        )}
                    </Form>
                </AlertDialogFooter>
            </AlertDialogContent>
        </AlertDialog>
    );
}

// Sends a new invitation with the same email and role.
function InviteAgain({ invitation }: { invitation: InvitationRow }) {
    return (
        <Form action="/members/invitations" method="post" options={{ preserveScroll: true }}>
            {({ processing }) => (
                <>
                    <input type="hidden" name="email" value={invitation.email} />
                    <input type="hidden" name="role" value={invitation.role} />
                    <Button type="submit" variant="ghost" size="sm" disabled={processing}>
                        {processing && <Spinner data-icon="inline-start" />}
                        Invite again
                    </Button>
                </>
            )}
        </Form>
    );
}

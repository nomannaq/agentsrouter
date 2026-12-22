import { Popover } from '@base-ui/react/popover';
import { Form, router, usePage } from '@inertiajs/react';
import {
    CloseCircleIcon,
    LetterIcon,
    Logout2Icon,
    MenuDotsIcon,
    UserMinusIcon,
    UserPlusIcon,
} from '@solar-icons/react/linear';
import { useRef, useState, type ReactNode } from 'react';

import { FieldControl, FormField } from '@/components/form-field';
import { RoleBadge, RoleIcon, RoleLabel } from '@/components/role-label';
import { StatusBadge } from '@/components/status-badge';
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
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Spinner } from '@/components/ui/spinner';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { useIsMobile } from '@/hooks/use-mobile';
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

function PeopleTable({ children, actions = true }: { children: ReactNode; actions?: boolean }) {
    return (
        <Table className="min-w-[42rem] table-fixed">
            <colgroup>
                <col className="w-2/5" />
                <col className="w-28" />
                <col />
                {actions && <col className="w-32" />}
            </colgroup>
            {children}
        </Table>
    );
}

function InvitePopoverContent({ children }: { children: ReactNode }) {
    return (
        <Popover.Portal>
            <Popover.Positioner align="end" sideOffset={({ anchor }) => -anchor.height} className="z-40">
                <Popover.Popup
                    data-slot="invite-popover-content"
                    className="grid max-h-(--available-height) w-80 max-w-(--available-width) gap-4 overflow-auto bg-popover p-4 text-sm text-popover-foreground outline-none"
                >
                    {children}
                </Popover.Popup>
            </Popover.Positioner>
        </Popover.Portal>
    );
}

const inviteDialog = {
    Root: Dialog,
    Trigger: DialogTrigger,
    Content: DialogContent,
    Title: DialogTitle,
    Description: DialogDescription,
};

const invitePopover = {
    Root: Popover.Root,
    Trigger: Popover.Trigger,
    Content: InvitePopoverContent,
    Title: Popover.Title,
    Description: Popover.Description,
};

export default function Members({ members, invitations, can_manage, my_role, my_user_id }: Props) {
    const { errors } = usePage().props;
    const isMobile = useIsMobile();
    const [inviteMode, setInviteMode] = useState<'dialog' | 'popover' | null>(null);
    const inviteOpen = inviteMode !== null;
    const preferredInviteMode = isMobile ? 'dialog' : 'popover';
    const Invite = (inviteMode ?? preferredInviteMode) === 'dialog' ? inviteDialog : invitePopover;
    const inviteTrigger = useRef<HTMLButtonElement>(null);

    function setInviteOpen(open: boolean) {
        // Keep the form mounted if the viewport crosses the breakpoint while editing.
        if (!open && inviteMode !== null && inviteMode !== preferredInviteMode) {
            requestAnimationFrame(() => inviteTrigger.current?.focus());
        }
        setInviteMode(open ? preferredInviteMode : null);
    }

    const [pending, setPending] = useState<MemberRow | null>(null);
    const owners = members.filter((member) => member.role === 'owner').length;
    const roleOptions = roles.filter((option) => atLeast(my_role, option));
    const leaving = pending != null && pending.user_id === my_user_id;
    const MemberActionIcon = leaving ? Logout2Icon : UserMinusIcon;

    return (
        <>
            <div className="dashboard-toolbar">
                <p className="max-w-prose text-sm text-muted-foreground">
                    People in this workspace, and the invitations sent in the last 30 days.
                </p>
                {can_manage && (
                    <Invite.Root open={inviteOpen} onOpenChange={setInviteOpen}>
                        <Invite.Trigger render={<Button ref={inviteTrigger} />}>
                            <UserPlusIcon data-icon="inline-start" />
                            Invite
                        </Invite.Trigger>
                        <Invite.Content>
                            <DialogHeader>
                                <Invite.Title className="font-heading text-base leading-none font-medium">
                                    Invite someone
                                </Invite.Title>
                                <Invite.Description className="text-sm text-muted-foreground">
                                    They get an email with a link to join this workspace.
                                </Invite.Description>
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
                                        <FieldControl id="role" label="Role" error={formErrors.role}>
                                            <Select name="role" defaultValue="member">
                                                <SelectTrigger
                                                    id="role"
                                                    className="w-full"
                                                    aria-invalid={Boolean(formErrors.role)}
                                                    aria-describedby={formErrors.role ? 'role-error' : undefined}
                                                >
                                                    <SelectValue>
                                                        {(value: string) => <RoleLabel role={value} />}
                                                    </SelectValue>
                                                </SelectTrigger>
                                                <SelectContent>
                                                    {roleOptions.map((option) => (
                                                        <SelectItem key={option} value={option}>
                                                            <RoleLabel role={option} />
                                                        </SelectItem>
                                                    ))}
                                                </SelectContent>
                                            </Select>
                                        </FieldControl>
                                        <DialogFooter>
                                            <Button type="submit" disabled={processing}>
                                                {processing && <Spinner data-icon="inline-start" />}
                                                Send invitation
                                            </Button>
                                        </DialogFooter>
                                    </>
                                )}
                            </Form>
                        </Invite.Content>
                    </Invite.Root>
                )}
            </div>
            {!inviteOpen && errors.email && <p className="text-sm text-destructive">{errors.email}</p>}
            {!inviteOpen && errors.role && <p className="text-sm text-destructive">{errors.role}</p>}
            <PeopleTable>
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
                                <TableCell className="leading-5 wrap-anywhere whitespace-normal">
                                    <div className="font-medium">{member.name}</div>
                                    <div className="text-xs text-muted-foreground">{member.email}</div>
                                </TableCell>
                                <TableCell>
                                    <RoleBadge role={member.role} />
                                </TableCell>
                                <TableCell className="whitespace-normal">{formatWhen(member.joined_at)}</TableCell>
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
                                                        <RoleIcon role={option} />
                                                        Make {roleLabel(option)}
                                                    </DropdownMenuItem>
                                                ))}
                                                {grants.length > 0 && canLeaveOrRemove && <DropdownMenuSeparator />}
                                                {canLeaveOrRemove && (
                                                    <DropdownMenuItem
                                                        variant="destructive"
                                                        onClick={() => setPending(member)}
                                                    >
                                                        {mine ? <Logout2Icon /> : <UserMinusIcon />}
                                                        {mine ? 'Leave workspace' : 'Remove'}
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
            </PeopleTable>
            {invitations.length > 0 && (
                <section className="grid gap-2">
                    <h2 className="text-sm font-medium">Invitations</h2>
                    <PeopleTable actions={can_manage}>
                        <TableHeader>
                            <TableRow>
                                <TableHead>Email</TableHead>
                                <TableHead>Role</TableHead>
                                <TableHead>Date</TableHead>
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
                                    <TableCell className="whitespace-normal">
                                        <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
                                            <span className="min-w-0 wrap-anywhere">{invitation.email}</span>
                                            <StatusBadge status={invitation.state} />
                                        </div>
                                    </TableCell>
                                    <TableCell>
                                        <RoleBadge role={invitation.role} />
                                    </TableCell>
                                    <TableCell className="whitespace-normal text-muted-foreground">
                                        {invitation.state === 'pending' && 'Expires '}
                                        {formatWhen(
                                            invitation.state === 'declined'
                                                ? invitation.updated_at
                                                : invitation.expires_at,
                                        )}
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
                    </PeopleTable>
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
                            {leaving ? 'Leave this workspace?' : `Remove ${pending?.name}?`}
                        </AlertDialogTitle>
                        <AlertDialogDescription>
                            {leaving
                                ? 'You will lose access to this workspace, and the API keys you created and apps you connected here will stop working.'
                                : 'They will lose access, and the API keys they created and apps they connected in this workspace will stop working.'}
                        </AlertDialogDescription>
                    </AlertDialogHeader>
                    <AlertDialogFooter>
                        <AlertDialogCancel>Cancel</AlertDialogCancel>
                        {pending && (
                            <Form action={`/members/${pending.user_id}`} method="delete">
                                {({ processing }) => (
                                    <AlertDialogAction type="submit" variant="destructive" disabled={processing}>
                                        {processing ? (
                                            <Spinner data-icon="inline-start" />
                                        ) : (
                                            <MemberActionIcon data-icon="inline-start" />
                                        )}
                                        {leaving ? 'Leave workspace' : 'Remove'}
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
function RevokeInvitation({ invitation }: { invitation: InvitationRow }) {
    return (
        <AlertDialog>
            <AlertDialogTrigger render={<Button variant="ghost" size="sm" />}>
                <CloseCircleIcon data-icon="inline-start" />
                Revoke
            </AlertDialogTrigger>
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
                                {processing ? (
                                    <Spinner data-icon="inline-start" />
                                ) : (
                                    <CloseCircleIcon data-icon="inline-start" />
                                )}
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
                        {processing ? <Spinner data-icon="inline-start" /> : <LetterIcon data-icon="inline-start" />}
                        Invite again
                    </Button>
                </>
            )}
        </Form>
    );
}

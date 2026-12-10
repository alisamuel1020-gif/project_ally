'use client'

import { useState } from 'react'
import type { FormEvent } from 'react'
import { useRouter } from 'next/navigation'
import { toast } from 'sonner'
import {
  Loader2,
  Pencil,
  Trash2,
  LogOut,
  UserPlus,
  Shield,
  X,
} from 'lucide-react'

import { useWorkspaceStore } from '@/store/workspace'
import { useAuthStore } from '@/store/auth'

import {
  useMembers,
  useRenameWorkspace,
  useDeleteWorkspace,
  useLeaveWorkspace,
  useAddWorkspaceMember,
  useUpdateMemberRole,
  useRemoveMember,
} from '@/hooks/useWorkspaces'

import type { Member } from '@/types'
import { getInitials, formatDate } from '@/lib/utils'

import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'

import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'

const roleColors = {
  admin: 'bg-violet-900/40 text-violet-300 border-violet-700/40',
  member: 'bg-blue-900/40 text-blue-300 border-blue-700/40',
  viewer: 'bg-slate-800 text-slate-400 border-slate-700',
}

type WorkspaceAction = 'rename' | 'delete' | 'leave' | null

export default function SettingsPage() {
  const router = useRouter()

  const { currentWorkspace, setCurrentWorkspace, clearWorkspace } =
    useWorkspaceStore()

  const { user } = useAuthStore()

  const { data: members, isLoading: membersLoading } = useMembers(
    currentWorkspace?.id || ''
  )

  const renameWorkspace = useRenameWorkspace()
  const deleteWorkspace = useDeleteWorkspace()
  const leaveWorkspace = useLeaveWorkspace()
  const addWorkspaceMember = useAddWorkspaceMember()
  const updateMemberRole = useUpdateMemberRole()
  const removeMember = useRemoveMember()

  const [action, setAction] = useState<WorkspaceAction>(null)
  const [workspaceName, setWorkspaceName] = useState('')
  const [confirmationName, setConfirmationName] = useState('')

  const [memberEmail, setMemberEmail] = useState('')
  const [newMemberRole, setNewMemberRole] =
    useState<Member['role']>('member')

  const isOwner = !!(
    currentWorkspace?.owner_id &&
    user?.id === currentWorkspace.owner_id
  )

  const currentMember = members?.find(
    (member) => member.user_id === user?.id
  )

  const isAdmin = currentMember?.role === 'admin'
  const canManageWorkspace = isOwner || isAdmin

  const isPending =
    renameWorkspace.isPending ||
    deleteWorkspace.isPending ||
    leaveWorkspace.isPending

  const openRenameDialog = () => {
    if (!currentWorkspace) return

    setWorkspaceName(currentWorkspace.name)
    setAction('rename')
  }

  const closeDialog = (open: boolean) => {
    if (isPending) return

    if (!open) {
      setAction(null)
      setWorkspaceName('')
      setConfirmationName('')
    }
  }

  const handleRename = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()

    if (!currentWorkspace) return

    const name = workspaceName.trim()

    if (name.length < 2 || name.length > 100) {
      toast.error('Workspace name must be between 2 and 100 characters')
      return
    }

    try {
      const updatedWorkspace = await renameWorkspace.mutateAsync({
        workspaceId: currentWorkspace.id,
        name,
      })

      setCurrentWorkspace(updatedWorkspace)
      setAction(null)
      toast.success('Workspace renamed successfully')
    } catch {
      toast.error('Unable to rename workspace. Please try again.')
    }
  }

  const handleDelete = async () => {
    if (!currentWorkspace || confirmationName !== currentWorkspace.name) {
      return
    }

    try {
      await deleteWorkspace.mutateAsync(currentWorkspace.id)

      clearWorkspace()
      setAction(null)

      toast.success('Workspace deleted successfully')
      router.push('/dashboard')
    } catch {
      toast.error('Unable to delete workspace. Please try again.')
    }
  }

  const handleLeave = async () => {
    if (!currentWorkspace) return

    try {
      await leaveWorkspace.mutateAsync(currentWorkspace.id)

      clearWorkspace()
      setAction(null)

      toast.success('You have left the workspace')
      router.push('/dashboard')
    } catch {
      toast.error('Unable to leave workspace. Please try again.')
    }
  }

  const handleAddMember = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()

    if (!currentWorkspace) return

    const email = memberEmail.trim().toLowerCase()

    if (!email) {
      toast.error('Enter the registered email address')
      return
    }

    try {
      await addWorkspaceMember.mutateAsync({
        workspaceId: currentWorkspace.id,
        email,
        role: newMemberRole,
      })

      setMemberEmail('')
      setNewMemberRole('member')
      toast.success('Member added to workspace')
    } catch {
      toast.error(
        'Unable to add member. Check that the account exists and is not already a member.'
      )
    }
  }

  const handleRoleChange = async (
    member: Member,
    role: Member['role']
  ) => {
    if (!currentWorkspace || member.role === role) return

    try {
      await updateMemberRole.mutateAsync({
        workspaceId: currentWorkspace.id,
        userId: member.user_id,
        role,
      })

      toast.success(`${member.name}'s role updated`)
    } catch {
      toast.error('Unable to update member role')
    }
  }

  const handleRemoveMember = async (member: Member) => {
    if (!currentWorkspace) return

    const confirmed = window.confirm(
      `Remove ${member.name} from ${currentWorkspace.name}? They will lose access to this workspace.`
    )

    if (!confirmed) return

    try {
      await removeMember.mutateAsync({
        workspaceId: currentWorkspace.id,
        userId: member.user_id,
      })

      toast.success(`${member.name} removed from workspace`)
    } catch {
      toast.error('Unable to remove member')
    }
  }

  const canManageMember = (member: Member) => {
    if (!canManageWorkspace) return false

    // The workspace owner cannot be modified or removed.
    if (member.user_id === currentWorkspace?.owner_id) return false

    // Admins cannot manage other admins.
    if (member.role === 'admin' && !isOwner) return false

    return true
  }

  return (
    <div className="max-w-3xl p-8">
      <h1 className="mb-8 text-2xl font-semibold text-white">Settings</h1>

      {/* Profile */}
      <section className="mb-8">
        <h2 className="mb-4 text-xs font-medium uppercase tracking-wider text-slate-500">
          Your profile
        </h2>

        <div className="rounded-xl border border-slate-800 bg-slate-900 p-5">
          <div className="flex items-center gap-4">
            <Avatar className="h-12 w-12">
              <AvatarFallback className="bg-violet-700 text-sm font-medium text-white">
                {user ? getInitials(user.name) : 'U'}
              </AvatarFallback>
            </Avatar>

            <div>
              <p className="font-medium text-white">{user?.name}</p>
              <p className="text-sm text-slate-400">{user?.email}</p>
              <p className="mt-0.5 text-xs text-slate-500">
                Member since {user ? formatDate(user.created_at) : '—'}
              </p>
            </div>
          </div>
        </div>
      </section>

      {/* Workspace */}
      {currentWorkspace && (
        <section className="mb-8">
          <div className="mb-4 flex items-center justify-between">
            <h2 className="text-xs font-medium uppercase tracking-wider text-slate-500">
              Workspace
            </h2>

            {canManageWorkspace && (
              <Button
                variant="outline"
                size="sm"
                onClick={openRenameDialog}
              >
                <Pencil />
                Rename
              </Button>
            )}
          </div>

          <div className="space-y-4 rounded-xl border border-slate-800 bg-slate-900 p-5">
            <div className="flex justify-between gap-4 text-sm">
              <span className="text-slate-400">Name</span>
              <span className="text-right text-white">
                {currentWorkspace.name}
              </span>
            </div>

            <div className="flex justify-between gap-4 text-sm">
              <span className="text-slate-400">Slug</span>
              <span className="rounded bg-slate-800 px-2 py-0.5 font-mono text-xs text-slate-300">
                {currentWorkspace.slug}
              </span>
            </div>

            <div className="flex justify-between gap-4 text-sm">
              <span className="text-slate-400">Created</span>
              <span className="text-white">
                {formatDate(currentWorkspace.created_at)}
              </span>
            </div>

            <div className="flex justify-between gap-4 border-t border-slate-800 pt-3 text-sm">
              <span className="text-slate-400">Your role</span>
              <span className="capitalize text-violet-300">
                {isOwner ? 'Owner' : currentMember?.role || 'Loading'}
              </span>
            </div>
          </div>
        </section>
      )}

      {/* Workspace actions */}
      {currentWorkspace && (isOwner || currentMember) && (
        <section className="mb-8">
          <h2 className="mb-4 text-xs font-medium uppercase tracking-wider text-slate-500">
            Workspace actions
          </h2>

          <div className="space-y-4 rounded-xl border border-slate-800 bg-slate-900 p-5">
            {isOwner ? (
              <div className="flex flex-col justify-between gap-3 sm:flex-row sm:items-center">
                <div>
                  <p className="text-sm font-medium text-white">
                    Delete workspace
                  </p>
                  <p className="mt-1 text-xs text-slate-500">
                    Permanently delete this workspace and its associated data.
                  </p>
                </div>

                <Button
                  variant="destructive"
                  size="sm"
                  onClick={() => {
                    setConfirmationName('')
                    setAction('delete')
                  }}
                >
                  <Trash2 />
                  Delete workspace
                </Button>
              </div>
            ) : (
              <div className="flex flex-col justify-between gap-3 sm:flex-row sm:items-center">
                <div>
                  <p className="text-sm font-medium text-white">
                    Leave workspace
                  </p>
                  <p className="mt-1 text-xs text-slate-500">
                    You will lose access to this workspace and its projects.
                  </p>
                </div>

                <Button
                  variant="outline"
                  size="sm"
                  onClick={() => setAction('leave')}
                >
                  <LogOut />
                  Leave workspace
                </Button>
              </div>
            )}
          </div>
        </section>
      )}

      {/* Members */}
      {currentWorkspace && (
        <section id="members">
          <div className="mb-4 flex items-center justify-between">
            <h2 className="text-xs font-medium uppercase tracking-wider text-slate-500">
              Members ({members?.length ?? 0})
            </h2>

            {canManageWorkspace && (
              <span className="flex items-center gap-1 text-xs text-violet-300">
                <Shield className="h-3.5 w-3.5" />
                Management enabled
              </span>
            )}
          </div>

          {/* Add existing user */}
          {canManageWorkspace && (
            <form
              onSubmit={handleAddMember}
              className="mb-4 rounded-xl border border-slate-800 bg-slate-900 p-5"
            >
              <div className="mb-3">
                <h3 className="text-sm font-medium text-white">
                  Add an existing user
                </h3>
                <p className="mt-1 text-xs text-slate-500">
                  Enter the email address already registered with Ally.
                </p>
              </div>

              <div className="flex flex-col gap-3 sm:flex-row">
                <Input
                  type="email"
                  value={memberEmail}
                  onChange={(event) => setMemberEmail(event.target.value)}
                  placeholder="person@example.com"
                  required
                  className="min-w-0 flex-1 border-slate-700 bg-slate-800 text-white"
                  disabled={addWorkspaceMember.isPending}
                />

                <select
                  value={newMemberRole}
                  onChange={(event) =>
                    setNewMemberRole(event.target.value as Member['role'])
                  }
                  className="h-10 rounded-md border border-slate-700 bg-slate-800 px-3 text-sm text-white"
                  disabled={addWorkspaceMember.isPending}
                  aria-label="New member role"
                >
                  {isOwner && <option value="admin">Admin</option>}
                  <option value="member">Member</option>
                  <option value="viewer">Viewer</option>
                </select>

                <Button
                  type="submit"
                  disabled={
                    addWorkspaceMember.isPending || !memberEmail.trim()
                  }
                >
                  {addWorkspaceMember.isPending ? (
                    <Loader2 className="h-4 w-4 animate-spin" />
                  ) : (
                    <UserPlus className="h-4 w-4" />
                  )}
                  Add member
                </Button>
              </div>
            </form>
          )}

          {/* Member list */}
          <div className="overflow-hidden rounded-xl border border-slate-800 bg-slate-900">
            {membersLoading ? (
              <div className="flex items-center justify-center gap-2 p-6 text-sm text-slate-400">
                <Loader2 className="h-4 w-4 animate-spin" />
                Loading members...
              </div>
            ) : members && members.length > 0 ? (
              members.map((member, index) => {
                const canManage = canManageMember(member)
                const changingRole =
                  updateMemberRole.isPending &&
                  updateMemberRole.variables?.userId === member.user_id
                const removingMember =
                  removeMember.isPending &&
                  removeMember.variables?.userId === member.user_id

                return (
                  <div
                    key={member.id}
                    className={`flex flex-col gap-3 p-4 sm:flex-row sm:items-center ${
                      index < members.length - 1
                        ? 'border-b border-slate-800'
                        : ''
                    }`}
                  >
                    <Avatar className="h-8 w-8">
                      <AvatarFallback className="bg-slate-700 text-xs text-white">
                        {getInitials(member.name)}
                      </AvatarFallback>
                    </Avatar>

                    <div className="min-w-0 flex-1">
                      <p className="truncate text-sm font-medium text-white">
                        {member.name}
                        {member.user_id === user?.id && (
                          <span className="ml-2 text-xs text-slate-500">
                            You
                          </span>
                        )}
                        {member.user_id === currentWorkspace.owner_id && (
                          <span className="ml-2 text-xs text-amber-400">
                            Workspace owner
                          </span>
                        )}
                      </p>
                      <p className="truncate text-xs text-slate-500">
                        {member.email}
                      </p>
                    </div>

                    <div className="flex items-center gap-2">
                      {canManage ? (
                        <>
                          <select
                            value={member.role}
                            onChange={(event) =>
                              handleRoleChange(
                                member,
                                event.target.value as Member['role']
                              )
                            }
                            disabled={
                              changingRole ||
                              updateMemberRole.isPending ||
                              removeMember.isPending
                            }
                            aria-label={`Change ${member.name}'s role`}
                            className="h-8 rounded-md border border-slate-700 bg-slate-800 px-2 text-xs capitalize text-white disabled:opacity-50"
                          >
                            {isOwner && (
                              <option value="admin">Admin</option>
                            )}
                            <option value="member">Member</option>
                            <option value="viewer">Viewer</option>
                          </select>

                          <Button
                            type="button"
                            variant="ghost"
                            size="icon"
                            title={`Remove ${member.name}`}
                            aria-label={`Remove ${member.name}`}
                            disabled={
                              removingMember ||
                              removeMember.isPending ||
                              updateMemberRole.isPending
                            }
                            onClick={() => handleRemoveMember(member)}
                            className="h-8 w-8 text-slate-400 hover:bg-red-950/40 hover:text-red-400"
                          >
                            {removingMember ? (
                              <Loader2 className="h-4 w-4 animate-spin" />
                            ) : (
                              <X className="h-4 w-4" />
                            )}
                          </Button>
                        </>
                      ) : (
                        <span
                          className={`rounded-full border px-2 py-0.5 text-xs font-medium capitalize ${
                            roleColors[member.role]
                          }`}
                        >
                          {member.role}
                        </span>
                      )}
                    </div>
                  </div>
                )
              })
            ) : (
              <p className="p-6 text-center text-sm text-slate-500">
                No workspace members found.
              </p>
            )}
          </div>
        </section>
      )}

      {/* Workspace action dialogs */}
      <Dialog open={action !== null} onOpenChange={closeDialog}>
        <DialogContent className="border border-slate-800 bg-slate-900 text-white sm:max-w-md">
          {action === 'rename' && (
            <form onSubmit={handleRename}>
              <DialogHeader>
                <DialogTitle>Rename workspace</DialogTitle>
                <DialogDescription>
                  Choose a new name for this workspace. Its slug will remain
                  unchanged.
                </DialogDescription>
              </DialogHeader>

              <div className="py-4">
                <label
                  htmlFor="workspace-name"
                  className="mb-2 block text-sm text-slate-300"
                >
                  Workspace name
                </label>

                <Input
                  id="workspace-name"
                  value={workspaceName}
                  onChange={(event) => setWorkspaceName(event.target.value)}
                  minLength={2}
                  maxLength={100}
                  required
                  autoFocus
                  className="border-slate-700 bg-slate-800 text-white"
                />
              </div>

              <DialogFooter>
                <Button
                  type="button"
                  variant="outline"
                  onClick={() => closeDialog(false)}
                  disabled={isPending}
                >
                  Cancel
                </Button>

                <Button type="submit" disabled={isPending}>
                  {renameWorkspace.isPending && (
                    <Loader2 className="animate-spin" />
                  )}
                  Save changes
                </Button>
              </DialogFooter>
            </form>
          )}

          {action === 'delete' && (
            <>
              <DialogHeader>
                <DialogTitle className="text-red-400">
                  Delete workspace permanently?
                </DialogTitle>

                <DialogDescription>
                  This action cannot be undone. Deleting this workspace will
                  also delete its associated projects and dependent data.
                  Enter the workspace name below to confirm.
                </DialogDescription>
              </DialogHeader>

              <div className="py-4">
                <label
                  htmlFor="confirm-workspace-name"
                  className="mb-2 block text-sm text-slate-300"
                >
                  Type <strong>{currentWorkspace?.name}</strong> to confirm
                </label>

                <Input
                  id="confirm-workspace-name"
                  value={confirmationName}
                  onChange={(event) =>
                    setConfirmationName(event.target.value)
                  }
                  autoComplete="off"
                  className="border-slate-700 bg-slate-800 text-white"
                />
              </div>

              <DialogFooter>
                <Button
                  variant="outline"
                  onClick={() => closeDialog(false)}
                  disabled={isPending}
                >
                  Cancel
                </Button>

                <Button
                  variant="destructive"
                  onClick={handleDelete}
                  disabled={
                    isPending ||
                    confirmationName !== currentWorkspace?.name
                  }
                >
                  {deleteWorkspace.isPending && (
                    <Loader2 className="animate-spin" />
                  )}
                  Delete permanently
                </Button>
              </DialogFooter>
            </>
          )}

          {action === 'leave' && (
            <>
              <DialogHeader>
                <DialogTitle>Leave workspace?</DialogTitle>
                <DialogDescription>
                  You will lose access to {currentWorkspace?.name} and its
                  projects. You will need to be added again to regain access.
                </DialogDescription>
              </DialogHeader>

              <DialogFooter>
                <Button
                  variant="outline"
                  onClick={() => closeDialog(false)}
                  disabled={isPending}
                >
                  Cancel
                </Button>

                <Button
                  variant="destructive"
                  onClick={handleLeave}
                  disabled={isPending}
                >
                  {leaveWorkspace.isPending && (
                    <Loader2 className="animate-spin" />
                  )}
                  Leave workspace
                </Button>
              </DialogFooter>
            </>
          )}
        </DialogContent>
      </Dialog>
    </div>
  )
}

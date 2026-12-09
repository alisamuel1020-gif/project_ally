'use client'

import { useState } from 'react'
import type { FormEvent } from 'react'
import { useRouter } from 'next/navigation'
import { toast } from 'sonner'
import axios from 'axios'

import {
  Building2,
  Check,
  Loader2,
  Plus,
} from 'lucide-react'

import {
  useWorkspaces,
  useCreateWorkspace,
} from '@/hooks/useWorkspaces'

import { useWorkspaceStore } from '@/store/workspace'

import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'

import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'

import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'

// Generate a valid alphanumeric workspace slug.
function generateSlug(value: string) {
  return value
    .toLowerCase()
    .trim()
    .replace(/[^a-z0-9]/g, '')
}

export default function WorkspaceSwitcher() {
  const router = useRouter()

  // Fetch the user's workspaces.
  const {
    data: workspaces,
    isLoading,
    isError,
    refetch,
  } = useWorkspaces()

  // Workspace creation mutation.
  const createWorkspace = useCreateWorkspace()

  // Workspace store.
  const {
    currentWorkspace,
    setCurrentWorkspace,
  } = useWorkspaceStore()

  // Dialog and form state.
  const [isCreateOpen, setIsCreateOpen] = useState(false)
  const [workspaceName, setWorkspaceName] = useState('')
  const [workspaceSlug, setWorkspaceSlug] = useState('')

  // Reset workspace creation form.
  const resetForm = () => {
    setWorkspaceName('')
    setWorkspaceSlug('')
  }

  // Switch to another workspace.
  const handleWorkspaceSwitch = (workspace: NonNullable<typeof workspaces>[number]) => {
    if (currentWorkspace?.id === workspace.id) {
      return
    }

    setCurrentWorkspace(workspace)

    // Return to dashboard instead of staying on a previous project's page.
    router.push('/dashboard')
  }

  // Create a workspace.
  const handleCreateWorkspace = async (
    event: FormEvent<HTMLFormElement>
  ) => {
    event.preventDefault()

    const name = workspaceName.trim()
    const slug = workspaceSlug.trim().toLowerCase()

    // Validate workspace name.
    if (name.length < 2 || name.length > 100) {
      toast.error(
        'Workspace name must be between 2 and 100 characters'
      )
      return
    }

    // Validate workspace slug.
    if (!/^[a-z0-9]{2,50}$/.test(slug)) {
      toast.error(
        'Slug must contain 2–50 letters or numbers only'
      )
      return
    }

    try {
      const workspace = await createWorkspace.mutateAsync({
        name,
        slug,
      })

      // Automatically select the newly created workspace.
      setCurrentWorkspace(workspace)

      // Close and reset the form.
      setIsCreateOpen(false)
      resetForm()

      toast.success(
        `${workspace.name} workspace created successfully`
      )

      // Navigate to dashboard.
      router.push('/dashboard')
    } catch (error) {
      if (
        axios.isAxiosError(error) &&
        error.response?.status === 409
      ) {
        toast.error(
          'That workspace slug is already in use. Try another one.'
        )
      } else {
        toast.error(
          'Unable to create workspace. Please try again.'
        )
      }
    }
  }

  // Handle workspace dialog visibility.
  const handleDialogChange = (open: boolean) => {
    if (createWorkspace.isPending) {
      return
    }

    setIsCreateOpen(open)

    if (!open) {
      resetForm()
    }
  }

  return (
    <>
      {/* Workspace Switcher Dropdown */}
      <DropdownMenu>
        <DropdownMenuTrigger asChild>
          <button
            type="button"
            aria-label="Switch workspace"
            title={currentWorkspace?.name ?? 'Workspaces'}
            className="flex h-10 w-10 items-center justify-center rounded-lg bg-slate-800 text-violet-400 transition-colors hover:bg-slate-700"
          >
            <Building2 size={18} />
          </button>
        </DropdownMenuTrigger>

        <DropdownMenuContent
          side="right"
          align="start"
          className="ml-2 w-64 border-slate-700 bg-slate-900 p-2 text-white"
        >
          {/* Dropdown Header */}
          <div className="px-2 py-2">
            <p className="text-xs font-semibold uppercase tracking-wider text-slate-500">
              Workspaces
            </p>
          </div>

          {/* Loading State */}
          {isLoading && (
            <div className="flex items-center gap-2 px-2 py-3 text-sm text-slate-400">
              <Loader2 className="h-4 w-4 animate-spin" />
              Loading workspaces...
            </div>
          )}

          {/* Error State */}
          {isError && (
            <div className="px-2 py-3">
              <p className="text-sm text-red-400">
                Unable to load workspaces.
              </p>

              <Button
                variant="outline"
                size="sm"
                className="mt-2"
                onClick={() => refetch()}
              >
                Try Again
              </Button>
            </div>
          )}

          {/* Empty State */}
          {!isLoading &&
            !isError &&
            workspaces?.length === 0 && (
              <p className="px-2 py-3 text-sm text-slate-400">
                You haven&apos;t joined any workspaces yet.
              </p>
            )}

          {/* Workspace List */}
          {!isError &&
            workspaces?.map((workspace) => {
              const isActive =
                currentWorkspace?.id === workspace.id

              return (
                <DropdownMenuItem
                  key={workspace.id}
                  onSelect={() =>
                    handleWorkspaceSwitch(workspace)
                  }
                  className="flex cursor-pointer items-center justify-between rounded-md px-2 py-2 focus:bg-slate-800 focus:text-white"
                >
                  <div className="min-w-0">
                    <p className="truncate text-sm font-medium">
                      {workspace.name}
                    </p>

                    <p className="truncate text-xs text-slate-500">
                      {workspace.slug}
                    </p>
                  </div>

                  {isActive && (
                    <Check className="ml-2 h-4 w-4 shrink-0 text-violet-400" />
                  )}
                </DropdownMenuItem>
              )
            })}

          <DropdownMenuSeparator className="bg-slate-700" />

          {/* Create Workspace Action */}
          <DropdownMenuItem
            onSelect={() => setIsCreateOpen(true)}
            className="cursor-pointer rounded-md px-2 py-2 text-violet-400 focus:bg-slate-800 focus:text-violet-300"
          >
            <Plus className="mr-2 h-4 w-4" />
            Create workspace
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>

      {/* Create Workspace Dialog */}
      <Dialog
        open={isCreateOpen}
        onOpenChange={handleDialogChange}
      >
        <DialogContent className="border border-slate-800 bg-slate-900 text-white sm:max-w-md">
          <DialogHeader>
            <DialogTitle className="text-xl">
              Create a workspace
            </DialogTitle>

            <DialogDescription className="text-slate-400">
              Create a workspace for your projects and team.
            </DialogDescription>
          </DialogHeader>

          <form
            onSubmit={handleCreateWorkspace}
            className="space-y-5"
          >
            {/* Workspace Name */}
            <div className="space-y-2">
              <Label htmlFor="workspace-name">
                Workspace name
              </Label>

              <Input
                id="workspace-name"
                placeholder="e.g. Product Team"
                value={workspaceName}
                onChange={(event) => {
                  const value = event.target.value

                  setWorkspaceName(value)
                  setWorkspaceSlug(generateSlug(value))
                }}
                minLength={2}
                maxLength={100}
                required
                disabled={createWorkspace.isPending}
                className="border-slate-700 bg-slate-950 text-white placeholder:text-slate-500"
              />
            </div>

            {/* Workspace Slug */}
            <div className="space-y-2">
              <Label htmlFor="workspace-slug">
                Workspace slug
              </Label>

              <Input
                id="workspace-slug"
                placeholder="e.g. productteam"
                value={workspaceSlug}
                onChange={(event) =>
                  setWorkspaceSlug(
                    event.target.value
                      .toLowerCase()
                      .replace(/[^a-z0-9]/g, '')
                  )
                }
                minLength={2}
                maxLength={50}
                required
                disabled={createWorkspace.isPending}
                className="border-slate-700 bg-slate-950 text-white placeholder:text-slate-500"
              />

              <p className="text-xs text-slate-500">
                Letters and numbers only. You can edit the generated slug.
              </p>
            </div>

            {/* Dialog Actions */}
            <DialogFooter>
              <Button
                type="button"
                variant="outline"
                disabled={createWorkspace.isPending}
                onClick={() => handleDialogChange(false)}
              >
                Cancel
              </Button>

              <Button
                type="submit"
                disabled={createWorkspace.isPending}
                className="bg-violet-600 text-white hover:bg-violet-700"
              >
                {createWorkspace.isPending ? (
                  <>
                    <Loader2 className="h-4 w-4 animate-spin" />
                    Creating...
                  </>
                ) : (
                  'Create workspace'
                )}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>
    </>
  )
}
'use client'

import { useEffect, useState } from 'react'
import type { FormEvent } from 'react'
import Link from 'next/link'

import {
  FolderKanban,
  ArrowUpRight,
  BriefcaseBusiness,
  Layers,
  Plus,
  Loader2,
  AlertCircle,
  Trash2,
  Pencil,
  Archive,
  RotateCcw,
} from 'lucide-react'

import { toast } from 'sonner'

import type { Project } from '@/types'

import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { Label } from '@/components/ui/label'

import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'

import {
  useProjects,
  useCreateProject,
  useUpdateProject,
  useDeleteProject,
} from '@/hooks/useProjects'

import {
  useMembers,
  useWorkspaces,
} from '@/hooks/useWorkspaces'

import { useAuthStore } from '@/store/auth'
import { useWorkspaceStore } from '@/store/workspace'

export default function DashboardPage() {
  // Authentication
  const { user } = useAuthStore()

  // Workspace and project state
  const {
    currentWorkspace,
    currentProject,
    setCurrentWorkspace,
    setCurrentProject,
  } = useWorkspaceStore()

  // Project dialog state
  const [isCreateOpen, setIsCreateOpen] = useState(false)
  const [projectName, setProjectName] = useState('')
  const [projectDescription, setProjectDescription] = useState('')

  const [projectToEdit, setProjectToEdit] = useState<Project | null>(null)
  const [editProjectName, setEditProjectName] = useState('')
  const [editProjectDescription, setEditProjectDescription] = useState('')

  const [projectToChangeStatus, setProjectToChangeStatus] =
    useState<Project | null>(null)

  const [projectToDelete, setProjectToDelete] = useState<Project | null>(null)

  // Project mutations
  const createProject = useCreateProject()
  const updateProject = useUpdateProject()
  const deleteProject = useDeleteProject()

  // Fetch workspaces
  const {
    data: workspaces,
    isLoading: workspacesLoading,
    isError: workspacesError,
    refetch: refetchWorkspaces,
  } = useWorkspaces()

  // Restore a valid workspace or select the first available workspace.
  useEffect(() => {
    if (!workspaces) return

    const selectedWorkspace = workspaces.find(
      (workspace) => workspace.id === currentWorkspace?.id
    )

    if (selectedWorkspace) {
      if (selectedWorkspace !== currentWorkspace) {
        setCurrentWorkspace(selectedWorkspace)
      }

      return
    }

    if (workspaces.length > 0) {
      setCurrentWorkspace(workspaces[0])
    } else {
      setCurrentWorkspace(null)
      setCurrentProject(null)
    }
  }, [
    workspaces,
    currentWorkspace,
    setCurrentWorkspace,
    setCurrentProject,
  ])

  // Current workspace ID
  const workspaceId = currentWorkspace?.id ?? ''

  // Fetch workspace members to determine the current user's role.
  const {
    data: members,
    isLoading: membersLoading,
  } = useMembers(workspaceId)

  const currentMember = members?.find(
    (member) => member.user_id === user?.id
  )

  const isWorkspaceAdmin = currentMember?.role === 'admin'

  // Fetch projects belonging to the selected workspace.
  const {
    data: projects,
    isLoading: projectsLoading,
    isError: projectsError,
    refetch: refetchProjects,
  } = useProjects(workspaceId)

  // Restore a valid project or select the first available project.
  useEffect(() => {
    if (!projects) return

    const selectedProject = projects.find(
      (project) =>
        project.id === currentProject?.id &&
        project.workspace_id === workspaceId
    )

    if (selectedProject) {
      if (selectedProject !== currentProject) {
        setCurrentProject(selectedProject)
      }

      return
    }

    const firstProject =
      projects.find((project) => project.status === 'active') ??
      projects[0] ??
      null

    setCurrentProject(firstProject)
  }, [
    projects,
    workspaceId,
    currentProject,
    setCurrentProject,
  ])

  // Reset project creation form.
  const resetProjectForm = () => {
    setProjectName('')
    setProjectDescription('')
  }

  // Handle project creation dialog changes.
  const handleDialogChange = (open: boolean) => {
    setIsCreateOpen(open)

    if (!open && !createProject.isPending) {
      resetProjectForm()
    }
  }

  // Create a new project.
  const handleCreateProject = async (
    event: FormEvent<HTMLFormElement>
  ) => {
    event.preventDefault()

    const name = projectName.trim()
    const description = projectDescription.trim()

    if (!workspaceId) {
      toast.error('Please select a workspace first')
      return
    }

    if (name.length < 2 || name.length > 100) {
      toast.error('Project name must be between 2 and 100 characters')
      return
    }

    try {
      await createProject.mutateAsync({
        workspaceId,
        data: {
          name,
          description,
        },
      })

      toast.success('Project created successfully')

      resetProjectForm()
      setIsCreateOpen(false)
    } catch {
      toast.error('Failed to create project. Please try again.')
    }
  }

  // Open the project editing dialog.
  const openEditProject = (project: Project) => {
    setProjectToEdit(project)
    setEditProjectName(project.name)
    setEditProjectDescription(project.description ?? '')
  }

  // Update project details.
  const handleUpdateProject = async (
    event: FormEvent<HTMLFormElement>
  ) => {
    event.preventDefault()

    if (!projectToEdit || !workspaceId) return

    const name = editProjectName.trim()
    const description = editProjectDescription.trim()

    if (name.length < 2 || name.length > 100) {
      toast.error('Project name must be between 2 and 100 characters')
      return
    }

    try {
      const updatedProject = await updateProject.mutateAsync({
        projectId: projectToEdit.id,
        workspaceId,
        data: {
          name,
          description,
        },
      })

      if (currentProject?.id === updatedProject.id) {
        setCurrentProject(updatedProject)
      }

      toast.success('Project updated successfully')
      setProjectToEdit(null)
    } catch {
      toast.error('Failed to update project. Please try again.')
    }
  }

  // Archive or restore a project.
  const handleProjectStatusChange = async () => {
    if (!projectToChangeStatus || !workspaceId) return

    const project = projectToChangeStatus
    const newStatus =
      project.status === 'active' ? 'archived' : 'active'

    try {
      const updatedProject = await updateProject.mutateAsync({
        projectId: project.id,
        workspaceId,
        data: {
          status: newStatus,
        },
      })

      if (
        newStatus === 'archived' &&
        currentProject?.id === project.id
      ) {
        setCurrentProject(null)
      } else if (
        newStatus === 'active' &&
        currentProject?.id === project.id
      ) {
        setCurrentProject(updatedProject)
      }

      toast.success(
        newStatus === 'archived'
          ? 'Project archived successfully'
          : 'Project restored successfully'
      )

      setProjectToChangeStatus(null)
    } catch {
      toast.error(
        newStatus === 'archived'
          ? 'Failed to archive project. Please try again.'
          : 'Failed to restore project. Please try again.'
      )
    }
  }

  // Delete a project after confirmation.
  const handleDeleteProject = async () => {
    if (!projectToDelete || !workspaceId) return

    try {
      await deleteProject.mutateAsync({
        projectId: projectToDelete.id,
        workspaceId,
      })

      if (currentProject?.id === projectToDelete.id) {
        setCurrentProject(null)
      }

      toast.success('Project deleted successfully')
      setProjectToDelete(null)
    } catch {
      toast.error('Failed to delete project. Please try again.')
    }
  }

  // Loading state
  if (workspacesLoading) {
    return (
      <div className="flex min-h-screen items-center justify-center bg-slate-950">
        <Loader2 className="h-7 w-7 animate-spin text-violet-500" />
      </div>
    )
  }

  // Workspace error state
  if (workspacesError) {
    return (
      <div className="min-h-screen bg-slate-950 p-8 text-white">
        <div className="mx-auto max-w-3xl rounded-xl border border-red-500/20 bg-red-500/5 p-6">
          <AlertCircle className="mb-3 h-7 w-7 text-red-400" />

          <h2 className="text-lg font-semibold">
            Unable to load workspaces
          </h2>

          <p className="mt-2 text-sm text-slate-400">
            Something went wrong while retrieving your workspaces.
            Check your connection and try again.
          </p>

          <Button
            variant="outline"
            className="mt-5"
            onClick={() => refetchWorkspaces()}
          >
            Try Again
          </Button>
        </div>
      </div>
    )
  }

  // Empty workspace state
  if (!workspaces || workspaces.length === 0) {
    return (
      <div className="min-h-screen bg-slate-950 p-8 text-white">
        <div className="mx-auto max-w-3xl py-20 text-center">
          <div className="mx-auto mb-5 flex h-16 w-16 items-center justify-center rounded-2xl bg-violet-500/10">
            <BriefcaseBusiness className="h-8 w-8 text-violet-400" />
          </div>

          <h1 className="text-2xl font-semibold">
            Welcome to Ally{user?.name ? `, ${user.name}` : ''}
          </h1>

          <p className="mt-3 text-slate-400">
            You don&apos;t have a workspace yet. A workspace is where
            your projects, issues, and team activities will live.
          </p>

          <p className="mt-5 text-sm text-slate-400">
            Select the workspace icon below the Ally logo in the sidebar
            to create your first workspace.
          </p>
        </div>
      </div>
    )
  }

  return (
    <div className="min-h-screen bg-slate-950 px-6 py-8 text-white md:px-10">
      <div className="mx-auto max-w-7xl">

        {/* Dashboard Header */}
        <header className="mb-10 flex flex-col justify-between gap-5 sm:flex-row sm:items-center">
          <div>
            <p className="mb-2 text-sm text-slate-400">
              Workspace overview
            </p>

            <h1 className="text-3xl font-bold tracking-tight">
              Welcome back{user?.name ? `, ${user.name}` : ''}
            </h1>

            <p className="mt-2 text-sm text-slate-400">
              Here&apos;s what&apos;s happening with your projects.
            </p>
          </div>

          <div className="flex items-center gap-2 rounded-lg border border-slate-800 bg-slate-900 px-4 py-2">
            <BriefcaseBusiness className="h-4 w-4 text-violet-400" />

            <span className="text-sm text-slate-300">
              {currentWorkspace?.name ?? 'Loading workspace...'}
            </span>
          </div>
        </header>

        {/* Dashboard Statistics */}
        <section className="mb-10 grid gap-4 sm:grid-cols-2">

          {/* Workspace Count */}
          <div className="rounded-xl border border-slate-800 bg-slate-900 p-5">
            <div className="mb-4 flex items-center justify-between">
              <span className="text-sm text-slate-400">
                Total Workspaces
              </span>

              <BriefcaseBusiness className="h-5 w-5 text-violet-400" />
            </div>

            <p className="text-3xl font-bold">
              {workspaces.length}
            </p>
          </div>

          {/* Project Count */}
          <div className="rounded-xl border border-slate-800 bg-slate-900 p-5">
            <div className="mb-4 flex items-center justify-between">
              <span className="text-sm text-slate-400">
                Total Projects
              </span>

              <FolderKanban className="h-5 w-5 text-blue-400" />
            </div>

            <p className="text-3xl font-bold">
              {projectsLoading ? '...' : projects?.length ?? 0}
            </p>
          </div>

        </section>

        {/* Projects Section */}
        <section>

          {/* Projects Header */}
          <div className="mb-5 flex items-center justify-between">
            <div>
              <h2 className="text-xl font-semibold">
                Your Projects
              </h2>

              <p className="mt-1 text-sm text-slate-400">
                Projects in {currentWorkspace?.name ?? 'your workspace'}
              </p>
            </div>

            <Button
              variant="outline"
              size="sm"
              onClick={() => setIsCreateOpen(true)}
            >
              <Plus className="h-4 w-4" />
              New Project
            </Button>
          </div>

          {/* Projects Loading */}
          {projectsLoading && (
            <div className="flex items-center gap-2 py-10 text-slate-400">
              <Loader2 className="h-5 w-5 animate-spin" />
              Loading projects...
            </div>
          )}

          {/* Projects Error */}
          {projectsError && (
            <div className="rounded-xl border border-red-500/20 bg-red-500/5 p-5">
              <p className="text-sm text-red-400">
                Unable to load projects. Please try again.
              </p>

              <Button
                variant="outline"
                size="sm"
                className="mt-4"
                onClick={() => refetchProjects()}
              >
                Try Again
              </Button>
            </div>
          )}

          {/* Empty Projects */}
          {!projectsLoading &&
            !projectsError &&
            projects?.length === 0 && (
              <div className="rounded-xl border border-dashed border-slate-700 bg-slate-900/50 px-6 py-14 text-center">
                <Layers className="mx-auto mb-4 h-9 w-9 text-slate-500" />

                <h3 className="text-lg font-medium">
                  No projects yet
                </h3>

                <p className="mt-2 text-sm text-slate-400">
                  Your workspace doesn&apos;t have any projects.
                  Create your first project to get started.
                </p>

                <Button
                  className="mt-5 bg-violet-600 text-white hover:bg-violet-700"
                  onClick={() => setIsCreateOpen(true)}
                >
                  <Plus className="h-4 w-4" />
                  Create Your First Project
                </Button>
              </div>
            )}

          {/* Projects Grid */}
          {!projectsLoading &&
            !projectsError &&
            projects &&
            projects.length > 0 && (
              <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
                {projects.map((project) => (
                  <div
                    key={project.id}
                    className="group rounded-xl border border-slate-800 bg-slate-900 p-5 transition-all hover:border-violet-500/50 hover:bg-slate-900/80"
                  >
                    <div className="mb-5 flex items-start justify-between">
                      <div className="flex h-10 w-10 items-center justify-center rounded-lg bg-violet-500/10">
                        <FolderKanban className="h-5 w-5 text-violet-400" />
                      </div>

                      {isWorkspaceAdmin && !membersLoading && (
                        <div className="flex items-center gap-1">
                          <button
                            type="button"
                            onClick={() => openEditProject(project)}
                            aria-label={`Edit ${project.name}`}
                            title="Edit project"
                            className="rounded-md p-2 text-slate-500 transition-colors hover:bg-violet-500/10 hover:text-violet-400"
                          >
                            <Pencil className="h-4 w-4" />
                          </button>

                          <button
                            type="button"
                            onClick={() => setProjectToChangeStatus(project)}
                            aria-label={
                              project.status === 'active'
                                ? `Archive ${project.name}`
                                : `Restore ${project.name}`
                            }
                            title={
                              project.status === 'active'
                                ? 'Archive project'
                                : 'Restore project'
                            }
                            className="rounded-md p-2 text-slate-500 transition-colors hover:bg-amber-500/10 hover:text-amber-400"
                          >
                            {project.status === 'active' ? (
                              <Archive className="h-4 w-4" />
                            ) : (
                              <RotateCcw className="h-4 w-4" />
                            )}
                          </button>

                          <button
                            type="button"
                            onClick={() => setProjectToDelete(project)}
                            aria-label={`Delete ${project.name}`}
                            title="Delete project"
                            className="rounded-md p-2 text-slate-500 transition-colors hover:bg-red-500/10 hover:text-red-400"
                          >
                            <Trash2 className="h-4 w-4" />
                          </button>
                        </div>
                      )}
                    </div>

                    <Link
                      href={`/projects/${project.id}/board`}
                      onClick={() => setCurrentProject(project)}
                      className="block"
                    >
                      <h3 className="text-base font-semibold text-white">
                        {project.name}
                      </h3>

                      <p className="mt-2 line-clamp-2 min-h-10 text-sm text-slate-400">
                        {project.description || 'No description provided.'}
                      </p>

                      <div className="mt-5 flex items-center justify-between border-t border-slate-800 pt-4">
                        <Badge
                          variant={
                            project.status === 'active'
                              ? 'default'
                              : 'secondary'
                          }
                          className={
                            project.status === 'active'
                              ? 'bg-emerald-500/10 text-emerald-400'
                              : ''
                          }
                        >
                          {project.status}
                        </Badge>

                        <span className="flex items-center gap-1 text-xs text-slate-500">
                          Open project
                          <ArrowUpRight className="h-3 w-3" />
                        </span>
                      </div>
                    </Link>
                  </div>
                ))}
              </div>
            )}

        </section>

        {/* Create Project Dialog */}
        <Dialog
          open={isCreateOpen}
          onOpenChange={handleDialogChange}
        >
          <DialogContent className="border border-slate-800 bg-slate-900 text-white sm:max-w-md">

            <DialogHeader>
              <DialogTitle className="text-xl">
                Create a new project
              </DialogTitle>

              <DialogDescription className="text-slate-400">
                Give your project a name and an optional description.
              </DialogDescription>
            </DialogHeader>

            <form
              onSubmit={handleCreateProject}
              className="space-y-5"
            >

              <div className="space-y-2">
                <Label htmlFor="project-name">
                  Project Name
                </Label>

                <Input
                  id="project-name"
                  placeholder="e.g. Website Redesign"
                  value={projectName}
                  onChange={(event) =>
                    setProjectName(event.target.value)
                  }
                  minLength={2}
                  maxLength={100}
                  required
                  disabled={createProject.isPending}
                  className="border-slate-700 bg-slate-950 text-white placeholder:text-slate-500"
                />
              </div>

              <div className="space-y-2">
                <Label htmlFor="project-description">
                  Description

                  <span className="ml-2 text-xs text-slate-500">
                    Optional
                  </span>
                </Label>

                <Textarea
                  id="project-description"
                  placeholder="What is this project about?"
                  value={projectDescription}
                  onChange={(event) =>
                    setProjectDescription(event.target.value)
                  }
                  rows={4}
                  disabled={createProject.isPending}
                  className="resize-none border-slate-700 bg-slate-950 text-white placeholder:text-slate-500"
                />
              </div>

              <DialogFooter className="border-slate-800">
                <Button
                  type="button"
                  variant="outline"
                  disabled={createProject.isPending}
                  onClick={() => handleDialogChange(false)}
                >
                  Cancel
                </Button>

                <Button
                  type="submit"
                  disabled={createProject.isPending}
                  className="bg-violet-600 text-white hover:bg-violet-700"
                >
                  {createProject.isPending ? (
                    <>
                      <Loader2 className="h-4 w-4 animate-spin" />
                      Creating...
                    </>
                  ) : (
                    'Create Project'
                  )}
                </Button>
              </DialogFooter>

            </form>
          </DialogContent>
        </Dialog>

        {/* Edit Project Dialog */}
        <Dialog
          open={!!projectToEdit}
          onOpenChange={(open) => {
            if (!open && !updateProject.isPending) {
              setProjectToEdit(null)
            }
          }}
        >
          <DialogContent className="border border-slate-800 bg-slate-900 text-white sm:max-w-md">
            <DialogHeader>
              <DialogTitle className="text-xl">
                Edit project
              </DialogTitle>

              <DialogDescription className="text-slate-400">
                Update your project name and description.
              </DialogDescription>
            </DialogHeader>

            <form
              onSubmit={handleUpdateProject}
              className="space-y-5"
            >
              <div className="space-y-2">
                <Label htmlFor="edit-project-name">
                  Project Name
                </Label>

                <Input
                  id="edit-project-name"
                  value={editProjectName}
                  onChange={(event) =>
                    setEditProjectName(event.target.value)
                  }
                  minLength={2}
                  maxLength={100}
                  required
                  disabled={updateProject.isPending}
                  className="border-slate-700 bg-slate-950 text-white"
                />
              </div>

              <div className="space-y-2">
                <Label htmlFor="edit-project-description">
                  Description
                  <span className="ml-2 text-xs text-slate-500">
                    Optional
                  </span>
                </Label>

                <Textarea
                  id="edit-project-description"
                  value={editProjectDescription}
                  onChange={(event) =>
                    setEditProjectDescription(event.target.value)
                  }
                  rows={4}
                  disabled={updateProject.isPending}
                  className="resize-none border-slate-700 bg-slate-950 text-white"
                />
              </div>

              <DialogFooter>
                <Button
                  type="button"
                  variant="outline"
                  disabled={updateProject.isPending}
                  onClick={() => setProjectToEdit(null)}
                >
                  Cancel
                </Button>

                <Button
                  type="submit"
                  disabled={updateProject.isPending}
                  className="bg-violet-600 text-white hover:bg-violet-700"
                >
                  {updateProject.isPending ? (
                    <>
                      <Loader2 className="h-4 w-4 animate-spin" />
                      Saving...
                    </>
                  ) : (
                    'Save Changes'
                  )}
                </Button>
              </DialogFooter>
            </form>
          </DialogContent>
        </Dialog>

        {/* Archive / Restore Confirmation Dialog */}
        <Dialog
          open={!!projectToChangeStatus}
          onOpenChange={(open) => {
            if (!open && !updateProject.isPending) {
              setProjectToChangeStatus(null)
            }
          }}
        >
          <DialogContent className="border border-slate-800 bg-slate-900 text-white sm:max-w-md">
            <DialogHeader>
              <DialogTitle className="flex items-center gap-2 text-xl">
                {projectToChangeStatus?.status === 'active' ? (
                  <Archive className="h-5 w-5 text-amber-400" />
                ) : (
                  <RotateCcw className="h-5 w-5 text-emerald-400" />
                )}

                {projectToChangeStatus?.status === 'active'
                  ? 'Archive project?'
                  : 'Restore project?'}
              </DialogTitle>

              <DialogDescription className="pt-2 text-slate-400">
                {projectToChangeStatus?.status === 'active' ? (
                  <>
                    Are you sure you want to archive{' '}
                    <span className="font-semibold text-white">
                      {projectToChangeStatus?.name}
                    </span>
                    ? You can restore it later.
                  </>
                ) : (
                  <>
                    Are you sure you want to restore{' '}
                    <span className="font-semibold text-white">
                      {projectToChangeStatus?.name}
                    </span>
                    ? It will become active again.
                  </>
                )}
              </DialogDescription>
            </DialogHeader>

            <DialogFooter>
              <Button
                type="button"
                variant="outline"
                disabled={updateProject.isPending}
                onClick={() => setProjectToChangeStatus(null)}
              >
                Cancel
              </Button>

              <Button
                type="button"
                disabled={updateProject.isPending}
                onClick={handleProjectStatusChange}
                className={
                  projectToChangeStatus?.status === 'active'
                    ? 'bg-amber-600 text-white hover:bg-amber-700'
                    : 'bg-emerald-600 text-white hover:bg-emerald-700'
                }
              >
                {updateProject.isPending ? (
                  <>
                    <Loader2 className="h-4 w-4 animate-spin" />
                    Processing...
                  </>
                ) : projectToChangeStatus?.status === 'active' ? (
                  'Archive Project'
                ) : (
                  'Restore Project'
                )}
              </Button>
            </DialogFooter>
          </DialogContent>
        </Dialog>

        {/* Delete Project Confirmation Dialog */}
        <Dialog
          open={!!projectToDelete}
          onOpenChange={(open) => {
            if (!open && !deleteProject.isPending) {
              setProjectToDelete(null)
            }
          }}
        >
          <DialogContent className="border border-slate-800 bg-slate-900 text-white sm:max-w-md">
            <DialogHeader>
              <DialogTitle className="flex items-center gap-2 text-xl">
                <Trash2 className="h-5 w-5 text-red-400" />
                Delete project?
              </DialogTitle>

              <DialogDescription className="pt-2 text-slate-400">
                Are you sure you want to delete{' '}
                <span className="font-semibold text-white">
                  {projectToDelete?.name}
                </span>
                ? This action cannot be undone.
              </DialogDescription>
            </DialogHeader>

            <div className="rounded-lg border border-red-500/20 bg-red-500/5 p-4">
              <p className="text-sm text-red-300">
                Warning: Deleting this project will permanently delete
                its associated issues, sprints, comments, and related
                records.
              </p>
            </div>

            <DialogFooter>
              <Button
                type="button"
                variant="outline"
                disabled={deleteProject.isPending}
                onClick={() => setProjectToDelete(null)}
              >
                Cancel
              </Button>

              <Button
                type="button"
                disabled={deleteProject.isPending}
                onClick={handleDeleteProject}
                className="bg-red-600 text-white hover:bg-red-700"
              >
                {deleteProject.isPending ? (
                  <>
                    <Loader2 className="h-4 w-4 animate-spin" />
                    Deleting...
                  </>
                ) : (
                  <>
                    <Trash2 className="h-4 w-4" />
                    Delete Project
                  </>
                )}
              </Button>
            </DialogFooter>
          </DialogContent>
        </Dialog>

      </div>
    </div>
  )
}

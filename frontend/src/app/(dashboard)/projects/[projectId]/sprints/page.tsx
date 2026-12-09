'use client'

import { useState } from 'react'
import { useParams } from 'next/navigation'
import {
  useSprints,
  useCreateSprint,
  useUpdateSprint,
  useAddIssueToSprint,
  useRemoveIssueFromSprint,
} from '@/hooks/useSprints'
import { useIssues } from '@/hooks/useIssues'
import { useWorkspaceStore } from '@/store/workspace'
import { Sprint } from '@/types'
import { formatDate, cn } from '@/lib/utils'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from '@/components/ui/dialog'
import { toast } from 'sonner'
import {
  Plus,
  Play,
  CheckCircle2,
  Clock,
  X,
} from 'lucide-react'

const sprintStatusConfig = {
  planned: {
    label: 'Planned',
    color: 'text-slate-400',
    bg: 'bg-slate-800',
    icon: Clock,
  },
  active: {
    label: 'Active',
    color: 'text-violet-400',
    bg: 'bg-violet-900/30',
    icon: Play,
  },
  completed: {
    label: 'Completed',
    color: 'text-emerald-400',
    bg: 'bg-emerald-900/30',
    icon: CheckCircle2,
  },
}

export default function SprintsPage() {
  const { projectId } = useParams<{ projectId: string }>()
  const { currentProject } = useWorkspaceStore()

  const { data: sprints, isLoading, isError } = useSprints(projectId)
  const {
    data: issuesData,
    isLoading: issuesLoading,
  } = useIssues(projectId, { page_size: 100 })

  const createSprint = useCreateSprint()
  const updateSprint = useUpdateSprint()
  const addIssue = useAddIssueToSprint()
  const removeIssue = useRemoveIssueFromSprint()

  const [open, setOpen] = useState(false)
  const [form, setForm] = useState({
    name: '',
    goal: '',
    start_date: '',
    end_date: '',
  })
  const [selectedIssues, setSelectedIssues] = useState<
    Record<string, string>
  >({})

  const issues = issuesData?.issues || []
  const unassignedIssues = issues.filter(
    (issue) => !issue.sprint_id
  )

  const handleCreate = async () => {
    if (!form.name.trim()) {
      toast.error('Sprint name is required')
      return
    }

    try {
      await createSprint.mutateAsync({
        projectId,
        data: {
          name: form.name.trim(),
          goal: form.goal.trim() || undefined,
          start_date: form.start_date || undefined,
          end_date: form.end_date || undefined,
        } as Partial<Sprint>,
      })

      setOpen(false)
      setForm({
        name: '',
        goal: '',
        start_date: '',
        end_date: '',
      })
      toast.success('Sprint created')
    } catch {
      toast.error('Failed to create sprint')
    }
  }

  const handleActivate = async (sprint: Sprint) => {
    try {
      await updateSprint.mutateAsync({
        sprintId: sprint.id,
        projectId,
        data: { status: 'active' },
      })
      toast.success('Sprint activated')
    } catch (error: unknown) {
      const message =
        error instanceof Error
          ? error.message
          : 'Failed to activate sprint'

      toast.error(
        message.toLowerCase().includes('active')
          ? 'A sprint is already active'
          : message
      )
    }
  }

  const handleComplete = async (sprint: Sprint) => {
    try {
      await updateSprint.mutateAsync({
        sprintId: sprint.id,
        projectId,
        data: { status: 'completed' },
      })
      toast.success('Sprint completed')
    } catch {
      toast.error('Failed to complete sprint')
    }
  }

  const handleAddIssue = async (sprint: Sprint) => {
    const issueId = selectedIssues[sprint.id]

    if (!issueId) {
      toast.error('Select an issue first')
      return
    }

    try {
      await addIssue.mutateAsync({
        sprintId: sprint.id,
        issueId,
        projectId,
      })

      setSelectedIssues((current) => ({
        ...current,
        [sprint.id]: '',
      }))

      toast.success('Issue added to sprint')
    } catch {
      toast.error('Failed to add issue to sprint')
    }
  }

  const handleRemoveIssue = async (
    sprint: Sprint,
    issueId: string
  ) => {
    try {
      await removeIssue.mutateAsync({
        sprintId: sprint.id,
        issueId,
        projectId,
      })
      toast.success('Issue removed from sprint')
    } catch {
      toast.error('Failed to remove issue from sprint')
    }
  }

  return (
    <div className="flex h-screen flex-col">
      <div className="flex flex-shrink-0 items-center justify-between border-b border-slate-800 px-6 py-4">
        <div>
          <h1 className="text-lg font-semibold text-white">
            {currentProject?.name || 'Project'} — Sprints
          </h1>
          <p className="mt-0.5 text-xs text-slate-500">
            {sprints?.length || 0} sprints
          </p>
        </div>

        <Dialog open={open} onOpenChange={setOpen}>
          <DialogTrigger asChild>
            <Button
              size="sm"
              className="h-8 bg-violet-600 text-white hover:bg-violet-700"
            >
              <Plus size={14} className="mr-1" />
              New sprint
            </Button>
          </DialogTrigger>

          <DialogContent className="border-slate-700 bg-slate-900 text-white">
            <DialogHeader>
              <DialogTitle>Create sprint</DialogTitle>
            </DialogHeader>

            <div className="space-y-4 pt-2">
              <div className="space-y-1.5">
                <Label className="text-slate-300">Name</Label>
                <Input
                  value={form.name}
                  onChange={(event) =>
                    setForm((current) => ({
                      ...current,
                      name: event.target.value,
                    }))
                  }
                  placeholder="Sprint 1"
                  className="border-slate-700 bg-slate-800 text-white"
                />
              </div>

              <div className="space-y-1.5">
                <Label className="text-slate-300">Goal</Label>
                <Input
                  value={form.goal}
                  onChange={(event) =>
                    setForm((current) => ({
                      ...current,
                      goal: event.target.value,
                    }))
                  }
                  placeholder="What do you want to achieve?"
                  className="border-slate-700 bg-slate-800 text-white"
                />
              </div>

              <div className="grid grid-cols-2 gap-3">
                <div className="space-y-1.5">
                  <Label className="text-slate-300">
                    Start date
                  </Label>
                  <Input
                    type="date"
                    value={form.start_date}
                    onChange={(event) =>
                      setForm((current) => ({
                        ...current,
                        start_date: event.target.value,
                      }))
                    }
                    className="border-slate-700 bg-slate-800 text-white"
                  />
                </div>

                <div className="space-y-1.5">
                  <Label className="text-slate-300">
                    End date
                  </Label>
                  <Input
                    type="date"
                    value={form.end_date}
                    onChange={(event) =>
                      setForm((current) => ({
                        ...current,
                        end_date: event.target.value,
                      }))
                    }
                    className="border-slate-700 bg-slate-800 text-white"
                  />
                </div>
              </div>

              <Button
                onClick={handleCreate}
                disabled={createSprint.isPending}
                className="w-full bg-violet-600 hover:bg-violet-700"
              >
                {createSprint.isPending
                  ? 'Creating...'
                  : 'Create sprint'}
              </Button>
            </div>
          </DialogContent>
        </Dialog>
      </div>

      <div className="flex-1 space-y-3 overflow-auto p-6">
        {isLoading ? (
          <div className="py-8 text-center text-slate-500">
            Loading sprints...
          </div>
        ) : isError ? (
          <div className="py-8 text-center text-red-400">
            Failed to load sprints. Please try again.
          </div>
        ) : sprints?.length === 0 ? (
          <div className="py-16 text-center">
            <p className="mb-3 text-slate-500">No sprints yet</p>
            <Button
              size="sm"
              variant="outline"
              onClick={() => setOpen(true)}
              className="border-slate-700 text-slate-300 hover:bg-slate-800"
            >
              <Plus size={14} className="mr-1" />
              Create first sprint
            </Button>
          </div>
        ) : (
          sprints?.map((sprint) => {
            const config = sprintStatusConfig[sprint.status]
            const Icon = config.icon
            const sprintIssues = issues.filter(
              (issue) => issue.sprint_id === sprint.id
            )

            return (
              <div
                key={sprint.id}
                className="rounded-xl border border-slate-800 bg-slate-900 p-5 transition-colors hover:border-slate-700"
              >
                <div className="flex items-start justify-between gap-4">
                  <div className="min-w-0 flex-1">
                    <div className="mb-1 flex items-center gap-2">
                      <span
                        className={cn(
                          'inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-xs font-medium',
                          config.bg,
                          config.color
                        )}
                      >
                        <Icon size={11} />
                        {config.label}
                      </span>
                    </div>

                    <h3 className="font-medium text-white">
                      {sprint.name}
                    </h3>

                    {sprint.goal && (
                      <p className="mt-1 text-sm text-slate-400">
                        {sprint.goal}
                      </p>
                    )}

                    {(sprint.start_date || sprint.end_date) && (
                      <p className="mt-2 text-xs text-slate-500">
                        {sprint.start_date &&
                          formatDate(sprint.start_date)}
                        {sprint.start_date &&
                          sprint.end_date &&
                          ' → '}
                        {sprint.end_date &&
                          formatDate(sprint.end_date)}
                      </p>
                    )}
                  </div>

                  <div className="flex flex-shrink-0 gap-2">
                    {sprint.status === 'planned' && (
                      <Button
                        size="sm"
                        onClick={() => handleActivate(sprint)}
                        disabled={updateSprint.isPending}
                        className="h-7 border border-violet-600/30 bg-violet-600/20 text-xs text-violet-400 hover:bg-violet-600/30"
                      >
                        Start sprint
                      </Button>
                    )}

                    {sprint.status === 'active' && (
                      <Button
                        size="sm"
                        onClick={() => handleComplete(sprint)}
                        disabled={updateSprint.isPending}
                        className="h-7 border border-emerald-600/30 bg-emerald-600/20 text-xs text-emerald-400 hover:bg-emerald-600/30"
                      >
                        Complete
                      </Button>
                    )}
                  </div>
                </div>

                <div className="mt-5 border-t border-slate-800 pt-4">
                  <div className="mb-3 flex items-center justify-between">
                    <h4 className="text-xs font-medium text-slate-300">
                      Sprint issues
                    </h4>
                    <span className="text-xs text-slate-500">
                      {sprintIssues.length} assigned
                    </span>
                  </div>

                  {sprintIssues.length > 0 ? (
                    <div className="mb-4 space-y-2">
                      {sprintIssues.map((issue) => (
                        <div
                          key={issue.id}
                          className="flex items-center justify-between gap-3 rounded-lg border border-slate-800 bg-slate-950/60 px-3 py-2"
                        >
                          <div className="min-w-0">
                            <p className="truncate text-sm text-slate-200">
                              {issue.title}
                            </p>
                            <p className="mt-0.5 text-xs text-slate-500">
                              {issue.status.replace('_', ' ')}
                            </p>
                          </div>

                          <button
                            onClick={() =>
                              handleRemoveIssue(sprint, issue.id)
                            }
                            disabled={removeIssue.isPending}
                            title="Remove issue from sprint"
                            aria-label={`Remove ${issue.title} from sprint`}
                            className="flex-shrink-0 rounded p-1 text-slate-500 hover:bg-slate-800 hover:text-red-400"
                          >
                            <X size={14} />
                          </button>
                        </div>
                      ))}
                    </div>
                  ) : (
                    <p className="mb-4 text-xs text-slate-600">
                      No issues assigned to this sprint yet.
                    </p>
                  )}

                  <div className="flex flex-col gap-2 sm:flex-row">
                    <select
                      value={selectedIssues[sprint.id] || ''}
                      onChange={(event) =>
                        setSelectedIssues((current) => ({
                          ...current,
                          [sprint.id]: event.target.value,
                        }))
                      }
                      disabled={
                        issuesLoading ||
                        unassignedIssues.length === 0
                      }
                      className="min-w-0 flex-1 rounded-md border border-slate-700 bg-slate-800 px-3 py-2 text-xs text-slate-300"
                    >
                      <option value="">
                        {issuesLoading
                          ? 'Loading issues...'
                          : unassignedIssues.length === 0
                            ? 'No unassigned issues'
                            : 'Select an issue to add'}
                      </option>

                      {unassignedIssues.map((issue) => (
                        <option key={issue.id} value={issue.id}>
                          {issue.title}
                        </option>
                      ))}
                    </select>

                    <Button
                      size="sm"
                      onClick={() => handleAddIssue(sprint)}
                      disabled={
                        !selectedIssues[sprint.id] ||
                        addIssue.isPending
                      }
                      className="bg-violet-600 text-white hover:bg-violet-700"
                    >
                      {addIssue.isPending ? 'Adding...' : 'Add issue'}
                    </Button>
                  </div>
                </div>
              </div>
            )
          })
        )}
      </div>
    </div>
  )
}

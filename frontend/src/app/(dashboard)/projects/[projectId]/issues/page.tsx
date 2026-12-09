'use client'

import { useState } from 'react'
import { useParams } from 'next/navigation'
import {
  useIssues,
  useCreateIssue,
  useUpdateIssue,
  useDeleteIssue,
} from '@/hooks/useIssues'
import { useComments, useCreateComment } from '@/hooks/useComments'
import { useMembers } from '@/hooks/useWorkspaces'
import { useWorkspaceStore } from '@/store/workspace'
import { Issue, IssueStatus, IssuePriority } from '@/types'
import {
  statusConfig,
  priorityConfig,
  formatRelativeTime,
  formatDate,
  cn,
} from '@/lib/utils'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from '@/components/ui/dialog'
import { toast } from 'sonner'
import { Plus, Trash2, Pencil } from 'lucide-react'

const STATUSES: IssueStatus[] = [
  'backlog',
  'todo',
  'in_progress',
  'in_review',
  'done',
  'cancelled',
]

const PRIORITIES: IssuePriority[] = [
  'urgent',
  'high',
  'medium',
  'low',
  'none',
]

interface IssueForm {
  title: string
  description: string
  status: IssueStatus
  priority: IssuePriority
  assignee_id: string
  due_date: string
  estimate: string
}

const emptyForm: IssueForm = {
  title: '',
  description: '',
  status: 'backlog',
  priority: 'none',
  assignee_id: '',
  due_date: '',
  estimate: '',
}

export default function IssuesPage() {
  const { projectId } = useParams<{ projectId: string }>()
  const { currentProject } = useWorkspaceStore()

  const [filterStatus, setFilterStatus] = useState('')
  const [filterPriority, setFilterPriority] = useState('')
  const [createOpen, setCreateOpen] = useState(false)
  const [editOpen, setEditOpen] = useState(false)
  const [selectedIssue, setSelectedIssue] = useState<Issue | null>(null)
  const [comment, setComment] = useState('')
  const [form, setForm] = useState({
    title: '',
    description: '',
    priority: 'none' as IssuePriority,
    status: 'backlog' as IssueStatus,
  })
  const [editForm, setEditForm] = useState<IssueForm>(emptyForm)

  const { data, isLoading, isError } = useIssues(projectId, {
    status: filterStatus || undefined,
    priority: filterPriority || undefined,
  })

  const { data: members } = useMembers(
    currentProject?.workspace_id ?? ''
  )

  const createIssue = useCreateIssue()
  const updateIssue = useUpdateIssue()
  const deleteIssue = useDeleteIssue()
  const { data: comments } = useComments(selectedIssue?.id || '')
  const createComment = useCreateComment()

  const issues = data?.issues || []

  const handleCreate = async () => {
    if (!form.title.trim()) {
      toast.error('Issue title is required')
      return
    }

    try {
      await createIssue.mutateAsync({
        projectId,
        data: {
          title: form.title.trim(),
          description: form.description.trim(),
          priority: form.priority,
          status: form.status,
        },
      })

      setCreateOpen(false)
      setForm({
        title: '',
        description: '',
        priority: 'none',
        status: 'backlog',
      })
      toast.success('Issue created')
    } catch {
      toast.error('Failed to create issue')
    }
  }

  const openEditDialog = (issue: Issue) => {
    setEditForm({
      title: issue.title,
      description: issue.description || '',
      status: issue.status,
      priority: issue.priority,
      assignee_id: issue.assignee_id || '',
      due_date: issue.due_date?.slice(0, 10) || '',
      estimate:
        issue.estimate === null ? '' : String(issue.estimate),
    })
    setEditOpen(true)
  }

  const handleEdit = async () => {
    if (!selectedIssue || !editForm.title.trim()) {
      toast.error('Issue title is required')
      return
    }

    const estimate = editForm.estimate.trim()
      ? Number(editForm.estimate)
      : null

    if (
      estimate !== null &&
      (!Number.isInteger(estimate) || estimate < 1)
    ) {
      toast.error('Estimate must be a positive whole number')
      return
    }

    try {
      const payload: Partial<Issue> = {
        title: editForm.title.trim(),
        description: editForm.description.trim(),
        status: editForm.status,
        priority: editForm.priority,
        assignee_id: editForm.assignee_id || null,
        due_date: editForm.due_date || null,
      }

      if (estimate !== null) {
        payload.estimate = estimate
      }

      const updated = await updateIssue.mutateAsync({
        issueId: selectedIssue.id,
        data: payload,
      })

      setSelectedIssue(updated)
      setEditOpen(false)
      toast.success('Issue updated')
    } catch {
      toast.error('Failed to update issue')
    }
  }

  const handleStatusChange = async (
    issue: Issue,
    status: IssueStatus
  ) => {
    try {
      const updated = await updateIssue.mutateAsync({
        issueId: issue.id,
        data: { status },
      })

      if (selectedIssue?.id === issue.id) {
        setSelectedIssue(updated)
      }
    } catch {
      toast.error('Failed to update status')
    }
  }

  const handleDelete = async (issue: Issue) => {
    try {
      await deleteIssue.mutateAsync({
        issueId: issue.id,
        projectId,
      })
      setSelectedIssue(null)
      toast.success('Issue deleted')
    } catch {
      toast.error('Failed to delete issue')
    }
  }

  const handleComment = async () => {
    if (!comment.trim() || !selectedIssue) return

    try {
      await createComment.mutateAsync({
        issueId: selectedIssue.id,
        body: comment,
      })
      setComment('')
    } catch {
      toast.error('Failed to post comment')
    }
  }

  return (
    <div className="flex h-screen">
      <div
        className={cn(
          'flex-1 flex flex-col overflow-hidden',
          selectedIssue ? 'hidden md:flex' : 'flex'
        )}
      >
        <div className="border-b border-slate-800 px-6 py-4">
          <div className="flex items-center justify-between gap-3">
            <div>
              <h1 className="text-lg font-semibold text-white">
                {currentProject?.name || 'Issues'}
              </h1>
              <p className="mt-0.5 text-xs text-slate-500">
                {data?.total || 0} issues
              </p>
            </div>

            <div className="flex items-center gap-2">
              <select
                value={filterStatus}
                onChange={(event) =>
                  setFilterStatus(event.target.value)
                }
                className="rounded-md border border-slate-700 bg-slate-800 px-2 py-1.5 text-xs text-slate-300"
              >
                <option value="">All statuses</option>
                {STATUSES.map((status) => (
                  <option key={status} value={status}>
                    {statusConfig[status].label}
                  </option>
                ))}
              </select>

              <select
                value={filterPriority}
                onChange={(event) =>
                  setFilterPriority(event.target.value)
                }
                className="rounded-md border border-slate-700 bg-slate-800 px-2 py-1.5 text-xs text-slate-300"
              >
                <option value="">All priorities</option>
                {PRIORITIES.map((priority) => (
                  <option key={priority} value={priority}>
                    {priorityConfig[priority].label}
                  </option>
                ))}
              </select>

              <Dialog
                open={createOpen}
                onOpenChange={setCreateOpen}
              >
                <DialogTrigger asChild>
                  <Button
                    size="sm"
                    className="h-8 bg-violet-600 text-white hover:bg-violet-700"
                  >
                    <Plus size={14} className="mr-1" />
                    New issue
                  </Button>
                </DialogTrigger>

                <DialogContent className="border-slate-700 bg-slate-900 text-white">
                  <DialogHeader>
                    <DialogTitle>Create issue</DialogTitle>
                  </DialogHeader>

                  <div className="space-y-4 pt-2">
                    <div className="space-y-1.5">
                      <Label className="text-slate-300">Title</Label>
                      <Input
                        value={form.title}
                        onChange={(event) =>
                          setForm((current) => ({
                            ...current,
                            title: event.target.value,
                          }))
                        }
                        placeholder="Issue title"
                        className="border-slate-700 bg-slate-800 text-white"
                      />
                    </div>

                    <div className="space-y-1.5">
                      <Label className="text-slate-300">
                        Description
                      </Label>
                      <Textarea
                        value={form.description}
                        onChange={(event) =>
                          setForm((current) => ({
                            ...current,
                            description: event.target.value,
                          }))
                        }
                        placeholder="Optional description"
                        className="min-h-20 border-slate-700 bg-slate-800 text-white"
                      />
                    </div>

                    <div className="grid grid-cols-2 gap-3">
                      <div className="space-y-1.5">
                        <Label className="text-slate-300">Status</Label>
                        <select
                          value={form.status}
                          onChange={(event) =>
                            setForm((current) => ({
                              ...current,
                              status: event.target.value as IssueStatus,
                            }))
                          }
                          className="w-full rounded-md border border-slate-700 bg-slate-800 px-3 py-2 text-sm text-white"
                        >
                          {STATUSES.map((status) => (
                            <option key={status} value={status}>
                              {statusConfig[status].label}
                            </option>
                          ))}
                        </select>
                      </div>

                      <div className="space-y-1.5">
                        <Label className="text-slate-300">
                          Priority
                        </Label>
                        <select
                          value={form.priority}
                          onChange={(event) =>
                            setForm((current) => ({
                              ...current,
                              priority: event.target.value as IssuePriority,
                            }))
                          }
                          className="w-full rounded-md border border-slate-700 bg-slate-800 px-3 py-2 text-sm text-white"
                        >
                          {PRIORITIES.map((priority) => (
                            <option key={priority} value={priority}>
                              {priorityConfig[priority].label}
                            </option>
                          ))}
                        </select>
                      </div>
                    </div>

                    <Button
                      onClick={handleCreate}
                      disabled={createIssue.isPending}
                      className="w-full bg-violet-600 hover:bg-violet-700"
                    >
                      {createIssue.isPending
                        ? 'Creating...'
                        : 'Create issue'}
                    </Button>
                  </div>
                </DialogContent>
              </Dialog>
            </div>
          </div>
        </div>

        <div className="flex-1 overflow-auto">
          {isLoading ? (
            <div className="flex h-40 items-center justify-center text-slate-500">
              Loading issues...
            </div>
          ) : isError ? (
            <div className="flex h-40 items-center justify-center text-red-400">
              Failed to load issues. Please try again.
            </div>
          ) : issues.length === 0 ? (
            <div className="flex h-40 flex-col items-center justify-center gap-2">
              <p className="text-slate-500">No issues found</p>
              <Button
                size="sm"
                variant="outline"
                onClick={() => setCreateOpen(true)}
                className="border-slate-700 text-slate-300 hover:bg-slate-800"
              >
                <Plus size={14} className="mr-1" />
                Create first issue
              </Button>
            </div>
          ) : (
            <table className="w-full text-sm">
              <thead>
                <tr className="border-b border-slate-800">
                  <th className="px-6 py-2 text-left text-xs font-medium text-slate-500">
                    Title
                  </th>
                  <th className="px-3 py-2 text-left text-xs font-medium text-slate-500">
                    Status
                  </th>
                  <th className="px-3 py-2 text-left text-xs font-medium text-slate-500">
                    Priority
                  </th>
                  <th className="px-3 py-2 text-left text-xs font-medium text-slate-500">
                    Updated
                  </th>
                </tr>
              </thead>
              <tbody>
                {issues.map((issue) => (
                  <tr
                    key={issue.id}
                    onClick={() => setSelectedIssue(issue)}
                    className={cn(
                      'cursor-pointer border-b border-slate-800/50 transition-colors hover:bg-slate-900/50',
                      selectedIssue?.id === issue.id &&
                        'bg-violet-600/5'
                    )}
                  >
                    <td className="px-6 py-3">
                      <div className="flex items-center gap-2">
                        <div
                          className={cn(
                            'h-2 w-2 flex-shrink-0 rounded-full',
                            statusConfig[issue.status].dot
                          )}
                        />
                        <span
                          className={cn(
                            'text-white',
                            issue.status === 'cancelled' &&
                              'text-slate-500 line-through'
                          )}
                        >
                          {issue.title}
                        </span>
                      </div>
                    </td>
                    <td className="px-3 py-3">
                      <span
                        className={cn(
                          'rounded-md px-2 py-0.5 text-xs font-medium',
                          statusConfig[issue.status].color
                        )}
                      >
                        {statusConfig[issue.status].label}
                      </span>
                    </td>
                    <td className="px-3 py-3">
                      <span
                        className={cn(
                          'text-xs font-medium',
                          priorityConfig[issue.priority].color
                        )}
                      >
                        {priorityConfig[issue.priority].icon}{' '}
                        {priorityConfig[issue.priority].label}
                      </span>
                    </td>
                    <td className="px-3 py-3 text-xs text-slate-500">
                      {formatRelativeTime(issue.updated_at)}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </div>
      </div>

      {selectedIssue && (
        <div className="flex w-full flex-col overflow-hidden border-l border-slate-800 bg-slate-950 md:w-96">
          <div className="flex items-center justify-between border-b border-slate-800 px-5 py-4">
            <h2 className="truncate pr-2 text-sm font-medium text-white">
              {selectedIssue.title}
            </h2>

            <div className="flex flex-shrink-0 items-center gap-2">
              <Dialog
                open={editOpen}
                onOpenChange={setEditOpen}
              >
                <Button
                  size="sm"
                  variant="ghost"
                  onClick={() => openEditDialog(selectedIssue)}
                  className="h-8 px-2 text-slate-400 hover:text-white"
                  title="Edit issue"
                >
                  <Pencil size={14} />
                </Button>

                <DialogContent className="max-h-[90vh] overflow-y-auto border-slate-700 bg-slate-900 text-white">
                  <DialogHeader>
                    <DialogTitle>Edit issue</DialogTitle>
                  </DialogHeader>

                  <div className="space-y-4 pt-2">
                    <div className="space-y-1.5">
                      <Label className="text-slate-300">Title</Label>
                      <Input
                        value={editForm.title}
                        onChange={(event) =>
                          setEditForm((current) => ({
                            ...current,
                            title: event.target.value,
                          }))
                        }
                        className="border-slate-700 bg-slate-800 text-white"
                      />
                    </div>

                    <div className="space-y-1.5">
                      <Label className="text-slate-300">
                        Description
                      </Label>
                      <Textarea
                        value={editForm.description}
                        onChange={(event) =>
                          setEditForm((current) => ({
                            ...current,
                            description: event.target.value,
                          }))
                        }
                        className="min-h-20 border-slate-700 bg-slate-800 text-white"
                      />
                    </div>

                    <div className="grid grid-cols-2 gap-3">
                      <div className="space-y-1.5">
                        <Label className="text-slate-300">Status</Label>
                        <select
                          value={editForm.status}
                          onChange={(event) =>
                            setEditForm((current) => ({
                              ...current,
                              status: event.target.value as IssueStatus,
                            }))
                          }
                          className="w-full rounded-md border border-slate-700 bg-slate-800 px-3 py-2 text-sm text-white"
                        >
                          {STATUSES.map((status) => (
                            <option key={status} value={status}>
                              {statusConfig[status].label}
                            </option>
                          ))}
                        </select>
                      </div>

                      <div className="space-y-1.5">
                        <Label className="text-slate-300">
                          Priority
                        </Label>
                        <select
                          value={editForm.priority}
                          onChange={(event) =>
                            setEditForm((current) => ({
                              ...current,
                              priority: event.target.value as IssuePriority,
                            }))
                          }
                          className="w-full rounded-md border border-slate-700 bg-slate-800 px-3 py-2 text-sm text-white"
                        >
                          {PRIORITIES.map((priority) => (
                            <option key={priority} value={priority}>
                              {priorityConfig[priority].label}
                            </option>
                          ))}
                        </select>
                      </div>
                    </div>

                    <div className="space-y-1.5">
                      <Label className="text-slate-300">Assignee</Label>
                      <select
                        value={editForm.assignee_id}
                        onChange={(event) =>
                          setEditForm((current) => ({
                            ...current,
                            assignee_id: event.target.value,
                          }))
                        }
                        className="w-full rounded-md border border-slate-700 bg-slate-800 px-3 py-2 text-sm text-white"
                      >
                        <option value="">Unassigned</option>
                        {members?.map((member) => (
                          <option
                            key={member.user_id}
                            value={member.user_id}
                          >
                            {member.name} ({member.email})
                          </option>
                        ))}
                      </select>
                    </div>

                    <div className="grid grid-cols-2 gap-3">
                      <div className="space-y-1.5">
                        <Label className="text-slate-300">
                          Due date
                        </Label>
                        <Input
                          type="date"
                          value={editForm.due_date}
                          onChange={(event) =>
                            setEditForm((current) => ({
                              ...current,
                              due_date: event.target.value,
                            }))
                          }
                          className="border-slate-700 bg-slate-800 text-white"
                        />
                      </div>

                      <div className="space-y-1.5">
                        <Label className="text-slate-300">
                          Estimate
                        </Label>
                        <Input
                          type="number"
                          min="1"
                          step="1"
                          value={editForm.estimate}
                          onChange={(event) =>
                            setEditForm((current) => ({
                              ...current,
                              estimate: event.target.value,
                            }))
                          }
                          placeholder="Points"
                          className="border-slate-700 bg-slate-800 text-white"
                        />
                      </div>
                    </div>

                    <Button
                      onClick={handleEdit}
                      disabled={updateIssue.isPending}
                      className="w-full bg-violet-600 hover:bg-violet-700"
                    >
                      {updateIssue.isPending
                        ? 'Saving...'
                        : 'Save changes'}
                    </Button>
                  </div>
                </DialogContent>
              </Dialog>

              <button
                onClick={() => handleDelete(selectedIssue)}
                className="rounded-md p-1.5 text-slate-500 transition-colors hover:bg-slate-800 hover:text-red-400"
                title="Delete issue"
              >
                <Trash2 size={14} />
              </button>

              <button
                onClick={() => setSelectedIssue(null)}
                className="px-1 text-lg leading-none text-slate-500 hover:text-white"
                aria-label="Close issue details"
              >
                ×
              </button>
            </div>
          </div>

          <div className="flex-1 space-y-5 overflow-auto px-5 py-4">
            <div className="grid grid-cols-2 gap-3">
              <div>
                <p className="mb-1.5 text-xs text-slate-500">Status</p>
                <select
                  value={selectedIssue.status}
                  onChange={(event) =>
                    handleStatusChange(
                      selectedIssue,
                      event.target.value as IssueStatus
                    )
                  }
                  className="w-full rounded-md border border-slate-700 bg-slate-800 px-2 py-1.5 text-xs text-white"
                >
                  {STATUSES.map((status) => (
                    <option key={status} value={status}>
                      {statusConfig[status].label}
                    </option>
                  ))}
                </select>
              </div>

              <div>
                <p className="mb-1.5 text-xs text-slate-500">
                  Priority
                </p>
                <div
                  className={cn(
                    'px-2 py-1.5 text-xs font-medium',
                    priorityConfig[selectedIssue.priority].color
                  )}
                >
                  {priorityConfig[selectedIssue.priority].icon}{' '}
                  {priorityConfig[selectedIssue.priority].label}
                </div>
              </div>
            </div>

            {selectedIssue.description && (
              <div>
                <p className="mb-1.5 text-xs text-slate-500">
                  Description
                </p>
                <p className="text-sm leading-relaxed text-slate-300">
                  {selectedIssue.description}
                </p>
              </div>
            )}

            <div className="space-y-2">
              <div className="flex justify-between text-xs">
                <span className="text-slate-500">Assignee</span>
                <span className="text-slate-400">
                  {members?.find(
                    (member) =>
                      member.user_id === selectedIssue.assignee_id
                  )?.name || 'Unassigned'}
                </span>
              </div>

              <div className="flex justify-between text-xs">
                <span className="text-slate-500">Due date</span>
                <span className="text-slate-400">
                  {selectedIssue.due_date
                    ? formatDate(selectedIssue.due_date)
                    : 'Not set'}
                </span>
              </div>

              <div className="flex justify-between text-xs">
                <span className="text-slate-500">Estimate</span>
                <span className="text-slate-400">
                  {selectedIssue.estimate ?? 'Not set'}
                </span>
              </div>

              <div className="flex justify-between text-xs">
                <span className="text-slate-500">Created</span>
                <span className="text-slate-400">
                  {formatDate(selectedIssue.created_at)}
                </span>
              </div>

              <div className="flex justify-between text-xs">
                <span className="text-slate-500">Updated</span>
                <span className="text-slate-400">
                  {formatRelativeTime(selectedIssue.updated_at)}
                </span>
              </div>
            </div>

            <div>
              <p className="mb-3 text-xs text-slate-500">
                Comments ({comments?.length || 0})
              </p>

              <div className="mb-3 space-y-3">
                {comments?.map((item) => (
                  <div
                    key={item.id}
                    className="rounded-lg bg-slate-900 p-3"
                  >
                    <p className="mb-1 text-xs text-slate-500">
                      {formatRelativeTime(item.created_at)}
                    </p>
                    <p className="text-sm text-slate-300">
                      {item.body}
                    </p>
                  </div>
                ))}
              </div>

              <div className="flex gap-2">
                <Input
                  value={comment}
                  onChange={(event) => setComment(event.target.value)}
                  onKeyDown={(event) =>
                    event.key === 'Enter' &&
                    !event.shiftKey &&
                    handleComment()
                  }
                  placeholder="Add a comment..."
                  className="flex-1 border-slate-700 bg-slate-800 text-xs text-white"
                />
                <Button
                  size="sm"
                  onClick={handleComment}
                  disabled={createComment.isPending}
                  className="bg-violet-600 text-white hover:bg-violet-700"
                >
                  Post
                </Button>
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}

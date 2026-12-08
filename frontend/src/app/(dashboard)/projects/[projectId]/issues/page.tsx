'use client'

import { useState } from 'react'
import { useParams } from 'next/navigation'
import { useIssues, useCreateIssue, useUpdateIssue, useDeleteIssue } from '@/hooks/useIssues'
import { useWorkspaceStore } from '@/store/workspace'
import { useAuthStore } from '@/store/auth'
import { Issue, IssueStatus, IssuePriority } from '@/types'
import { statusConfig, priorityConfig, formatRelativeTime, cn } from '@/lib/utils'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { Badge } from '@/components/ui/badge'
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogTrigger } from '@/components/ui/dialog'
import { Sheet, SheetContent, SheetHeader, SheetTitle } from '@/components/ui/sheet'
import { toast } from 'sonner'
import { Plus, Filter, Trash2, ChevronDown } from 'lucide-react'
import { useComments, useCreateComment } from '@/hooks/useComments'
import { formatDate } from '@/lib/utils'

const STATUSES: IssueStatus[] = ['backlog', 'todo', 'in_progress', 'in_review', 'done', 'cancelled']
const PRIORITIES: IssuePriority[] = ['urgent', 'high', 'medium', 'low', 'none']

export default function IssuesPage() {
  const { projectId } = useParams<{ projectId: string }>()
  const { currentProject } = useWorkspaceStore()
  const { user } = useAuthStore()
  const [filterStatus, setFilterStatus] = useState('')
  const [filterPriority, setFilterPriority] = useState('')
  const [createOpen, setCreateOpen] = useState(false)
  const [selectedIssue, setSelectedIssue] = useState<Issue | null>(null)
  const [comment, setComment] = useState('')

  const { data, isLoading } = useIssues(projectId, {
    status: filterStatus || undefined,
    priority: filterPriority || undefined,
  })
  const createIssue = useCreateIssue()
  const updateIssue = useUpdateIssue()
  const deleteIssue = useDeleteIssue()
  const { data: comments } = useComments(selectedIssue?.id || '')
  const createComment = useCreateComment()

  const [form, setForm] = useState({ title: '', description: '', priority: 'none' as IssuePriority, status: 'backlog' as IssueStatus })

  const handleCreate = async () => {
    if (!form.title.trim()) return
    try {
      await createIssue.mutateAsync({ projectId, data: form })
      setCreateOpen(false)
      setForm({ title: '', description: '', priority: 'none', status: 'backlog' })
      toast.success('Issue created')
    } catch {
      toast.error('Failed to create issue')
    }
  }

  const handleStatusChange = async (issue: Issue, status: IssueStatus) => {
    try {
      const updated = await updateIssue.mutateAsync({ issueId: issue.id, data: { status } })
      if (selectedIssue?.id === issue.id) setSelectedIssue(updated)
    } catch {
      toast.error('Failed to update status')
    }
  }

  const handleDelete = async (issue: Issue) => {
    try {
      await deleteIssue.mutateAsync({ issueId: issue.id, projectId })
      setSelectedIssue(null)
      toast.success('Issue deleted')
    } catch {
      toast.error('Failed to delete issue')
    }
  }

  const handleComment = async () => {
    if (!comment.trim() || !selectedIssue) return
    try {
      await createComment.mutateAsync({ issueId: selectedIssue.id, body: comment })
      setComment('')
    } catch {
      toast.error('Failed to post comment')
    }
  }

  const issues = data?.issues || []

  return (
    <div className="flex h-screen">
      {/* Main panel */}
      <div className={cn('flex-1 flex flex-col overflow-hidden', selectedIssue ? 'hidden md:flex' : 'flex')}>
        <div className="border-b border-slate-800 px-6 py-4">
          <div className="flex items-center justify-between">
            <div>
              <h1 className="text-lg font-semibold text-white">{currentProject?.name || 'Issues'}</h1>
              <p className="text-xs text-slate-500 mt-0.5">{data?.total || 0} issues</p>
            </div>
            <div className="flex items-center gap-2">
              {/* Filter status */}
              <select
                value={filterStatus}
                onChange={e => setFilterStatus(e.target.value)}
                className="bg-slate-800 border border-slate-700 text-slate-300 text-xs rounded-md px-2 py-1.5"
              >
                <option value="">All statuses</option>
                {STATUSES.map(s => <option key={s} value={s}>{statusConfig[s].label}</option>)}
              </select>

              {/* Filter priority */}
              <select
                value={filterPriority}
                onChange={e => setFilterPriority(e.target.value)}
                className="bg-slate-800 border border-slate-700 text-slate-300 text-xs rounded-md px-2 py-1.5"
              >
                <option value="">All priorities</option>
                {PRIORITIES.map(p => <option key={p} value={p}>{priorityConfig[p].label}</option>)}
              </select>

              <Dialog open={createOpen} onOpenChange={setCreateOpen}>
                <DialogTrigger asChild>
                  <Button size="sm" className="bg-violet-600 hover:bg-violet-700 text-white h-8">
                    <Plus size={14} className="mr-1" /> New issue
                  </Button>
                </DialogTrigger>
                <DialogContent className="bg-slate-900 border-slate-700 text-white">
                  <DialogHeader><DialogTitle>Create issue</DialogTitle></DialogHeader>
                  <div className="space-y-4 pt-2">
                    <div className="space-y-1.5">
                      <Label className="text-slate-300">Title</Label>
                      <Input value={form.title} onChange={e => setForm(f => ({ ...f, title: e.target.value }))}
                        placeholder="Issue title" className="bg-slate-800 border-slate-700 text-white" />
                    </div>
                    <div className="space-y-1.5">
                      <Label className="text-slate-300">Description</Label>
                      <Textarea value={form.description} onChange={e => setForm(f => ({ ...f, description: e.target.value }))}
                        placeholder="Optional description" className="bg-slate-800 border-slate-700 text-white min-h-20" />
                    </div>
                    <div className="grid grid-cols-2 gap-3">
                      <div className="space-y-1.5">
                        <Label className="text-slate-300">Status</Label>
                        <select value={form.status} onChange={e => setForm(f => ({ ...f, status: e.target.value as IssueStatus }))}
                          className="w-full bg-slate-800 border border-slate-700 text-white text-sm rounded-md px-3 py-2">
                          {STATUSES.map(s => <option key={s} value={s}>{statusConfig[s].label}</option>)}
                        </select>
                      </div>
                      <div className="space-y-1.5">
                        <Label className="text-slate-300">Priority</Label>
                        <select value={form.priority} onChange={e => setForm(f => ({ ...f, priority: e.target.value as IssuePriority }))}
                          className="w-full bg-slate-800 border border-slate-700 text-white text-sm rounded-md px-3 py-2">
                          {PRIORITIES.map(p => <option key={p} value={p}>{priorityConfig[p].label}</option>)}
                        </select>
                      </div>
                    </div>
                    <Button onClick={handleCreate} disabled={createIssue.isPending}
                      className="w-full bg-violet-600 hover:bg-violet-700">
                      {createIssue.isPending ? 'Creating...' : 'Create issue'}
                    </Button>
                  </div>
                </DialogContent>
              </Dialog>
            </div>
          </div>
        </div>

        <div className="flex-1 overflow-auto">
          {isLoading ? (
            <div className="flex items-center justify-center h-40 text-slate-500">Loading issues...</div>
          ) : issues.length === 0 ? (
            <div className="flex flex-col items-center justify-center h-40 gap-2">
              <p className="text-slate-500">No issues found</p>
              <Button size="sm" variant="outline" onClick={() => setCreateOpen(true)}
                className="border-slate-700 text-slate-300 hover:bg-slate-800">
                <Plus size={14} className="mr-1" /> Create first issue
              </Button>
            </div>
          ) : (
            <table className="w-full text-sm">
              <thead>
                <tr className="border-b border-slate-800">
                  <th className="text-left text-slate-500 font-medium px-6 py-2 text-xs">Title</th>
                  <th className="text-left text-slate-500 font-medium px-3 py-2 text-xs">Status</th>
                  <th className="text-left text-slate-500 font-medium px-3 py-2 text-xs">Priority</th>
                  <th className="text-left text-slate-500 font-medium px-3 py-2 text-xs">Updated</th>
                </tr>
              </thead>
              <tbody>
                {issues.map((issue) => (
                  <tr
                    key={issue.id}
                    onClick={() => setSelectedIssue(issue)}
                    className={cn(
                      'border-b border-slate-800/50 hover:bg-slate-900/50 cursor-pointer transition-colors',
                      selectedIssue?.id === issue.id && 'bg-violet-600/5'
                    )}
                  >
                    <td className="px-6 py-3">
                      <div className="flex items-center gap-2">
                        <div className={cn('w-2 h-2 rounded-full flex-shrink-0', statusConfig[issue.status].dot)} />
                        <span className={cn('text-white', issue.status === 'cancelled' && 'line-through text-slate-500')}>
                          {issue.title}
                        </span>
                      </div>
                    </td>
                    <td className="px-3 py-3">
                      <span className={cn('text-xs px-2 py-0.5 rounded-md font-medium', statusConfig[issue.status].color)}>
                        {statusConfig[issue.status].label}
                      </span>
                    </td>
                    <td className="px-3 py-3">
                      <span className={cn('text-xs font-medium', priorityConfig[issue.priority].color)}>
                        {priorityConfig[issue.priority].icon} {priorityConfig[issue.priority].label}
                      </span>
                    </td>
                    <td className="px-3 py-3 text-slate-500 text-xs">
                      {formatRelativeTime(issue.updated_at)}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </div>
      </div>

      {/* Issue detail panel */}
      {selectedIssue && (
        <div className="w-full md:w-96 border-l border-slate-800 flex flex-col bg-slate-950 overflow-hidden">
          <div className="flex items-center justify-between px-5 py-4 border-b border-slate-800">
            <h2 className="text-sm font-medium text-white truncate pr-2">{selectedIssue.title}</h2>
            <div className="flex items-center gap-2 flex-shrink-0">
              <button onClick={() => handleDelete(selectedIssue)}
                className="p-1.5 text-slate-500 hover:text-red-400 hover:bg-slate-800 rounded-md transition-colors">
                <Trash2 size={14} />
              </button>
              <button onClick={() => setSelectedIssue(null)}
                className="text-slate-500 hover:text-white text-lg leading-none px-1">×</button>
            </div>
          </div>

          <div className="flex-1 overflow-auto px-5 py-4 space-y-5">
            {/* Status and priority */}
            <div className="grid grid-cols-2 gap-3">
              <div>
                <p className="text-xs text-slate-500 mb-1.5">Status</p>
                <select
                  value={selectedIssue.status}
                  onChange={e => handleStatusChange(selectedIssue, e.target.value as IssueStatus)}
                  className="w-full bg-slate-800 border border-slate-700 text-white text-xs rounded-md px-2 py-1.5"
                >
                  {STATUSES.map(s => <option key={s} value={s}>{statusConfig[s].label}</option>)}
                </select>
              </div>
              <div>
                <p className="text-xs text-slate-500 mb-1.5">Priority</p>
                <div className={cn('text-xs font-medium px-2 py-1.5', priorityConfig[selectedIssue.priority].color)}>
                  {priorityConfig[selectedIssue.priority].icon} {priorityConfig[selectedIssue.priority].label}
                </div>
              </div>
            </div>

            {/* Description */}
            {selectedIssue.description && (
              <div>
                <p className="text-xs text-slate-500 mb-1.5">Description</p>
                <p className="text-sm text-slate-300 leading-relaxed">{selectedIssue.description}</p>
              </div>
            )}

            {/* Metadata */}
            <div className="space-y-1.5">
              <div className="flex justify-between text-xs">
                <span className="text-slate-500">Created</span>
                <span className="text-slate-400">{formatDate(selectedIssue.created_at)}</span>
              </div>
              <div className="flex justify-between text-xs">
                <span className="text-slate-500">Updated</span>
                <span className="text-slate-400">{formatRelativeTime(selectedIssue.updated_at)}</span>
              </div>
            </div>

            {/* Comments */}
            <div>
              <p className="text-xs text-slate-500 mb-3">Comments ({comments?.length || 0})</p>
              <div className="space-y-3 mb-3">
                {comments?.map((c) => (
                  <div key={c.id} className="bg-slate-900 rounded-lg p-3">
                    <p className="text-xs text-slate-500 mb-1">{formatRelativeTime(c.created_at)}</p>
                    <p className="text-sm text-slate-300">{c.body}</p>
                  </div>
                ))}
              </div>
              <div className="flex gap-2">
                <Input
                  value={comment}
                  onChange={e => setComment(e.target.value)}
                  onKeyDown={e => e.key === 'Enter' && !e.shiftKey && handleComment()}
                  placeholder="Add a comment..."
                  className="bg-slate-800 border-slate-700 text-white text-xs flex-1"
                />
                <Button size="sm" onClick={handleComment} disabled={createComment.isPending}
                  className="bg-violet-600 hover:bg-violet-700 text-white">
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

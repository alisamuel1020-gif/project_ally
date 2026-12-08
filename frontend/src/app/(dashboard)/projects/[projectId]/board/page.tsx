'use client'

import { useParams } from 'next/navigation'
import { useIssues, useUpdateIssue } from '@/hooks/useIssues'
import { useWorkspaceStore } from '@/store/workspace'
import { Issue, IssueStatus } from '@/types'
import { statusConfig, cn } from '@/lib/utils'
import { priorityConfig } from '@/lib/utils'
import { toast } from 'sonner'

const COLUMNS: IssueStatus[] = ['backlog', 'todo', 'in_progress', 'in_review', 'done']

export default function BoardPage() {
  const { projectId } = useParams<{ projectId: string }>()
  const { currentProject } = useWorkspaceStore()
  const { data, isLoading } = useIssues(projectId, { page_size: 100 })
  const updateIssue = useUpdateIssue()

  const issuesByStatus = (status: IssueStatus) =>
    (data?.issues || []).filter(i => i.status === status)

  const handleDrop = async (e: React.DragEvent, status: IssueStatus) => {
    e.preventDefault()
    const issueId = e.dataTransfer.getData('issueId')
    const projectId_ = e.dataTransfer.getData('projectId')
    try {
      await updateIssue.mutateAsync({ issueId, data: { status } })
    } catch {
      toast.error('Failed to move issue')
    }
  }

  if (isLoading) return (
    <div className="flex items-center justify-center h-full text-slate-500">Loading board...</div>
  )

  return (
    <div className="flex flex-col h-screen">
      <div className="border-b border-slate-800 px-6 py-4 flex-shrink-0">
        <h1 className="text-lg font-semibold text-white">{currentProject?.name} — Board</h1>
        <p className="text-xs text-slate-500 mt-0.5">{data?.total || 0} issues</p>
      </div>

      <div className="flex-1 overflow-x-auto p-6">
        <div className="flex gap-4 h-full" style={{ minWidth: `${COLUMNS.length * 280}px` }}>
          {COLUMNS.map((status) => {
            const issues = issuesByStatus(status)
            const config = statusConfig[status]

            return (
              <div
                key={status}
                className="flex flex-col w-70 flex-shrink-0"
                style={{ width: 272 }}
                onDragOver={e => e.preventDefault()}
                onDrop={e => handleDrop(e, status)}
              >
                <div className="flex items-center gap-2 mb-3 px-1">
                  <div className={cn('w-2 h-2 rounded-full', config.dot)} />
                  <span className="text-sm font-medium text-slate-300">{config.label}</span>
                  <span className="text-xs text-slate-500 ml-auto">{issues.length}</span>
                </div>

                <div className="flex-1 space-y-2 overflow-y-auto">
                  {issues.map((issue) => (
                    <div
                      key={issue.id}
                      draggable
                      onDragStart={e => {
                        e.dataTransfer.setData('issueId', issue.id)
                        e.dataTransfer.setData('projectId', issue.project_id)
                      }}
                      className="bg-slate-900 border border-slate-800 rounded-lg p-3 cursor-grab active:cursor-grabbing hover:border-slate-700 transition-colors"
                    >
                      <p className={cn('text-sm text-white mb-2 leading-snug', issue.status === 'cancelled' && 'line-through text-slate-500')}>
                        {issue.title}
                      </p>
                      <div className="flex items-center justify-between">
                        <span className={cn('text-xs', priorityConfig[issue.priority].color)}>
                          {priorityConfig[issue.priority].icon}
                        </span>
                        {issue.due_date && (
                          <span className="text-xs text-slate-500">
                            {new Date(issue.due_date).toLocaleDateString('en-US', { month: 'short', day: 'numeric' })}
                          </span>
                        )}
                      </div>
                    </div>
                  ))}

                  {issues.length === 0 && (
                    <div className="border border-dashed border-slate-800 rounded-lg p-4 text-center text-xs text-slate-600">
                      Drop issues here
                    </div>
                  )}
                </div>
              </div>
            )
          })}
        </div>
      </div>
    </div>
  )
}

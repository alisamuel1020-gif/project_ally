'use client'

import { useParams } from 'next/navigation'
import { useIssues, useUpdateIssue } from '@/hooks/useIssues'
import { useWorkspaceStore } from '@/store/workspace'
import { IssueStatus } from '@/types'
import { statusConfig, priorityConfig, cn } from '@/lib/utils'
import { toast } from 'sonner'

const COLUMNS: IssueStatus[] = [
  'backlog',
  'todo',
  'in_progress',
  'in_review',
  'done',
  'cancelled',
]

export default function BoardPage() {
  const { projectId } = useParams<{ projectId: string }>()
  const { currentProject } = useWorkspaceStore()
  const { data, isLoading, isError } = useIssues(projectId, {
    page_size: 100,
  })
  const updateIssue = useUpdateIssue()

  const issuesByStatus = (status: IssueStatus) =>
    (data?.issues || []).filter((issue) => issue.status === status)

  const handleDrop = async (
    event: React.DragEvent<HTMLDivElement>,
    status: IssueStatus
  ) => {
    event.preventDefault()

    const issueId = event.dataTransfer.getData('issueId')
    if (!issueId) return

    try {
      await updateIssue.mutateAsync({
        issueId,
        data: { status },
      })
      toast.success(`Issue moved to ${statusConfig[status].label}`)
    } catch {
      toast.error('Failed to move issue')
    }
  }

  if (isLoading) {
    return (
      <div className="flex h-full items-center justify-center text-slate-500">
        Loading board...
      </div>
    )
  }

  if (isError) {
    return (
      <div className="flex h-full items-center justify-center text-red-400">
        Failed to load the project board. Please try again.
      </div>
    )
  }

  return (
    <div className="flex h-screen flex-col">
      <div className="flex-shrink-0 border-b border-slate-800 px-6 py-4">
        <h1 className="text-lg font-semibold text-white">
          {currentProject?.name || 'Project'} — Board
        </h1>
        <p className="mt-0.5 text-xs text-slate-500">
          {data?.total || 0} issues
        </p>
      </div>

      <div className="flex-1 overflow-x-auto p-6">
        <div
          className="flex h-full gap-4"
          style={{ minWidth: `${COLUMNS.length * 280}px` }}
        >
          {COLUMNS.map((status) => {
            const issues = issuesByStatus(status)
            const config = statusConfig[status]

            return (
              <div
                key={status}
                className="flex w-[272px] flex-shrink-0 flex-col"
                onDragOver={(event) => event.preventDefault()}
                onDrop={(event) => handleDrop(event, status)}
              >
                <div className="mb-3 flex items-center gap-2 px-1">
                  <div className={cn('h-2 w-2 rounded-full', config.dot)} />
                  <span className="text-sm font-medium text-slate-300">
                    {config.label}
                  </span>
                  <span className="ml-auto text-xs text-slate-500">
                    {issues.length}
                  </span>
                </div>

                <div className="flex-1 space-y-2 overflow-y-auto">
                  {issues.map((issue) => (
                    <div
                      key={issue.id}
                      draggable
                      onDragStart={(event) => {
                        event.dataTransfer.setData('issueId', issue.id)
                      }}
                      className="cursor-grab rounded-lg border border-slate-800 bg-slate-900 p-3 transition-colors hover:border-slate-700 active:cursor-grabbing"
                    >
                      <p
                        className={cn(
                          'mb-2 text-sm leading-snug text-white',
                          issue.status === 'cancelled' &&
                            'text-slate-500 line-through'
                        )}
                      >
                        {issue.title}
                      </p>

                      <div className="flex items-center justify-between">
                        <span
                          className={cn(
                            'text-xs',
                            priorityConfig[issue.priority].color
                          )}
                        >
                          {priorityConfig[issue.priority].icon}{' '}
                          {priorityConfig[issue.priority].label}
                        </span>

                        {issue.due_date && (
                          <span className="text-xs text-slate-500">
                            {new Date(issue.due_date).toLocaleDateString(
                              'en-US',
                              { month: 'short', day: 'numeric' }
                            )}
                          </span>
                        )}
                      </div>
                    </div>
                  ))}

                  {issues.length === 0 && (
                    <div className="rounded-lg border border-dashed border-slate-800 p-4 text-center text-xs text-slate-600">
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

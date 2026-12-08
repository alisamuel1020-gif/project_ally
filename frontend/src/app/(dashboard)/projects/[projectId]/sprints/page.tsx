'use client'

import { useState } from 'react'
import { useParams } from 'next/navigation'
import { useSprints, useCreateSprint, useUpdateSprint } from '@/hooks/useSprints'
import { useWorkspaceStore } from '@/store/workspace'
import { Sprint } from '@/types'
import { formatDate, cn } from '@/lib/utils'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogTrigger } from '@/components/ui/dialog'
import { toast } from 'sonner'
import { Plus, Play, CheckCircle2, Clock } from 'lucide-react'

const sprintStatusConfig = {
  planned:   { label: 'Planned',   color: 'text-slate-400',   bg: 'bg-slate-800',       icon: Clock },
  active:    { label: 'Active',    color: 'text-violet-400',  bg: 'bg-violet-900/30',   icon: Play },
  completed: { label: 'Completed', color: 'text-emerald-400', bg: 'bg-emerald-900/30',  icon: CheckCircle2 },
}

export default function SprintsPage() {
  const { projectId } = useParams<{ projectId: string }>()
  const { currentProject } = useWorkspaceStore()
  const { data: sprints, isLoading } = useSprints(projectId)
  const createSprint = useCreateSprint()
  const updateSprint = useUpdateSprint()
  const [open, setOpen] = useState(false)
  const [form, setForm] = useState({ name: '', goal: '', start_date: '', end_date: '' })

  const handleCreate = async () => {
    if (!form.name.trim()) return
    try {
      await createSprint.mutateAsync({
        projectId,
        data: {
          name: form.name,
          goal: form.goal || undefined,
          start_date: form.start_date || undefined,
          end_date: form.end_date || undefined,
        } as Partial<Sprint>,
      })
      setOpen(false)
      setForm({ name: '', goal: '', start_date: '', end_date: '' })
      toast.success('Sprint created')
    } catch {
      toast.error('Failed to create sprint')
    }
  }

  const handleActivate = async (sprint: Sprint) => {
    try {
      await updateSprint.mutateAsync({ sprintId: sprint.id, projectId, data: { status: 'active' } })
      toast.success('Sprint activated')
    } catch (e: unknown) {
      const msg = e instanceof Error ? e.message : 'Failed to activate sprint'
      toast.error(msg.includes('active') ? 'A sprint is already active' : msg)
    }
  }

  const handleComplete = async (sprint: Sprint) => {
    try {
      await updateSprint.mutateAsync({ sprintId: sprint.id, projectId, data: { status: 'completed' } })
      toast.success('Sprint completed')
    } catch {
      toast.error('Failed to complete sprint')
    }
  }

  return (
    <div className="flex flex-col h-screen">
      <div className="border-b border-slate-800 px-6 py-4 flex-shrink-0 flex items-center justify-between">
        <div>
          <h1 className="text-lg font-semibold text-white">{currentProject?.name} — Sprints</h1>
          <p className="text-xs text-slate-500 mt-0.5">{sprints?.length || 0} sprints</p>
        </div>
        <Dialog open={open} onOpenChange={setOpen}>
          <DialogTrigger asChild>
            <Button size="sm" className="bg-violet-600 hover:bg-violet-700 text-white h-8">
              <Plus size={14} className="mr-1" /> New sprint
            </Button>
          </DialogTrigger>
          <DialogContent className="bg-slate-900 border-slate-700 text-white">
            <DialogHeader><DialogTitle>Create sprint</DialogTitle></DialogHeader>
            <div className="space-y-4 pt-2">
              <div className="space-y-1.5">
                <Label className="text-slate-300">Name</Label>
                <Input value={form.name} onChange={e => setForm(f => ({ ...f, name: e.target.value }))}
                  placeholder="Sprint 1" className="bg-slate-800 border-slate-700 text-white" />
              </div>
              <div className="space-y-1.5">
                <Label className="text-slate-300">Goal</Label>
                <Input value={form.goal} onChange={e => setForm(f => ({ ...f, goal: e.target.value }))}
                  placeholder="What do you want to achieve?" className="bg-slate-800 border-slate-700 text-white" />
              </div>
              <div className="grid grid-cols-2 gap-3">
                <div className="space-y-1.5">
                  <Label className="text-slate-300">Start date</Label>
                  <Input type="date" value={form.start_date} onChange={e => setForm(f => ({ ...f, start_date: e.target.value }))}
                    className="bg-slate-800 border-slate-700 text-white" />
                </div>
                <div className="space-y-1.5">
                  <Label className="text-slate-300">End date</Label>
                  <Input type="date" value={form.end_date} onChange={e => setForm(f => ({ ...f, end_date: e.target.value }))}
                    className="bg-slate-800 border-slate-700 text-white" />
                </div>
              </div>
              <Button onClick={handleCreate} disabled={createSprint.isPending}
                className="w-full bg-violet-600 hover:bg-violet-700">
                {createSprint.isPending ? 'Creating...' : 'Create sprint'}
              </Button>
            </div>
          </DialogContent>
        </Dialog>
      </div>

      <div className="flex-1 overflow-auto p-6 space-y-3">
        {isLoading ? (
          <div className="text-slate-500 text-center py-8">Loading sprints...</div>
        ) : sprints?.length === 0 ? (
          <div className="text-center py-16">
            <p className="text-slate-500 mb-3">No sprints yet</p>
            <Button size="sm" variant="outline" onClick={() => setOpen(true)}
              className="border-slate-700 text-slate-300 hover:bg-slate-800">
              <Plus size={14} className="mr-1" /> Create first sprint
            </Button>
          </div>
        ) : (
          sprints?.map((sprint: Sprint) => {
            const cfg = sprintStatusConfig[sprint.status]
            const Icon = cfg.icon
            return (
              <div key={sprint.id} className="bg-slate-900 border border-slate-800 rounded-xl p-5 hover:border-slate-700 transition-colors">
                <div className="flex items-start justify-between gap-4">
                  <div className="flex-1">
                    <div className="flex items-center gap-2 mb-1">
                      <span className={cn('inline-flex items-center gap-1 text-xs px-2 py-0.5 rounded-full font-medium', cfg.bg, cfg.color)}>
                        <Icon size={11} />
                        {cfg.label}
                      </span>
                    </div>
                    <h3 className="text-white font-medium">{sprint.name}</h3>
                    {sprint.goal && <p className="text-slate-400 text-sm mt-1">{sprint.goal}</p>}
                    {(sprint.start_date || sprint.end_date) && (
                      <p className="text-slate-500 text-xs mt-2">
                        {sprint.start_date && formatDate(sprint.start_date)}
                        {sprint.start_date && sprint.end_date && ' → '}
                        {sprint.end_date && formatDate(sprint.end_date)}
                      </p>
                    )}
                  </div>
                  <div className="flex gap-2 flex-shrink-0">
                    {sprint.status === 'planned' && (
                      <Button size="sm" onClick={() => handleActivate(sprint)}
                        className="bg-violet-600/20 text-violet-400 hover:bg-violet-600/30 border border-violet-600/30 h-7 text-xs">
                        Start sprint
                      </Button>
                    )}
                    {sprint.status === 'active' && (
                      <Button size="sm" onClick={() => handleComplete(sprint)}
                        className="bg-emerald-600/20 text-emerald-400 hover:bg-emerald-600/30 border border-emerald-600/30 h-7 text-xs">
                        Complete
                      </Button>
                    )}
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

import { clsx, type ClassValue } from 'clsx'
import { twMerge } from 'tailwind-merge'
import { IssueStatus, IssuePriority } from '@/types'

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs))
}

export const statusConfig: Record<IssueStatus, { label: string; color: string; dot: string }> = {
  backlog:     { label: 'Backlog',     color: 'bg-slate-100 text-slate-600 dark:bg-slate-800 dark:text-slate-400', dot: 'bg-slate-400' },
  todo:        { label: 'Todo',        color: 'bg-blue-50 text-blue-600 dark:bg-blue-900/30 dark:text-blue-400',   dot: 'bg-blue-400' },
  in_progress: { label: 'In Progress', color: 'bg-violet-50 text-violet-600 dark:bg-violet-900/30 dark:text-violet-400', dot: 'bg-violet-500' },
  in_review:   { label: 'In Review',   color: 'bg-amber-50 text-amber-600 dark:bg-amber-900/30 dark:text-amber-400', dot: 'bg-amber-400' },
  done:        { label: 'Done',        color: 'bg-emerald-50 text-emerald-600 dark:bg-emerald-900/30 dark:text-emerald-400', dot: 'bg-emerald-500' },
  cancelled:   { label: 'Cancelled',   color: 'bg-slate-100 text-slate-500 dark:bg-slate-800 dark:text-slate-500', dot: 'bg-slate-300' },
}

export const priorityConfig: Record<IssuePriority, { label: string; color: string; icon: string }> = {
  urgent: { label: 'Urgent', color: 'text-red-500',    icon: '🔴' },
  high:   { label: 'High',   color: 'text-orange-500', icon: '🟠' },
  medium: { label: 'Medium', color: 'text-amber-500',  icon: '🟡' },
  low:    { label: 'Low',    color: 'text-blue-400',   icon: '🔵' },
  none:   { label: 'None',   color: 'text-slate-400',  icon: '⚪' },
}

export function formatDate(dateStr: string): string {
  return new Date(dateStr).toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' })
}

export function formatRelativeTime(dateStr: string): string {
  const diff = Date.now() - new Date(dateStr).getTime()
  const mins = Math.floor(diff / 60000)
  if (mins < 1) return 'just now'
  if (mins < 60) return `${mins}m ago`
  const hours = Math.floor(mins / 60)
  if (hours < 24) return `${hours}h ago`
  const days = Math.floor(hours / 24)
  if (days < 7) return `${days}d ago`
  return formatDate(dateStr)
}

export function getInitials(name: string): string {
  return name.split(' ').map((n) => n[0]).join('').toUpperCase().slice(0, 2)
}

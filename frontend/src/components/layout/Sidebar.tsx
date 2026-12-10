'use client'

import Link from 'next/link'
import WorkspaceSwitcher from '@/components/layout/WorkspaceSwitcher'
import { usePathname } from 'next/navigation'
import { useWorkspaceStore } from '@/store/workspace'
import { useAuthStore } from '@/store/auth'
import { useLogout } from '@/hooks/useAuth'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import { getInitials } from '@/lib/utils'
import {
  LayoutList, LayoutDashboard, RefreshCw, Settings, LogOut, Users, Layers
} from 'lucide-react'
import { cn } from '@/lib/utils'

const navItems = [
  { icon: LayoutDashboard, label: 'Dashboard', href: '/dashboard' },
  { icon: LayoutList, label: 'Issues', href: 'issues' },
  { icon: Layers, label: 'Board', href: 'board' },
  { icon: RefreshCw, label: 'Sprints', href: 'sprints' },
  { icon: Users, label: 'Members', href: '/settings#members' },
]

export default function Sidebar() {
  const pathname = usePathname()
  const { currentProject } = useWorkspaceStore()
  const { user } = useAuthStore()
  const logout = useLogout()

  const getHref = (item: typeof navItems[0]) => {
    if (item.href.startsWith('/')) return item.href
    if (!currentProject) return '/dashboard'
    return `/projects/${currentProject.id}/${item.href}`
  }

  return (
    <aside className="w-14 bg-slate-900 border-r border-slate-800 flex flex-col items-center py-3 gap-2 fixed left-0 top-0 h-screen z-40">
      <Link href="/dashboard" className="mb-2">
        <div className="w-8 h-8 rounded-lg bg-violet-600 flex items-center justify-center">
          <span className="text-white font-bold text-sm">A</span>
        </div>
      </Link>

      <div className="mb-2 flex justify-center">
        <WorkspaceSwitcher />
      </div>

      <div className="flex flex-col gap-1 flex-1 w-full px-2">
        {navItems.map((item) => {
          const href = getHref(item)
          const isActive = item.href === '/dashboard'
            ? pathname === '/dashboard'
            : item.href.startsWith('/')
              ? pathname === '/settings'
              : pathname.includes(item.href)

          return (
            <Tooltip key={item.href} delayDuration={0}>
              <TooltipTrigger asChild>
                <Link
                  href={href}
                  className={cn(
                    'w-10 h-10 rounded-lg flex items-center justify-center transition-colors',
                    isActive
                      ? 'bg-violet-600/20 text-violet-400'
                      : 'text-slate-500 hover:text-slate-300 hover:bg-slate-800'
                  )}
                >
                  <item.icon size={18} />
                </Link>
              </TooltipTrigger>
              <TooltipContent side="right" className="bg-slate-800 text-slate-200 border-slate-700">
                {item.label}
              </TooltipContent>
            </Tooltip>
          )
        })}
      </div>

      <div className="flex flex-col gap-1 w-full px-2 mt-auto">
        <Tooltip delayDuration={0}>
          <TooltipTrigger asChild>
            <Link href="/settings" className="w-10 h-10 rounded-lg flex items-center justify-center text-slate-500 hover:text-slate-300 hover:bg-slate-800 transition-colors">
              <Settings size={18} />
            </Link>
          </TooltipTrigger>
          <TooltipContent side="right" className="bg-slate-800 text-slate-200 border-slate-700">Settings</TooltipContent>
        </Tooltip>

        <Tooltip delayDuration={0}>
          <TooltipTrigger asChild>
            <button onClick={logout} className="w-10 h-10 rounded-lg flex items-center justify-center text-slate-500 hover:text-red-400 hover:bg-slate-800 transition-colors">
              <LogOut size={18} />
            </button>
          </TooltipTrigger>
          <TooltipContent side="right" className="bg-slate-800 text-slate-200 border-slate-700">Sign out</TooltipContent>
        </Tooltip>

        <Tooltip delayDuration={0}>
          <TooltipTrigger asChild>
            <div className="w-10 h-10 flex items-center justify-center cursor-pointer">
              <Avatar className="w-7 h-7">
                <AvatarFallback className="bg-violet-700 text-white text-xs">
                  {user ? getInitials(user.name) : 'U'}
                </AvatarFallback>
              </Avatar>
            </div>
          </TooltipTrigger>
          <TooltipContent side="right" className="bg-slate-800 text-slate-200 border-slate-700">
            {user?.name}
          </TooltipContent>
        </Tooltip>
      </div>
    </aside>
  )
}

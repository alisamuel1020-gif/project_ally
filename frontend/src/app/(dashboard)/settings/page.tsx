'use client'

import { useWorkspaceStore } from '@/store/workspace'
import { useAuthStore } from '@/store/auth'
import { useMembers } from '@/hooks/useWorkspaces'
import { getInitials, formatDate } from '@/lib/utils'
import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import { Badge } from '@/components/ui/badge'

const roleColors = {
  admin:  'bg-violet-900/40 text-violet-300 border-violet-700/40',
  member: 'bg-blue-900/40 text-blue-300 border-blue-700/40',
  viewer: 'bg-slate-800 text-slate-400 border-slate-700',
}

export default function SettingsPage() {
  const { currentWorkspace } = useWorkspaceStore()
  const { user } = useAuthStore()
  const { data: members } = useMembers(currentWorkspace?.id || '')

  return (
    <div className="p-8 max-w-2xl">
      <h1 className="text-2xl font-semibold text-white mb-8">Settings</h1>

      {/* Profile */}
      <section className="mb-8">
        <h2 className="text-xs font-medium text-slate-500 uppercase tracking-wider mb-4">Your profile</h2>
        <div className="bg-slate-900 border border-slate-800 rounded-xl p-5">
          <div className="flex items-center gap-4">
            <Avatar className="w-12 h-12">
              <AvatarFallback className="bg-violet-700 text-white text-sm font-medium">
                {user ? getInitials(user.name) : 'U'}
              </AvatarFallback>
            </Avatar>
            <div>
              <p className="text-white font-medium">{user?.name}</p>
              <p className="text-slate-400 text-sm">{user?.email}</p>
              <p className="text-slate-500 text-xs mt-0.5">Member since {user ? formatDate(user.created_at) : '—'}</p>
            </div>
          </div>
        </div>
      </section>

      {/* Workspace */}
      {currentWorkspace && (
        <section className="mb-8">
          <h2 className="text-xs font-medium text-slate-500 uppercase tracking-wider mb-4">Workspace</h2>
          <div className="bg-slate-900 border border-slate-800 rounded-xl p-5 space-y-3">
            <div className="flex justify-between text-sm">
              <span className="text-slate-400">Name</span>
              <span className="text-white">{currentWorkspace.name}</span>
            </div>
            <div className="flex justify-between text-sm">
              <span className="text-slate-400">Slug</span>
              <span className="text-slate-300 font-mono text-xs bg-slate-800 px-2 py-0.5 rounded">{currentWorkspace.slug}</span>
            </div>
            <div className="flex justify-between text-sm">
              <span className="text-slate-400">Created</span>
              <span className="text-white">{formatDate(currentWorkspace.created_at)}</span>
            </div>
          </div>
        </section>
      )}

      {/* Members */}
      {currentWorkspace && members && (
        <section>
          <h2 className="text-xs font-medium text-slate-500 uppercase tracking-wider mb-4">
            Members ({members.length})
          </h2>
          <div className="bg-slate-900 border border-slate-800 rounded-xl overflow-hidden">
            {members.map((member, i) => (
              <div key={member.id} className={`flex items-center gap-3 p-4 ${i < members.length - 1 ? 'border-b border-slate-800' : ''}`}>
                <Avatar className="w-8 h-8">
                  <AvatarFallback className="bg-slate-700 text-white text-xs">
                    {getInitials(member.name)}
                  </AvatarFallback>
                </Avatar>
                <div className="flex-1">
                  <p className="text-white text-sm font-medium">{member.name}</p>
                  <p className="text-slate-500 text-xs">{member.email}</p>
                </div>
                <span className={`text-xs px-2 py-0.5 rounded-full border font-medium ${roleColors[member.role]}`}>
                  {member.role}
                </span>
              </div>
            ))}
          </div>
        </section>
      )}
    </div>
  )
}

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import api from '@/lib/api'
import { ApiResponse, Member, Workspace } from '@/types'

export function useWorkspaces() {
  return useQuery({
    queryKey: ['workspaces'],
    queryFn: async () => {
      const res = await api.get<ApiResponse<Workspace[]>>('/workspaces')
      return res.data.data
    },
  })
}

export function useWorkspace(id: string) {
  return useQuery({
    queryKey: ['workspace', id],
    queryFn: async () => {
      const res = await api.get<ApiResponse<Workspace>>(`/workspaces/${id}`)
      return res.data.data
    },
    enabled: !!id,
  })
}

export function useCreateWorkspace() {
  const qc = useQueryClient()

  return useMutation({
    mutationFn: async (data: { name: string; slug: string }) => {
      const res = await api.post<ApiResponse<Workspace>>('/workspaces', data)
      return res.data.data
    },
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['workspaces'] })
    },
  })
}

export function useMembers(workspaceId: string) {
  return useQuery({
    queryKey: ['members', workspaceId],
    queryFn: async () => {
      const res = await api.get<ApiResponse<Member[]>>(
        `/workspaces/${workspaceId}/members`
      )
      return res.data.data
    },
    enabled: !!workspaceId,
  })
}

export function useRenameWorkspace() {
  const qc = useQueryClient()

  return useMutation({
    mutationFn: async ({
      workspaceId,
      name,
    }: {
      workspaceId: string
      name: string
    }) => {
      const res = await api.put<ApiResponse<Workspace>>(
        `/workspaces/${workspaceId}`,
        { name }
      )
      return res.data.data
    },
    onSuccess: (workspace) => {
      qc.setQueryData(['workspace', workspace.id], workspace)
      qc.invalidateQueries({ queryKey: ['workspaces'] })
    },
  })
}

export function useDeleteWorkspace() {
  const qc = useQueryClient()

  return useMutation({
    mutationFn: async (workspaceId: string) => {
      await api.delete(`/workspaces/${workspaceId}`)
      return workspaceId
    },
    onSuccess: (workspaceId) => {
      qc.removeQueries({ queryKey: ['workspace', workspaceId] })
      qc.removeQueries({ queryKey: ['members', workspaceId] })
      qc.removeQueries({ queryKey: ['projects', workspaceId] })
      qc.invalidateQueries({ queryKey: ['workspaces'] })
    },
  })
}

export function useLeaveWorkspace() {
  const qc = useQueryClient()

  return useMutation({
    mutationFn: async (workspaceId: string) => {
      await api.post(`/workspaces/${workspaceId}/leave`)
      return workspaceId
    },
    onSuccess: (workspaceId) => {
      qc.removeQueries({ queryKey: ['workspace', workspaceId] })
      qc.removeQueries({ queryKey: ['members', workspaceId] })
      qc.removeQueries({ queryKey: ['projects', workspaceId] })
      qc.invalidateQueries({ queryKey: ['workspaces'] })
    },
  })
}

export function useRemoveMember() {
  const qc = useQueryClient()

  return useMutation({
    mutationFn: async ({
      workspaceId,
      userId,
    }: {
      workspaceId: string
      userId: string
    }) => {
      await api.delete(`/workspaces/${workspaceId}/members/${userId}`)
    },
    onSuccess: (_, { workspaceId }) => {
      qc.invalidateQueries({ queryKey: ['members', workspaceId] })
    },
  })
}

export function useUpdateMemberRole() {
  const qc = useQueryClient()

  return useMutation({
    mutationFn: async ({
      workspaceId,
      userId,
      role,
    }: {
      workspaceId: string
      userId: string
      role: Member['role']
    }) => {
      const res = await api.put<ApiResponse<Member>>(
        `/workspaces/${workspaceId}/members/${userId}`,
        { role }
      )
      return res.data.data
    },
    onSuccess: (_, { workspaceId }) => {
      qc.invalidateQueries({ queryKey: ['members', workspaceId] })
    },
  })
}

export function useAddWorkspaceMember() {
  const qc = useQueryClient()

  return useMutation({
    mutationFn: async ({
      workspaceId,
      email,
      role,
    }: {
      workspaceId: string
      email: string
      role: Member['role']
    }) => {
      const res = await api.post<ApiResponse<Member>>(
        `/workspaces/${workspaceId}/members`,
        { email, role }
      )
      return res.data.data
    },
    onSuccess: (_, { workspaceId }) => {
      qc.invalidateQueries({ queryKey: ['members', workspaceId] })
    },
  })
}

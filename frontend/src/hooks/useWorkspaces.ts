import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import api from '@/lib/api'
import { Workspace, Member, ApiResponse } from '@/types'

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
    onSuccess: () => qc.invalidateQueries({ queryKey: ['workspaces'] }),
  })
}

export function useMembers(workspaceId: string) {
  return useQuery({
    queryKey: ['members', workspaceId],
    queryFn: async () => {
      const res = await api.get<ApiResponse<Member[]>>(`/workspaces/${workspaceId}/members`)
      return res.data.data
    },
    enabled: !!workspaceId,
  })
}

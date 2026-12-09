import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import api from '@/lib/api'
import { Project, ApiResponse } from '@/types'

export function useProjects(workspaceId: string) {
  return useQuery({
    queryKey: ['projects', workspaceId],
    queryFn: async () => {
      const res = await api.get<ApiResponse<Project[]>>(
        `/workspaces/${workspaceId}/projects`
      )
      return res.data.data
    },
    enabled: !!workspaceId,
  })
}

export function useCreateProject() {
  const qc = useQueryClient()

  return useMutation({
    mutationFn: async ({
      workspaceId,
      data,
    }: {
      workspaceId: string
      data: { name: string; description?: string }
    }) => {
      const res = await api.post<ApiResponse<Project>>(
        `/workspaces/${workspaceId}/projects`,
        data
      )
      return res.data.data
    },
    onSuccess: (_, { workspaceId }) =>
      qc.invalidateQueries({ queryKey: ['projects', workspaceId] }),
  })
}

export function useUpdateProject() {
  const qc = useQueryClient()

  return useMutation({
    mutationFn: async ({
      projectId,
      workspaceId,
      data,
    }: {
      projectId: string
      workspaceId: string
      data: {
        name?: string
        description?: string
        status?: 'active' | 'archived'
      }
    }) => {
      const res = await api.patch<ApiResponse<Project>>(
        `/projects/${projectId}`,
        data
      )
      return res.data.data
    },
    onSuccess: (_, { workspaceId }) =>
      qc.invalidateQueries({ queryKey: ['projects', workspaceId] }),
  })
}

export function useDeleteProject() {
  const qc = useQueryClient()

  return useMutation({
    mutationFn: async ({
      projectId,
    }: {
      projectId: string
      workspaceId: string
    }) => {
      await api.delete(`/projects/${projectId}`)
    },
    onSuccess: (_, { workspaceId }) =>
      qc.invalidateQueries({ queryKey: ['projects', workspaceId] }),
  })
}

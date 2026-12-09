import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import api from '@/lib/api'
import { Sprint, ApiResponse } from '@/types'

export function useSprints(projectId: string) {
  return useQuery({
    queryKey: ['sprints', projectId],
    queryFn: async () => {
      const res = await api.get<ApiResponse<Sprint[]>>(
        `/projects/${projectId}/sprints`
      )
      return res.data.data
    },
    enabled: !!projectId,
  })
}

export function useCreateSprint() {
  const qc = useQueryClient()

  return useMutation({
    mutationFn: async ({
      projectId,
      data,
    }: {
      projectId: string
      data: Partial<Sprint>
    }) => {
      const res = await api.post<ApiResponse<Sprint>>(
        `/projects/${projectId}/sprints`,
        data
      )
      return res.data.data
    },
    onSuccess: (_, { projectId }) =>
      qc.invalidateQueries({ queryKey: ['sprints', projectId] }),
  })
}

export function useUpdateSprint() {
  const qc = useQueryClient()

  return useMutation({
    mutationFn: async ({
      sprintId,
      data,
    }: {
      sprintId: string
      projectId: string
      data: Partial<Sprint>
    }) => {
      const res = await api.put<ApiResponse<Sprint>>(
        `/sprints/${sprintId}`,
        data
      )
      return res.data.data
    },
    onSuccess: (data) =>
      qc.invalidateQueries({ queryKey: ['sprints', data.project_id] }),
  })
}

export function useAddIssueToSprint() {
  const qc = useQueryClient()

  return useMutation({
    mutationFn: async ({
      sprintId,
      issueId,
    }: {
      sprintId: string
      issueId: string
      projectId: string
    }) => {
      await api.post(`/sprints/${sprintId}/issues`, {
        issue_id: issueId,
      })
      return { sprintId, issueId }
    },
    onSuccess: (_, { projectId }) => {
      qc.invalidateQueries({ queryKey: ['sprints', projectId] })
      qc.invalidateQueries({ queryKey: ['issues', projectId] })
    },
  })
}

export function useRemoveIssueFromSprint() {
  const qc = useQueryClient()

  return useMutation({
    mutationFn: async ({
      sprintId,
      issueId,
    }: {
      sprintId: string
      issueId: string
      projectId: string
    }) => {
      await api.delete(`/sprints/${sprintId}/issues/${issueId}`)
      return { sprintId, issueId }
    },
    onSuccess: (_, { projectId }) => {
      qc.invalidateQueries({ queryKey: ['sprints', projectId] })
      qc.invalidateQueries({ queryKey: ['issues', projectId] })
    },
  })
}

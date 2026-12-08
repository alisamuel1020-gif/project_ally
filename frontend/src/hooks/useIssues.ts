import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import api from '@/lib/api'
import { Issue, IssueListResponse, ApiResponse } from '@/types'

interface IssueFilters {
  status?: string
  priority?: string
  page?: number
  page_size?: number
}

export function useIssues(projectId: string, filters: IssueFilters = {}) {
  return useQuery({
    queryKey: ['issues', projectId, filters],
    queryFn: async () => {
      const params = new URLSearchParams()
      if (filters.status) params.set('status', filters.status)
      if (filters.priority) params.set('priority', filters.priority)
      params.set('page', String(filters.page || 1))
      params.set('page_size', String(filters.page_size || 50))
      const res = await api.get<ApiResponse<IssueListResponse>>(`/projects/${projectId}/issues?${params}`)
      return res.data.data
    },
    enabled: !!projectId,
  })
}

export function useIssue(issueId: string) {
  return useQuery({
    queryKey: ['issue', issueId],
    queryFn: async () => {
      const res = await api.get<ApiResponse<Issue>>(`/issues/${issueId}`)
      return res.data.data
    },
    enabled: !!issueId,
  })
}

export function useCreateIssue() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: async ({ projectId, data }: { projectId: string; data: Partial<Issue> }) => {
      const res = await api.post<ApiResponse<Issue>>(`/projects/${projectId}/issues`, data)
      return res.data.data
    },
    onSuccess: (_, { projectId }) => qc.invalidateQueries({ queryKey: ['issues', projectId] }),
  })
}

export function useUpdateIssue() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: async ({ issueId, data }: { issueId: string; data: Partial<Issue> }) => {
      const res = await api.put<ApiResponse<Issue>>(`/issues/${issueId}`, data)
      return res.data.data
    },
    onSuccess: (data) => {
      qc.invalidateQueries({ queryKey: ['issues', data.project_id] })
      qc.invalidateQueries({ queryKey: ['issue', data.id] })
    },
  })
}

export function useDeleteIssue() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: async ({ issueId, projectId }: { issueId: string; projectId: string }) => {
      await api.delete(`/issues/${issueId}`)
      return { issueId, projectId }
    },
    onSuccess: (_, { projectId }) => qc.invalidateQueries({ queryKey: ['issues', projectId] }),
  })
}

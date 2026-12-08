import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import api from '@/lib/api'
import { Comment, ApiResponse } from '@/types'

export function useComments(issueId: string) {
  return useQuery({
    queryKey: ['comments', issueId],
    queryFn: async () => {
      const res = await api.get<ApiResponse<Comment[]>>(`/issues/${issueId}/comments`)
      return res.data.data
    },
    enabled: !!issueId,
  })
}

export function useCreateComment() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: async ({ issueId, body }: { issueId: string; body: string }) => {
      const res = await api.post<ApiResponse<Comment>>(`/issues/${issueId}/comments`, { body })
      return res.data.data
    },
    onSuccess: (_, { issueId }) => qc.invalidateQueries({ queryKey: ['comments', issueId] }),
  })
}

export function useDeleteComment() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: async ({ commentId, issueId }: { commentId: string; issueId: string }) => {
      await api.delete(`/comments/${commentId}`)
      return { issueId }
    },
    onSuccess: (_, { issueId }) => qc.invalidateQueries({ queryKey: ['comments', issueId] }),
  })
}

export interface User {
  id: string
  name: string
  email: string
  avatar_url: string | null
  created_at: string
}

export interface AuthResponse {
  access_token: string
  refresh_token: string
  user: User
}

export interface Workspace {
  id: string
  name: string
  slug: string
  owner_id: string | null
  created_at: string
  updated_at: string
}

export interface Member {
  id: string
  workspace_id: string
  user_id: string
  name: string
  email: string
  role: 'admin' | 'member' | 'viewer'
  joined_at: string
}

export interface Project {
  id: string
  workspace_id: string
  name: string
  description: string | null
  status: 'active' | 'archived'
  created_at: string
  updated_at: string
}

export type IssueStatus = 'backlog' | 'todo' | 'in_progress' | 'in_review' | 'done' | 'cancelled'
export type IssuePriority = 'none' | 'low' | 'medium' | 'high' | 'urgent'

export interface Issue {
  id: string
  project_id: string
  sprint_id: string | null
  title: string
  description: string | null
  status: IssueStatus
  priority: IssuePriority
  assignee_id: string | null
  reporter_id: string | null
  estimate: number | null
  due_date: string | null
  created_at: string
  updated_at: string
}

export interface IssueListResponse {
  issues: Issue[]
  total: number
  page: number
  page_size: number
}

export interface Comment {
  id: string
  issue_id: string
  author_id: string | null
  body: string
  created_at: string
  updated_at: string
}

export interface Sprint {
  id: string
  project_id: string
  name: string
  goal: string | null
  start_date: string | null
  end_date: string | null
  status: 'planned' | 'active' | 'completed'
  created_at: string
  updated_at: string
}

export interface Label {
  id: string
  workspace_id: string
  name: string
  color: string
}

export interface ActivityLog {
  id: string
  entity_type: string
  entity_id: string
  actor_id: string | null
  action: string
  metadata: Record<string, string> | null
  created_at: string
}

export interface ApiResponse<T> {
  success: boolean
  data: T
}

export interface ApiError {
  success: false
  error: string
}

import { create } from 'zustand'
import { persist } from 'zustand/middleware'
import { Workspace, Project } from '@/types'

interface WorkspaceState {
  currentWorkspace: Workspace | null
  currentProject: Project | null
  setCurrentWorkspace: (workspace: Workspace | null) => void
  setCurrentProject: (project: Project | null) => void
  clearWorkspace: () => void
}

export const useWorkspaceStore = create<WorkspaceState>()(
  persist(
    (set) => ({
      currentWorkspace: null,
      currentProject: null,

      setCurrentWorkspace: (workspace) =>
        set((state) => ({
          currentWorkspace: workspace,
          currentProject:
            state.currentWorkspace?.id === workspace?.id
              ? state.currentProject
              : null,
        })),

      setCurrentProject: (project) =>
        set({ currentProject: project }),

      clearWorkspace: () =>
        set({
          currentWorkspace: null,
          currentProject: null,
        }),
    }),
    {
      name: 'ally-workspace',
      skipHydration: true,
    }
  )
)

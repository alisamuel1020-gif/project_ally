'use client'

import { useEffect, useState, Suspense } from 'react'
import { useRouter } from 'next/navigation'
import { useAuthStore } from '@/store/auth'
import { useWorkspaceStore } from '@/store/workspace'
import Sidebar from '@/components/layout/Sidebar'

export default function DashboardLayout({
  children,
}: {
  children: React.ReactNode
}) {
  const [hydrated, setHydrated] = useState(false)

  const accessToken = useAuthStore((state) => state.accessToken)
  const router = useRouter()

  useEffect(() => {
    const hydrateStores = async () => {
      await Promise.all([
        useAuthStore.persist.rehydrate(),
        useWorkspaceStore.persist.rehydrate(),
      ])

      setHydrated(true)
    }

    hydrateStores()
  }, [])

  useEffect(() => {
    if (hydrated && !accessToken) {
      router.replace('/login')
    }
  }, [hydrated, accessToken, router])

  if (!hydrated || !accessToken) {
    return null
  }

  return (
    <div className="flex min-h-screen bg-slate-950">
      <Suspense fallback={<div className="w-14 min-h-screen" />}>
        <Sidebar />
      </Suspense>

      <main className="flex-1 ml-14 min-h-screen">
        <Suspense
          fallback={
            <div className="flex items-center justify-center min-h-screen text-slate-500">
              Loading page...
            </div>
          }
        >
          {children}
        </Suspense>
      </main>
    </div>
  )
}

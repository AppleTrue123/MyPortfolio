'use client'

import { ProjectGrid } from '@/components/ProjectGrid'
import { useProjects } from '@/hooks/useProjects'
import { WarmupSpinner } from '@/components/ui/WarmupSpinner'
import { Alert, AlertDescription } from '@/components/ui/Alert'
import { Button } from '@/components/ui/Button'
import { useState } from 'react'

export default function ProjectsPage() {
  const [page, setPage] = useState(1)
  const limit = 12
  const { data, loading, error } = useProjects(page, limit)

  const handleViewDetails = (project: any) => {
    console.log('Viewing details for:', project.title)
    // Implement project details modal or navigation
  }

  const handleNextPage = () => {
    if (data?.hasMore) {
      setPage(page + 1)
    }
  }

  const handlePrevPage = () => {
    if (page > 1) {
      setPage(page - 1)
    }
  }

  return (
    <div className="min-h-screen bg-gradient-to-br from-slate-50 to-slate-100 dark:from-slate-900 dark:to-slate-800">
      <div className="container mx-auto px-4 py-16 space-y-8">
        {/* Header */}
        <div className="text-center space-y-4">
          <h1 className="text-4xl font-bold text-slate-900 dark:text-white">
            All Projects
          </h1>
          <p className="text-slate-600 dark:text-slate-300 max-w-2xl mx-auto">
            A comprehensive collection of my work, showcasing various technologies and problem-solving approaches.
          </p>
        </div>

        {/* Projects Grid */}
        <ProjectGrid
          projects={data?.data || []}
          loading={loading}
          error={error}
          onViewDetails={handleViewDetails}
        />

        {/* Pagination */}
        {data && (
          <div className="flex justify-center items-center space-x-4">
            <Button
              variant="outline"
              onClick={handlePrevPage}
              disabled={page === 1}
            >
              Previous
            </Button>
            <span className="text-sm text-slate-600 dark:text-slate-300">
              Page {page} of {Math.ceil((data.total || 0) / limit)}
            </span>
            <Button
              variant="outline"
              onClick={handleNextPage}
              disabled={!data.hasMore}
            >
              Next
            </Button>
          </div>
        )}

        {/* Loading State */}
        {loading && (
          <div className="flex justify-center items-center py-12">
            <WarmupSpinner />
          </div>
        )}

        {/* Error State */}
        {error && (
          <Alert variant="destructive">
            <AlertDescription>{error}</AlertDescription>
          </Alert>
        )}
      </div>
    </div>
  )
}

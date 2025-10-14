'use client'

import React from 'react'
import { ProjectCard } from '@/components/ProjectCard'
import { Project } from '@/types/project'
import { Spinner } from '@/components/ui/Spinner'
import { Alert, AlertDescription } from '@/components/ui/Alert'
import { ProjectGridSkeleton } from '@/components/ui/Skeleton'

interface ProjectGridProps {
  projects: Project[]
  loading?: boolean
  error?: string | null
  onViewDetails?: (project: Project) => void
  className?: string
}

const ProjectGrid: React.FC<ProjectGridProps> = ({
  projects,
  loading = false,
  error,
  onViewDetails,
  className
}) => {
  if (loading) {
    return <ProjectGridSkeleton count={6} />
  }

  if (error) {
    return (
      <Alert variant="destructive">
        <AlertDescription>{error}</AlertDescription>
      </Alert>
    )
  }

  if (!projects || projects.length === 0) {
    return (
      <div className="text-center py-12">
        <p className="text-muted-foreground">No projects found.</p>
      </div>
    )
  }

  return (
    <div className={`grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6 ${className}`}>
      {projects.map((project) => (
        <ProjectCard
          key={project.id}
          project={project}
          onViewDetails={onViewDetails}
        />
      ))}
    </div>
  )
}

export { ProjectGrid }


'use client'

import { useState, useEffect } from 'react'
import { useParams } from 'next/navigation'
import { apiClient } from '@/lib/api'
import { Project } from '@/types/project'
import { Button } from '@/components/ui/Button'
import { Badge } from '@/components/ui/Badge'
import { Spinner } from '@/components/ui/Spinner'
import { Alert, AlertDescription } from '@/components/ui/Alert'
import { ExternalLink, Github, Calendar, ArrowLeft } from 'lucide-react'
import Link from 'next/link'
import { useToast } from '@/components/ui/Toast'

export default function ProjectDetailsPage() {
  const params = useParams()
  const projectId = params.id as string
  const [project, setProject] = useState<Project | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [currentImageIndex, setCurrentImageIndex] = useState(0)
  const { toast } = useToast()

  useEffect(() => {
    const fetchProject = async () => {
      try {
        setLoading(true)
        setError(null)
        const data = await apiClient.getProject(projectId)
        setProject(data)
      } catch (err) {
        const errorMessage = err instanceof Error ? err.message : 'Failed to fetch project'
        setError(errorMessage)
        toast.error(errorMessage, 'Project not found')
      } finally {
        setLoading(false)
      }
    }

    if (projectId) {
      fetchProject()
    }
  }, [projectId, toast])

  const handleImageNavigation = (direction: 'prev' | 'next') => {
    if (!project?.images || project.images.length <= 1) return

    setCurrentImageIndex(prev => {
      if (direction === 'prev') {
        return prev === 0 ? project.images.length - 1 : prev - 1
      } else {
        return prev === project.images.length - 1 ? 0 : prev + 1
      }
    })
  }

  if (loading) {
    return (
      <div className="min-h-screen bg-gradient-to-br from-slate-50 to-slate-100 dark:from-slate-900 dark:to-slate-800">
        <div className="container mx-auto px-4 py-16">
          <div className="flex justify-center items-center py-12">
            <Spinner size="lg" />
          </div>
        </div>
      </div>
    )
  }

  if (error || !project) {
    return (
      <div className="min-h-screen bg-gradient-to-br from-slate-50 to-slate-100 dark:from-slate-900 dark:to-slate-800">
        <div className="container mx-auto px-4 py-16">
          <div className="max-w-2xl mx-auto text-center">
            <Alert variant="destructive">
              <AlertDescription>
                {error || 'Project not found'}
              </AlertDescription>
            </Alert>
            <Link href="/projects">
              <Button variant="outline" className="mt-4">
                <ArrowLeft className="h-4 w-4 mr-2" />
                Back to Projects
              </Button>
            </Link>
          </div>
        </div>
      </div>
    )
  }

  return (
    <div className="min-h-screen bg-gradient-to-br from-slate-50 to-slate-100 dark:from-slate-900 dark:to-slate-800">
      <div className="container mx-auto px-4 py-16">
        <div className="max-w-6xl mx-auto">
          {/* Back Button */}
          <Link href="/projects">
            <Button variant="outline" className="mb-8">
              <ArrowLeft className="h-4 w-4 mr-2" />
              Back to Projects
            </Button>
          </Link>

          <div className="grid lg:grid-cols-2 gap-12">
            {/* Project Images */}
            <div className="space-y-4">
              {project.images && project.images.length > 0 ? (
                <>
                  {/* Main Image */}
                  <div className="aspect-video bg-muted rounded-xl overflow-hidden">
                    <img
                      src={project.images[currentImageIndex]}
                      alt={`${project.title} - Image ${currentImageIndex + 1}`}
                      className="w-full h-full object-cover"
                    />
                  </div>

                  {/* Image Navigation */}
                  {project.images.length > 1 && (
                    <div className="flex items-center justify-between">
                      <Button
                        variant="outline"
                        size="sm"
                        onClick={() => handleImageNavigation('prev')}
                        disabled={project.images.length <= 1}
                      >
                        Previous
                      </Button>
                      <span className="text-sm text-slate-600 dark:text-slate-300">
                        {currentImageIndex + 1} of {project.images.length}
                      </span>
                      <Button
                        variant="outline"
                        size="sm"
                        onClick={() => handleImageNavigation('next')}
                        disabled={project.images.length <= 1}
                      >
                        Next
                      </Button>
                    </div>
                  )}

                  {/* Thumbnail Grid */}
                  {project.images.length > 1 && (
                    <div className="grid grid-cols-4 gap-2">
                      {project.images.map((image, index) => (
                        <button
                          key={index}
                          onClick={() => setCurrentImageIndex(index)}
                          className={`aspect-video rounded-md overflow-hidden border-2 transition-colors ${
                            index === currentImageIndex
                              ? 'border-primary-500'
                              : 'border-transparent hover:border-gray-300'
                          }`}
                        >
                          <img
                            src={image}
                            alt={`${project.title} - Thumbnail ${index + 1}`}
                            className="w-full h-full object-cover"
                          />
                        </button>
                      ))}
                    </div>
                  )}
                </>
              ) : (
                <div className="aspect-video bg-muted rounded-xl flex items-center justify-center">
                  <p className="text-slate-500">No images available</p>
                </div>
              )}
            </div>

            {/* Project Details */}
            <div className="space-y-6">
              {/* Header */}
              <div>
                <div className="flex items-start justify-between mb-4">
                  <h1 className="text-3xl font-bold text-slate-900 dark:text-white">
                    {project.title}
                  </h1>
                  {project.featured && (
                    <Badge variant="default">Featured</Badge>
                  )}
                </div>
                <p className="text-lg text-slate-600 dark:text-slate-300 leading-relaxed">
                  {project.description}
                </p>
              </div>

              {/* Technologies */}
              <div>
                <h3 className="text-lg font-semibold text-slate-900 dark:text-white mb-3">
                  Technologies Used
                </h3>
                <div className="flex flex-wrap gap-2">
                  {project.technologies.map((tech, index) => (
                    <Badge key={index} variant="outline">
                      {tech}
                    </Badge>
                  ))}
                </div>
              </div>

              {/* Project Links */}
              <div className="space-y-3">
                <h3 className="text-lg font-semibold text-slate-900 dark:text-white">
                  Project Links
                </h3>
                <div className="flex flex-wrap gap-3">
                  {project.githubUrl && (
                    <Button asChild>
                      <a href={project.githubUrl} target="_blank" rel="noopener noreferrer">
                        <Github className="h-4 w-4 mr-2" />
                        View Code
                      </a>
                    </Button>
                  )}
                  {project.liveUrl && (
                    <Button variant="outline" asChild>
                      <a href={project.liveUrl} target="_blank" rel="noopener noreferrer">
                        <ExternalLink className="h-4 w-4 mr-2" />
                        Live Demo
                      </a>
                    </Button>
                  )}
                </div>
              </div>

              {/* Project Info */}
              <div className="space-y-3">
                <h3 className="text-lg font-semibold text-slate-900 dark:text-white">
                  Project Information
                </h3>
                <div className="space-y-2 text-sm text-slate-600 dark:text-slate-300">
                  <div className="flex items-center gap-2">
                    <Calendar className="h-4 w-4" />
                    <span>Created: {new Date(project.createdAt).toLocaleDateString()}</span>
                  </div>
                  {project.updatedAt !== project.createdAt && (
                    <div className="flex items-center gap-2">
                      <Calendar className="h-4 w-4" />
                      <span>Updated: {new Date(project.updatedAt).toLocaleDateString()}</span>
                    </div>
                  )}
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}

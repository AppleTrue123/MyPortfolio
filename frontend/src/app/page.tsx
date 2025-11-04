'use client'

import { ProfileCard } from '@/components/ProfileCard'
import { ProjectGrid } from '@/components/ProjectGrid'
import { useProfile } from '@/hooks/useProfile'
import { useFeaturedProjects } from '@/hooks/useProjects'
import { WarmupSpinner } from '@/components/ui/WarmupSpinner'
import { Alert, AlertDescription } from '@/components/ui/Alert'

export default function Home() {
  const { profile, loading: profileLoading, error: profileError } = useProfile()
  const { projects: featuredProjects, loading: featuredLoading, error: featuredError } = useFeaturedProjects()

  const handleViewDetails = (project: any) => {
    console.log('Viewing details for:', project.title)
    // Implement project details modal or navigation
  }

  return (
    <div className="min-h-screen bg-gradient-to-br from-pink-50 to-pink-100 dark:from-pink-900 dark:to-pink-800">
      <div className="container mx-auto px-4 py-16 space-y-16">
        {/* Profile Section */}
        <section>
          {profileLoading ? (
            <div className="flex justify-center items-center py-12">
              <WarmupSpinner />
            </div>
          ) : profileError ? (
            <Alert variant="destructive">
              <AlertDescription>{profileError}</AlertDescription>
            </Alert>
          ) : profile ? (
            <ProfileCard profile={profile} loading={profileLoading} />
          ) : null}
        </section>

        {/* Projects Section */}
        <section id="projects" className="space-y-8">
          <div className="text-center space-y-4">
            <h2 className="text-3xl font-bold text-slate-900 dark:text-white">
              My Projects
            </h2>
            <p className="text-slate-600 dark:text-slate-300 max-w-2xl mx-auto">
              Here are some of the projects I've worked on. Each one represents a unique challenge and learning opportunity.
            </p>
          </div>

          {/* Projects Grid */}
          <ProjectGrid
            projects={featuredProjects || []}
            loading={featuredLoading}
            error={featuredError}
            onViewDetails={handleViewDetails}
          />
        </section>
      </div>
    </div>
  )
}
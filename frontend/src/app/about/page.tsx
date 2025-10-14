'use client'

import { useProfile } from '@/hooks/useProfile'
import { Spinner } from '@/components/ui/Spinner'
import { Alert, AlertDescription } from '@/components/ui/Alert'
import { Badge } from '@/components/ui/Badge'
import { Button } from '@/components/ui/Button'
import { Github, Linkedin, Mail, ExternalLink } from 'lucide-react'

export default function AboutPage() {
  const { profile, loading, error } = useProfile()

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

  if (error) {
    return (
      <div className="min-h-screen bg-gradient-to-br from-slate-50 to-slate-100 dark:from-slate-900 dark:to-slate-800">
        <div className="container mx-auto px-4 py-16">
          <Alert variant="destructive">
            <AlertDescription>{error}</AlertDescription>
          </Alert>
        </div>
      </div>
    )
  }

  if (!profile) {
    return (
      <div className="min-h-screen bg-gradient-to-br from-slate-50 to-slate-100 dark:from-slate-900 dark:to-slate-800">
        <div className="container mx-auto px-4 py-16">
          <div className="text-center">
            <h1 className="text-4xl font-bold text-slate-900 dark:text-white mb-4">
              About Me
            </h1>
            <p className="text-slate-600 dark:text-slate-300">
              Profile information not available.
            </p>
          </div>
        </div>
      </div>
    )
  }

  return (
    <div className="min-h-screen bg-gradient-to-br from-slate-50 to-slate-100 dark:from-slate-900 dark:to-slate-800">
      <div className="container mx-auto px-4 py-16">
        <div className="max-w-4xl mx-auto">
          {/* Header */}
          <div className="text-center mb-12">
            <div className="mb-6">
              {profile.avatar && (
                <img
                  src={profile.avatar}
                  alt={profile.name}
                  className="w-32 h-32 rounded-full mx-auto mb-4 object-cover"
                />
              )}
              <h1 className="text-4xl font-bold text-slate-900 dark:text-white mb-2">
                {profile.name}
              </h1>
              <p className="text-xl text-slate-600 dark:text-slate-300">
                {profile.title}
              </p>
            </div>
          </div>

          {/* Bio */}
          <div className="bg-white dark:bg-slate-800 rounded-xl shadow-sm border border-gray-200 dark:border-slate-700 p-8 mb-8">
            <h2 className="text-2xl font-semibold text-slate-900 dark:text-white mb-4">
              About Me
            </h2>
            <p className="text-slate-600 dark:text-slate-300 leading-relaxed">
              {profile.bio}
            </p>
          </div>

          {/* Skills */}
          <div className="bg-white dark:bg-slate-800 rounded-xl shadow-sm border border-gray-200 dark:border-slate-700 p-8 mb-8">
            <h2 className="text-2xl font-semibold text-slate-900 dark:text-white mb-4">
              Skills & Technologies
            </h2>
            <div className="flex flex-wrap gap-2">
              {profile.skills?.map((skill, index) => (
                <Badge key={index} variant="secondary" className="text-sm">
                  {skill}
                </Badge>
              ))}
            </div>
          </div>

          {/* Social Links */}
          <div className="bg-white dark:bg-slate-800 rounded-xl shadow-sm border border-gray-200 dark:border-slate-700 p-8">
            <h2 className="text-2xl font-semibold text-slate-900 dark:text-white mb-4">
              Get In Touch
            </h2>
            <div className="flex flex-wrap gap-4">
              {profile.socialLinks?.github && (
                <Button variant="outline" asChild>
                  <a href={profile.socialLinks.github} target="_blank" rel="noopener noreferrer">
                    <Github className="h-4 w-4 mr-2" />
                    GitHub
                  </a>
                </Button>
              )}
              {profile.socialLinks?.linkedin && (
                <Button variant="outline" asChild>
                  <a href={profile.socialLinks.linkedin} target="_blank" rel="noopener noreferrer">
                    <Linkedin className="h-4 w-4 mr-2" />
                    LinkedIn
                  </a>
                </Button>
              )}
              {profile.socialLinks?.email && (
                <Button variant="outline" asChild>
                  <a href={`mailto:${profile.socialLinks.email}`}>
                    <Mail className="h-4 w-4 mr-2" />
                    Email
                  </a>
                </Button>
              )}
              {profile.socialLinks?.website && (
                <Button variant="outline" asChild>
                  <a href={profile.socialLinks.website} target="_blank" rel="noopener noreferrer">
                    <ExternalLink className="h-4 w-4 mr-2" />
                    Website
                  </a>
                </Button>
              )}
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}

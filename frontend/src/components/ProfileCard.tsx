'use client'

import React from 'react'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/Card'
import { Badge } from '@/components/ui/Badge'
import { Button } from '@/components/ui/Button'
import { Github, Linkedin, Mail, ExternalLink } from 'lucide-react'
import { Profile } from '@/types/profile'
import { ProfileCardSkeleton } from '@/components/ui/Skeleton'

interface ProfileCardProps {
  profile: Profile
  loading?: boolean
}

const ProfileCard: React.FC<ProfileCardProps> = ({ profile, loading = false }) => {
  if (loading) {
    return <ProfileCardSkeleton />
  }
  const socialIcons = {
    github: Github,
    linkedin: Linkedin,
    email: Mail,
    website: ExternalLink
  }

  return (
    <Card className="w-full max-w-2xl mx-auto">
      <CardHeader className="text-center">
        {profile.avatar && (
          <div className="mx-auto mb-4 w-24 h-24 rounded-full overflow-hidden">
            <img
              src={profile.avatar}
              alt={profile.name}
              className="w-full h-full object-cover"
            />
          </div>
        )}
        <CardTitle className="text-3xl">{profile.name}</CardTitle>
        <CardDescription className="text-lg">{profile.title}</CardDescription>
      </CardHeader>
      
      <CardContent className="space-y-6">
        {/* Bio */}
        <div>
          <h3 className="font-semibold mb-2">About</h3>
          <p className="text-muted-foreground leading-relaxed">
            {profile.bio}
          </p>
        </div>
        
        {/* Skills */}
        <div>
          <h3 className="font-semibold mb-3">Skills</h3>
          <div className="flex flex-wrap gap-2">
            {profile.skills.map((skill, index) => (
              <Badge key={index} variant="secondary">
                {skill}
              </Badge>
            ))}
          </div>
        </div>
        
        {/* Social Links */}
        <div>
          <h3 className="font-semibold mb-3">Connect</h3>
          <div className="flex flex-wrap gap-2">
            {profile.socialLinks && Object.entries(profile.socialLinks).map(([platform, url]) => {
              if (!url) return null
              const Icon = socialIcons[platform as keyof typeof socialIcons]
              return (
                <Button
                  key={platform}
                  variant="outline"
                  size="sm"
                  asChild
                >
                  <a href={url} target="_blank" rel="noopener noreferrer">
                    {Icon && <Icon className="h-4 w-4 mr-2" />}
                    {platform.charAt(0).toUpperCase() + platform.slice(1)}
                  </a>
                </Button>
              )
            })}
          </div>
        </div>
      </CardContent>
    </Card>
  )
}

export { ProfileCard }


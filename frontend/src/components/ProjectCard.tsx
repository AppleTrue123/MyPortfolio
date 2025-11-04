'use client'

import React from 'react'
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from '@/components/ui/Card'
import { Badge } from '@/components/ui/Badge'
import { Button } from '@/components/ui/Button'
import { ExternalLink, Github, Lock } from 'lucide-react'
import { Project } from '@/types/project'
import Link from 'next/link'

interface ProjectCardProps {
  project: Project
  onViewDetails?: (project: Project) => void
}

const ProjectCard: React.FC<ProjectCardProps> = ({ project, onViewDetails }) => {
  return (
    <Card className="group h-full flex flex-col hover:shadow-2xl transition-all duration-300 border-0 bg-white overflow-hidden rounded-xl">
      {/* Project Image - Large and Prominent */}
      {project.images && project.images.length > 0 && (
        <div className="aspect-[4/3] bg-gradient-to-br from-gray-100 to-gray-200 overflow-hidden relative">
          <img
            src={project.images[0]}
            alt={project.title}
            className="w-full h-full object-cover group-hover:scale-105 transition-transform duration-700 ease-out"
          />
          {project.featured && (
            <div className="absolute top-4 right-4">
              <Badge className="bg-blue-600 text-white shadow-lg px-3 py-1 text-xs font-semibold">
                Featured
              </Badge>
            </div>
          )}
        </div>
      )}
      
      {/* Content Section */}
      <div className="flex-1 flex flex-col p-6 space-y-4">
        {/* Title and Description */}
        <div className="space-y-3 flex-1">
          <div className="flex items-start justify-between gap-3">
            <CardTitle className="text-2xl font-bold text-gray-900 leading-tight group-hover:text-blue-600 transition-colors pr-4">
              {project.title}
            </CardTitle>
            {/* Lock/Privacy Icon */}
            <div className="flex-shrink-0 mt-1">
              <Lock className="h-5 w-5 text-gray-400" strokeWidth={2} />
            </div>
          </div>
          
          <CardDescription className="text-gray-600 text-base leading-relaxed line-clamp-3">
            {project.description}
          </CardDescription>
        </div>
        
        {/* Technologies - Subtle */}
        {project.technologies && project.technologies.length > 0 && (
          <div className="flex flex-wrap gap-2 pt-2">
            {project.technologies.slice(0, 3).map((tech, index) => (
              <Badge 
                key={index} 
                variant="outline" 
                className="text-xs bg-gray-50 text-gray-600 border-gray-200 font-normal px-2 py-0.5"
              >
                {tech}
              </Badge>
            ))}
            {project.technologies.length > 3 && (
              <Badge variant="outline" className="text-xs bg-gray-50 text-gray-500 border-gray-200 font-normal px-2 py-0.5">
                +{project.technologies.length - 3}
              </Badge>
            )}
          </div>
        )}
        
        {/* Action Links - Bottom Right */}
        <div className="flex items-center justify-end gap-3 pt-4 border-t border-gray-100">
          {project.githubUrl && (
            <a 
              href={project.githubUrl} 
              target="_blank" 
              rel="noopener noreferrer"
              className="text-gray-600 hover:text-gray-900 transition-colors"
              onClick={(e) => e.stopPropagation()}
            >
              <Github className="h-5 w-5" />
            </a>
          )}
          {project.liveUrl && (
            <a 
              href={project.liveUrl} 
              target="_blank" 
              rel="noopener noreferrer"
              className="text-gray-600 hover:text-gray-900 transition-colors"
              onClick={(e) => e.stopPropagation()}
            >
              <ExternalLink className="h-5 w-5" />
            </a>
          )}
        </div>
      </div>
    </Card>
  )
}

export { ProjectCard }


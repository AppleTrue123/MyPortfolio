import { useFeaturedProjects } from '@/hooks/useProjects'
import { useProfile } from '@/hooks/useProfile'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/Card'
import { Button } from '@/components/ui/Button'
import { LoadingSpinner } from '@/components/ui/LoadingSpinner'
import Link from 'next/link'

export default function Home() {
  return (
    <div className="min-h-screen">
      {/* Hero Section */}
      <section className="py-20 px-4">
        <div className="container mx-auto text-center">
          <h1 className="text-4xl md:text-6xl font-bold text-gray-900 mb-6">
            欢迎来到我的
            <span className="text-primary-600">作品集</span>
          </h1>
          <p className="text-xl text-gray-600 mb-8 max-w-2xl mx-auto">
            我是全栈开发者，专注于使用现代技术栈构建高质量的应用
          </p>
          <div className="flex flex-col sm:flex-row gap-4 justify-center">
            <Link href="/projects">
              <Button size="lg">查看项目</Button>
            </Link>
            <Link href="/about">
              <Button variant="outline" size="lg">了解更多</Button>
            </Link>
          </div>
        </div>
      </section>

      {/* Featured Projects Section */}
      <section className="py-16 px-4 bg-gray-50">
        <div className="container mx-auto">
          <div className="text-center mb-12">
            <h2 className="text-3xl font-bold text-gray-900 mb-4">精选项目</h2>
            <p className="text-gray-600 max-w-2xl mx-auto">
              这里展示我最引以为豪的项目，每个项目都体现了我的技术能力和创新思维
            </p>
          </div>
          
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-8">
            {/* 项目卡片占位符 */}
            <Card>
              <CardHeader>
                <CardTitle>项目标题</CardTitle>
                <CardDescription>项目描述</CardDescription>
              </CardHeader>
              <CardContent>
                <div className="space-y-4">
                  <div className="h-48 bg-gray-200 rounded-lg"></div>
                  <div className="flex flex-wrap gap-2">
                    <span className="px-2 py-1 bg-primary-100 text-primary-800 text-xs rounded-full">
                      TypeScript
                    </span>
                    <span className="px-2 py-1 bg-primary-100 text-primary-800 text-xs rounded-full">
                      React
                    </span>
                    <span className="px-2 py-1 bg-primary-100 text-primary-800 text-xs rounded-full">
                      Go
                    </span>
                  </div>
                </div>
              </CardContent>
            </Card>

            <Card>
              <CardHeader>
                <CardTitle>项目标题</CardTitle>
                <CardDescription>项目描述</CardDescription>
              </CardHeader>
              <CardContent>
                <div className="space-y-4">
                  <div className="h-48 bg-gray-200 rounded-lg"></div>
                  <div className="flex flex-wrap gap-2">
                    <span className="px-2 py-1 bg-primary-100 text-primary-800 text-xs rounded-full">
                      Next.js
                    </span>
                    <span className="px-2 py-1 bg-primary-100 text-primary-800 text-xs rounded-full">
                      Firebase
                    </span>
                  </div>
                </div>
              </CardContent>
            </Card>

            <Card>
              <CardHeader>
                <CardTitle>项目标题</CardTitle>
                <CardDescription>项目描述</CardDescription>
              </CardHeader>
              <CardContent>
                <div className="space-y-4">
                  <div className="h-48 bg-gray-200 rounded-lg"></div>
                  <div className="flex flex-wrap gap-2">
                    <span className="px-2 py-1 bg-primary-100 text-primary-800 text-xs rounded-full">
                      Milvus
                    </span>
                    <span className="px-2 py-1 bg-primary-100 text-primary-800 text-xs rounded-full">
                      AI
                    </span>
                  </div>
                </div>
              </CardContent>
            </Card>
          </div>

          <div className="text-center mt-12">
            <Link href="/projects">
              <Button variant="outline">查看所有项目</Button>
            </Link>
          </div>
        </div>
      </section>

      {/* Skills Section */}
      <section className="py-16 px-4">
        <div className="container mx-auto">
          <div className="text-center mb-12">
            <h2 className="text-3xl font-bold text-gray-900 mb-4">技术栈</h2>
            <p className="text-gray-600 max-w-2xl mx-auto">
              我使用现代技术栈来构建高效、可扩展的应用程序
            </p>
          </div>
          
          <div className="grid grid-cols-2 md:grid-cols-4 lg:grid-cols-6 gap-6">
            {['TypeScript', 'JavaScript', 'React', 'Next.js', 'Go', 'Gin', 'Firebase', 'Milvus', 'Tailwind CSS', 'Framer Motion', 'Docker', 'Kubernetes'].map((skill) => (
              <div key={skill} className="text-center p-4 rounded-lg border border-gray-200 hover:border-primary-300 transition-colors">
                <div className="h-12 w-12 bg-primary-100 rounded-lg mx-auto mb-2"></div>
                <span className="text-sm font-medium text-gray-700">{skill}</span>
              </div>
            ))}
          </div>
        </div>
      </section>
    </div>
  )
}
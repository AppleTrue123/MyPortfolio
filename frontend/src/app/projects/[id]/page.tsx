import ProjectDetailsClient from './ProjectDetailsClient'

export const dynamicParams = false
export const dynamic = 'error'

export async function generateStaticParams(): Promise<{ id: string }[]> {
  // 为静态导出提供空参数列表，避免在构建期访问后端
  return []
}

export default function ProjectDetailsPage({ params }: { params: { id: string } }) {
  return <ProjectDetailsClient id={params.id} />
}

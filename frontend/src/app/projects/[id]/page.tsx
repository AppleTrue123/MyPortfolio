import ProjectDetailsClient from './ProjectDetailsClient'

// Ensure Next.js only builds predefined static routes
export const dynamicParams = false
export const dynamic = 'error'

// Generate all project IDs at build time
export async function generateStaticParams(): Promise<{ id: string }[]> {
  const res = await fetch('https://myportfolio-gc16.onrender.com/api/projects', {
    cache: 'force-cache', // ensure static build
  });
  const projects = await res.json();

  // Return all IDs that should be statically generated
  return projects.map((project: { id: string }) => ({
    id: project.id.toString(),
  }));
}

export default function ProjectDetailsPage({ params }: { params: { id: string } }) {
  return <ProjectDetailsClient id={params.id} />;
}

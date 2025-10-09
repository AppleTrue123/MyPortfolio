import { useState, useEffect } from 'react';
import { projectService } from '@/services/projectService';
import { Project } from '@/types';

export const useProjects = (page = 1, limit = 10) => {
  const [projects, setProjects] = useState<Project[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [hasMore, setHasMore] = useState(false);

  useEffect(() => {
    const fetchProjects = async () => {
      try {
        setLoading(true);
        setError(null);
        const response = await projectService.getProjects(page, limit);
        setProjects(response.data);
        setHasMore(response.hasMore);
      } catch (err) {
        setError(err instanceof Error ? err.message : '获取项目失败');
      } finally {
        setLoading(false);
      }
    };

    fetchProjects();
  }, [page, limit]);

  return { projects, loading, error, hasMore };
};

export const useProject = (id: string) => {
  const [project, setProject] = useState<Project | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!id) return;

    const fetchProject = async () => {
      try {
        setLoading(true);
        setError(null);
        const data = await projectService.getProject(id);
        setProject(data);
      } catch (err) {
        setError(err instanceof Error ? err.message : '获取项目失败');
      } finally {
        setLoading(false);
      }
    };

    fetchProject();
  }, [id]);

  return { project, loading, error };
};

export const useFeaturedProjects = () => {
  const [projects, setProjects] = useState<Project[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const fetchFeaturedProjects = async () => {
      try {
        setLoading(true);
        setError(null);
        const data = await projectService.getFeaturedProjects();
        setProjects(data);
      } catch (err) {
        setError(err instanceof Error ? err.message : '获取精选项目失败');
      } finally {
        setLoading(false);
      }
    };

    fetchFeaturedProjects();
  }, []);

  return { projects, loading, error };
};

import { useState, useEffect } from "react";
import { apiClient, Project, ApiResponse } from "@/lib/api";

export function useProjects(page = 1, limit = 10) {
  const [data, setData] = useState<ApiResponse<Project[]> | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const fetchProjects = async () => {
      try {
        setLoading(true);
        setError(null);
        // eslint-disable-next-line no-console
        console.log('[useProjects] start fetching projects', { page, limit });
        const result = await apiClient.getProjects(page, limit);
        // eslint-disable-next-line no-console
        console.log('[useProjects] projects loaded:', result);
        setData(result);
      } catch (err) {
        // eslint-disable-next-line no-console
        console.error('[useProjects] error:', err);
        setError(
          err instanceof Error ? err.message : "Failed to fetch projects"
        );
      } finally {
        setLoading(false);
      }
    };

    fetchProjects();
  }, [page, limit]);

  return { data, loading, error };
}

export function useFeaturedProjects() {
  const [projects, setProjects] = useState<Project[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const fetchFeatured = async () => {
      try {
        setLoading(true);
        setError(null);
        // eslint-disable-next-line no-console
        console.log('[useFeaturedProjects] start fetching featured projects');
        const result = await apiClient.getFeaturedProjects();
        // eslint-disable-next-line no-console
        console.log('[useFeaturedProjects] featured projects loaded:', result);
        setProjects(result);
      } catch (err) {
        // eslint-disable-next-line no-console
        console.error('[useFeaturedProjects] error:', err);
        setError(
          err instanceof Error
            ? err.message
            : "Failed to fetch featured projects"
        );
      } finally {
        setLoading(false);
      }
    };

    fetchFeatured();
  }, []);

  return { projects, loading, error };
}

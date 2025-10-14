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
        const result = await apiClient.getProjects(page, limit);
        setData(result);
      } catch (err) {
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
        const result = await apiClient.getFeaturedProjects();
        setProjects(result);
      } catch (err) {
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

import { useState, useEffect } from "react";
import { apiClient, Profile } from "@/lib/api";

export function useProfile() {
  const [profile, setProfile] = useState<Profile | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const fetchProfile = async () => {
      try {
        setLoading(true);
        setError(null);
        // eslint-disable-next-line no-console
        console.log("[useProfile] start fetching profile");
        const result = await apiClient.getProfile();
        // eslint-disable-next-line no-console
        console.log("[useProfile] profile loaded:", result);
        setProfile(result);
      } catch (err) {
        // eslint-disable-next-line no-console
        console.error("[useProfile] error:", err);
        setError(
          err instanceof Error ? err.message : "Failed to fetch profile"
        );
      } finally {
        setLoading(false);
      }
    };

    fetchProfile();
  }, []);

  return { profile, loading, error };
}

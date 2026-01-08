import { useState, useEffect, useCallback } from 'react';

export interface ContainerStatus {
  running: boolean;
  container_id?: string;
  status: string;
}

interface UseContainerStatusReturn {
  status: ContainerStatus | null;
  isLoading: boolean;
  error: string | null;
  refresh: () => Promise<void>;
  start: () => Promise<void>;
  stop: () => Promise<void>;
}

export function useContainerStatus(): UseContainerStatusReturn {
  const [status, setStatus] = useState<ContainerStatus | null>(null);
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const refresh = useCallback(async () => {
    try {
      const response = await fetch('/api/container/status');
      if (!response.ok) throw new Error('Failed to fetch status');
      const data = await response.json();
      setStatus(data);
      setError(null);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Unknown error');
    }
  }, []);

  const start = useCallback(async () => {
    setIsLoading(true);
    setError(null);
    try {
      const response = await fetch('/api/container/start', { method: 'POST' });
      if (!response.ok) throw new Error('Failed to start container');
      
      // Poll for status updates
      const pollInterval = setInterval(async () => {
        await refresh();
      }, 2000);

      // Stop polling after 2 minutes
      setTimeout(() => clearInterval(pollInterval), 120000);
      
      await refresh();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Unknown error');
    } finally {
      setIsLoading(false);
    }
  }, [refresh]);

  const stop = useCallback(async () => {
    setIsLoading(true);
    setError(null);
    try {
      const response = await fetch('/api/container/stop', { method: 'POST' });
      if (!response.ok) throw new Error('Failed to stop container');
      await refresh();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Unknown error');
    } finally {
      setIsLoading(false);
    }
  }, [refresh]);

  useEffect(() => {
    refresh();
    const interval = setInterval(refresh, 5000);
    return () => clearInterval(interval);
  }, [refresh]);

  return {
    status,
    isLoading,
    error,
    refresh,
    start,
    stop,
  };
}

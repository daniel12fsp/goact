import { useState, useEffect, useCallback } from 'react';
import { useTauriEvent } from './useTauriEvent';
import { invoke } from '@tauri-apps/api/core';

export interface MonitorInfo {
  id: number;
  name: string;
  width: number;
  height: number;
  scale_factor: number;
  is_primary: boolean;
  modules?: string[];
}

export interface MonitorConfig {
  modules: string[];
  position?: 'top' | 'bottom' | 'left' | 'right';
  height?: number;
  enabled: boolean;
}

interface UseMonitorReturn {
  monitors: MonitorInfo[];
  primaryMonitor: MonitorInfo | null;
  currentMonitor: MonitorInfo | null;
  monitorConfig: MonitorConfig | null;
  isLoading: boolean;
  error: string | null;
  refreshMonitors: () => Promise<void>;
}

export function useMonitor(): UseMonitorReturn {
  const [monitors, setMonitors] = useState<MonitorInfo[]>([]);
  const [primaryMonitor, setPrimaryMonitor] = useState<MonitorInfo | null>(null);
  const [currentMonitor, setCurrentMonitor] = useState<MonitorInfo | null>(null);
  const [monitorConfig, setMonitorConfig] = useState<MonitorConfig | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  // Listen for monitor info from backend
  useTauriEvent<MonitorInfo>('monitor:info', (data) => {
    setCurrentMonitor(data);
    setMonitorConfig({
      modules: data.modules || [],
      enabled: true,
    });
    setIsLoading(false);
  });

  // Listen for monitor changes
  useTauriEvent<MonitorInfo>('monitor:changed', (data) => {
    setMonitors((prev) => {
      const index = prev.findIndex((m) => m.name === data.name);
      if (index >= 0) {
        const updated = [...prev];
        updated[index] = data;
        return updated;
      }
      return [...prev, data];
    });

    if (currentMonitor?.name === data.name) {
      setCurrentMonitor(data);
    }
  });

  // Listen for primary monitor changes
  useTauriEvent<{ primary_monitor: string; is_primary: boolean }>(
    'monitor:primary_changed',
    (data) => {
      setMonitors((prev) =>
        prev.map((m) => ({
          ...m,
          is_primary: m.name === data.primary_monitor,
        }))
      );

      if (currentMonitor?.name === data.primary_monitor) {
        setCurrentMonitor((prev) =>
          prev ? { ...prev, is_primary: true } : prev
        );
      }
    }
  );

  // Fetch all monitors
  const refreshMonitors = useCallback(async () => {
    try {
      setIsLoading(true);
      setError(null);
      const monitorsData = await invoke<MonitorInfo[]>('get_monitors');
      setMonitors(monitorsData);

      const primary = await invoke<MonitorInfo | null>('get_primary_monitor');
      setPrimaryMonitor(primary);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to fetch monitors');
    } finally {
      setIsLoading(false);
    }
  }, []);

  // Initial fetch
  useEffect(() => {
    refreshMonitors();
  }, [refreshMonitors]);

  return {
    monitors,
    primaryMonitor,
    currentMonitor,
    monitorConfig,
    isLoading,
    error,
    refreshMonitors,
  };
}

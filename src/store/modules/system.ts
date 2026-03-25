import { useAppStore } from '../index';
import { useCallback } from 'react';

// Re-export from store/index.ts for convenience
export type { SystemState as SystemInfoState } from '../index';

export const useSystemState = () => useAppStore((state) => state.modules.system);
export const useCpuUsage = () => useAppStore((state) => state.modules.system.cpuUsage);
export const useMemoryUsage = () => useAppStore((state) => state.modules.system.memoryUsage);
export const useBatteryLevel = () => useAppStore((state) => state.modules.system.batteryLevel);
export const useSystemError = () => useAppStore((state) => state.modules.system.error);

export const useSystemActions = () => {
  const updateModule = useAppStore((state) => state.updateModule);

  const updateCpuUsage = useCallback((cpuUsage: number) => {
    updateModule('system', { cpuUsage });
  }, [updateModule]);

  const updateMemoryUsage = useCallback((memoryUsage: number) => {
    updateModule('system', { memoryUsage });
  }, [updateModule]);

  const updateBatteryLevel = useCallback((batteryLevel: number | undefined) => {
    updateModule('system', { batteryLevel });
  }, [updateModule]);

  const setSystemError = useCallback((error: string | null) => {
    updateModule('system', { error });
  }, [updateModule]);

  const updateSystemConfig = useCallback((config: Partial<{ cpuUsage: number; memoryUsage: number; batteryLevel?: number; error?: string | null }>) => {
    updateModule('system', config);
  }, [updateModule]);

  return {
    updateCpuUsage,
    updateMemoryUsage,
    updateBatteryLevel,
    setSystemError,
    updateSystemConfig,
  };
};

export const useSystemSelectors = () => {
  const state = useSystemState();
  
  return {
    isCpuWarning: state.cpuUsage >= 80,
    isCpuCritical: state.cpuUsage >= 95,
    isMemoryWarning: state.memoryUsage >= 75,
    isMemoryCritical: state.memoryUsage >= 90,
    isBatteryLow: (state.batteryLevel ?? 100) <= 20,
    isBatteryCritical: (state.batteryLevel ?? 100) <= 10,
    hasError: state.error !== null && state.error !== undefined,
  };
};

import { useAppStore } from '../index';

export const useSystemState = () => useAppStore((state) => state.modules.system);
export const useCpuUsage = () => useAppStore((state) => state.modules.system.cpuUsage);
export const useMemoryUsage = () => useAppStore((state) => state.modules.system.memoryUsage);
export const useBatteryLevel = () => useAppStore((state) => state.modules.system.batteryLevel);

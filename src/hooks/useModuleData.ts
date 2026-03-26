import { useState } from 'react';
import { useTauriEvent } from './useTauriEvent';

// Module data types
export interface ClockData {
  time: string;
  timezone: string;
}

export interface SystemInfoData {
  cpu_usage: number;
  memory_usage: number;
  memory_total: number;
  battery_percentage?: number;
  battery_status?: string;
}

export interface WorkspaceData {
  id: number;
  name: string;
  is_active: boolean;
  is_urgent: boolean;
}

export interface TrayItem {
  id: string;
  service: string;
  icon_name?: string;
  tooltip?: string;
  status: string;
}

type ModuleDataMap = {
  clock: ClockData;
  system: SystemInfoData;
  workspaces: WorkspaceData[];
  tray: TrayItem[];
};

/**
 * Hook to access data from specific modules
 * This allows custom modules to get data from built-in modules
 * 
 * @param moduleName The name of the module to get data from
 * @returns The data from the specified module
 * 
 * @example
 * const clockData = useModuleData('clock');
 * const systemInfo = useModuleData('system');
 * const workspaces = useModuleData('workspaces');
 */
export function useModuleData<T extends keyof ModuleDataMap>(
  moduleName: T
): ModuleDataMap[T] | null {
  const [data, setData] = useState<ModuleDataMap[T] | null>(null);

  const eventMap: Record<string, string> = {
    clock: 'time:update',
    system: 'system:info',
    workspaces: 'workspace:update',
    tray: 'tray:update',
  };

  const eventName = eventMap[moduleName];

  useTauriEvent<{ data: ModuleDataMap[T] }>(eventName, (payload) => {
    setData(payload.data);
  });

  return data;
}

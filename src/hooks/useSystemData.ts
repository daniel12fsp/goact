import { useState } from 'react';
import { useTauriEvent } from './useTauriEvent';

/**
 * Hook to access system data events from any module
 * This allows custom modules to subscribe to any system event
 * 
 * @param eventType The type of event to listen for (e.g., 'system:info', 'tray:update', etc.)
 * @returns The latest data for the specified event type
 * 
 * @example
 * const systemInfo = useSystemData<SystemInfoData>('system:info');
 * const trayItems = useSystemData<TrayItem[]>('tray:update');
 */
export function useSystemData<T>(eventType: string): T | null {
  const [data, setData] = useState<T | null>(null);

  useTauriEvent<{ data: T }>(eventType, (payload) => {
    setData(payload.data);
  });

  return data;
}

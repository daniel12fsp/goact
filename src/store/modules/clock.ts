import { useAppStore } from '../index';
import { useCallback } from 'react';

export const useClockState = () => useAppStore((state) => state.modules.clock);
export const useClockTime = () => useAppStore((state) => state.modules.clock.time);
export const useClockTimezone = () => useAppStore((state) => state.modules.clock.timezone);
export const useClockFormat = () => useAppStore((state) => state.modules.clock.format);

export const useClockActions = () => {
  const updateModule = useAppStore((state) => state.updateModule);

  const setTime = useCallback((time: string) => {
    updateModule('clock', { time });
  }, [updateModule]);

  const setTimezone = useCallback((timezone: string) => {
    updateModule('clock', { timezone });
  }, [updateModule]);

  const setFormat = useCallback((format: string) => {
    updateModule('clock', { format });
  }, [updateModule]);

  const updateClockConfig = useCallback((config: Partial<{ time: string; timezone: string; format: string }>) => {
    updateModule('clock', config);
  }, [updateModule]);

  return {
    setTime,
    setTimezone,
    setFormat,
    updateClockConfig,
  };
};

export const useClockSelectors = () => {
  const state = useClockState();
  
  return {
    is12Hour: state.format.includes('h') || state.format.includes('A'),
    is24Hour: !state.format.includes('h') && !state.format.includes('A'),
    showSeconds: state.format.includes('s') || state.format.includes('S'),
    isLocalTimezone: state.timezone === 'local',
  };
};

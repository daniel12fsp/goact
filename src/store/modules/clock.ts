import { useAppStore } from '../index';

export const useClockState = () => useAppStore((state) => state.modules.clock);
export const useClockTime = () => useAppStore((state) => state.modules.clock.time);
export const useClockTimezone = () => useAppStore((state) => state.modules.clock.timezone);
export const useClockFormat = () => useAppStore((state) => state.modules.clock.format);

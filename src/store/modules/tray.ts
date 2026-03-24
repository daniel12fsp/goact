import { useAppStore } from '../index';

export const useTrayState = () => useAppStore((state) => state.modules.tray);
export const useTrayItems = () => useAppStore((state) => state.modules.tray.items);

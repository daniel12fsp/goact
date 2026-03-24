import { useAppStore } from './index';

// Config selectors
export const useConfig = () => useAppStore((state) => state.config);
export const useConfigPosition = () => useAppStore((state) => state.config.position);
export const useConfigHeight = () => useAppStore((state) => state.config.height);
export const useConfigMonitor = () => useAppStore((state) => state.config.monitor);
export const useConfigModules = () => useAppStore((state) => state.config.modules);
export const useConfigTheme = () => useAppStore((state) => state.config.theme);

// UI selectors
export const useUIState = () => useAppStore((state) => state.ui);
export const usePlatform = () => useAppStore((state) => state.ui.platform);
export const useError = () => useAppStore((state) => state.ui.error);
export const useIsLoading = () => useAppStore((state) => state.ui.isLoading);

// Action selectors
export const useSetConfig = () => useAppStore((state) => state.setConfig);
export const useUpdateModule = () => useAppStore((state) => state.updateModule);
export const useSetUI = () => useAppStore((state) => state.setUI);

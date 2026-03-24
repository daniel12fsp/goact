import { create } from 'zustand';
import { persist, createJSONStorage } from 'zustand/middleware';

export interface ConfigState {
  position: 'top' | 'bottom' | 'left' | 'right';
  height: number;
  monitor: number | 'all';
  modules: ModuleConfig[];
  theme: ThemeConfig;
}

export interface ModuleConfig {
  type: string;
  enabled: boolean;
  position: 'left' | 'center' | 'right';
  config: Record<string, unknown>;
}

export interface ThemeConfig {
  background: string;
  foreground: string;
  accent: string;
  warning: string;
  error: string;
}

export interface ClockState {
  time: string;
  timezone: string;
  format: string;
}

export interface SystemState {
  cpuUsage: number;
  memoryUsage: number;
  batteryLevel?: number;
}

export interface WorkspacesState {
  workspaces: WorkspaceData[];
  focusedWorkspace: number | null;
}

export interface WorkspaceData {
  id: number;
  name: string;
  isActive: boolean;
  isUrgent: boolean;
}

export interface TrayState {
  items: TrayItem[];
}

export interface TrayItem {
  id: string;
  iconName: string;
  tooltip?: string;
  status: string;
}

export interface ModulesState {
  clock: ClockState;
  system: SystemState;
  workspaces: WorkspacesState;
  tray: TrayState;
}

export interface UIState {
  platform: 'x11' | 'wayland' | 'unknown';
  error: string | null;
  isLoading: boolean;
}

interface AppState {
  config: ConfigState;
  modules: ModulesState;
  ui: UIState;
  setConfig: (config: Partial<ConfigState>) => void;
  updateModule: <T extends keyof ModulesState>(module: T, state: Partial<ModulesState[T]>) => void;
  setUI: (ui: Partial<UIState>) => void;
}

const defaultConfig: ConfigState = {
  position: 'top',
  height: 28,
  monitor: 'all',
  modules: [
    {
      type: 'clock',
      enabled: true,
      position: 'center',
      config: {
        format: 'HH:mm',
        showSeconds: false,
        timezone: 'local',
      },
    },
  ],
  theme: {
    background: '#1e1e2e',
    foreground: '#cdd6f4',
    accent: '#89b4fa',
    warning: '#f9e2af',
    error: '#f38ba8',
  },
};

const defaultModules: ModulesState = {
  clock: {
    time: '',
    timezone: 'local',
    format: 'HH:mm',
  },
  system: {
    cpuUsage: 0,
    memoryUsage: 0,
  },
  workspaces: {
    workspaces: [],
    focusedWorkspace: null,
  },
  tray: {
    items: [],
  },
};

export const useAppStore = create<AppState>()(
  persist(
    (set) => ({
      config: defaultConfig,
      modules: defaultModules,
      ui: {
        platform: 'unknown',
        error: null,
        isLoading: true,
      },
      setConfig: (config) =>
        set((state) => ({ config: { ...state.config, ...config } })),
      updateModule: (module, moduleState) =>
        set((state) => ({
          modules: {
            ...state.modules,
            [module]: { ...state.modules[module], ...moduleState },
          },
        })),
      setUI: (ui) =>
        set((state) => ({ ui: { ...state.ui, ...ui } })),
    }),
    {
      name: 'mybar-config',
      storage: createJSONStorage(() => localStorage),
      partialize: (state) => ({ config: state.config }),
    }
  )
);

export default useAppStore;

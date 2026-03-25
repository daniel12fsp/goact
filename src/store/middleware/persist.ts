import { StateCreator } from 'zustand';

// Types for persistence configuration
type PersistConfig<T> = {
  name: string;
  partialize?: (state: T) => Partial<T>;
  storage?: Storage;
};

type Storage = {
  getItem: (name: string) => string | null | Promise<string | null>;
  setItem: (name: string, value: string) => void | Promise<void>;
};

// Fallback storage using localStorage for browser/testing environment
const createFallbackStorage = (): Storage => ({
  getItem: (name: string): string | null => {
    try {
      return localStorage.getItem(name);
    } catch {
      return null;
    }
  },
  setItem: (name: string, value: string): void => {
    try {
      localStorage.setItem(name, value);
    } catch {
      // Fail silently
    }
  },
});

// Detect if we're in a Tauri environment
const isTauri = (): boolean => {
  return typeof window !== 'undefined' && '__TAURI__' in window;
};

// Create file-based storage for Tauri environment
const createFileStorage = (): Storage => {
  let configPath: string | null = null;
  let initialized = false;
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  let fsModule: any = null;
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  let pathModule: any = null;

  const initModules = async (): Promise<boolean> => {
    if (initialized) return fsModule !== null;
    
    if (!isTauri()) {
      initialized = true;
      return false;
    }
    
    try {
      // Import using a variable to prevent static analysis
      const modulePath = '@tauri-apps/api/fs';
      const pathModulePath = '@tauri-apps/api/path';
      // eslint-disable-next-line @typescript-eslint/no-implied-eval
      const fs = await eval(`import("${modulePath}")`);
      // eslint-disable-next-line @typescript-eslint/no-implied-eval
      const path = await eval(`import("${pathModulePath}")`);
      fsModule = fs;
      pathModule = path;
      initialized = true;
      return true;
    } catch {
      initialized = true;
      return false;
    }
  };

  const getConfigPath = async (): Promise<string | null> => {
    if (!pathModule) return null;
    if (configPath) return configPath;
    
    try {
      const appDir = await pathModule.appConfigDir();
      configPath = await pathModule.join(appDir, 'config.json');
      return configPath;
    } catch {
      return null;
    }
  };

  const ensureConfigDir = async (): Promise<void> => {
    if (!fsModule) return;
    
    try {
      const path = await getConfigPath();
      if (!path) return;
      
      const appDir = path.replace('/config.json', '');
      await fsModule.mkdir(appDir, { recursive: true });
    } catch {
      // Directory might already exist
    }
  };

  return {
    getItem: async (_name: string): Promise<string | null> => {
      const hasModules = await initModules();
      if (!hasModules || !fsModule) {
        // Fall back to localStorage
        return createFallbackStorage().getItem(_name);
      }
      
      try {
        const path = await getConfigPath();
        if (!path) return null;
        
        return await fsModule.readTextFile(path);
      } catch {
        return null;
      }
    },
    setItem: async (_name: string, value: string): Promise<void> => {
      const hasModules = await initModules();
      if (!hasModules || !fsModule) {
        // Fall back to localStorage
        createFallbackStorage().setItem(_name, value);
        return;
      }
      
      try {
        await ensureConfigDir();
        const path = await getConfigPath();
        if (!path) return;
        
        await fsModule.writeTextFile(path, value);
      } catch {
        // Fail silently - config persistence is best-effort
      }
    },
  };
};

// eslint-disable-next-line @typescript-eslint/no-explicit-any
type Persist = <T extends object>(
  initializer: StateCreator<T>,
  config: PersistConfig<T>
) => StateCreator<T>;

export const persist: Persist = (stateCreator, config) => {
  return (set, get, api) => {
    const store = stateCreator(set, get, api);
    const storage = config.storage || createFileStorage();
    const storageKey = config.name;

    // Load persisted state
    const loadPersistedState = async () => {
      try {
        const persistedData = await storage.getItem(storageKey);
        if (persistedData) {
          const parsed = JSON.parse(persistedData);
          // eslint-disable-next-line @typescript-eslint/no-explicit-any
          const currentState = get() as Record<string, any>;
          
          // Merge persisted state with current state
          // eslint-disable-next-line @typescript-eslint/no-explicit-any
          const mergedState: Record<string, any> = {};
          for (const key in parsed) {
            if (key in currentState) {
              mergedState[key] = parsed[key];
            }
          }
          
          if (Object.keys(mergedState).length > 0) {
            // eslint-disable-next-line @typescript-eslint/no-explicit-any
            set(mergedState as any);
          }
        }
      } catch {
        // Fail silently - use default state
      }
    };

    // Load on initialization
    loadPersistedState();

    return store;
  };
};

export const createJSONStorage = (getStorage: () => Storage): (() => Storage) => {
  return getStorage;
};

export { createFileStorage, createFallbackStorage, isTauri };
export type { Storage, PersistConfig };

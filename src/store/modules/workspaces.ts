import { useAppStore, WorkspaceData } from '../index';
import { useCallback } from 'react';
import { invoke } from '@tauri-apps/api/core';

// Re-export types for convenience
export type { WorkspaceData, WindowData } from '../index';

// Selectors
export const useWorkspacesState = () => useAppStore((state) => state.modules.workspaces);
export const useWorkspaces = () => useAppStore((state) => state.modules.workspaces.workspaces);
export const useFocusedWorkspace = () => useAppStore((state) => state.modules.workspaces.focusedWorkspace);
export const useWorkspacesAvailable = () => useAppStore((state) => state.modules.workspaces.isAvailable);
export const useWorkspacesConnected = () => useAppStore((state) => state.modules.workspaces.isConnected);
export const useWorkspacesError = () => useAppStore((state) => state.modules.workspaces.error);

// Actions
export const useWorkspaceActions = () => {
  const updateModule = useAppStore((state) => state.updateModule);

  const updateWorkspaces = useCallback((workspaces: WorkspaceData[]) => {
    updateModule('workspaces', { workspaces });
  }, [updateModule]);

  const updateFocusedWorkspace = useCallback((focusedWorkspace: number | null) => {
    updateModule('workspaces', { focusedWorkspace });
  }, [updateModule]);

  const setAvailability = useCallback((isAvailable: boolean) => {
    updateModule('workspaces', { isAvailable });
  }, [updateModule]);

  const setConnectionState = useCallback((isConnected: boolean) => {
    updateModule('workspaces', { isConnected });
  }, [updateModule]);

  const setError = useCallback((error: string | null) => {
    updateModule('workspaces', { error });
  }, [updateModule]);

  const switchToWorkspace = useCallback(async (workspaceName: string) => {
    try {
      await invoke('switch_workspace', { workspaceName });
    } catch (err) {
      console.error('Failed to switch workspace:', err);
      setError(err instanceof Error ? err.message : 'Failed to switch workspace');
      throw err;
    }
  }, [setError]);

  return {
    updateWorkspaces,
    updateFocusedWorkspace,
    setAvailability,
    setConnectionState,
    setError,
    switchToWorkspace,
  };
};

// Complex selectors
export const useActiveWorkspace = () => {
  const workspaces = useWorkspaces();
  return workspaces.find(ws => ws.is_focused) || null;
};

export const useUrgentWorkspaces = () => {
  const workspaces = useWorkspaces();
  return workspaces.filter(ws => ws.is_urgent);
};

export const useWorkspaceByName = (name: string) => {
  const workspaces = useWorkspaces();
  return workspaces.find(ws => ws.name === name);
};

export const useWorkspaceByNum = (num: number) => {
  const workspaces = useWorkspaces();
  return workspaces.find(ws => ws.num === num);
};

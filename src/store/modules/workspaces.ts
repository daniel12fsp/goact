import { useAppStore } from '../index';

export const useWorkspacesState = () => useAppStore((state) => state.modules.workspaces);
export const useWorkspaces = () => useAppStore((state) => state.modules.workspaces.workspaces);
export const useFocusedWorkspace = () => useAppStore((state) => state.modules.workspaces.focusedWorkspace);

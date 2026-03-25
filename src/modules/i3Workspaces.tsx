import React, { useEffect, useCallback, useState } from 'react';
import ErrorBoundary from '../components/ErrorBoundary';
import { useEvent } from '../contexts/EventContext';
import { EVENTS } from '../utils/constants';
import {
  useWorkspaces,
  useWorkspacesAvailable,
  useWorkspaceActions,
  WorkspaceData,
} from '../store/modules/workspaces';

export interface i3WorkspacesProps {
  /** Show workspace names (default: true) */
  showNames?: boolean;
  /** Show empty workspaces (default: true) */
  showEmpty?: boolean;
  /** Custom icons for workspaces */
  icons?: Record<string, string>;
  /** Click handler override */
  onClick?: (workspace: WorkspaceData) => void;
  /** Additional CSS classes */
  className?: string;
  /** Custom workspace formatter */
  formatWorkspaceName?: (name: string) => string;
}

interface WorkspaceEventData {
  data: WorkspaceData[];
}

const I3WorkspacesComponent: React.FC<i3WorkspacesProps> = ({
  showNames = true,
  showEmpty = true,
  icons = {},
  onClick,
  className = '',
  formatWorkspaceName,
}) => {
  const workspaces = useWorkspaces();
  const isAvailable = useWorkspacesAvailable();
  const { updateWorkspaces, setAvailability, setConnectionState, setError } = useWorkspaceActions();
  const [error, setLocalError] = useState<string | null>(null);

  // Listen for workspace updates from Rust backend
  useEvent<WorkspaceEventData>(EVENTS.WORKSPACE_UPDATE, (eventData) => {
    if (eventData?.data && Array.isArray(eventData.data)) {
      updateWorkspaces(eventData.data);
      setConnectionState(true);
      setError(null);
      setLocalError(null);
    }
  });

  // Check availability on mount
  useEffect(() => {
    // Check if we receive events - if not, module should be hidden
    const timeout = setTimeout(() => {
      if (workspaces.length === 0) {
        setAvailability(false);
      } else {
        setAvailability(true);
      }
    }, 1000);

    return () => clearTimeout(timeout);
  }, [workspaces.length, setAvailability]);

  const handleWorkspaceClick = useCallback(async (workspace: WorkspaceData) => {
    if (onClick) {
      onClick(workspace);
      return;
    }

    try {
      const { switchToWorkspace } = useWorkspaceActions();
      await switchToWorkspace(workspace.name);
    } catch (err) {
      console.error('Failed to switch workspace:', err);
      setLocalError(err instanceof Error ? err.message : 'Failed to switch');
    }
  }, [onClick]);

  // Hide module if not available or no workspaces
  if (!isAvailable || workspaces.length === 0) {
    return null;
  }

  // Filter workspaces if showEmpty is false
  const displayWorkspaces = showEmpty
    ? workspaces
    : workspaces.filter(ws => ws.window_count > 0);

  if (displayWorkspaces.length === 0) {
    return null;
  }

  const getWorkspaceDisplay = (workspace: WorkspaceData): string => {
    // Check for custom icon
    if (icons[workspace.name]) {
      return icons[workspace.name];
    }
    if (workspace.num !== null && icons[workspace.num.toString()]) {
      return icons[workspace.num.toString()];
    }

    // Format name
    let display = workspace.name;
    if (formatWorkspaceName) {
      display = formatWorkspaceName(display);
    } else if (!showNames && workspace.num !== null) {
      display = workspace.num.toString();
    }

    return display;
  };

  return (
    <div className={`flex items-center gap-1 ${className}`}>
      {error && (
        <span
          className="text-xs text-error mr-2"
          title={error}
        >
          ⚠
        </span>
      )}
      {displayWorkspaces.map((workspace) => {
        const isActive = workspace.is_focused;
        const isUrgent = workspace.is_urgent;

        let buttonClasses = 'px-3 py-1 rounded text-sm font-medium transition-all duration-150 ';

        if (isActive) {
          buttonClasses += 'bg-accent text-accent-fg ';
        } else if (isUrgent) {
          buttonClasses += 'bg-warning text-warning-fg animate-pulse ';
        } else {
          buttonClasses += 'bg-transparent text-bar-fg hover:bg-bar-highlight ';
        }

        return (
          <button
            key={workspace.id}
            onClick={() => handleWorkspaceClick(workspace)}
            className={buttonClasses}
            title={`Workspace ${workspace.name}${workspace.output ? ` on ${workspace.output}` : ''}`}
            aria-label={`Switch to workspace ${workspace.name}`}
            aria-pressed={isActive}
          >
            {getWorkspaceDisplay(workspace)}
          </button>
        );
      })}
    </div>
  );
};

const i3Workspaces: React.FC<i3WorkspacesProps> = (props) => {
  return (
    <ErrorBoundary
      fallback={null}
      onError={(error) => {
        console.error('i3Workspaces module error:', error);
      }}
    >
      <I3WorkspacesComponent {...props} />
    </ErrorBoundary>
  );
};

export default i3Workspaces;

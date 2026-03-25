import React, { useState, useEffect } from 'react';
import ErrorBoundary from '../components/ErrorBoundary';
import { useEvent } from '../contexts/EventContext';
import { EVENTS } from '../utils/constants';

export interface CurrentWindowProps {
  /** Maximum length of window title (default: 50) */
  maxLength?: number;
  /** Show application name (default: true) */
  showAppName?: boolean;
  /** Additional CSS classes */
  className?: string;
  /** Custom formatter for window title */
  formatTitle?: (title: string, appName: string) => string;
}

export interface WindowData {
  id: number;
  title: string;
  app_name: string;
  class: string;
}

interface WindowEventData {
  data: WindowData | null;
}

const CurrentWindowComponent: React.FC<CurrentWindowProps> = ({
  maxLength = 50,
  showAppName = true,
  className = '',
  formatTitle,
}) => {
  const [windowData, setWindowData] = useState<WindowData | null>(null);
  const [isAvailable, setIsAvailable] = useState(false);
  const [error, setError] = useState<string | null>(null);

  // Listen for window updates from Rust backend
  useEvent<WindowEventData>(EVENTS.WINDOW_UPDATE, (eventData) => {
    if (eventData) {
      setWindowData(eventData.data);
      setIsAvailable(true);
      setError(null);
    }
  });

  // Check availability on mount
  useEffect(() => {
    const timeout = setTimeout(() => {
      if (!windowData) {
        setIsAvailable(false);
      }
    }, 2000);

    return () => clearTimeout(timeout);
  }, [windowData]);

  // Hide if not available
  if (!isAvailable || !windowData) {
    return null;
  }

  const truncate = (str: string, length: number): string => {
    if (str.length <= length) return str;
    return str.substring(0, length - 3) + '...';
  };

  const getDisplayText = (): string => {
    const { title, app_name } = windowData;

    if (formatTitle) {
      return formatTitle(title, app_name);
    }

    if (showAppName && app_name && app_name !== title) {
      const displayText = `${app_name}: ${title}`;
      return truncate(displayText, maxLength);
    }

    return truncate(title, maxLength);
  };

  const displayText = getDisplayText();
  const fullTitle = showAppName && windowData.app_name
    ? `${windowData.app_name}: ${windowData.title}`
    : windowData.title;

  return (
    <div className={`flex items-center gap-2 ${className}`}>
      {error && (
        <span className="text-xs text-error" title={error}>
          ⚠
        </span>
      )}
      <span
        className="text-bar-fg text-sm truncate max-w-md"
        title={fullTitle}
      >
        {displayText}
      </span>
    </div>
  );
};

const CurrentWindow: React.FC<CurrentWindowProps> = (props) => {
  return (
    <ErrorBoundary
      fallback={null}
      onError={(error) => {
        console.error('CurrentWindow module error:', error);
      }}
    >
      <CurrentWindowComponent {...props} />
    </ErrorBoundary>
  );
};

export default CurrentWindow;

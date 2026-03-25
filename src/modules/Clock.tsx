import React, { useState, useEffect, useRef, useCallback } from 'react';
import ErrorBoundary from '../components/ErrorBoundary';
import { useEvent } from '../contexts/EventContext';

export interface ClockProps {
  format?: string;
  timezone?: string;
  showSeconds?: boolean;
  interval?: number;
  className?: string;
  onUpdate?: (time: string) => void;
}

interface TimeData {
  time: string;
  timezone: string;
  format: string;
  timestamp: number;
  hour12: boolean;
}

const ClockComponent: React.FC<ClockProps> = ({
  format = 'HH:mm',
  timezone = 'local',
  showSeconds = false,
  interval = 1000,
  className = '',
  onUpdate,
}) => {
  const [time, setTime] = useState<string>('');
  const [error, setError] = useState<string | null>(null);
  const intervalRef = useRef<ReturnType<typeof setInterval> | null>(null);
  const lastUpdateRef = useRef<number>(Date.now());
  const driftWarningRef = useRef<boolean>(false);

  const formatTime = useCallback((date: Date): string => {
    try {
      const is12Hour = format.includes('h') || format.includes('A');
      const hour12 = format.includes('h') && !format.includes('HH');
      
      const options: Intl.DateTimeFormatOptions = {
        hour: hour12 ? 'numeric' : '2-digit',
        minute: '2-digit',
        hour12: is12Hour,
      };

      if (showSeconds || format.includes('s') || format.includes('S')) {
        options.second = '2-digit';
      }

      let timeZone: string | undefined;
      if (timezone !== 'local') {
        try {
          // Test if timezone is valid
          Intl.DateTimeFormat(undefined, { timeZone });
          timeZone = timezone;
        } catch {
          if (!driftWarningRef.current) {
            console.warn(`Invalid timezone: ${timezone}, falling back to local`);
            driftWarningRef.current = true;
          }
          timeZone = undefined;
        }
      }

      if (timeZone) {
        options.timeZone = timeZone;
      }

      return date.toLocaleTimeString('en-US', options);
    } catch (err) {
      const errorMsg = err instanceof Error ? err.message : 'Unknown error formatting time';
      setError(errorMsg);
      // Fallback to basic formatting
      return date.toLocaleTimeString();
    }
  }, [format, timezone, showSeconds]);

  const updateTime = useCallback(() => {
    try {
      const now = new Date();
      const currentTime = formatTime(now);
      
      // Check for time drift (> 5 seconds from expected update)
      const expectedUpdate = lastUpdateRef.current + interval;
      const drift = Math.abs(Date.now() - expectedUpdate);
      
      if (drift > 5000 && !driftWarningRef.current) {
        console.warn(`Time drift detected: ${drift}ms, re-syncing clock`);
        driftWarningRef.current = true;
      } else if (drift <= 5000) {
        driftWarningRef.current = false;
      }
      
      lastUpdateRef.current = Date.now();
      setTime(currentTime);
      setError(null);
      onUpdate?.(currentTime);
    } catch (err) {
      const errorMsg = err instanceof Error ? err.message : 'Unknown error updating time';
      setError(errorMsg);
      console.error('Clock update error:', err);
    }
  }, [formatTime, interval, onUpdate]);

  // Listen to Rust backend clock events
  useEvent<TimeData>('clock:update', (data) => {
    if (data && data.time) {
      setTime(data.time);
      lastUpdateRef.current = Date.now();
      onUpdate?.(data.time);
    }
  });

  useEffect(() => {
    // Initial update
    updateTime();
    
    // Set up interval for updates (respecting the interval prop)
    const safeInterval = Math.max(interval, 100); // Minimum 100ms
    intervalRef.current = setInterval(updateTime, safeInterval);

    return () => {
      if (intervalRef.current) {
        clearInterval(intervalRef.current);
        intervalRef.current = null;
      }
    };
  }, [updateTime, interval]);

  // Re-sync when props change
  useEffect(() => {
    updateTime();
    driftWarningRef.current = false;
  }, [format, timezone, showSeconds, updateTime]);

  if (error) {
    return (
      <span 
        className={`text-bar-fg text-bar font-mono ${className}`}
        title={`Clock error: ${error}`}
      >
        --:--
      </span>
    );
  }

  return (
    <span className={`text-bar-fg text-bar font-mono ${className}`}>
      {time || '--:--'}
    </span>
  );
};

const Clock: React.FC<ClockProps> = (props) => {
  return (
    <ErrorBoundary
      fallback={
        <span className="text-bar-fg text-bar font-mono" title="Clock module error">
          --:--
        </span>
      }
      onError={(error) => {
        console.error('Clock module error boundary caught:', error);
      }}
    >
      <ClockComponent {...props} />
    </ErrorBoundary>
  );
};

export default Clock;

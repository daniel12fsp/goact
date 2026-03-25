import React, { useState, useRef, useCallback } from 'react';
import ErrorBoundary from '../components/ErrorBoundary';
import { useEvent } from '../contexts/EventContext';
import { useSystemActions } from '../store/modules/system';

export interface BatteryIcons {
  full?: string;
  high?: string;
  medium?: string;
  low?: string;
  critical?: string;
  charging?: string;
}

export interface BatteryProps {
  lowThreshold?: number;
  criticalThreshold?: number;
  showTimeRemaining?: boolean;
  icons?: BatteryIcons;
  className?: string;
}

interface BatteryData {
  level: number;
  charging: boolean;
  time_remaining?: number;
}

const DEFAULT_ICONS: BatteryIcons = {
  full: '🔋',
  high: '🔋',
  medium: '🪫',
  low: '🪫',
  critical: '⚠️',
  charging: '⚡',
};

const BatteryComponent: React.FC<BatteryProps> = ({
  lowThreshold = 20,
  criticalThreshold = 10,
  showTimeRemaining = false,
  icons = {},
  className = '',
}) => {
  const [batteryLevel, setBatteryLevel] = useState<number>(0);
  const [isCharging, setIsCharging] = useState<boolean>(false);
  const [timeRemaining, setTimeRemaining] = useState<number | undefined>(undefined);
  const [hasBattery, setHasBattery] = useState<boolean>(true);
  const [error, setError] = useState<string | null>(null);
  const containerRef = useRef<HTMLDivElement>(null);
  const { updateBatteryLevel } = useSystemActions();

  const mergedIcons = { ...DEFAULT_ICONS, ...icons };

  // Listen to Rust backend battery events
  useEvent<BatteryData>('battery:update', (data) => {
    if (data === null || data === undefined) {
      setHasBattery(false);
      return;
    }

    if (typeof data.level === 'number') {
      setBatteryLevel(data.level);
      setIsCharging(data.charging);
      setTimeRemaining(data.time_remaining);
      setHasBattery(true);
      updateBatteryLevel(data.level);
      setError(null);
    }
  });



  const getBatteryIcon = useCallback((): string => {
    if (isCharging) return mergedIcons.charging || '⚡';
    if (batteryLevel <= criticalThreshold) return mergedIcons.critical || '⚠️';
    if (batteryLevel <= lowThreshold) return mergedIcons.low || '🪫';
    if (batteryLevel <= 50) return mergedIcons.medium || '🪫';
    if (batteryLevel <= 80) return mergedIcons.high || '🔋';
    return mergedIcons.full || '🔋';
  }, [batteryLevel, isCharging, criticalThreshold, lowThreshold, mergedIcons]);

  const getColorClass = useCallback((): string => {
    if (error === 'N/A') return 'text-bar-fg';
    if (batteryLevel <= criticalThreshold) return 'text-bar-error animate-pulse';
    if (batteryLevel <= lowThreshold) return 'text-bar-warning';
    return 'text-bar-fg';
  }, [error, batteryLevel, criticalThreshold, lowThreshold]);

  const formatTimeRemaining = useCallback((minutes: number): string => {
    if (minutes >= 60) {
      const hours = Math.floor(minutes / 60);
      const mins = minutes % 60;
      return `${hours}h ${mins}m`;
    }
    return `${minutes}m`;
  }, []);

  // If no battery (desktop), return null (hidden entirely)
  if (!hasBattery) {
    return null;
  }

  return (
    <div 
      ref={containerRef}
      className={`flex items-center gap-2 ${className}`}
      title={error ? `Battery: ${error}` : `Battery: ${batteryLevel}%${isCharging ? ' (Charging)' : ''}${timeRemaining ? ` - ${formatTimeRemaining(timeRemaining)} remaining` : ''}`}
    >
      <span className={`text-sm ${getColorClass()}`}>
        {getBatteryIcon()}
      </span>
      
      <span className={`text-sm font-mono ${getColorClass()}`}>
        {error === 'N/A' ? 'N/A' : `${batteryLevel}%`}
      </span>

      {showTimeRemaining && timeRemaining !== undefined && !error && (
        <span className="text-xs text-bar-fg opacity-70">
          {formatTimeRemaining(timeRemaining)}
        </span>
      )}

      {batteryLevel <= lowThreshold && !isCharging && !error && (
        <span className="text-xs text-bar-warning animate-pulse">
          Low
        </span>
      )}

      {error === 'N/A' && (
        <span className="text-xs text-bar-fg opacity-50">(N/A)</span>
      )}
    </div>
  );
};

const Battery: React.FC<BatteryProps> = (props) => {
  return (
    <ErrorBoundary
      fallback={null} // Battery errors should hide the component
      onError={(error) => {
        console.error('Battery module error:', error);
      }}
    >
      <BatteryComponent {...props} />
    </ErrorBoundary>
  );
};

export default Battery;

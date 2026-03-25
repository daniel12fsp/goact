import React, { useState, useRef, useCallback } from 'react';
import ErrorBoundary from '../components/ErrorBoundary';
import { useEvent } from '../contexts/EventContext';
import { useSystemActions } from '../store/modules/system';

export interface MemoryUsageProps {
  showPercentage?: boolean;
  showSwap?: boolean;
  refreshInterval?: number;
  className?: string;
}

interface SystemInfoData {
  cpu_usage: number;
  memory_total: number;
  memory_used: number;
  memory_usage_percent: number;
}

const MemoryUsageComponent: React.FC<MemoryUsageProps> = ({
  showPercentage = true,
  className = '',
}) => {
  const [memoryTotal, setMemoryTotal] = useState<number>(0);
  const [memoryUsed, setMemoryUsed] = useState<number>(0);
  const [memoryPercent, setMemoryPercent] = useState<number>(0);
  const [error, setError] = useState<string | null>(null);
  const containerRef = useRef<HTMLDivElement>(null);
  const { updateMemoryUsage } = useSystemActions();

  // Listen to Rust backend system info events
  useEvent<SystemInfoData>('system:info', (data) => {
    if (data && typeof data.memory_total === 'number') {
      if (data.memory_total > 0) {
        setMemoryTotal(data.memory_total);
        setMemoryUsed(data.memory_used);
        const percent = data.memory_usage_percent < 0 ? 0 : data.memory_usage_percent;
        setMemoryPercent(percent);
        updateMemoryUsage(percent);
        setError(null);
      } else {
        setError('N/A');
      }
    }
  });



  // Format bytes to human-readable
  const formatBytes = useCallback((bytes: number): string => {
    if (bytes === 0) return '0 B';
    const k = 1024;
    const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    const size = bytes / Math.pow(k, i);
    
    // Format based on size
    if (size >= 100) {
      return `${Math.round(size)} ${sizes[i]}`;
    } else if (size >= 10) {
      return `${size.toFixed(1)} ${sizes[i]}`;
    } else {
      return `${size.toFixed(2)} ${sizes[i]}`;
    }
  }, []);

  // Convert KB to bytes for formatting
  const formatKB = useCallback((kb: number): string => {
    return formatBytes(kb * 1024);
  }, [formatBytes]);

  const formatMemoryUsage = useCallback((): string => {
    if (error === 'N/A') return 'N/A';
    
    if (showPercentage) {
      return `${memoryPercent.toFixed(1)}%`;
    } else {
      return `${formatKB(memoryUsed)} / ${formatKB(memoryTotal)}`;
    }
  }, [error, showPercentage, memoryPercent, memoryUsed, memoryTotal, formatKB]);

  const getColorClass = useCallback((): string => {
    if (error === 'N/A') return 'text-bar-fg';
    if (memoryPercent >= 90) return 'text-bar-error';
    if (memoryPercent >= 75) return 'text-bar-warning';
    if (memoryPercent >= 50) return 'text-bar-accent';
    return 'text-bar-fg';
  }, [error, memoryPercent]);

  return (
    <div 
      ref={containerRef}
      className={`flex items-center gap-2 ${className}`}
      title={error ? `Memory: ${error}` : `Memory: ${formatKB(memoryUsed)} / ${formatKB(memoryTotal)} (${memoryPercent.toFixed(1)}%)`}
    >
      <span className="text-xs text-bar-fg opacity-70">RAM</span>
      <span className={`text-sm font-mono ${getColorClass()}`}>
        {formatMemoryUsage()}
      </span>

      {error === 'N/A' && (
        <span className="text-xs text-bar-fg opacity-50">(N/A)</span>
      )}
    </div>
  );
};

const MemoryUsage: React.FC<MemoryUsageProps> = (props) => {
  return (
    <ErrorBoundary
      fallback={
        <span className="text-bar-fg text-sm" title="Memory module error">
          RAM: --
        </span>
      }
      onError={(error) => {
        console.error('Memory usage module error:', error);
      }}
    >
      <MemoryUsageComponent {...props} />
    </ErrorBoundary>
  );
};

export default MemoryUsage;

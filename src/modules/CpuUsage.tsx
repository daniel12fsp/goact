import React, { useState, useEffect, useRef, useCallback } from 'react';
import ErrorBoundary from '../components/ErrorBoundary';
import { useEvent } from '../contexts/EventContext';
import { useSystemActions } from '../store/modules/system';

export interface CpuUsageProps {
  showGraph?: boolean;
  graphHistory?: number;
  warningThreshold?: number;
  refreshInterval?: number;
  className?: string;
}

interface SystemInfoData {
  cpu_usage: number;
  memory_total: number;
  memory_used: number;
  memory_usage_percent: number;
}

const CpuUsageComponent: React.FC<CpuUsageProps> = ({
  showGraph = true,
  graphHistory = 60,
  warningThreshold = 80,
  className = '',
}) => {
  const [cpuUsage, setCpuUsage] = useState<number>(0);
  const [history, setHistory] = useState<number[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [isVisible, setIsVisible] = useState<boolean>(true);
  const intervalRef = useRef<ReturnType<typeof setInterval> | null>(null);
  const containerRef = useRef<HTMLDivElement>(null);
  const { updateCpuUsage } = useSystemActions();

  // Listen to Rust backend system info events
  useEvent<SystemInfoData>('system:info', (data) => {
    if (data && typeof data.cpu_usage === 'number') {
      const usage = data.cpu_usage < 0 ? 0 : data.cpu_usage;
      setCpuUsage(usage);
      updateCpuUsage(usage);
      
      if (data.cpu_usage >= 0) {
        setError(null);
        setHistory((prev) => {
          const newHistory = [...prev, usage];
          return newHistory.slice(-graphHistory);
        });
      } else {
        setError('N/A');
      }
    }
  });

  // Efficient polling - only when visible
  useEffect(() => {
    if (!containerRef.current) return;

    const observer = new IntersectionObserver(
      ([entry]) => {
        setIsVisible(entry.isIntersecting);
      },
      { threshold: 0.1 }
    );

    observer.observe(containerRef.current);

    return () => observer.disconnect();
  }, []);

  // Cleanup interval when not visible
  useEffect(() => {
    if (!isVisible && intervalRef.current) {
      clearInterval(intervalRef.current);
      intervalRef.current = null;
    }
  }, [isVisible]);

  const formatCpuUsage = useCallback((usage: number): string => {
    if (error === 'N/A') return 'N/A';
    return `${usage.toFixed(1)}%`;
  }, [error]);

  const getColorClass = useCallback((usage: number): string => {
    if (error === 'N/A') return 'text-bar-fg';
    if (usage >= warningThreshold) return 'text-bar-warning';
    if (usage >= 60) return 'text-bar-accent';
    return 'text-bar-fg';
  }, [error, warningThreshold]);

  // Generate SVG graph path
  const generateGraphPath = useCallback((): string => {
    if (history.length === 0) return '';
    
    const width = 100;
    const height = 20;
    const step = width / (graphHistory - 1);
    
    return history
      .map((value, index) => {
        const x = index * step;
        const y = height - (value / 100) * height;
        return `${index === 0 ? 'M' : 'L'} ${x} ${y}`;
      })
      .join(' ');
  }, [history, graphHistory]);

  return (
    <div 
      ref={containerRef}
      className={`flex items-center gap-2 ${className}`}
      title={error ? `CPU: ${error}` : `CPU Usage: ${cpuUsage.toFixed(1)}%`}
    >
      <span className="text-xs text-bar-fg opacity-70">CPU</span>
      <span className={`text-sm font-mono ${getColorClass(cpuUsage)}`}>
        {formatCpuUsage(cpuUsage)}
      </span>
      
      {showGraph && history.length > 0 && !error && (
        <svg
          width="60"
          height="20"
          viewBox="0 0 100 20"
          className="overflow-visible"
          preserveAspectRatio="none"
        >
          <path
            d={generateGraphPath()}
            fill="none"
            stroke="currentColor"
            strokeWidth="1.5"
            className={getColorClass(cpuUsage)}
            vectorEffect="non-scaling-stroke"
          />
        </svg>
      )}

      {error === 'N/A' && (
        <span className="text-xs text-bar-fg opacity-50">(N/A)</span>
      )}
    </div>
  );
};

const CpuUsage: React.FC<CpuUsageProps> = (props) => {
  return (
    <ErrorBoundary
      fallback={
        <span className="text-bar-fg text-sm" title="CPU module error">
          CPU: --
        </span>
      }
      onError={(error) => {
        console.error('CPU usage module error:', error);
      }}
    >
      <CpuUsageComponent {...props} />
    </ErrorBoundary>
  );
};

export default CpuUsage;

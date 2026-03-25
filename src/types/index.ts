import { ReactNode } from 'react';

export interface BarProps {
  monitor?: number | 'all';
  position?: 'top' | 'bottom' | 'left' | 'right';
  height?: number;
  className?: string;
  children: ReactNode;
}

export interface SectionProps {
  align: 'left' | 'center' | 'right';
  className?: string;
  children: ReactNode;
}

export interface ModuleProps<T = unknown> {
  data: T;
  className?: string;
  refreshInterval?: number;
  fallback?: ReactNode;
  onError?: (error: Error) => void;
}

export interface ErrorBoundaryProps {
  children: ReactNode;
  fallback?: ReactNode;
  onError?: (error: Error, errorInfo: { componentStack: string }) => void;
}

export interface ErrorBoundaryState {
  hasError: boolean;
  error: Error | null;
}

export type BarPosition = 'top' | 'bottom' | 'left' | 'right';
export type SectionAlignment = 'left' | 'center' | 'right';
export type MonitorTarget = number | 'all';

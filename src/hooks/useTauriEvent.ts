import { useEffect, useRef, useCallback, useState } from 'react';
import { listen, Event } from '@tauri-apps/api/event';
import { EVENTS, DEBOUNCE_INTERVALS } from '../utils/constants';

export interface EventMetadata {
  eventId: string;
  timestamp: number;
  module: string;
}

export interface TypedEvent<T> extends Event<T> {
  payload: T & Partial<EventMetadata>;
}

export interface UseTauriEventOptions {
  debounceMs?: number;
  skipFirst?: boolean;
  onError?: (error: Error) => void;
}

export function useTauriEvent<T>(
  eventName: string, 
  handler: (payload: T) => void,
  options: UseTauriEventOptions = {}
) {
  const { debounceMs, skipFirst = false, onError } = options;
  const handlerRef = useRef(handler);
  const timeoutRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const lastEventTime = useRef<number>(0);
  const isFirstEvent = useRef(true);
  const unlistenRef = useRef<(() => void) | null>(null);

  useEffect(() => {
    handlerRef.current = handler;
  }, [handler]);

  const debouncedHandler = useCallback((payload: T) => {
    const now = Date.now();
    
    if (skipFirst && isFirstEvent.current) {
      isFirstEvent.current = false;
      return;
    }

    if (debounceMs && debounceMs > 0) {
      if (timeoutRef.current) {
        clearTimeout(timeoutRef.current);
      }
      
      timeoutRef.current = setTimeout(() => {
        const latency = Date.now() - now;
        if (latency > 50) {
          console.warn(`Event ${eventName} latency exceeded 50ms: ${latency}ms`);
        }
        handlerRef.current(payload);
      }, debounceMs);
    } else {
      const latency = now - lastEventTime.current;
      lastEventTime.current = now;
      
      if (latency > 50 && lastEventTime.current > 0) {
        console.warn(`Event ${eventName} latency exceeded 50ms: ${latency}ms`);
      }
      handlerRef.current(payload);
    }
  }, [eventName, debounceMs, skipFirst]);

  useEffect(() => {
    let isMounted = true;

    const setupListener = async () => {
      try {
        const unlisten = await listen<T>(eventName, (event: Event<T>) => {
          if (isMounted) {
            debouncedHandler(event.payload);
          }
        });

        if (isMounted) {
          unlistenRef.current = unlisten;
        } else {
          unlisten();
        }
      } catch (error) {
        console.error(`Failed to setup listener for ${eventName}:`, error);
        onError?.(error instanceof Error ? error : new Error(String(error)));
      }
    };

    setupListener();

    return () => {
      isMounted = false;
      if (timeoutRef.current) {
        clearTimeout(timeoutRef.current);
      }
      if (unlistenRef.current) {
        unlistenRef.current();
        unlistenRef.current = null;
      }
    };
  }, [eventName, debouncedHandler, onError]);
}

export function useEventLatency() {
  const [latencies, setLatencies] = useState<Record<string, number>>({});

  const recordLatency = useCallback((eventName: string, latencyMs: number) => {
    setLatencies(prev => ({
      ...prev,
      [eventName]: latencyMs
    }));
  }, []);

  const getAverageLatency = useCallback(() => {
    const values = Object.values(latencies);
    if (values.length === 0) return 0;
    return values.reduce((a, b) => a + b, 0) / values.length;
  }, [latencies]);

  return { latencies, recordLatency, getAverageLatency };
}

export function useErrorHandler() {
  const [error, setError] = useState<string | null>(null);

  const handleError = useCallback((err: Error | string) => {
    const message = err instanceof Error ? err.message : err;
    setError(message);
    console.error('Error:', message);
  }, []);

  const clearError = useCallback(() => {
    setError(null);
  }, []);

  return { error, handleError, clearError };
}

export function useClockEvent(onUpdate?: (time: string) => void) {
  useTauriEvent<{ time: string; timezone: string; format: string }>(
    EVENTS.CLOCK_UPDATE,
    (payload) => {
      onUpdate?.(payload.time);
    },
    { debounceMs: DEBOUNCE_INTERVALS.CLOCK }
  );
}

export function useWorkspaceEvent(onUpdate?: (workspaces: unknown[]) => void) {
  useTauriEvent<unknown[]>(
    EVENTS.WORKSPACE_UPDATE,
    (payload) => {
      onUpdate?.(payload);
    }
  );
}

export function useSystemInfoEvent(onUpdate?: (info: { cpu_usage: number; memory_usage_percent: number }) => void) {
  useTauriEvent<{ cpu_usage: number; memory_usage_percent: number }>(
    EVENTS.SYSTEM_INFO,
    (payload) => {
      onUpdate?.(payload);
    },
    { debounceMs: DEBOUNCE_INTERVALS.SYSTEM_INFO }
  );
}

export function useTrayEvent(onUpdate?: (items: unknown[]) => void) {
  useTauriEvent<{ items: unknown[] }>(
    EVENTS.TRAY_UPDATE,
    (payload) => {
      onUpdate?.(payload.items);
    }
  );
}

export function useBatteryEvent(onUpdate?: (battery: { level: number; charging: boolean }) => void) {
  useTauriEvent<{ level: number; charging: boolean }>(
    EVENTS.BATTERY_UPDATE,
    (payload) => {
      onUpdate?.(payload);
    },
    { debounceMs: DEBOUNCE_INTERVALS.BATTERY }
  );
}

export function useErrorEvent(onError?: (error: { module: string; message: string }) => void) {
  useTauriEvent<{ module: string; message: string }>(
    EVENTS.ERROR,
    (payload) => {
      console.error(`Error from ${payload.module}:`, payload.message);
      onError?.(payload);
    }
  );
}

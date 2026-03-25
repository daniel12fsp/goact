import React, { createContext, useContext, useState, useCallback, useEffect, ReactNode } from 'react';
import { Event, listen } from '@tauri-apps/api/event';

export interface EventPayload<T = unknown> {
  data: T;
  timestamp: number;
  module: string;
  eventId: string;
}

export interface EventSubscription<T = unknown> {
  eventName: string;
  handler: (payload: T) => void;
  id: string;
}

export interface EventError {
  eventName: string;
  error: Error;
  timestamp: number;
}

export interface EventContextType {
  subscribe: <T>(eventName: string, handler: (payload: T) => void) => string;
  unsubscribe: (subscriptionId: string) => void;
  unsubscribeAll: (eventName: string) => void;
  emit: <T>(eventName: string, payload: T) => void;
  getLastEvent: <T>(eventName: string) => EventPayload<T> | undefined;
  getEventHistory: (eventName: string) => EventPayload<unknown>[];
  clearEventHistory: (eventName?: string) => void;
  getSubscribers: (eventName?: string) => string[];
  errors: EventError[];
  clearErrors: () => void;
  latency: Record<string, number>;
}

const EventContext = createContext<EventContextType | undefined>(undefined);

export function useEventContext() {
  const context = useContext(EventContext);
  if (context === undefined) {
    throw new Error('useEventContext must be used within an EventProvider');
  }
  return context;
}

interface EventProviderProps {
  children: ReactNode;
  maxHistorySize?: number;
  maxErrorCount?: number;
}

export function EventProvider({ 
  children, 
  maxHistorySize = 50,
  maxErrorCount = 10 
}: EventProviderProps) {
  const [subscriptions, setSubscriptions] = useState<Map<string, Set<EventSubscription<unknown>>>>(new Map());
  const [history, setHistory] = useState<Map<string, EventPayload<unknown>[]>>(new Map());
  const [errors, setErrors] = useState<EventError[]>([]);
  const [latency, setLatency] = useState<Record<string, number>>({});
  const [unlisteners, setUnlisteners] = useState<Map<string, () => void>>(new Map());

  const addError = useCallback((eventName: string, error: Error) => {
    setErrors(prev => {
      const newError: EventError = {
        eventName,
        error,
        timestamp: Date.now(),
      };
      const updated = [...prev, newError];
      return updated.slice(-maxErrorCount);
    });
  }, [maxErrorCount]);

  const setupListener = useCallback(async (eventName: string) => {
    if (unlisteners.has(eventName)) {
      return;
    }

    try {
      const unlisten = await listen<unknown>(eventName, (event: Event<unknown>) => {
        const startTime = performance.now();
        
        setHistory(prev => {
          const eventHistory = prev.get(eventName) || [];
          const payload: EventPayload<unknown> = {
            data: event.payload,
            timestamp: Date.now(),
            module: (event.payload as { module?: string })?.module || 'unknown',
            eventId: (event.payload as { eventId?: string })?.eventId || `${Date.now()}-${Math.random()}`,
          };
          
          const updated = [...eventHistory, payload];
          const newHistory = new Map(prev);
          newHistory.set(eventName, updated.slice(-maxHistorySize));
          return newHistory;
        });

        const currentSubs = subscriptions.get(eventName);
        if (currentSubs) {
          currentSubs.forEach(sub => {
            try {
              sub.handler(event.payload);
            } catch (err) {
              console.error(`Error in event handler for ${eventName}:`, err);
              addError(eventName, err instanceof Error ? err : new Error(String(err)));
            }
          });
        }

        const endTime = performance.now();
        setLatency(prev => ({
          ...prev,
          [eventName]: endTime - startTime,
        }));
      });

      setUnlisteners(prev => new Map(prev).set(eventName, unlisten));
    } catch (err) {
      console.error(`Failed to setup listener for ${eventName}:`, err);
      addError(eventName, err instanceof Error ? err : new Error(String(err)));
    }
  }, [subscriptions, maxHistorySize, addError, unlisteners]);

  const subscribe = useCallback(<T,>(eventName: string, handler: (payload: T) => void): string => {
    const id = `${eventName}-${Date.now()}-${Math.random().toString(36).substr(2, 9)}`;
    const subscription: EventSubscription<T> = {
      eventName,
      handler: handler as (payload: unknown) => void,
      id,
    };

    setSubscriptions(prev => {
      const newSubs = new Map(prev);
      const eventSubs = newSubs.get(eventName) || new Set();
      eventSubs.add(subscription as EventSubscription<unknown>);
      newSubs.set(eventName, eventSubs);
      return newSubs;
    });

    if (!unlisteners.has(eventName)) {
      setupListener(eventName);
    }

    return id;
  }, [setupListener, unlisteners]);

  const unsubscribe = useCallback((subscriptionId: string) => {
    setSubscriptions(prev => {
      const newSubs = new Map(prev);
      for (const [eventName, subs] of newSubs) {
        for (const sub of subs) {
          if (sub.id === subscriptionId) {
            subs.delete(sub);
            if (subs.size === 0) {
              const unlisten = unlisteners.get(eventName);
              if (unlisten) {
                unlisten();
                setUnlisteners(u => {
                  const newU = new Map(u);
                  newU.delete(eventName);
                  return newU;
                });
              }
              newSubs.delete(eventName);
            }
            return newSubs;
          }
        }
      }
      return newSubs;
    });
  }, [unlisteners]);

  const unsubscribeAll = useCallback((eventName: string) => {
    setSubscriptions(prev => {
      const newSubs = new Map(prev);
      newSubs.delete(eventName);
      return newSubs;
    });

    const unlisten = unlisteners.get(eventName);
    if (unlisten) {
      unlisten();
      setUnlisteners(prev => {
        const newU = new Map(prev);
        newU.delete(eventName);
        return newU;
      });
    }
  }, [unlisteners]);

  const emit = useCallback(<T,>(_eventName: string, _payload: T) => {
    console.warn('emit is not implemented in EventContext - events should be emitted from Rust backend');
  }, []);

  const getLastEvent = useCallback(<T,>(eventName: string): EventPayload<T> | undefined => {
    const eventHistory = history.get(eventName);
    if (eventHistory && eventHistory.length > 0) {
      return eventHistory[eventHistory.length - 1] as EventPayload<T>;
    }
    return undefined;
  }, [history]);

  const getEventHistory = useCallback((eventName: string): EventPayload<unknown>[] => {
    return history.get(eventName) || [];
  }, [history]);

  const clearEventHistory = useCallback((eventName?: string) => {
    setHistory(prev => {
      if (eventName) {
        const newHistory = new Map(prev);
        newHistory.delete(eventName);
        return newHistory;
      }
      return new Map();
    });
  }, []);

  const getSubscribers = useCallback((eventName?: string): string[] => {
    if (eventName) {
      const subs = subscriptions.get(eventName);
      return subs ? Array.from(subs).map(s => s.id) : [];
    }
    return Array.from(subscriptions.values()).flatMap(s => Array.from(s).map(sub => sub.id));
  }, [subscriptions]);

  const clearErrors = useCallback(() => {
    setErrors([]);
  }, []);

  useEffect(() => {
    return () => {
      unlisteners.forEach(unlisten => unlisten());
      setUnlisteners(new Map());
    };
  }, []);

  const value: EventContextType = {
    subscribe,
    unsubscribe,
    unsubscribeAll,
    emit,
    getLastEvent,
    getEventHistory,
    clearEventHistory,
    getSubscribers,
    errors,
    clearErrors,
    latency,
  };

  return (
    <EventContext.Provider value={value}>
      {children}
    </EventContext.Provider>
  );
}

export function useEvent<T>(eventName: string, handler: (payload: T) => void) {
  const { subscribe, unsubscribe } = useEventContext();

  useEffect(() => {
    const id = subscribe<T>(eventName, handler);
    return () => unsubscribe(id);
  }, [eventName, handler, subscribe, unsubscribe]);
}

export function useEventHistory<T>(eventName: string): EventPayload<T>[] {
  const { getEventHistory } = useEventContext();
  return getEventHistory(eventName) as EventPayload<T>[];
}

export function useLastEvent<T>(eventName: string): EventPayload<T> | undefined {
  const { getLastEvent } = useEventContext();
  return getLastEvent<T>(eventName);
}

export function useEventLatency(eventName?: string): Record<string, number> | number {
  const { latency } = useEventContext();
  
  if (eventName) {
    return latency[eventName] || 0;
  }
  
  return latency;
}

export function useEventErrors(): { errors: EventError[]; clearErrors: () => void } {
  const { errors, clearErrors } = useEventContext();
  return { errors, clearErrors };
}

export function useMultiEvent<T extends Record<string, unknown>>(
  eventHandlers: { [K in keyof T]: (payload: T[K]) => void }
) {
  const { subscribe, unsubscribe } = useEventContext();
  const subscriptionIds = React.useRef<string[]>([]);

  useEffect(() => {
    const ids: string[] = [];
    
    for (const [eventName, handler] of Object.entries(eventHandlers)) {
      const id = subscribe(eventName, handler as (payload: unknown) => void);
      ids.push(id);
    }
    
    subscriptionIds.current = ids;

    return () => {
      ids.forEach(id => unsubscribe(id));
    };
  }, [eventHandlers, subscribe, unsubscribe]);
}

export function EventLatencyMonitor({ events, onLatencyExceed }: { 
  events: string[]; 
  onLatencyExceed?: (eventName: string, latencyMs: number) => void;
}) {
  const latency = useEventLatency() as Record<string, number>;

  useEffect(() => {
    events.forEach(eventName => {
      const eventLatency = latency[eventName];
      if (eventLatency && eventLatency > 50) {
        console.warn(`Event ${eventName} latency exceeded 50ms: ${eventLatency.toFixed(2)}ms`);
        onLatencyExceed?.(eventName, eventLatency);
      }
    });
  }, [latency, events, onLatencyExceed]);

  return null;
}

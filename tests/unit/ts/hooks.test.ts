import { describe, test, expect, vi, beforeEach } from 'vitest';
import { renderHook, waitFor, act } from '@testing-library/react';
import { useErrorHandler } from '../../../src/hooks/useErrorHandler';
import { useTauriEvent } from '../../../src/hooks/useTauriEvent';
import { mockEvent, resetTauriMocks, setupTauriMockResponse } from '../../../src/test-utils';

describe('useErrorHandler', () => {
  beforeEach(() => {
    vi.spyOn(console, 'error').mockImplementation(() => {});
  });

  test('should initialize with null error', () => {
    const { result } = renderHook(() => useErrorHandler());
    
    expect(result.current.error).toBeNull();
  });

  test('should handle Error object', () => {
    const { result } = renderHook(() => useErrorHandler());
    
    act(() => {
      result.current.handleError(new Error('Test error'));
    });
    
    expect(result.current.error).toBe('Test error');
  });

  test('should handle string error', () => {
    const { result } = renderHook(() => useErrorHandler());
    
    act(() => {
      result.current.handleError('String error message');
    });
    
    expect(result.current.error).toBe('String error message');
  });

  test('should clear error', () => {
    const { result } = renderHook(() => useErrorHandler());
    
    act(() => {
      result.current.handleError('Test error');
    });
    expect(result.current.error).toBe('Test error');
    
    act(() => {
      result.current.clearError();
    });
    expect(result.current.error).toBeNull();
  });

  test('should log error to console', () => {
    const { result } = renderHook(() => useErrorHandler());
    
    act(() => {
      result.current.handleError('Test error');
    });
    
    expect(console.error).toHaveBeenCalledWith('Error:', 'Test error');
  });
});

describe('useTauriEvent', () => {
  beforeEach(() => {
    resetTauriMocks();
  });

  test('should set up event listener', async () => {
    const mockHandler = vi.fn();
    const mockUnlisten = vi.fn();
    
    mockEvent.listen.mockResolvedValueOnce(mockUnlisten);
    
    renderHook(() => useTauriEvent('test:event', mockHandler));
    
    await waitFor(() => {
      expect(mockEvent.listen).toHaveBeenCalledWith('test:event', expect.any(Function));
    });
  });

  test('should call handler when event is received', async () => {
    const mockHandler = vi.fn();
    const mockUnlisten = vi.fn();
    let capturedHandler: ((event: { payload: { test: string } }) => void) | null = null;

    mockEvent.listen.mockImplementationOnce((eventName: string, handler: (event: { payload: { test: string } }) => void) => {
      capturedHandler = handler;
      return Promise.resolve(mockUnlisten);
    });

    renderHook(() => useTauriEvent<{ test: string }>('test:event', mockHandler));

    await waitFor(() => {
      expect(mockEvent.listen).toHaveBeenCalledWith('test:event', expect.any(Function));
    });

    // Simulate receiving an event
    if (capturedHandler) {
      (capturedHandler as (event: { payload: { test: string } }) => void)({ payload: { test: 'data' } });
    }

    expect(mockHandler).toHaveBeenCalledWith({ test: 'data' });
  });

  test('should unlisten on unmount', async () => {
    const mockUnlisten = vi.fn();
    
    mockEvent.listen.mockResolvedValueOnce(mockUnlisten);
    
    const { unmount } = renderHook(() => useTauriEvent('test:event', vi.fn()));
    
    await waitFor(() => {
      expect(mockEvent.listen).toHaveBeenCalled();
    });
    
    unmount();
    
    expect(mockUnlisten).toHaveBeenCalled();
  });

  test('should handle multiple events', async () => {
    const handlers: Record<string, any> = {};
    
    mockEvent.listen.mockImplementation((eventName: string, handler: any) => {
      handlers[eventName] = handler;
      return Promise.resolve(vi.fn());
    });
    
    renderHook(() => useTauriEvent('event:1', vi.fn()));
    renderHook(() => useTauriEvent('event:2', vi.fn()));
    
    await waitFor(() => {
      expect(handlers['event:1']).toBeDefined();
      expect(handlers['event:2']).toBeDefined();
    });
  });

  test('should clean up listener when effect changes', async () => {
    const mockUnlisten = vi.fn();
    
    mockEvent.listen.mockResolvedValue(mockUnlisten);
    
    const { rerender } = renderHook(
      ({ eventName }: { eventName: string }) => useTauriEvent(eventName, vi.fn()),
      { initialProps: { eventName: 'event:1' } }
    );
    
    await waitFor(() => {
      expect(mockEvent.listen).toHaveBeenCalled();
    });
    
    rerender({ eventName: 'event:2' });
    
    await waitFor(() => {
      expect(mockUnlisten).toHaveBeenCalled();
    });
  });

  test('should handle event with complex payload', async () => {
    const mockHandler = vi.fn();
    const mockUnlisten = vi.fn();
    let capturedHandler: ((event: { payload: any }) => void) | null = null;

    mockEvent.listen.mockImplementationOnce((eventName: string, handler: (event: { payload: any }) => void) => {
      capturedHandler = handler;
      return Promise.resolve(mockUnlisten);
    });

    renderHook(() => useTauriEvent('test:event', mockHandler));

    await waitFor(() => {
      expect(mockEvent.listen).toHaveBeenCalled();
    });

    if (capturedHandler) {
      (capturedHandler as (event: { payload: any }) => void)({ payload: { nested: { data: 'value' }, array: [1, 2, 3] } });
    }

    expect(mockHandler).toHaveBeenCalledWith({ nested: { data: 'value' }, array: [1, 2, 3] });
  });
});

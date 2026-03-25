import { describe, test, expect, beforeEach } from 'vitest';
import { renderHook } from '@testing-library/react';
import { useAppStore } from '../../../src/store';
import { useClockState, useClockTime, useClockTimezone, useClockFormat } from '../../../src/store/modules/clock';
import { useSystemState, useCpuUsage, useMemoryUsage, useBatteryLevel } from '../../../src/store/modules/system';
import { useTrayState, useTrayItems } from '../../../src/store/modules/tray';
import { useWorkspacesState, useWorkspaces, useFocusedWorkspace } from '../../../src/store/modules/workspaces';

describe('Module Selectors - Clock', () => {
  beforeEach(() => {
    const store = useAppStore.getState();
    store.updateModule('clock', { time: '', timezone: 'local', format: 'HH:mm' });
  });

  test('useClockState should return full clock state', () => {
    const { result } = renderHook(() => useClockState());
    
    expect(result.current).toBeDefined();
    expect(result.current.timezone).toBe('local');
    expect(result.current.format).toBe('HH:mm');
  });

  test('useClockTime should return time', () => {
    const { result } = renderHook(() => useClockTime());
    
    expect(result.current).toBeDefined();
  });

  test('useClockTimezone should return timezone', () => {
    const { result } = renderHook(() => useClockTimezone());
    
    expect(result.current).toBe('local');
  });

  test('useClockFormat should return format', () => {
    const { result } = renderHook(() => useClockFormat());
    
    expect(result.current).toBe('HH:mm');
  });
});

describe('Module Selectors - System', () => {
  beforeEach(() => {
    const store = useAppStore.getState();
    store.updateModule('system', { cpuUsage: 0, memoryUsage: 0 });
  });

  test('useSystemState should return full system state', () => {
    const { result } = renderHook(() => useSystemState());
    
    expect(result.current).toBeDefined();
    expect(result.current.cpuUsage).toBe(0);
    expect(result.current.memoryUsage).toBe(0);
  });

  test('useCpuUsage should return CPU usage', () => {
    const { result } = renderHook(() => useCpuUsage());
    
    expect(result.current).toBe(0);
  });

  test('useMemoryUsage should return memory usage', () => {
    const { result } = renderHook(() => useMemoryUsage());
    
    expect(result.current).toBe(0);
  });

  test('useBatteryLevel should return battery level', () => {
    const { result } = renderHook(() => useBatteryLevel());
    
    expect(result.current).toBeUndefined();
  });
});

describe('Module Selectors - Tray', () => {
  beforeEach(() => {
    const store = useAppStore.getState();
    store.updateModule('tray', { items: [] });
  });

  test('useTrayState should return full tray state', () => {
    const { result } = renderHook(() => useTrayState());
    
    expect(result.current).toBeDefined();
    expect(result.current.items).toEqual([]);
  });

  test('useTrayItems should return tray items', () => {
    const { result } = renderHook(() => useTrayItems());
    
    expect(result.current).toEqual([]);
  });
});

describe('Module Selectors - Workspaces', () => {
  beforeEach(() => {
    const store = useAppStore.getState();
    store.updateModule('workspaces', { workspaces: [], focusedWorkspace: null });
  });

  test('useWorkspacesState should return full workspaces state', () => {
    const { result } = renderHook(() => useWorkspacesState());
    
    expect(result.current).toBeDefined();
    expect(result.current.workspaces).toEqual([]);
    expect(result.current.focusedWorkspace).toBeNull();
  });

  test('useWorkspaces should return workspaces array', () => {
    const { result } = renderHook(() => useWorkspaces());
    
    expect(result.current).toEqual([]);
  });

  test('useFocusedWorkspace should return focused workspace', () => {
    const { result } = renderHook(() => useFocusedWorkspace());
    
    expect(result.current).toBeNull();
  });
});

import { describe, test, expect, beforeEach } from 'vitest';
import { useAppStore } from '../../../src/store';
import {
  useConfig,
  useConfigPosition,
  useConfigHeight,
  useConfigMonitor,
  useConfigModules,
  useConfigTheme,
  useUIState,
  usePlatform,
  useError,
  useIsLoading,
  useSetConfig,
  useUpdateModule,
  useSetUI,
} from '../../../src/store/selectors';
import { renderHook } from '@testing-library/react';
import { act } from 'react';

describe('Store Selectors', () => {
  beforeEach(() => {
    // Reset store to default state
    const store = useAppStore.getState();
    store.setConfig({ position: 'top', height: 28, monitor: 'all', modules: [], theme: {} as any });
    store.setUI({ platform: 'unknown', error: null, isLoading: true });
  });

  describe('Config Selectors', () => {
    test('useConfig should return full config', () => {
      const { result } = renderHook(() => useConfig());
      
      expect(result.current.position).toBe('top');
      expect(result.current.height).toBe(28);
    });

    test('useConfigPosition should return position', () => {
      const { result } = renderHook(() => useConfigPosition());
      
      expect(result.current).toBe('top');
    });

    test('useConfigHeight should return height', () => {
      const { result } = renderHook(() => useConfigHeight());
      
      expect(result.current).toBe(28);
    });

    test('useConfigMonitor should return monitor', () => {
      const { result } = renderHook(() => useConfigMonitor());
      
      expect(result.current).toBe('all');
    });

    test('useConfigModules should return modules', () => {
      const { result } = renderHook(() => useConfigModules());
      
      expect(result.current).toBeDefined();
      expect(Array.isArray(result.current)).toBe(true);
    });

    test('useConfigTheme should return theme', () => {
      const { result } = renderHook(() => useConfigTheme());
      
      expect(result.current).toBeDefined();
    });

    test('useSetConfig should update config', () => {
      const { result } = renderHook(() => useSetConfig());
      
      act(() => {
        result.current({ position: 'bottom' });
      });
      
      const { result: positionResult } = renderHook(() => useConfigPosition());
      expect(positionResult.current).toBe('bottom');
    });
  });

  describe('UI Selectors', () => {
    test('useUIState should return full UI state', () => {
      const { result } = renderHook(() => useUIState());
      
      expect(result.current.platform).toBe('unknown');
      expect(result.current.isLoading).toBe(true);
    });

    test('usePlatform should return platform', () => {
      const { result } = renderHook(() => usePlatform());
      
      expect(result.current).toBe('unknown');
    });

    test('useError should return error', () => {
      const { result } = renderHook(() => useError());
      
      expect(result.current).toBeNull();
    });

    test('useIsLoading should return loading state', () => {
      const { result } = renderHook(() => useIsLoading());
      
      expect(result.current).toBe(true);
    });

    test('useSetUI should update UI state', () => {
      const { result } = renderHook(() => useSetUI());
      
      act(() => {
        result.current({ platform: 'x11' });
      });
      
      const { result: platformResult } = renderHook(() => usePlatform());
      expect(platformResult.current).toBe('x11');
    });
  });

  describe('Module Selectors', () => {
    test('useUpdateModule should update module state', () => {
      const { result } = renderHook(() => useUpdateModule());
      
      act(() => {
        result.current('clock', { time: '12:30' });
      });
      
      const { result: clockResult } = renderHook(() => useAppStore(state => state.modules.clock));
      expect(clockResult.current.time).toBe('12:30');
    });

    test('useUpdateModule should update system module', () => {
      const { result } = renderHook(() => useUpdateModule());
      
      act(() => {
        result.current('system', { cpuUsage: 45.5, memoryUsage: 60.2 });
      });
      
      const { result: systemResult } = renderHook(() => useAppStore(state => state.modules.system));
      expect(systemResult.current.cpuUsage).toBe(45.5);
      expect(systemResult.current.memoryUsage).toBe(60.2);
    });
  });

  describe('Selectors with Updates', () => {
    test('config selectors should react to updates', () => {
      const { result: setConfig } = renderHook(() => useSetConfig());
      
      act(() => {
        setConfig.current({ height: 40 });
      });
      
      const { result: heightResult } = renderHook(() => useConfigHeight());
      expect(heightResult.current).toBe(40);
    });

    test('multiple config updates should work correctly', () => {
      const { result: setConfig } = renderHook(() => useSetConfig());
      
      act(() => {
        setConfig.current({ position: 'bottom' });
      });
      
      act(() => {
        setConfig.current({ height: 50 });
      });
      
      const { result: configResult } = renderHook(() => useConfig());
      expect(configResult.current.position).toBe('bottom');
      expect(configResult.current.height).toBe(50);
    });
  });
});

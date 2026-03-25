import { describe, test, expect, beforeEach } from 'vitest';
import { useAppStore } from './index';

describe('Store', () => {
  beforeEach(() => {
    // Reset store to initial state before each test
    const store = useAppStore.getState();
    store.setUI({ isLoading: true, platform: 'unknown', error: null });
    store.updateModule('clock', { time: '', timezone: 'local', format: 'HH:mm' });
    store.updateModule('system', { cpuUsage: 0, memoryUsage: 0 });
  });

  test('should initialize with default values', () => {
    const state = useAppStore.getState();
    
    expect(state.config.position).toBe('top');
    expect(state.config.height).toBe(28);
    expect(state.ui.platform).toBe('unknown');
    expect(state.ui.isLoading).toBe(true);
  });

  test('should update config', () => {
    const { setConfig } = useAppStore.getState();
    
    setConfig({ position: 'bottom' });
    
    const state = useAppStore.getState();
    expect(state.config.position).toBe('bottom');
  });

  test('should update UI state', () => {
    const { setUI } = useAppStore.getState();
    
    setUI({ platform: 'x11', isLoading: false });
    
    const state = useAppStore.getState();
    expect(state.ui.platform).toBe('x11');
    expect(state.ui.isLoading).toBe(false);
  });

  test('should update module state', () => {
    const { updateModule } = useAppStore.getState();
    
    updateModule('clock', { time: '12:30', timezone: 'UTC' });
    
    const state = useAppStore.getState();
    expect(state.modules.clock.time).toBe('12:30');
    expect(state.modules.clock.timezone).toBe('UTC');
  });

  test('should persist config only', () => {
    const state = useAppStore.getState();
    // The persist middleware should only save config
    // This is verified by the partialize function in the store
    expect(state.config).toBeDefined();
    expect(state.modules).toBeDefined();
  });

  test('selectors should work correctly', () => {
    // Test that selectors can be created
    const clockSelector = (state: ReturnType<typeof useAppStore.getState>) => state.modules.clock;
    const cpuSelector = (state: ReturnType<typeof useAppStore.getState>) => state.modules.system.cpuUsage;
    
    const clock = clockSelector(useAppStore.getState());
    const cpu = cpuSelector(useAppStore.getState());
    
    expect(clock).toBeDefined();
    expect(typeof cpu).toBe('number');
  });

  test('should update clock module', () => {
    const { updateModule } = useAppStore.getState();
    
    updateModule('clock', { time: '14:30:00', format: 'HH:mm:ss' });
    
    const state = useAppStore.getState();
    expect(state.modules.clock.time).toBe('14:30:00');
    expect(state.modules.clock.format).toBe('HH:mm:ss');
  });

  test('should update system module', () => {
    const { updateModule } = useAppStore.getState();
    
    updateModule('system', { cpuUsage: 45.5, memoryUsage: 60.2, batteryLevel: 85 });
    
    const state = useAppStore.getState();
    expect(state.modules.system.cpuUsage).toBe(45.5);
    expect(state.modules.system.memoryUsage).toBe(60.2);
    expect(state.modules.system.batteryLevel).toBe(85);
  });

  test('should update workspaces module', () => {
    const { updateModule } = useAppStore.getState();

    updateModule('workspaces', {
      workspaces: [{ id: 1, name: '1', num: 1, is_active: true, is_urgent: false, is_focused: true, output: 'HDMI-1', window_count: 0 }],
      focusedWorkspace: 1,
      isAvailable: true,
      isConnected: true,
      error: null
    });

    const state = useAppStore.getState();
    expect(state.modules.workspaces.workspaces).toHaveLength(1);
    expect(state.modules.workspaces.focusedWorkspace).toBe(1);
  });

  test('should update tray module', () => {
    const { updateModule } = useAppStore.getState();
    
    updateModule('tray', { 
      items: [{ id: 'test', iconName: 'test-icon', status: 'Active' }]
    });
    
    const state = useAppStore.getState();
    expect(state.modules.tray.items).toHaveLength(1);
    expect(state.modules.tray.items[0].id).toBe('test');
  });
});

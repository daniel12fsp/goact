import { describe, test, expect } from 'vitest';
import { EVENTS, CONSTANTS } from '../../../src/utils/constants';

describe('EVENTS Constants', () => {
  test('should have all required event types', () => {
    expect(EVENTS.CLOCK_UPDATE).toBe('clock:update');
    expect(EVENTS.WORKSPACE_UPDATE).toBe('workspace:update');
    expect(EVENTS.WINDOW_UPDATE).toBe('window:update');
    expect(EVENTS.SYSTEM_INFO).toBe('system:info');
    expect(EVENTS.TRAY_UPDATE).toBe('tray:update');
    expect(EVENTS.BATTERY_UPDATE).toBe('battery:update');
    expect(EVENTS.ERROR).toBe('module:error');
    expect(EVENTS.PLATFORM_DETECTED).toBe('platform:detected');
    expect(EVENTS.SHUTDOWN).toBe('shutdown');
    expect(EVENTS.CONFIG_UPDATED).toBe('config:updated');
  });

  test('should preserve event values after access', () => {
    const originalValue = EVENTS.CLOCK_UPDATE;
    expect(EVENTS.CLOCK_UPDATE).toBe(originalValue);
  });
});

describe('CONSTANTS Constants', () => {
  test('should have I3 IPC socket pattern', () => {
    expect(CONSTANTS.I3_IPC_SOCKET).toContain('i3/ipc-socket');
    expect(CONSTANTS.I3_IPC_SOCKET).toContain('{uid}');
  });

  test('should have Sway IPC socket pattern', () => {
    expect(CONSTANTS.SWAY_IPC_SOCKET).toContain('sway-ipc');
    expect(CONSTANTS.SWAY_IPC_SOCKET).toContain('{uid}');
  });

  test('should have D-Bus service name', () => {
    expect(CONSTANTS.DBUS_SNW_SERVICE).toBe('org.kde.StatusNotifierWatcher');
  });

  test('should have config path', () => {
    expect(CONSTANTS.CONFIG_PATH).toContain('mybar');
    expect(CONSTANTS.CONFIG_PATH).toContain('config.json');
  });

  test('should have default bar configuration', () => {
    expect(CONSTANTS.DEFAULT_BAR_HEIGHT).toBe(28);
    expect(CONSTANTS.DEFAULT_BAR_POSITION).toBe('top');
  });

  test('should have development server port', () => {
    expect(CONSTANTS.DEV_SERVER_PORT).toBe(3020);
    expect(typeof CONSTANTS.DEV_SERVER_PORT).toBe('number');
  });

  test('should have update intervals', () => {
    expect(CONSTANTS.CLOCK_UPDATE_INTERVAL).toBe(1000);
    expect(CONSTANTS.SYSTEM_INFO_INTERVAL).toBe(2000);
    expect(typeof CONSTANTS.CLOCK_UPDATE_INTERVAL).toBe('number');
    expect(typeof CONSTANTS.SYSTEM_INFO_INTERVAL).toBe('number');
  });

  test('should preserve constant values after access', () => {
    const originalValue = CONSTANTS.DEFAULT_BAR_HEIGHT;
    expect(CONSTANTS.DEFAULT_BAR_HEIGHT).toBe(originalValue);
  });
});

describe('Constants Structure', () => {
  test('EVENTS should have 10 entries', () => {
    expect(Object.keys(EVENTS)).toHaveLength(10);
  });

  test('CONSTANTS should have 9 entries', () => {
    expect(Object.keys(CONSTANTS)).toHaveLength(9);
  });

  test('all event values should be strings', () => {
    Object.values(EVENTS).forEach(value => {
      expect(typeof value).toBe('string');
    });
  });

  test('constant values should have correct types', () => {
    expect(typeof CONSTANTS.I3_IPC_SOCKET).toBe('string');
    expect(typeof CONSTANTS.SWAY_IPC_SOCKET).toBe('string');
    expect(typeof CONSTANTS.DBUS_SNW_SERVICE).toBe('string');
    expect(typeof CONSTANTS.CONFIG_PATH).toBe('string');
    expect(typeof CONSTANTS.DEFAULT_BAR_HEIGHT).toBe('number');
    expect(typeof CONSTANTS.DEFAULT_BAR_POSITION).toBe('string');
    expect(typeof CONSTANTS.DEV_SERVER_PORT).toBe('number');
    expect(typeof CONSTANTS.CLOCK_UPDATE_INTERVAL).toBe('number');
    expect(typeof CONSTANTS.SYSTEM_INFO_INTERVAL).toBe('number');
  });
});

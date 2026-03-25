export const EVENTS = {
  CLOCK_UPDATE: 'clock:update',
  WORKSPACE_UPDATE: 'workspace:update',
  WINDOW_UPDATE: 'window:update',
  SYSTEM_INFO: 'system:info',
  TRAY_UPDATE: 'tray:update',
  BATTERY_UPDATE: 'battery:update',
  ERROR: 'module:error',
  PLATFORM_DETECTED: 'platform:detected',
  SHUTDOWN: 'shutdown',
  CONFIG_UPDATED: 'config:updated',
} as const;

export type EventName = typeof EVENTS[keyof typeof EVENTS];

export const DEBOUNCE_INTERVALS = {
  CLOCK: 100,      // 100ms for clock updates
  SYSTEM_INFO: 150, // 150ms for system info (CPU, memory)
  BATTERY: 200,     // 200ms for battery updates
  DEFAULT: 50,      // 50ms default for other events
} as const;

export const CONSTANTS = {
  I3_IPC_SOCKET: '/run/user/{uid}/i3/ipc-socket.*',
  SWAY_IPC_SOCKET: '/run/user/{uid}/sway-ipc.*',
  DBUS_SNW_SERVICE: 'org.kde.StatusNotifierWatcher',
  CONFIG_PATH: '~/.config/mybar/config.json',
  DEFAULT_BAR_HEIGHT: 28,
  DEFAULT_BAR_POSITION: 'top',
  DEV_SERVER_PORT: 3020,
  CLOCK_UPDATE_INTERVAL: 1000,
  SYSTEM_INFO_INTERVAL: 2000,
} as const;

export const EVENT_TYPE_MAP: Record<string, string> = {
  'workspace:update': 'WorkspaceUpdate',
  'clock:update': 'TimeUpdate',
  'system:info': 'SystemInfo',
  'tray:update': 'TrayUpdate',
  'battery:update': 'BatteryUpdate',
  'module:error': 'Error',
} as const;

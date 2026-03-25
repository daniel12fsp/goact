import { invoke } from '@tauri-apps/api/core';
import { listen, Event } from '@tauri-apps/api/event';

export type DisplayServer = 'x11' | 'wayland' | 'unknown';
export type DockPosition = 'top' | 'bottom' | 'left' | 'right';

export interface DockConfig {
  position: DockPosition;
  size: number;
  monitor_id?: number;
  auto_exclusive_zone: boolean;
  namespace?: string;
}

let currentPlatform: DisplayServer | null = null;

export async function getPlatform(): Promise<DisplayServer> {
  if (currentPlatform) {
    return currentPlatform;
  }
  
  const platform = await invoke<string>('get_platform');
  currentPlatform = platform as DisplayServer;
  return currentPlatform;
}

export function isX11(): Promise<boolean> {
  return getPlatform().then(p => p === 'x11');
}

export function isWayland(): Promise<boolean> {
  return getPlatform().then(p => p === 'wayland');
}

export function isUnknown(): Promise<boolean> {
  return getPlatform().then(p => p === 'unknown');
}

export async function setDockMode(
  position: DockPosition,
  size: number,
  monitorId?: number
): Promise<void> {
  await invoke('cmd_set_dock_mode', {
    position,
    size,
    monitorId
  });
}

export async function getDockConfig(): Promise<DockConfig> {
  const json = await invoke<string>('cmd_get_dock_config');
  return JSON.parse(json);
}

export function onPlatformDetected(
  callback: (platform: DisplayServer) => void
): Promise<() => void> {
  return listen('platform:detected', (event: Event<DisplayServer>) => {
    currentPlatform = event.payload;
    callback(event.payload);
  });
}

export function getDisplayServerName(platform: DisplayServer): string {
  switch (platform) {
    case 'x11':
      return 'X11';
    case 'wayland':
      return 'Wayland';
    case 'unknown':
      return 'Unknown';
    default:
      return 'Unknown';
  }
}

export function isDockPositionValid(position: string): position is DockPosition {
  return ['top', 'bottom', 'left', 'right'].includes(position);
}

export function parseDockPosition(position: string): DockPosition {
  if (isDockPositionValid(position)) {
    return position;
  }
  throw new Error(`Invalid dock position: ${position}`);
}

export async function supportsLayerShell(): Promise<boolean> {
  const platform = await getPlatform();
  return platform === 'wayland';
}

export async function supportsStruts(): Promise<boolean> {
  const platform = await getPlatform();
  return platform === 'x11';
}

import { expect, afterEach, beforeEach, vi } from 'vitest';
import { cleanup } from '@testing-library/react';
import * as matchers from '@testing-library/jest-dom/matchers';


expect.extend(matchers);

// Mock localStorage for tests
const mockLocalStorage = {
  getItem: vi.fn(),
  setItem: vi.fn(),
  removeItem: vi.fn(),
  clear: vi.fn(),
};

Object.defineProperty(window, 'localStorage', {
  value: mockLocalStorage,
});

// Comprehensive Tauri API mocks
export const mockTauriAPI = {
  invoke: vi.fn().mockResolvedValue(undefined),
  listen: vi.fn().mockResolvedValue(vi.fn()),
  emit: vi.fn().mockResolvedValue(undefined),
  getVersion: vi.fn().mockResolvedValue('1.0.0'),
  getName: vi.fn().mockResolvedValue('mybar'),
};

export const mockCore = {
  invoke: mockTauriAPI.invoke,
};

export const mockEvent = {
  listen: mockTauriAPI.listen,
  emit: mockTauriAPI.emit,
  Event: vi.fn(),
};

// Clear all mocks before each test
beforeEach(() => {
  vi.clearAllMocks();
  mockLocalStorage.clear();
  mockLocalStorage.getItem.mockReturnValue(null);
});

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
});

// Mock Tauri API modules
vi.mock('@tauri-apps/api', async () => ({
  invoke: mockTauriAPI.invoke,
}));

vi.mock('@tauri-apps/api/core', async () => ({
  invoke: mockTauriAPI.invoke,
}));

vi.mock('@tauri-apps/api/event', async () => ({
  listen: mockEvent.listen,
  emit: mockEvent.emit,
}));

// Utility to reset Tauri mocks
export function resetTauriMocks() {
  mockTauriAPI.invoke.mockClear();
  mockTauriAPI.listen.mockClear();
  mockTauriAPI.emit.mockClear();
}

// Utility to setup Tauri mock responses
export function setupTauriMockResponse<T>(command: string, response: T) {
  mockTauriAPI.invoke.mockImplementation((cmd: string) => {
    if (cmd === command) {
      return Promise.resolve(response);
    }
    return Promise.resolve(undefined);
  });
}

// Utility to setup Tauri mock error
export function setupTauriMockError(command: string, error: Error) {
  mockTauriAPI.invoke.mockImplementation((cmd: string) => {
    if (cmd === command) {
      return Promise.reject(error);
    }
    return Promise.resolve(undefined);
  });
}

export { render, screen, fireEvent, waitFor, renderHook } from '@testing-library/react';
export { default as userEvent } from '@testing-library/user-event';

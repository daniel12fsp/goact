import { expect, afterEach, vi } from 'vitest';
import { cleanup } from '@testing-library/react';
import * as matchers from '@testing-library/jest-dom/matchers';

expect.extend(matchers);

afterEach(() => {
  cleanup();
});

export const mockTauriAPI = {
  invoke: vi.fn(),
  listen: vi.fn(() => vi.fn()),
  emit: vi.fn(),
};

vi.mock('@tauri-apps/api', () => ({
  invoke: (...args: unknown[]) => mockTauriAPI.invoke(...args),
  listen: (...args: unknown[]) => mockTauriAPI.listen(...args),
  emit: (...args: unknown[]) => mockTauriAPI.emit(...args),
}));

vi.mock('@tauri-apps/api/tauri', () => ({
  invoke: (...args: unknown[]) => mockTauriAPI.invoke(...args),
}));

vi.mock('@tauri-apps/api/event', () => ({
  listen: (...args: unknown[]) => mockTauriAPI.listen(...args),
  emit: (...args: unknown[]) => mockTauriAPI.emit(...args),
}));

export { render, screen, fireEvent, waitFor } from '@testing-library/react';
export { default as userEvent } from '@testing-library/user-event';

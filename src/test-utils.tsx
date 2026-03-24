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
  invoke: mockTauriAPI.invoke,
  listen: mockTauriAPI.listen,
  emit: mockTauriAPI.emit,
}));

vi.mock('@tauri-apps/api/tauri', () => ({
  invoke: mockTauriAPI.invoke,
}));

vi.mock('@tauri-apps/api/event', () => ({
  listen: mockTauriAPI.listen,
  emit: mockTauriAPI.emit,
}));

export { render, screen, fireEvent, waitFor } from '@testing-library/react';
export { default as userEvent } from '@testing-library/user-event';

import { vi } from 'vitest';

export const invoke = vi.fn();
export const listen = vi.fn(() => vi.fn());
export const emit = vi.fn();

export default {
  invoke,
  listen,
  emit,
};

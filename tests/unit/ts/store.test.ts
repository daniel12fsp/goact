import { expect, test, describe } from 'vitest';
import { render, screen } from '@testing-library/react';
import { useAppStore } from '../../../src/store';

describe('Store', () => {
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
});
